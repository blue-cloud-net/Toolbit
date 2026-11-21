package pkisvc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 本文件覆盖 v0.6.0 的「写」侧能力：CSR 生成、证书签发、CRL 签发、
// 吊销判定、OCSP、PKCS#12、PKCS#7。
//
// 全部材料在测试内临时生成，**不**依赖任何真实密钥或证书。

// newTestKey 生成一把测试用的密钥。
func newTestKey(t *testing.T, algorithm string, bits int, curve string) *PrivateKey {
	t.Helper()
	pair, err := Generate(algorithm, bits, curve)
	if err != nil {
		t.Fatalf("生成 %s 密钥失败：%v", algorithm, err)
	}
	t.Cleanup(func() { _ = pair.Close() })
	return pair.Private
}

// newTestPair 生成一把测试用的密钥对（保留公钥句柄）。
func newTestPair(t *testing.T, algorithm string, bits int, curve string) *KeyPair {
	t.Helper()
	pair, err := Generate(algorithm, bits, curve)
	if err != nil {
		t.Fatalf("生成 %s 密钥失败：%v", algorithm, err)
	}
	t.Cleanup(func() { _ = pair.Close() })
	return pair
}

// testSubject 返回一组测试用的 DN 条目。
func testSubject(cn string) []NameEntryInfo {
	return []NameEntryInfo{
		{Field: "C", Value: "CN"},
		{Field: "O", Value: "Toolbit Test"},
		{Field: "CN", Value: cn},
	}
}

// issueTestCA 签发一张测试用 CA 证书。
func issueTestCA(t *testing.T, pair *KeyPair, cn string) *Certificate {
	t.Helper()
	serial, err := RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	now := time.Now()
	cert, err := IssueCertificate(CertIssueOptions{
		Subject:          testSubject(cn),
		Serial:           serial,
		NotBefore:        now.Add(-time.Hour),
		NotAfter:         now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:         []string{"critical", "keyCertSign", "cRLSign"},
		BasicConstraints: &BasicConstraintsOption{IsCA: true, PathLen: 1},
		AutoKeyID:        true,
	}, pair.Public, pair.Private, nil)
	if err != nil {
		t.Fatalf("签发 CA 证书失败：%v", err)
	}
	t.Cleanup(func() { _ = cert.Close() })
	return cert
}

// issueTestLeaf 用 CA 签发一张测试用叶证书。
func issueTestLeaf(t *testing.T, leaf *KeyPair, ca *Certificate, caKey *PrivateKey,
	cn string) *Certificate {
	t.Helper()
	serial, err := RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	now := time.Now()
	cert, err := IssueCertificate(CertIssueOptions{
		Subject:          testSubject(cn),
		Serial:           serial,
		NotBefore:        now.Add(-time.Hour),
		NotAfter:         now.Add(365 * 24 * time.Hour),
		SAN:              []string{"DNS:" + cn},
		KeyUsage:         []string{"critical", "digitalSignature", "keyEncipherment"},
		ExtendedKeyUsage: []string{"serverAuth"},
		BasicConstraints: &BasicConstraintsOption{IsCA: false, PathLen: -1},
		AutoKeyID:        true,
	}, leaf.Public, caKey, ca)
	if err != nil {
		t.Fatalf("签发叶证书失败：%v", err)
	}
	t.Cleanup(func() { _ = cert.Close() })
	return cert
}

func TestCreateCSRAndParse(t *testing.T) {
	key := newTestKey(t, AlgRSA, 2048, "")

	result, err := CreateCSR(CSRGenOptions{
		Subject: testSubject("csr.example.com"),
		SANEntries: []SANEntry{
			{Type: SANTypeDNS, Value: "csr.example.com"},
			{Type: SANTypeDNS, Value: "www.csr.example.com"},
		},
		KeyUsage:          []string{"critical", "digitalSignature"},
		BasicConstraints:  &BasicConstraintsOption{IsCA: false, PathLen: -1},
		ChallengePassword: "test-only",
	}, key)
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}

	if !strings.Contains(string(result.PEM), "CERTIFICATE REQUEST") {
		t.Fatalf("CSR PEM 标签不正确：\n%s", result.PEM)
	}
	if result.Info == nil || !result.Info.SignatureValid {
		t.Fatal("自签名校验应通过")
	}
	if !result.Info.ChallengePasswordPresent {
		t.Error("ChallengePasswordPresent 应为 true")
	}
	if len(result.Info.SAN) != 2 {
		t.Errorf("SAN 条目数 = %d，期望 2", len(result.Info.SAN))
	}
	if result.Info.SAN[0].Type != SANTypeDNS || result.Info.SAN[0].Value != "csr.example.com" {
		t.Errorf("SAN[0] = %+v，期望 dns/csr.example.com", result.Info.SAN[0])
	}

	// 重新解析应得到同样结论（PEM 可被独立读取）。
	parsed, err := ParseCSR(result.PEM, true)
	if err != nil {
		t.Fatalf("解析刚生成的 CSR 失败：%v", err)
	}
	if !parsed.SignatureValid {
		t.Error("重新解析后 signatureValid 应为 true")
	}
	if parsed.FingerprintSHA256 != result.Info.FingerprintSHA256 {
		t.Error("两次解析的指纹应一致")
	}
}

func TestCreateCSRRejectsInvalidDN(t *testing.T) {
	key := newTestKey(t, AlgEC, 0, CurveP256)

	_, err := CreateCSR(CSRGenOptions{
		Subject: []NameEntryInfo{{Field: "NotAField", Value: "x"}},
	}, key)
	if err == nil {
		t.Fatal("非法 DN 字段名应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeInvalidField {
		t.Fatalf("期望 INVALID_FIELD，实际 %v", err)
	}
}

// TestCreateCSRWithDigest 验证显式签名摘要生效。
//
// 上游 `SignWithDigest` 在 v0.14.0 起可用；不传摘要时保持「按密钥类型自动」。
func TestCreateCSRWithDigest(t *testing.T) {
	cases := []struct {
		name      string
		algorithm string
		bits      int
		curve     string
		digest    string
		wantAlg   string
	}{
		{"RSA/SHA-384", AlgRSA, 2048, "", DigestSHA384, "RSA-SHA384"},
		{"RSA/SHA-512", AlgRSA, 2048, "", DigestSHA512, "RSA-SHA512"},
		{"EC/SHA-384", AlgEC, 0, CurveP256, DigestSHA384, "ecdsa-with-SHA384"},
		{"默认行为", AlgRSA, 2048, "", "", "RSA-SHA256"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key := newTestKey(t, tc.algorithm, tc.bits, tc.curve)

			result, err := CreateCSR(CSRGenOptions{
				Subject: testSubject("digest.example.com"),
				Digest:  tc.digest,
			}, key)
			if err != nil {
				t.Fatalf("生成 CSR 失败：%v", err)
			}
			if result.Info == nil {
				t.Fatal("元信息不应为空")
			}
			if result.Info.SignatureAlgorithm != tc.wantAlg {
				t.Errorf("签名算法 = %q，期望 %q", result.Info.SignatureAlgorithm, tc.wantAlg)
			}
			if !result.Info.SignatureValid {
				t.Error("自签名校验应通过")
			}

			// 独立解析应得到同样的结论。
			parsed, err := ParseCSR(result.PEM, true)
			if err != nil {
				t.Fatalf("解析 CSR 失败：%v", err)
			}
			if parsed.SignatureAlgorithm != tc.wantAlg {
				t.Errorf("重新解析的签名算法 = %q，期望 %q", parsed.SignatureAlgorithm, tc.wantAlg)
			}
		})
	}
}

// TestCreateCSRRejectsIncompatibleDigest 验证摘要与密钥不兼容时直接报错。
//
// Ed25519 / Ed448 没有摘要概念，SM2 只接受 SM3 —— 这两类组合
// 必须**明确报错**，不能静默回落成默认摘要。
func TestCreateCSRRejectsIncompatibleDigest(t *testing.T) {
	cases := []struct {
		name      string
		algorithm string
		bits      int
		curve     string
		digest    string
	}{
		{"Ed25519 + SHA-256", AlgEd25519, 0, "", DigestSHA256},
		{"Ed448 + SHA-384", AlgEd448, 0, "", DigestSHA384},
		{"SM2 + SHA-256", AlgSM2, 0, "", DigestSHA256},
		{"RSA + SM3", AlgRSA, 2048, "", DigestSM3},
		{"EC + SM3", AlgEC, 0, CurveP256, DigestSM3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key := newTestKey(t, tc.algorithm, tc.bits, tc.curve)

			_, err := CreateCSR(CSRGenOptions{
				Subject: testSubject("digest.example.com"),
				Digest:  tc.digest,
			}, key)
			if err == nil {
				t.Fatal("不兼容的摘要组合应报错")
			}
		})
	}
}

// TestValidateSigningDigest 验证摘要取值域与密钥兼容性校验。
func TestValidateSigningDigest(t *testing.T) {
	if err := ValidateSigningDigest("", AlgRSA); err != nil {
		t.Errorf("空摘要应通过（按密钥类型自动）：%v", err)
	}
	if err := ValidateSigningDigest(DigestSHA384, AlgRSA); err != nil {
		t.Errorf("RSA + SHA-384 应通过：%v", err)
	}
	if err := ValidateSigningDigest(DigestSM3, AlgSM2); err != nil {
		t.Errorf("SM2 + SM3 应通过：%v", err)
	}
	if err := ValidateSigningDigest(DigestSHA256, AlgSM2); err == nil {
		t.Error("SM2 + SHA-256 应报错")
	}
	if err := ValidateSigningDigest(DigestSHA256, AlgEd25519); err == nil {
		t.Error("Ed25519 + SHA-256 应报错")
	}
	if err := ValidateSigningDigest("NOT-A-DIGEST", AlgRSA); err == nil {
		t.Error("未知摘要名应报错")
	}

	// Ed25519 / Ed448 没有可选摘要。
	if got := SigningDigestsFor(AlgEd25519); len(got) != 0 {
		t.Errorf("Ed25519 的可选摘要 = %v，期望空", got)
	}
	if got := SigningDigestsFor(AlgSM2); len(got) != 1 || got[0] != DigestSM3 {
		t.Errorf("SM2 的可选摘要 = %v，期望 [SM3]", got)
	}
	// SM3 与 RSA / EC 不兼容。
	if got := SigningDigestsFor(AlgRSA); len(got) != 3 {
		t.Errorf("RSA 的可选摘要 = %v，期望 3 项", got)
	}
	for _, d := range SigningDigestsFor(AlgRSA) {
		if d == DigestSM3 {
			t.Error("RSA 的可选摘要不应包含 SM3")
		}
	}
}

func TestIssueCertificateSelfSigned(t *testing.T) {
	pair := newTestPair(t, AlgSM2, 0, "")
	serial, err := RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	now := time.Now()

	cert, err := IssueCertificate(CertIssueOptions{
		Subject:          testSubject("self.example.com"),
		Serial:           serial,
		NotBefore:        now.Add(-time.Minute),
		NotAfter:         now.Add(24 * time.Hour),
		BasicConstraints: &BasicConstraintsOption{IsCA: true, PathLen: -1},
		AutoKeyID:        true,
	}, pair.Public, pair.Private, nil)
	if err != nil {
		t.Fatalf("自签证书失败：%v", err)
	}
	defer func() { _ = cert.Close() }()

	info, err := Describe(cert, zeroTime, nil)
	if err != nil {
		t.Fatalf("Describe 失败：%v", err)
	}
	if !info.SelfSigned {
		t.Error("SelfSigned 应为 true")
	}
	if info.SubjectKeyID == "" || info.AuthorityKeyID == "" {
		t.Errorf("SKID / AKID 应自动补齐：skid=%q akid=%q", info.SubjectKeyID, info.AuthorityKeyID)
	}
	if info.SubjectKeyID != info.AuthorityKeyID {
		t.Error("自签场景 SKID 与 AKID 应相同")
	}
	if info.Serial == "" {
		t.Error("序列号不应为空")
	}
}

func TestIssueCertificateByCA(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Test Root CA")

	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "leaf.toolbit.test")

	info, err := Describe(leaf, zeroTime, nil)
	if err != nil {
		t.Fatalf("Describe 失败：%v", err)
	}
	if info.SelfSigned {
		t.Error("CA 签发的证书不应判为自签")
	}
	if !strings.Contains(info.IssuerText, "Test Root CA") {
		t.Errorf("IssuerText = %q，期望包含 Test Root CA", info.IssuerText)
	}

	caInfo, err := Describe(ca, zeroTime, nil)
	if err != nil {
		t.Fatalf("Describe CA 失败：%v", err)
	}
	if info.AuthorityKeyID != caInfo.SubjectKeyID {
		t.Errorf("叶证书 AKID (%q) 应等于 CA 的 SKID (%q)",
			info.AuthorityKeyID, caInfo.SubjectKeyID)
	}
	if len(info.SAN) == 0 || info.SAN[0] != "DNS:leaf.toolbit.test" {
		t.Errorf("SAN = %v，期望包含 DNS:leaf.toolbit.test", info.SAN)
	}
}

func TestIssueCertificateKeyMismatch(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Mismatch CA")
	other := newTestPair(t, AlgEC, 0, CurveP256)

	serial, err := RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	now := time.Now()

	// 自签模式：公钥与签名私钥不配对。
	_, err = IssueCertificate(CertIssueOptions{
		Subject:   testSubject("bad.example.com"),
		Serial:    serial,
		NotBefore: now.Add(-time.Minute),
		NotAfter:  now.Add(time.Hour),
	}, other.Public, caPair.Private, nil)
	if err == nil {
		t.Fatal("自签模式下公钥与签名私钥不配对应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeKeyMismatch {
		t.Fatalf("期望 KEY_MISMATCH，实际 %v", err)
	}

	// CA 模式：签名私钥与签发者证书不配对。
	_, err = IssueCertificate(CertIssueOptions{
		Subject:   testSubject("bad.example.com"),
		Serial:    serial,
		NotBefore: now.Add(-time.Minute),
		NotAfter:  now.Add(time.Hour),
	}, other.Public, other.Private, ca)
	if err == nil {
		t.Fatal("CA 模式下签名私钥与签发者证书不配对应报错")
	}
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeKeyMismatch {
		t.Fatalf("期望 KEY_MISMATCH，实际 %v", err)
	}
}

func TestIssueCertificateInvalidValidity(t *testing.T) {
	pair := newTestPair(t, AlgEC, 0, CurveP256)
	now := time.Now()

	_, err := IssueCertificate(CertIssueOptions{
		Subject:   testSubject("bad.example.com"),
		Serial:    1,
		NotBefore: now,
		NotAfter:  now.Add(-time.Hour),
	}, pair.Public, pair.Private, nil)
	if err == nil {
		t.Fatal("notAfter 早于 notBefore 应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeNotAfterBeforeNow {
		t.Fatalf("期望 NOT_AFTER_BEFORE_NOW，实际 %v", err)
	}
}

func TestCreateCRLAndCheckRevocation(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "CRL CA")

	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	revoked := issueTestLeaf(t, leafPair, ca, caPair.Private, "revoked.toolbit.test")

	goodPair := newTestPair(t, AlgEC, 0, CurveP256)
	good := issueTestLeaf(t, goodPair, ca, caPair.Private, "good.toolbit.test")

	now := time.Now()
	result, err := CreateCRL(ca, caPair.Private, CRLGenOptions{
		ThisUpdate: now,
		NextUpdate: now.Add(24 * time.Hour),
	}, []CRLRevokeItem{{
		Cert:   revoked,
		Reason: ReasonKeyCompromise,
	}})
	if err != nil {
		t.Fatalf("签发 CRL 失败：%v", err)
	}
	if result.Info == nil {
		t.Fatal("CRL 元信息不应为空")
	}
	if len(result.Info.Revoked) != 1 {
		t.Fatalf("吊销条目数 = %d，期望 1", len(result.Info.Revoked))
	}
	if result.Info.Revoked[0].ReasonText != "keyCompromise" {
		t.Errorf("原因名 = %q，期望 keyCompromise", result.Info.Revoked[0].ReasonText)
	}
	if result.Info.Number == 0 {
		t.Error("CRL Number 应自动生成")
	}

	crl, err := LoadRevocationList(result.PEM, true)
	if err != nil {
		t.Fatalf("加载刚签发的 CRL 失败：%v", err)
	}
	defer func() { _ = crl.Close() }()

	check, err := CheckRevocation(revoked, crl, ca, zeroTime)
	if err != nil {
		t.Fatalf("吊销判定失败：%v", err)
	}
	if check.Status != RevocationRevoked {
		t.Errorf("已吊销证书状态 = %q，期望 %q", check.Status, RevocationRevoked)
	}
	if !check.SignatureVerified {
		t.Error("给了 issuer 时应完成验签")
	}
	if check.ReasonCode != ReasonKeyCompromise {
		t.Errorf("原因码 = %d，期望 %d", check.ReasonCode, ReasonKeyCompromise)
	}

	checkGood, err := CheckRevocation(good, crl, ca, zeroTime)
	if err != nil {
		t.Fatalf("吊销判定失败：%v", err)
	}
	if checkGood.Status != RevocationGood {
		t.Errorf("未吊销证书状态 = %q，期望 %q", checkGood.Status, RevocationGood)
	}
}

func TestCheckRevocationWithoutIssuerIsUnverified(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Unverified CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "u.toolbit.test")

	now := time.Now()
	result, err := CreateCRL(ca, caPair.Private, CRLGenOptions{
		ThisUpdate: now,
		NextUpdate: now.Add(time.Hour),
	}, nil)
	if err != nil {
		t.Fatalf("签发空 CRL 失败：%v", err)
	}

	crl, err := LoadRevocationList(result.DER, false)
	if err != nil {
		t.Fatalf("加载 CRL 失败：%v", err)
	}
	defer func() { _ = crl.Close() }()

	check, err := CheckRevocation(leaf, crl, nil, zeroTime)
	if err != nil {
		t.Fatalf("吊销判定失败：%v", err)
	}
	if check.Status == RevocationGood {
		t.Fatal("未验签时不得返回 good")
	}
	if check.Status != RevocationUnverified {
		t.Errorf("状态 = %q，期望 %q", check.Status, RevocationUnverified)
	}
	if check.SignatureVerified {
		t.Error("未给 issuer 时 SignatureVerified 应为 false")
	}
}

func TestCreateCRLRejectsReservedReason(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Reason CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "r.toolbit.test")

	now := time.Now()
	_, err := CreateCRL(ca, caPair.Private, CRLGenOptions{
		ThisUpdate: now,
		NextUpdate: now.Add(time.Hour),
	}, []CRLRevokeItem{{Cert: leaf, Reason: 7}})
	if err == nil {
		t.Fatal("保留原因码 7 应被拒绝")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeInvalidField {
		t.Fatalf("期望 INVALID_FIELD，实际 %v", err)
	}
}

func TestCreateCRLRejectsStaleWindow(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Window CA")
	now := time.Now()

	_, err := CreateCRL(ca, caPair.Private, CRLGenOptions{
		ThisUpdate: now,
		NextUpdate: now.Add(-time.Hour),
	}, nil)
	if err == nil {
		t.Fatal("nextUpdate 早于 thisUpdate 应报错")
	}
}

func TestCheckRevocationRejectsStaleCRL(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Stale CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "s.toolbit.test")

	past := time.Now().Add(-48 * time.Hour)
	result, err := CreateCRL(ca, caPair.Private, CRLGenOptions{
		ThisUpdate: past,
		NextUpdate: past.Add(time.Hour),
	}, nil)
	if err != nil {
		t.Fatalf("签发 CRL 失败：%v", err)
	}

	crl, err := LoadRevocationList(result.PEM, true)
	if err != nil {
		t.Fatalf("加载 CRL 失败：%v", err)
	}
	defer func() { _ = crl.Close() }()

	_, err = CheckRevocation(leaf, crl, ca, zeroTime)
	if err == nil {
		t.Fatal("过期 CRL 不应作为吊销依据")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeInvalidCRL {
		t.Fatalf("期望 INVALID_CRL，实际 %v", err)
	}
}

func TestOCSPRequestAndResponseError(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "OCSP CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "ocsp.toolbit.test")

	for _, hash := range OCSPHashes() {
		result, err := CreateOCSPRequestDER(leaf, ca, hash)
		if err != nil {
			t.Fatalf("生成 OCSP 请求（%s）失败：%v", hash, err)
		}
		if len(result.DER) == 0 {
			t.Fatalf("OCSP 请求（%s）的 DER 为空", hash)
		}
		if result.Hash != hash {
			t.Errorf("Hash = %q，期望 %q", result.Hash, hash)
		}
	}

	_, err := CreateOCSPRequestDER(leaf, ca, "sha512")
	if err == nil {
		t.Fatal("不支持的 OCSP 哈希算法应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeUnsupportedAlgorithm {
		t.Fatalf("期望 UNSUPPORTED_ALGORITHM，实际 %v", err)
	}

	// 用 OCSP 请求字节冒充响应：必须被拒绝，而不是解析出垃圾结论。
	req, err := CreateOCSPRequestDER(leaf, ca, OCSPHashSHA256)
	if err != nil {
		t.Fatalf("生成 OCSP 请求失败：%v", err)
	}
	if _, err := ParseOCSPResponseDER(req.DER, leaf, ca); err == nil {
		t.Fatal("把请求当响应解析应报错")
	}
}

// TestOCSPResponseLevelFailureIsNotGood 验证响应级失败不会被当成「证书正常」。
//
// 上游在 `Status != 0` 时只填响应级字段，`CertStatus` 留零值 ——
// 而零值恰好是 `OCSPCertGood`。直接读 `CertStatus` 会误报「正常」，
// 因此必须经 `CertStatusName()` 判定。
func TestOCSPResponseLevelFailureIsNotGood(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "OCSP Status CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "ocsp-status.toolbit.test")

	// `SEQUENCE { [0] { INTEGER 1 } }` = responseStatus = malformedRequest。
	der := []byte{0x30, 0x03, 0x0a, 0x01, 0x01}
	resp, err := ParseOCSPResponseDER(der, leaf, ca)
	if err != nil {
		t.Fatalf("解析响应级失败应成功：%v", err)
	}
	defer func() { _ = resp.Close() }()

	info := resp.Info()
	if info.Status == 0 {
		t.Fatalf("期望响应级状态非 0，实际 %d", info.Status)
	}
	if got := info.CertStatusName(); got != OCSPStatusUnknown {
		t.Errorf("响应级失败时的证书状态 = %q，期望 %q", got, OCSPStatusUnknown)
	}
}

func TestPKCS12RoundTrip(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "P12 CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "p12.toolbit.test")

	der, err := PackPKCS12(leaf, leafPair.Private, PKCS12PackOptions{
		Password:     "test-pass",
		FriendlyName: "toolbit-test",
		CACerts:      []*Certificate{ca},
	})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}

	bundle, err := ParsePKCS12(der, "test-pass")
	if err != nil {
		t.Fatalf("解析 PKCS#12 失败：%v", err)
	}
	if bundle.Certificate == nil {
		t.Fatal("主证书不应为空")
	}
	if bundle.PrivateKey == nil {
		t.Fatal("私钥不应为空")
	}
	if len(bundle.CACerts) != 1 {
		t.Errorf("CA 链长度 = %d，期望 1", len(bundle.CACerts))
	}
	if err := bundle.Close(); err != nil {
		t.Errorf("关闭 Bundle 失败：%v", err)
	}
	// 幂等：重复关闭不应报错。
	if err := bundle.Close(); err != nil {
		t.Errorf("重复关闭 Bundle 失败：%v", err)
	}
}

func TestPKCS12WrongPassphrase(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "P12 Bad CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "p12b.toolbit.test")

	der, err := PackPKCS12(leaf, leafPair.Private, PKCS12PackOptions{Password: "right"})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}

	_, err = ParsePKCS12(der, "wrong")
	if err == nil {
		t.Fatal("错误口令应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodePassphraseIncorrect {
		t.Fatalf("期望 PASSPHRASE_INCORRECT，实际 %v", err)
	}
}

func TestPKCS12ChangePassword(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "P12 Chg CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "p12c.toolbit.test")

	der, err := PackPKCS12(leaf, leafPair.Private, PKCS12PackOptions{Password: "old-pass"})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}

	updated, err := ChangePKCS12Password(der, "old-pass", "new-pass")
	if err != nil {
		t.Fatalf("改口令失败：%v", err)
	}

	if _, err := ParsePKCS12(updated, "old-pass"); err == nil {
		t.Fatal("旧口令应失效")
	}
	bundle, err := ParsePKCS12(updated, "new-pass")
	if err != nil {
		t.Fatalf("新口令应可用：%v", err)
	}
	if err := bundle.Close(); err != nil {
		t.Errorf("关闭 Bundle 失败：%v", err)
	}
}

func TestPKCS12KeyMismatch(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "P12 Mix CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "p12m.toolbit.test")
	other := newTestPair(t, AlgEC, 0, CurveP256)

	_, err := PackPKCS12(leaf, other.Private, PKCS12PackOptions{Password: "x"})
	if err == nil {
		t.Fatal("私钥与证书不配对时应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeKeyMismatch {
		t.Fatalf("期望 KEY_MISMATCH，实际 %v", err)
	}
}

func TestPKCS7RoundTrip(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "P7 CA")
	leafPair := newTestPair(t, AlgEC, 0, CurveP256)
	leaf := issueTestLeaf(t, leafPair, ca, caPair.Private, "p7.toolbit.test")

	der, err := BuildPKCS7([]*Certificate{leaf, ca})
	if err != nil {
		t.Fatalf("打包 PKCS#7 失败：%v", err)
	}

	certs, err := ExtractPKCS7(der)
	if err != nil {
		t.Fatalf("提取 PKCS#7 失败：%v", err)
	}
	if len(certs) != 2 {
		t.Fatalf("提取证书数 = %d，期望 2", len(certs))
	}
	for _, cert := range certs {
		if err := cert.Close(); err != nil {
			t.Errorf("关闭证书失败：%v", err)
		}
	}

	if pem := EncodePKCS7PEM(der); !strings.Contains(string(pem), "PKCS7") {
		t.Errorf("PKCS#7 PEM 标签不正确：\n%s", pem)
	}
}

func TestExtractPKCS7RejectsGarbage(t *testing.T) {
	_, err := ExtractPKCS7([]byte{0x30, 0x03, 0x02, 0x01, 0x01})
	if err == nil {
		t.Fatal("非法 PKCS#7 应报错")
	}
	var toolErr *toolerr.Error
	if !asToolerr(err, &toolErr) || toolErr.Code != toolerr.CodeInvalidPKCS7 {
		t.Fatalf("期望 INVALID_PKCS7，实际 %v", err)
	}
}

func TestStoreAddAndClose(t *testing.T) {
	caPair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, caPair, "Store CA")

	store := NewStore()
	if err := store.AddCertificate(ca); err != nil {
		t.Fatalf("加入信任库失败：%v", err)
	}
	if err := store.Close(); err != nil {
		t.Errorf("关闭信任库失败：%v", err)
	}
	if err := store.Close(); err != nil {
		t.Errorf("重复关闭信任库失败：%v", err)
	}
}

// asToolerr 判断 err 是否为 toolerr.Error 并取出。
func asToolerr(err error, target **toolerr.Error) bool {
	for err != nil {
		if typed, ok := err.(*toolerr.Error); ok {
			*target = typed
			return true
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapper.Unwrap()
	}
	return false
}

// TestGenerateToolbitP12 生成**Toolbit 自己打包**的 PKCS#12 夹具。
//
// 只有设置 TOOLBIT_V060_FIXTURES 时才执行，平时 Skip。
// 需要它的原因：上游 `PKCS12_newpass` 无法对外部实现产出的容器改密
// （见 docs/upstream/tongsuo-go-issues.md I-21），
// 因此 pfx-change-password 的契约数据必须用本库打包的容器。
func TestGenerateToolbitP12(t *testing.T) {
	dir := os.Getenv("TOOLBIT_V060_FIXTURES")
	if dir == "" {
		t.Skip("未设置 TOOLBIT_V060_FIXTURES，跳过夹具生成")
	}

	load := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("读取 %s 失败：%v", name, err)
		}
		return data
	}

	cert, err := LoadCertificate(load("leaf2.crt.pem"), true)
	if err != nil {
		t.Fatalf("加载叶证书失败：%v", err)
	}
	defer func() { _ = cert.Close() }()

	key, err := LoadPrivateKey(load("leaf2.key.pem"), "")
	if err != nil {
		t.Fatalf("加载私钥失败：%v", err)
	}
	defer func() { _ = key.Close() }()

	ca, err := LoadCertificate(load("ca2.crt.pem"), true)
	if err != nil {
		t.Fatalf("加载 CA 证书失败：%v", err)
	}
	defer func() { _ = ca.Close() }()

	der, err := PackPKCS12(cert, key, PKCS12PackOptions{
		Password:     "test-pass",
		FriendlyName: "toolbit-test",
		CACerts:      []*Certificate{ca},
	})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}

	path := filepath.Join(dir, "bundle-toolbit.p12")
	if err := os.WriteFile(path, der, 0o600); err != nil {
		t.Fatalf("写入 %s 失败：%v", path, err)
	}
	t.Logf("已写入 %s（%d 字节）", path, len(der))
}

// ── CSR 结构化 SAN 与「由证书导出」 ────────────────────────────────

// TestCreateCSRWithStructuredSAN 验证结构化 SAN 写入 CSR 后可被独立读回。
func TestCreateCSRWithStructuredSAN(t *testing.T) {
	key := newTestKey(t, AlgEC, 0, CurveP256)

	result, err := CreateCSR(CSRGenOptions{
		Subject: testSubject("san.example.com"),
		SANEntries: []SANEntry{
			{Type: SANTypeDNS, Value: "san.example.com"},
			{Type: SANTypeIP, Value: "10.0.0.1"},
			{Type: SANTypeEmail, Value: "ops@example.com"},
			{Type: SANTypeURI, Value: "https://example.com/x"},
		},
	}, key)
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}

	if len(result.Info.SAN) != 4 {
		t.Fatalf("SAN 条目数 = %d，期望 4", len(result.Info.SAN))
	}
	want := []SANEntry{
		{Type: SANTypeDNS, Value: "san.example.com"},
		{Type: SANTypeIP, Value: "10.0.0.1"},
		{Type: SANTypeEmail, Value: "ops@example.com"},
		{Type: SANTypeURI, Value: "https://example.com/x"},
	}
	for i, entry := range want {
		if result.Info.SAN[i] != entry {
			t.Errorf("SAN[%d] = %+v，期望 %+v", i, result.Info.SAN[i], entry)
		}
	}
}

// TestFormatAndParseSANEntries 验证 SAN 条目与 OpenSSL 字符串形式互转。
func TestFormatAndParseSANEntries(t *testing.T) {
	entries := []SANEntry{
		{Type: SANTypeDNS, Value: "a.example.com"},
		{Type: SANTypeIP, Value: "10.0.0.1"},
	}
	formatted := FormatSANEntries(entries)
	if formatted != "DNS:a.example.com,IP:10.0.0.1" {
		t.Fatalf("格式化结果 = %q", formatted)
	}

	parsed, err := ParseSANEntries([]string{"DNS:a.example.com", "IP:10.0.0.1"})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(parsed) != 2 || parsed[0] != entries[0] || parsed[1] != entries[1] {
		t.Fatalf("解析结果 = %+v", parsed)
	}

	if _, err := ParseSANEntries([]string{"a.example.com"}); err == nil {
		t.Error("缺少前缀应报错")
	}
	if _, err := ParseSANEntries([]string{"XYZ:a.example.com"}); err == nil {
		t.Error("未知前缀应报错")
	}
}

// TestValidateSANEntries 验证 SAN 条目的硬校验。
func TestValidateSANEntries(t *testing.T) {
	cases := []struct {
		name    string
		entries []SANEntry
		wantErr bool
	}{
		{"合法 DNS", []SANEntry{{Type: SANTypeDNS, Value: "a.example.com"}}, false},
		{"合法通配符", []SANEntry{{Type: SANTypeDNS, Value: "*.example.com"}}, false},
		{"非法 IP", []SANEntry{{Type: SANTypeIP, Value: "300.1.1.1"}}, true},
		{"非法 URI", []SANEntry{{Type: SANTypeURI, Value: "not-a-uri"}}, true},
		{"非法邮箱", []SANEntry{{Type: SANTypeEmail, Value: "nope"}}, true},
		{"未知类型", []SANEntry{{Type: "nope", Value: "x"}}, true},
		{"空值", []SANEntry{{Type: SANTypeDNS, Value: "  "}}, true},
	}
	for _, tc := range cases {
		err := ValidateSANEntries(tc.entries, "sans")
		if tc.wantErr && err == nil {
			t.Errorf("%s：期望报错", tc.name)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("%s：期望通过，实际 %v", tc.name, err)
		}
	}
}

// TestCreateCSRFromCertificate 验证「由证书导出 CSR」的主体与 SAN 沿用。
func TestCreateCSRFromCertificate(t *testing.T) {
	pair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, pair, "ca.example.com")

	certPEM, err := ca.MarshalPEM()
	if err != nil {
		t.Fatalf("导出证书 PEM 失败：%v", err)
	}

	result, err := CreateCSRFromCertificate(certPEM, CSRGenOptions{
		KeyUsage:         []string{"critical", "keyCertSign"},
		BasicConstraints: &BasicConstraintsOption{IsCA: true, PathLen: -1},
	}, pair.Private)
	if err != nil {
		t.Fatalf("由证书导出 CSR 失败：%v", err)
	}
	if !result.Info.SignatureValid {
		t.Error("导出的 CSR 自签名应校验通过")
	}
	if result.Info.SubjectText != describeCertSubjectText(t, ca) {
		t.Errorf("主体 = %q，期望 %q", result.Info.SubjectText, describeCertSubjectText(t, ca))
	}
}

// TestCreateCSRFromCertificateOverrides 验证显式主体与 SAN 覆盖证书里的值。
func TestCreateCSRFromCertificateOverrides(t *testing.T) {
	pair := newTestPair(t, AlgEC, 0, CurveP256)
	ca := issueTestCA(t, pair, "ca.example.com")

	certPEM, err := ca.MarshalPEM()
	if err != nil {
		t.Fatalf("导出证书 PEM 失败：%v", err)
	}

	result, err := CreateCSRFromCertificate(certPEM, CSRGenOptions{
		Subject:    []NameEntryInfo{{Field: "CN", Value: "override.example.com"}},
		SANEntries: []SANEntry{{Type: SANTypeDNS, Value: "override.example.com"}},
	}, pair.Private)
	if err != nil {
		t.Fatalf("由证书导出 CSR 失败：%v", err)
	}
	if result.Info.SubjectText != "/CN=override.example.com" {
		t.Errorf("主体 = %q，期望被覆盖", result.Info.SubjectText)
	}
	if len(result.Info.SAN) != 1 || result.Info.SAN[0].Value != "override.example.com" {
		t.Errorf("SAN = %+v，期望被覆盖", result.Info.SAN)
	}
}

// TestCSRKeyUsageAndEKU 验证 CSR 的密钥用途与扩展用途可被解析。
func TestCSRKeyUsageAndEKU(t *testing.T) {
	key := newTestKey(t, AlgEC, 0, CurveP256)

	result, err := CreateCSR(CSRGenOptions{
		Subject:          testSubject("usage.example.com"),
		KeyUsage:         []string{"critical", "digitalSignature", "keyEncipherment"},
		ExtendedKeyUsage: []string{"serverAuth"},
	}, key)
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	if len(result.Info.KeyUsage) != 2 {
		t.Errorf("密钥用途 = %v，期望 2 项", result.Info.KeyUsage)
	}
	if len(result.Info.ExtendedKeyUsage) != 1 || result.Info.ExtendedKeyUsage[0] != "serverAuth" {
		t.Errorf("扩展用途 = %v，期望 serverAuth", result.Info.ExtendedKeyUsage)
	}
}

// TestCSRBasicConstraintsPathLen 验证 CSR 的基本约束能带路径长度。
func TestCSRBasicConstraintsPathLen(t *testing.T) {
	key := newTestKey(t, AlgEC, 0, CurveP256)

	result, err := CreateCSR(CSRGenOptions{
		Subject:          testSubject("ca.example.com"),
		BasicConstraints: &BasicConstraintsOption{IsCA: true, PathLen: 0},
	}, key)
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	if result.Info.BasicConstraints == nil {
		t.Fatal("应解析出 basicConstraints")
	}
	if !result.Info.BasicConstraints.IsCA || result.Info.BasicConstraints.PathLen != 0 {
		t.Errorf("基本约束 = %+v，期望 CA:true/pathlen:0", result.Info.BasicConstraints)
	}
}

// TestSigningKeyAlgorithms 验证可签名算法白名单排除了不能签名的算法。
//
// 不能签名的有两类：X25519 / X448（只能密钥交换）与 ML-KEM（只能密钥封装）。
func TestSigningKeyAlgorithms(t *testing.T) {
	for _, alg := range SigningKeyAlgorithms() {
		if alg == AlgX25519 || alg == AlgX448 {
			t.Errorf("%s 不能签名，不应出现在白名单里", alg)
		}
		if AlgorithmFamily(alg) == FamilyPQCKEM {
			t.Errorf("%s 只能密钥封装，不应出现在可签名白名单里", alg)
		}
	}
	if len(SigningKeyAlgorithms()) != 20 {
		t.Errorf("白名单长度 = %d，期望 20", len(SigningKeyAlgorithms()))
	}
	// 全部后量子签名算法都应在白名单里。
	for _, alg := range PQCSigningAlgorithms() {
		if !containsString(SigningKeyAlgorithms(), alg) {
			t.Errorf("%s 可签名，不应缺席白名单", alg)
		}
	}
}

// TestKeyAlgorithms 验证密钥算法白名单覆盖传统算法与全部后量子算法。
func TestKeyAlgorithms(t *testing.T) {
	if len(KeyAlgorithms()) != 25 {
		t.Errorf("白名单长度 = %d，期望 25", len(KeyAlgorithms()))
	}
	for _, alg := range PQCAlgorithms() {
		if !containsString(KeyAlgorithms(), alg) {
			t.Errorf("%s 应在密钥算法白名单里", alg)
		}
	}
	// 顺序稳定：传统算法在前，后量子算法在后。
	if got := KeyAlgorithms()[0]; got != AlgRSA {
		t.Errorf("首个算法 = %s，期望 %s", got, AlgRSA)
	}
	if got := KeyAlgorithms()[7]; got != AlgMLDSA44 {
		t.Errorf("第 8 个算法 = %s，期望 %s", got, AlgMLDSA44)
	}
}

// TestPQCKEMNotSignable 验证 ML-KEM 只能密钥封装，不能签名。
func TestPQCKEMNotSignable(t *testing.T) {
	for _, alg := range PQCKEMAlgorithms() {
		if containsString(SigningKeyAlgorithms(), alg) {
			t.Errorf("%s 不能签名，不应出现在可签名白名单里", alg)
		}
		if got := AlgorithmFamily(alg); got != FamilyPQCKEM {
			t.Errorf("%s 的算法族 = %s，期望 %s", alg, got, FamilyPQCKEM)
		}
		if got := SigningDigestsFor(alg); len(got) != 0 {
			t.Errorf("%s 的可选摘要 = %v，期望空", alg, got)
		}
	}
}

// TestPQCKeyGeneration 验证后量子密钥生成与格式往返。
func TestPQCKeyGeneration(t *testing.T) {
	for _, alg := range PQCAlgorithms() {
		t.Run(alg, func(t *testing.T) {
			pair, err := Generate(alg, 0, "")
			if err != nil {
				t.Fatalf("生成 %s 密钥失败：%v", alg, err)
			}
			defer func() { _ = pair.Close() }()

			if got := pair.Private.Algorithm(); got != alg {
				t.Errorf("私钥算法 = %s，期望 %s", got, alg)
			}
			if got := pair.Public.Algorithm(); got != alg {
				t.Errorf("公钥算法 = %s，期望 %s", got, alg)
			}

			// 私钥 PKCS#8 往返后算法名不变。
			privPEM, err := pair.Private.MarshalPKCS8PEM()
			if err != nil {
				t.Fatalf("导出私钥失败：%v", err)
			}
			reloaded, err := LoadPrivateKey(privPEM, "")
			if err != nil {
				t.Fatalf("重新加载私钥失败：%v", err)
			}
			defer func() { _ = reloaded.Close() }()
			if got := reloaded.Algorithm(); got != alg {
				t.Errorf("往返后私钥算法 = %s，期望 %s", got, alg)
			}

			// 公钥 SPKI 往返后算法名不变。
			pubPEM, err := pair.Public.MarshalPEM()
			if err != nil {
				t.Fatalf("导出公钥失败：%v", err)
			}
			reloadedPub, err := LoadPublicKey(pubPEM)
			if err != nil {
				t.Fatalf("重新加载公钥失败：%v", err)
			}
			defer func() { _ = reloadedPub.Close() }()
			if got := reloadedPub.Algorithm(); got != alg {
				t.Errorf("往返后公钥算法 = %s，期望 %s", got, alg)
			}

			// 同一把钥匙：私钥与公钥的指纹一致。
			privInfo, err := DescribePrivateKey(pair.Private)
			if err != nil {
				t.Fatalf("读取私钥信息失败：%v", err)
			}
			pubInfo, err := DescribePublicKey(pair.Public)
			if err != nil {
				t.Fatalf("读取公钥信息失败：%v", err)
			}
			if privInfo.FingerprintSHA256 != pubInfo.FingerprintSHA256 {
				t.Errorf("公私钥指纹不一致：%s vs %s",
					privInfo.FingerprintSHA256, pubInfo.FingerprintSHA256)
			}
			if privInfo.Algorithm != alg {
				t.Errorf("私钥元信息算法 = %s，期望 %s", privInfo.Algorithm, alg)
			}
		})
	}
}

// TestSigningDigestsForPQC 验证后量子算法没有可选签名摘要。
//
// 无摘要概念的算法必须返回**空切片**而不是 nil：nil 会序列化成 JSON `null`，
// 前端会把它回退成全部摘要。
func TestSigningDigestsForPQC(t *testing.T) {
	for _, alg := range PQCSigningAlgorithms() {
		got := SigningDigestsFor(alg)
		if len(got) != 0 {
			t.Errorf("%s 的可选摘要 = %v，期望空", alg, got)
		}
		if got == nil {
			t.Errorf("%s 的可选摘要为 nil，期望空切片", alg)
		}
	}
	// Ed25519 / Ed448 同样没有摘要概念（既有行为一并修正）。
	for _, alg := range []string{AlgEd25519, AlgEd448} {
		got := SigningDigestsFor(alg)
		if len(got) != 0 || got == nil {
			t.Errorf("%s 的可选摘要 = %v，期望空切片", alg, got)
		}
	}
	// 显式摘要与后量子密钥不兼容。
	if err := ValidateSigningDigest(DigestSHA256, AlgMLDSA44); err == nil {
		t.Error("ML-DSA-44 + SHA-256 应报错")
	}
}

// TestCreateCSRWithPQC 验证用后量子密钥签出 CSR 并自验签。
func TestCreateCSRWithPQC(t *testing.T) {
	for _, alg := range []string{AlgMLDSA44, AlgSLHDSASHA2128S} {
		t.Run(alg, func(t *testing.T) {
			signer := newTestKey(t, alg, 0, "")
			result, err := CreateCSR(CSRGenOptions{
				Subject: testSubject("pqc.example.com"),
			}, signer)
			if err != nil {
				t.Fatalf("生成 CSR 失败：%v", err)
			}
			if !result.Info.SignatureValid {
				t.Error("CSR 自签名校验未通过")
			}
			if !strings.Contains(strings.ToUpper(result.Info.SignatureAlgorithm), alg) {
				t.Errorf("签名算法 = %q，期望包含 %s",
					result.Info.SignatureAlgorithm, alg)
			}
			if result.PublicKeyFingerprint == "" {
				t.Error("公钥指纹为空")
			}
			// 显式摘要与后量子密钥不兼容。
			if err := ValidateSigningDigest(DigestSHA256, alg); err == nil {
				t.Errorf("%s + SHA-256 应报错", alg)
			}
		})
	}
}

// describeCertSubjectText 读取证书主体的单行文本。
func describeCertSubjectText(t *testing.T, cert *Certificate) string {
	t.Helper()
	info, err := Describe(cert, time.Time{}, nil)
	if err != nil {
		t.Fatalf("读取证书信息失败：%v", err)
	}
	return info.SubjectText
}
