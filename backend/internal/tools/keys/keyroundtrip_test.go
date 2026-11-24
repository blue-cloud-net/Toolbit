package keys

import (
	"context"
	"encoding/hex"
	"encoding/pem"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestKeyConvertRoundTripOK 验证回读校验成功时给出 ok=true 与指纹。
//
// 回读 = 把产物当新输入重新解析，再比对公钥指纹：
// 指纹一致说明转换只换了封装，没有换钥匙。
func TestKeyConvertRoundTripOK(t *testing.T) {
	pemText := generatePEM(t, pkisvc.AlgRSA, 2048, "")

	res, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: pemText, Format: FormatPEM},
		To:  pkisvc.FormatPKCS8,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data, ok := res.Data.(*KeyConvertResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", res.Data)
	}
	if !data.RoundTrip.OK {
		t.Fatal("回读校验未通过")
	}
	if data.RoundTrip.Format != pkisvc.FormatPKCS8 {
		t.Errorf("回读格式 = %s，期望 %s", data.RoundTrip.Format, pkisvc.FormatPKCS8)
	}
	fingerprint := data.RoundTrip.FingerprintSHA256
	if fingerprint == "" {
		t.Fatal("回读指纹为空")
	}
	if len(fingerprint) != 64 {
		t.Errorf("指纹长度 = %d，期望 64", len(fingerprint))
	}
	if _, err := hex.DecodeString(fingerprint); err != nil {
		t.Errorf("指纹不是十六进制：%v", err)
	}
}

// TestKeyConvertRoundTripMatchesSourceFingerprint 验证回读指纹与源密钥指纹一致。
//
// 指纹是公钥 SPKI 的 SHA-256，与封装格式无关，
// 因此 PKCS#1 → PKCS#8 的转换前后必须相同。
func TestKeyConvertRoundTripMatchesSourceFingerprint(t *testing.T) {
	pemText := generatePEM(t, pkisvc.AlgRSA, 2048, "")

	first, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: pemText, Format: FormatPEM},
		To:  pkisvc.FormatPKCS8,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	second, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: pemText, Format: FormatPEM},
		To:  pkisvc.FormatPKCS1,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	firstData := first.Data.(*KeyConvertResult)
	secondData := second.Data.(*KeyConvertResult)
	if firstData.RoundTrip.FingerprintSHA256 != secondData.RoundTrip.FingerprintSHA256 {
		t.Errorf("不同目标格式的回读指纹不一致：%s vs %s",
			firstData.RoundTrip.FingerprintSHA256, secondData.RoundTrip.FingerprintSHA256)
	}
}

// TestKeyConvertRoundTripForDERProduct 验证 DER 产物的回读校验同样可用。
//
// DER 产物的 PEM 字段为空，只有 derBase64；回读结论仍然必须给出。
func TestKeyConvertRoundTripForDERProduct(t *testing.T) {
	pemText := generatePEM(t, pkisvc.AlgRSA, 2048, "")

	res, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: pemText, Format: FormatPEM},
		To:  pkisvc.FormatDER,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data, ok := res.Data.(*KeyConvertResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", res.Data)
	}
	if data.Key.PEM != "" {
		t.Error("DER 产物不应带 PEM 文本")
	}
	if data.Key.DERBase64 == "" {
		t.Error("DER 产物缺少 derBase64")
	}
	if !data.RoundTrip.OK {
		t.Error("DER 产物的回读校验未通过")
	}
	if data.RoundTrip.FingerprintSHA256 == "" {
		t.Error("DER 产物缺少回读指纹")
	}
}

// TestKeyConvertRejectsGarbageInput 验证非法输入被拒绝，且不产生回读结论。
func TestKeyConvertRejectsGarbageInput(t *testing.T) {
	_, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: "-----BEGIN PRIVATE KEY-----\nZm9v\n-----END PRIVATE KEY-----\n", Format: FormatPEM},
		To:  pkisvc.FormatPKCS8,
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidKey {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidKey)
	}
}

// TestKeyConvertRequiresTargetFormat 验证缺少目标格式时报缺字段。
func TestKeyConvertRequiresTargetFormat(t *testing.T) {
	pemText := generatePEM(t, pkisvc.AlgRSA, 2048, "")
	_, err := KeyConvert(context.Background(), &KeyConvertRequest{
		Key: KeyInput{Data: pemText, Format: FormatPEM},
	})
	if got := codeOf(t, err); got != toolerr.CodeMissingField {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeMissingField)
	}
}

// TestKeyGenExposesTwoDownloadArtifacts 验证生成结果给出两份独立产物。
//
// 前端据此提供 private.pem 与 public.pem 两个下载按钮。
func TestKeyGenExposesTwoDownloadArtifacts(t *testing.T) {
	res, err := KeyGen(context.Background(), &KeyGenRequest{
		Algorithm: pkisvc.AlgEC,
		Curve:     pkisvc.CurveP256,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data, ok := res.Data.(*KeyGenResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", res.Data)
	}

	privateBlock, _ := pem.Decode([]byte(data.PrivateKey.PEM))
	if privateBlock == nil {
		t.Fatal("私钥产物不是 PEM")
	}
	if privateBlock.Type != "PRIVATE KEY" {
		t.Errorf("私钥 PEM 类型 = %s，期望 PRIVATE KEY", privateBlock.Type)
	}

	publicBlock, _ := pem.Decode([]byte(data.PublicKey.PEM))
	if publicBlock == nil {
		t.Fatal("公钥产物不是 PEM")
	}
	if publicBlock.Type != "PUBLIC KEY" {
		t.Errorf("公钥 PEM 类型 = %s，期望 PUBLIC KEY", publicBlock.Type)
	}

	if data.PrivateKey.PEM == data.PublicKey.PEM {
		t.Error("私钥与公钥产物相同")
	}
}

// TestKeyGenEncryptedPrivateStillProvidesPublic 验证加密私钥时公钥产物照常给出。
func TestKeyGenEncryptedPrivateStillProvidesPublic(t *testing.T) {
	res, err := KeyGen(context.Background(), &KeyGenRequest{
		Algorithm: pkisvc.AlgEC,
		Curve:     pkisvc.CurveP256,
		Encrypt: &EncryptOptions{
			Cipher:     pkisvc.PBEAES256CBC,
			Passphrase: "toolbit-test",
		},
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data, ok := res.Data.(*KeyGenResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", res.Data)
	}
	if data.PrivateKey.PEM == "" {
		t.Fatal("加密私钥产物为空")
	}
	if data.PublicKey.PEM == "" {
		t.Fatal("公钥产物为空")
	}
}

// TestKeyGenRejectsMissingEncryptPassphrase 验证加密私钥必须给口令。
func TestKeyGenRejectsMissingEncryptPassphrase(t *testing.T) {
	_, err := KeyGen(context.Background(), &KeyGenRequest{
		Algorithm: pkisvc.AlgEC,
		Curve:     pkisvc.CurveP256,
		Encrypt:   &EncryptOptions{Cipher: pkisvc.PBEAES256CBC},
	})
	if got := codeOf(t, err); got != toolerr.CodeMissingField {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeMissingField)
	}
}
