package pki

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// chainFixtureDir 是证书夹具目录。
const chainFixtureDir = "../../../testdata/fixtures/pki"

// loadChainFixture 读取一份证书夹具。
func loadChainFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(chainFixtureDir, name))
	if err != nil {
		t.Fatalf("读取夹具 %s 失败：%v", name, err)
	}
	return string(data)
}

// fakeIssuerPEM 生成一张「名字对得上、签名对不上」的伪中间 CA 证书。
//
// 主体与 leaf.crt.pem 的签发者完全一致（因此能按名字接上链），
// 但密钥不同（因此验签必然失败）；且不写 SKID / AKID，
// 免得被密钥标识符的匹配挡在名字匹配之前。
func fakeIssuerPEM(t *testing.T) string {
	t.Helper()
	pair, err := pkisvc.Generate(pkisvc.AlgEC, 0, pkisvc.CurveP256)
	if err != nil {
		t.Fatalf("生成密钥失败：%v", err)
	}
	defer func() { _ = pair.Close() }()

	cert, err := pkisvc.IssueCertificate(pkisvc.CertIssueOptions{
		Subject: []pkisvc.NameEntryInfo{
			{Field: "C", Value: "CN"},
			{Field: "O", Value: "Toolbit Test"},
			{Field: "CN", Value: "Toolbit Test Intermediate CA"},
		},
		Serial:           20241124,
		NotBefore:        time.Now().Add(-time.Hour),
		NotAfter:         time.Now().Add(24 * time.Hour),
		BasicConstraints: &pkisvc.BasicConstraintsOption{IsCA: true},
		AutoKeyID:        false,
	}, pair.Public, pair.Private, nil)
	if err != nil {
		t.Fatalf("签发伪中间证书失败：%v", err)
	}
	defer func() { _ = cert.Close() }()

	pem, err := cert.MarshalPEM()
	if err != nil {
		t.Fatalf("导出 PEM 失败：%v", err)
	}
	return string(pem)
}

// TestChainParseVerifiesLinks 验证链上每对相邻证书都按「名字 + 签名」判定通过。
func TestChainParseVerifiesLinks(t *testing.T) {
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: loadChainFixture(t, "chain.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.LinkBasis != linkBasisNameSignature {
		t.Errorf("LinkBasis = %q，期望 %q", data.LinkBasis, linkBasisNameSignature)
	}
	if !data.LinkVerified {
		t.Errorf("LinkVerified = false，期望 true")
	}
	if data.SignaturesVerified != 2 {
		t.Errorf("SignaturesVerified = %d，期望 2", data.SignaturesVerified)
	}
	// 链首没有上一级：不参与判定。
	if data.Chain[0].Link.Basis != "" || data.Chain[0].Link.Verified {
		t.Errorf("链首的连接结论应为空：%+v", data.Chain[0].Link)
	}
	for i := 1; i < len(data.Chain); i++ {
		link := data.Chain[i].Link
		if link.Basis != linkBasisNameSignature {
			t.Errorf("第 %d 张的判定依据 = %q，期望 %q", i, link.Basis, linkBasisNameSignature)
		}
		if !link.NameLinked {
			t.Errorf("第 %d 张的名字链接不成立", i)
		}
		if !link.SignatureVerified {
			t.Errorf("第 %d 张的验签不成立", i)
		}
		if !link.Verified {
			t.Errorf("第 %d 张的连接结论不成立", i)
		}
		if link.VerifyReason != "" {
			t.Errorf("第 %d 张的验签原因 = %q，期望空", i, link.VerifyReason)
		}
	}
}

// TestChainParseWithoutLinks 验证只有一张证书时不做任何判定。
//
// 「没验过」不等于「验过了」：没有相邻证书就没有可判定的连接。
func TestChainParseWithoutLinks(t *testing.T) {
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: loadChainFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.LinkBasis != "" {
		t.Errorf("LinkBasis = %q，期望空", data.LinkBasis)
	}
	if data.LinkVerified {
		t.Error("LinkVerified = true，期望 false")
	}
	if data.SignaturesVerified != 0 {
		t.Errorf("SignaturesVerified = %d，期望 0", data.SignaturesVerified)
	}
}

// TestChainParseReportsSignatureInvalid 验证名字对得上但签名对不上时给出稳定码。
func TestChainParseReportsSignatureInvalid(t *testing.T) {
	bundle := loadChainFixture(t, "leaf.crt.pem") + "\n" + fakeIssuerPEM(t)
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: bundle, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if len(data.Chain) != 2 {
		t.Fatalf("链长度 = %d，期望 2", len(data.Chain))
	}
	if data.LinkVerified {
		t.Error("LinkVerified = true，期望 false")
	}
	if data.SignaturesVerified != 0 {
		t.Errorf("SignaturesVerified = %d，期望 0", data.SignaturesVerified)
	}
	if data.LinkBasis != linkBasisName {
		t.Errorf("LinkBasis = %q，期望 %q", data.LinkBasis, linkBasisName)
	}
	link := data.Chain[1].Link
	if !link.NameLinked {
		t.Error("名字链接不成立")
	}
	if link.SignatureVerified {
		t.Error("验签不应成立")
	}
	if link.Verified {
		t.Error("连接结论不应成立")
	}
	if link.VerifyReason != pkisvc.LinkReasonSignatureInvalid {
		t.Errorf("验签原因 = %q，期望 %q", link.VerifyReason, pkisvc.LinkReasonSignatureInvalid)
	}
}

// TestChainParseRejectsInvalidBundle 验证非法材料给出稳定的错误码。
func TestChainParseRejectsInvalidBundle(t *testing.T) {
	_, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: "not a certificate", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法证书应报错")
	}
	if code := toolerr.From(err).Code; code != toolerr.CodeInvalidPEM {
		t.Errorf("错误码 = %s，期望 %s", code, toolerr.CodeInvalidPEM)
	}
}

// TestChainVerifyHostnameStatus 验证主机名检查的三态结论与稳定码。
func TestChainVerifyHostnameStatus(t *testing.T) {
	cases := []struct {
		name    string
		host    string
		status  string
		errCode string
	}{
		{name: "match", host: "leaf.example.com", status: hostnameStatusMatch},
		{name: "mismatch", host: "other.example.com", status: hostnameStatusMismatch, errCode: hostnameErrorMismatch},
		{name: "notChecked", host: "", status: hostnameStatusNotChecked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ChainVerify(context.Background(), &ChainVerifyRequest{
				Bundle:       PemBundle{Data: loadChainFixture(t, "chain.pem"), Format: "pem"},
				TrustedRoots: []PemBundle{{Data: loadChainFixture(t, "ca.crt.pem"), Format: "pem"}},
				Host:         tc.host,
			})
			if err != nil {
				t.Fatalf("ChainVerify 失败：%v", err)
			}
			data := res.Data.(*ChainVerifyResult)
			if data.HostnameStatus != tc.status {
				t.Errorf("HostnameStatus = %q，期望 %q", data.HostnameStatus, tc.status)
			}
			if data.HostnameError != tc.errCode {
				t.Errorf("HostnameError = %q，期望 %q", data.HostnameError, tc.errCode)
			}
			// 兼容字段：与三态结论保持一致。
			if tc.status == hostnameStatusMatch && !data.HostnameMatch {
				t.Error("HostnameMatch = false，期望 true")
			}
			if tc.status == hostnameStatusMismatch && data.HostnameMatch {
				t.Error("HostnameMatch = true，期望 false")
			}
			// chainPem 给出可直接下载的整链文本。
			if got := strings.Count(data.ChainPem, "BEGIN CERTIFICATE"); got != 3 {
				t.Errorf("ChainPem 的证书数 = %d，期望 3", got)
			}
			if !strings.HasSuffix(data.ChainPem, "\n") {
				t.Error("ChainPem 未以换行收尾")
			}
		})
	}
}

// TestChainVerifyRejectsInvalidBundle 验证非法材料给出稳定的错误码。
func TestChainVerifyRejectsInvalidBundle(t *testing.T) {
	_, err := ChainVerify(context.Background(), &ChainVerifyRequest{
		Bundle: PemBundle{Data: "not a certificate", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法证书应报错")
	}
	if code := toolerr.From(err).Code; code != toolerr.CodeInvalidPEM {
		t.Errorf("错误码 = %s，期望 %s", code, toolerr.CodeInvalidPEM)
	}
}

// TestChainRepairExposesChainPemText 验证补全后的链能直接复制与下载。
func TestChainRepairExposesChainPemText(t *testing.T) {
	res, err := ChainRepair(context.Background(), &ChainRepairRequest{
		Cert:          PemBundle{Data: loadChainFixture(t, "leaf.crt.pem"), Format: "pem"},
		Intermediates: []PemBundle{{Data: loadChainFixture(t, "inter.crt.pem"), Format: "pem"}},
		TrustedRoots:  []PemBundle{{Data: loadChainFixture(t, "ca.crt.pem"), Format: "pem"}},
	})
	if err != nil {
		t.Fatalf("ChainRepair 失败：%v", err)
	}
	data := res.Data.(*ChainRepairResult)
	if len(data.ChainPem) != 3 {
		t.Fatalf("链长度 = %d，期望 3", len(data.ChainPem))
	}
	if data.ChainPemText == "" {
		t.Fatal("ChainPemText 为空")
	}
	if got := strings.Count(data.ChainPemText, "BEGIN CERTIFICATE"); got != 3 {
		t.Errorf("ChainPemText 的证书数 = %d，期望 3", got)
	}
	for i, block := range data.ChainPem {
		if !strings.Contains(data.ChainPemText, strings.TrimSpace(block)) {
			t.Errorf("ChainPemText 缺少第 %d 块 PEM", i)
		}
	}
}

// TestChainRepairRejectsInvalidCertificate 验证非法材料给出稳定的错误码。
func TestChainRepairRejectsInvalidCertificate(t *testing.T) {
	_, err := ChainRepair(context.Background(), &ChainRepairRequest{
		Cert: PemBundle{Data: "not a certificate", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法证书应报错")
	}
	if code := toolerr.From(err).Code; code != toolerr.CodeInvalidCert {
		t.Errorf("错误码 = %s，期望 %s", code, toolerr.CodeInvalidCert)
	}
}
