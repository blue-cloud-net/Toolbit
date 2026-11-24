package encoding

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 测试材料。
//
// 下面两对「公钥 + 令牌」是**一次性生成**的测试向量：
// 私钥不落库，因此只能验证「用给定公钥验签通过」，
// 不能在测试里重新签名。
const (
	// jwtTestECPublicKey 是 P-256 公钥（SPKI PEM）。
	jwtTestECPublicKey = `-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE6WQW7GPXu1vCaZpEw3lyKAU994Mz
wyM2BCw5dX0dlFCvLLUg+ljpoknbua3gkV3qjtjWanszXUDlTkxrnotEKg==
-----END PUBLIC KEY-----
`

	// jwtTestECToken 是对应私钥签出的 ES256 令牌。
	//
	// JWS 的 ECDSA 签名是**裸** r‖s（64 字节），不是 DER。
	jwtTestECToken = "eyJhbGciOiJFUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJpYXQiOjE3MDAwMDAwMDAsImlzcyI6Imh0dHBzOi8vdG9vbGJpdC5leGFtcGxlIiwic3ViIjoidG9vbGJpdC10ZXN0In0." +
		"AojPOwCcnctXjeSy6UaKWTOaC5YRO1pxQsf4LADFZeTEjZF5ln1nhg5WwSKE9uf_2aw6snajzp0p5x0GD2ZuBQ"

	// jwtTestRSAPublicKey 是 RSA-2048 公钥（SPKI PEM）。
	jwtTestRSAPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAmvxZZCdfpWpqlfenwqvA
Vn077QJarua6ejBzFcP/VHCqKpZ8Netn9dkG6X89gjsCIzckO2GXloh6bxcCQH36
61FPpu2C5XAzpONPQSnngGSF5wT6dRIkvs1w4B/F/UCbFFV/Sy6NNYJRqzt97Qe7
xRboLIBMwsjKYB8LGs0FjRuZ4nJlgQFF5rwbSkQaenSK4+NMgxSBCtazQJII0kLM
2Y7jTpLsoPqWC0xUG7qChN4JQJ5KCHQfWFkbvpaspHQJkBLy/vWiWmwzqSMagkN3
Kb3GGDzaIyuHhjJoI22yT5c73/n+4S0wICrtIwSEBPJxYTY7bxfRJcLpMYTpA/jI
VwIDAQAB
-----END PUBLIC KEY-----
`

	// jwtTestRSAToken 是对应私钥签出的 RS256 令牌。
	jwtTestRSAToken = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJpYXQiOjE3MDAwMDAwMDAsImlzcyI6Imh0dHBzOi8vdG9vbGJpdC5leGFtcGxlIiwic3ViIjoidG9vbGJpdC10ZXN0In0." +
		"c_oEGQFGmB7sQ_H_i6YJDpqhFtsq53-BD4cTyZbZgJMf52culcNYJ5ACfXVpnoVaC2dqhb36b1Bu3Kwma-Vi8aRO65sM" +
		"-uPyuIEIt2un_seh-S5HvZhLgx5OPEXGhB7U6h7QP98EnEYaNkMTRefdgot_g7JmXcbhNzt2OLFcRZPoRy7aOxlGGNe7AdmbwU" +
		"LpBjA_6q5paX_lc8VDkImiYWP8jm0B6iyZ26SAVf3cP5W9YHbP7wfZ4ETeVrxo0asvV6pOLCidxnyfnMTPpDnKh_Vtigw7d-" +
		"OBaMK6Y5tKWzNMhjpIS5rP0Hxsb8ibuzntCFmpKZZRW2y-YXmSmSJyaA"
)

// jwtCall 调用工具并返回结果。
func jwtCall(t *testing.T, req *JWTCodecRequest) JWTCodecResult {
	t.Helper()
	res, err := JWTCodec(context.Background(), req)
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	return res.Data.(JWTCodecResult)
}

func TestJWTCodecDecode(t *testing.T) {
	// 头部 {"alg":"HS256","typ":"JWT"}，载荷 {"sub":"1234567890"}。
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJzdWIiOiIxMjM0NTY3ODkwIn0." +
		"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	if got.Header["alg"] != "HS256" {
		t.Errorf("alg = %v，期望 HS256", got.Header["alg"])
	}
	if got.Payload["sub"] != "1234567890" {
		t.Errorf("sub = %v，期望 1234567890", got.Payload["sub"])
	}
	if got.Signature == "" {
		t.Error("签名不应为空")
	}

	// 解析不做验签尝试：结论是「未检测」，**不是**「签名无效」。
	if got.Verification.Attempted {
		t.Error("解析不应做验签尝试")
	}
	if got.Verification.Outcome != JWTOutcomeNotAttempted {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeNotAttempted)
	}
	if got.Verification.Reason != JWTReasonNotAttempted {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonNotAttempted)
	}
	if got.Verification.Algorithm != JWTHS256 {
		t.Errorf("algorithm = %s，期望 %s", got.Verification.Algorithm, JWTHS256)
	}
	if got.Verification.KeyKind != "" {
		t.Errorf("keyKind = %s，期望空串", got.Verification.KeyKind)
	}
	if got.Valid != nil {
		t.Error("未做验签尝试时不应出现 valid 字段")
	}
	if !got.HeaderAlg.Known || got.HeaderAlg.Value != JWTHS256 {
		t.Errorf("headerAlg = %+v，期望 known 且值为 %s", got.HeaderAlg, JWTHS256)
	}
	if got.Time.Status != JWTTimeStatusNone {
		t.Errorf("time.status = %s，期望 %s", got.Time.Status, JWTTimeStatusNone)
	}
}

func TestJWTCodecDecodeFlagsUnknownAlgorithm(t *testing.T) {
	// 头部 {"alg":"HS1-XLVA"}：未知算法要显式标注。
	token := "eyJhbGciOiJIUzEtWExWQSJ9.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	if got.HeaderAlg.Known {
		t.Error("未知算法不应标记为 known")
	}
	if got.HeaderAlg.Value != "HS1-XLVA" {
		t.Errorf("headerAlg.value = %s，期望 HS1-XLVA", got.HeaderAlg.Value)
	}
	if got.Verification.Outcome != JWTOutcomeNotAttempted {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeNotAttempted)
	}
}

func TestJWTCodecDecodeFlagsNoneAlgorithm(t *testing.T) {
	// 头部 {"alg":"none"}：未签名令牌要显式标注。
	token := "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	if got.HeaderAlg.Known {
		t.Error("alg:none 不应标记为 known")
	}
	if got.HeaderAlg.Value != "none" {
		t.Errorf("headerAlg.value = %s，期望 none", got.HeaderAlg.Value)
	}
}

func TestJWTCodecEncodeAndVerify(t *testing.T) {
	req := &JWTCodecRequest{
		Operation: JWTEncode,
		Header:    map[string]any{"alg": JWTHS256},
		Payload:   map[string]any{"sub": "42"},
		Secret:    "s3cret",
	}
	encoded := jwtCall(t, req)
	if encoded.Token == "" {
		t.Fatal("令牌不应为空")
	}
	// 生成同样不做验签尝试。
	if encoded.Verification.Outcome != JWTOutcomeNotAttempted {
		t.Errorf("outcome = %s，期望 %s", encoded.Verification.Outcome, JWTOutcomeNotAttempted)
	}

	verified := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     encoded.Token,
		Secret:    "s3cret",
	})
	if verified.Valid == nil || !*verified.Valid {
		t.Error("签名应校验通过")
	}
	if !verified.Verification.Attempted {
		t.Error("验签应标记为已尝试")
	}
	if verified.Verification.Outcome != JWTOutcomeValid {
		t.Errorf("outcome = %s，期望 %s", verified.Verification.Outcome, JWTOutcomeValid)
	}
	if verified.Verification.Reason != JWTReasonSignatureValid {
		t.Errorf("reason = %s，期望 %s", verified.Verification.Reason, JWTReasonSignatureValid)
	}
	if verified.Verification.KeyKind != JWTKeyKindHMAC {
		t.Errorf("keyKind = %s，期望 %s", verified.Verification.KeyKind, JWTKeyKindHMAC)
	}
	if verified.Verification.Algorithm != JWTHS256 {
		t.Errorf("algorithm = %s，期望 %s", verified.Verification.Algorithm, JWTHS256)
	}
}

func TestJWTCodecVerifyReportsSignatureMismatch(t *testing.T) {
	// 错误密钥必须得出「签名无效」的结论（而不是报错）。
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJzdWIiOiIxMjM0NTY3ODkwIn0." +
		"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
		Secret:    "wrong",
	})

	if got.Valid == nil || *got.Valid {
		t.Error("错误密钥不应校验通过")
	}
	if got.Verification.Outcome != JWTOutcomeInvalid {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeInvalid)
	}
	if got.Verification.Reason != JWTReasonSignatureMismatch {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonSignatureMismatch)
	}
	if !got.Verification.Attempted {
		t.Error("验签应标记为已尝试")
	}
}

func TestJWTCodecVerifyReportsMissingKey(t *testing.T) {
	// HS 系列缺共享密钥：结论是「密钥不可用」，不是请求错误。
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
		"eyJzdWIiOiIxMjM0NTY3ODkwIn0." +
		"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
	})

	if got.Verification.Outcome != JWTOutcomeKeyUnavailable {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeKeyUnavailable)
	}
	if got.Verification.Reason != JWTReasonKeyMissing {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonKeyMissing)
	}
	if got.Verification.Attempted {
		t.Error("没有密钥时不应做验签尝试")
	}
	if got.Valid != nil {
		t.Error("没有验签尝试时不应出现 valid 字段")
	}
}

func TestJWTCodecVerifyReportsUnsupportedAlgorithm(t *testing.T) {
	// 头部 {"alg":"HS1-XLVA"}：未知算法没法验签，是结论不是错误。
	token := "eyJhbGciOiJIUzEtWExWQSJ9.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
		Secret:    "s3cret",
	})

	if got.Verification.Outcome != JWTOutcomeAlgorithmUnsupported {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeAlgorithmUnsupported)
	}
	if got.Verification.Reason != JWTReasonAlgorithmUnsupported {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonAlgorithmUnsupported)
	}
	if got.Verification.Attempted {
		t.Error("算法不支持时不应做验签尝试")
	}
}

func TestJWTCodecVerifyReportsNoneAlgorithm(t *testing.T) {
	// alg:none 的令牌没有签名可验。
	token := "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
		Secret:    "s3cret",
	})

	if got.Verification.Outcome != JWTOutcomeAlgorithmUnsupported {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeAlgorithmUnsupported)
	}
	if got.Verification.Reason != JWTReasonAlgorithmNone {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonAlgorithmNone)
	}
}

func TestJWTCodecVerifyReportsMissingAlgorithm(t *testing.T) {
	// 头部 {"typ":"JWT"}：没有 alg 就无从判断用什么算法验签。
	token := "eyJ0eXAiOiJKV1QifQ.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
		Secret:    "s3cret",
	})

	if got.Verification.Outcome != JWTOutcomeAlgorithmUnsupported {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeAlgorithmUnsupported)
	}
	if got.Verification.Reason != JWTReasonAlgorithmMissing {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonAlgorithmMissing)
	}
}

func TestJWTCodecVerifyReportsInvalidKey(t *testing.T) {
	// 公钥不是合法的 PEM：结论是「密钥不可用」。
	token := "eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiIxIn0.c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     token,
		PublicKey: "-----BEGIN PUBLIC KEY-----\n不是公钥\n-----END PUBLIC KEY-----\n",
	})

	if got.Verification.Outcome != JWTOutcomeKeyUnavailable {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeKeyUnavailable)
	}
	if got.Verification.Reason != JWTReasonKeyInvalid {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonKeyInvalid)
	}
	if got.Verification.Attempted {
		t.Error("密钥不可用时不应做验签尝试")
	}
}

func TestJWTCodecVerifyReportsKeyTypeMismatch(t *testing.T) {
	// ES256 的令牌配 RSA 公钥：结论是「密钥类型不匹配」。
	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     jwtTestECToken,
		PublicKey: jwtTestRSAPublicKey,
	})

	if got.Verification.Outcome != JWTOutcomeKeyUnavailable {
		t.Errorf("outcome = %s，期望 %s", got.Verification.Outcome, JWTOutcomeKeyUnavailable)
	}
	if got.Verification.Reason != JWTReasonKeyTypeMismatch {
		t.Errorf("reason = %s，期望 %s", got.Verification.Reason, JWTReasonKeyTypeMismatch)
	}
	if got.Verification.KeyKind != JWTKeyKindRSA {
		t.Errorf("keyKind = %s，期望 %s", got.Verification.KeyKind, JWTKeyKindRSA)
	}
}

func TestJWTCodecVerifyRS256(t *testing.T) {
	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     jwtTestRSAToken,
		PublicKey: jwtTestRSAPublicKey,
	})

	if got.Verification.Outcome != JWTOutcomeValid {
		t.Fatalf("outcome = %s（reason = %s），期望 %s",
			got.Verification.Outcome, got.Verification.Reason, JWTOutcomeValid)
	}
	if got.Verification.KeyKind != JWTKeyKindRSA {
		t.Errorf("keyKind = %s，期望 %s", got.Verification.KeyKind, JWTKeyKindRSA)
	}
	if got.Verification.Algorithm != JWTRS256 {
		t.Errorf("algorithm = %s，期望 %s", got.Verification.Algorithm, JWTRS256)
	}
}

func TestJWTCodecVerifyES256(t *testing.T) {
	// JWS 的 ECDSA 签名是裸 r‖s：验签前要转成底层要求的 DER。
	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     jwtTestECToken,
		PublicKey: jwtTestECPublicKey,
	})

	if got.Verification.Outcome != JWTOutcomeValid {
		t.Fatalf("outcome = %s（reason = %s），期望 %s",
			got.Verification.Outcome, got.Verification.Reason, JWTOutcomeValid)
	}
	if got.Verification.KeyKind != JWTKeyKindEC {
		t.Errorf("keyKind = %s，期望 %s", got.Verification.KeyKind, JWTKeyKindEC)
	}
	if got.Verification.Algorithm != JWTES256 {
		t.Errorf("algorithm = %s，期望 %s", got.Verification.Algorithm, JWTES256)
	}
}

func TestJWTCodecRejectsMalformedToken(t *testing.T) {
	_, err := JWTCodec(context.Background(), &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     "not-a-token",
	})
	assertToolErrCode(t, err, toolerr.CodeInvalidJWT)
}

func TestJWTCodecRejectsUnknownRequestAlgorithm(t *testing.T) {
	// 请求里的 algorithm 字段是枚举：不合法直接报错。
	_, err := JWTCodec(context.Background(), &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2ln",
		Algorithm: "HS1-XLVA",
	})
	assertToolErrCode(t, err, toolerr.CodeUnsupportedAlgorithm)
}

func TestJWTCodecRejectsAlgorithmMismatch(t *testing.T) {
	// 显式指定的算法与头部不一致：报错（不允许算法混淆）。
	_, err := JWTCodec(context.Background(), &JWTCodecRequest{
		Operation: JWTVerify,
		Token:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIn0.c2ln",
		Algorithm: JWTHS512,
		Secret:    "s3cret",
	})
	assertToolErrCode(t, err, toolerr.CodeInvalidField)
}

func TestJWTCodecRejectsMissingSecretOnEncode(t *testing.T) {
	_, err := JWTCodec(context.Background(), &JWTCodecRequest{
		Operation: JWTEncode,
		Header:    map[string]any{"alg": JWTHS256},
		Payload:   map[string]any{"sub": "42"},
	})
	assertToolErrCode(t, err, toolerr.CodeMissingField)
}

func TestJWTCodecStatusReportsExpiry(t *testing.T) {
	// 载荷 {"exp":1} —— 早已过期。
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"exp":1}`))
	token := header + "." + payload + ".c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	status := got.Status
	if status == nil || !status.Expired {
		t.Error("过期令牌应标记 expired")
	}
	if got.Time.Status != JWTTimeStatusExpired {
		t.Errorf("time.status = %s，期望 %s", got.Time.Status, JWTTimeStatusExpired)
	}
	if got.Time.Exp != 1 {
		t.Errorf("time.exp = %d，期望 1", got.Time.Exp)
	}
	if got.Time.Now == 0 {
		t.Error("time.now 不应为空")
	}
}

func TestJWTCodecStatusReportsNotYetValid(t *testing.T) {
	// 载荷 {"nbf":4102444800} —— 尚未生效（2100 年）。
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"nbf":4102444800}`))
	token := header + "." + payload + ".c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	if got.Status == nil || !got.Status.NotYetValid {
		t.Error("尚未生效的令牌应标记 notYetValid")
	}
	if got.Time.Status != JWTTimeStatusNotYetValid {
		t.Errorf("time.status = %s，期望 %s", got.Time.Status, JWTTimeStatusNotYetValid)
	}
	if got.Time.Nbf != 4102444800 {
		t.Errorf("time.nbf = %d，期望 4102444800", got.Time.Nbf)
	}
}

func TestJWTCodecTimeReportsNone(t *testing.T) {
	// 载荷没有任何时间声明：状态是 none。
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"1"}`))
	token := header + "." + payload + ".c2ln"

	got := jwtCall(t, &JWTCodecRequest{
		Operation: JWTDecode,
		Token:     token,
	})

	if got.Time.Status != JWTTimeStatusNone {
		t.Errorf("time.status = %s，期望 %s", got.Time.Status, JWTTimeStatusNone)
	}
	if got.Time.Iat != 0 || got.Time.Exp != 0 || got.Time.Nbf != 0 {
		t.Errorf("没有时间声明时 iat/exp/nbf 应为 0，实际 %d/%d/%d",
			got.Time.Iat, got.Time.Exp, got.Time.Nbf)
	}
	if got.Status != nil {
		t.Error("没有时间声明时不应出现 status 字段")
	}
}
