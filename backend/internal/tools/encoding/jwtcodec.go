package encoding

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// JWT 操作。
const (
	// JWTDecode 解析令牌的头部、载荷与签名。
	JWTDecode = "decode"
	// JWTEncode 生成令牌。
	JWTEncode = "encode"
	// JWTVerify 校验令牌的签名。
	JWTVerify = "verify"
)

// JWT 支持的签名算法。
const (
	// JWTHS256 是 HMAC-SHA256。
	JWTHS256 = "HS256"
	// JWTHS384 是 HMAC-SHA384。
	JWTHS384 = "HS384"
	// JWTHS512 是 HMAC-SHA512。
	JWTHS512 = "HS512"
	// JWTRS256 是 RSA-PKCS1-v1_5 + SHA-256。
	JWTRS256 = "RS256"
	// JWTRS384 是 RSA-PKCS1-v1_5 + SHA-384。
	JWTRS384 = "RS384"
	// JWTRS512 是 RSA-PKCS1-v1_5 + SHA-512。
	JWTRS512 = "RS512"
	// JWTPS256 是 RSA-PSS + SHA-256。
	JWTPS256 = "PS256"
	// JWTPS384 是 RSA-PSS + SHA-384。
	JWTPS384 = "PS384"
	// JWTPS512 是 RSA-PSS + SHA-512。
	JWTPS512 = "PS512"
	// JWTES256 是 ECDSA + SHA-256。
	JWTES256 = "ES256"
	// JWTES384 是 ECDSA + SHA-384。
	//
	// 当前**不支持**：cryptosvc 的 ECDSA 摘要固定为 SHA-256。
	JWTES384 = "ES384"
)

// jwtAlgNone 是 JOSE 的「无签名」算法（RFC 7515 §4.1.5）。
//
// 令牌带 alg:none 时**没有**可验证的签名：结论是「未检测」而不是「签名无效」。
const jwtAlgNone = "none"

// JWT 验签结论。
const (
	// JWTOutcomeValid 表示验签通过。
	JWTOutcomeValid = "valid"
	// JWTOutcomeInvalid 表示做了验签但没通过。
	JWTOutcomeInvalid = "invalid"
	// JWTOutcomeNotAttempted 表示本次操作没有做验签尝试（解析 / 生成）。
	JWTOutcomeNotAttempted = "notAttempted"
	// JWTOutcomeAlgorithmUnsupported 表示算法不可用，没法验签。
	JWTOutcomeAlgorithmUnsupported = "algorithmUnsupported"
	// JWTOutcomeKeyUnavailable 表示密钥不可用，没法验签。
	JWTOutcomeKeyUnavailable = "keyUnavailable"
)

// JWT 验签原因（稳定码）。
//
// 这些码**不是**错误码：它们是正常响应里的字段，
// 由前端按语言组装文案（AGENTS.md §4.5 的「不回显输入」同样适用）。
const (
	// JWTReasonNotAttempted 表示本次操作不做验签尝试。
	JWTReasonNotAttempted = "notAttempted"
	// JWTReasonSignatureValid 表示验签通过。
	JWTReasonSignatureValid = "signatureValid"
	// JWTReasonSignatureMismatch 表示验签不通过（签名与密钥不匹配）。
	JWTReasonSignatureMismatch = "signatureMismatch"
	// JWTReasonSignatureMalformed 表示签名结构非法。
	JWTReasonSignatureMalformed = "signatureMalformed"
	// JWTReasonAlgorithmMissing 表示头部没有声明 alg。
	JWTReasonAlgorithmMissing = "algorithmMissing"
	// JWTReasonAlgorithmNone 表示 alg 为 none（未签名令牌）。
	JWTReasonAlgorithmNone = "algorithmNone"
	// JWTReasonAlgorithmUnsupported 表示算法不在受支持集合内。
	JWTReasonAlgorithmUnsupported = "algorithmUnsupported"
	// JWTReasonKeyMissing 表示没有提供验签所需的密钥。
	JWTReasonKeyMissing = "keyMissing"
	// JWTReasonKeyInvalid 表示密钥不可用（无法解析或不是公钥）。
	JWTReasonKeyInvalid = "keyInvalid"
	// JWTReasonKeyTypeMismatch 表示密钥类型与算法不匹配。
	JWTReasonKeyTypeMismatch = "keyTypeMismatch"
)

// JWT 时间状态。
const (
	// JWTTimeStatusNone 表示载荷里没有任何时间声明。
	JWTTimeStatusNone = "none"
	// JWTTimeStatusExpired 表示令牌已过期。
	JWTTimeStatusExpired = "expired"
	// JWTTimeStatusNotYetValid 表示令牌尚未生效。
	JWTTimeStatusNotYetValid = "notYetValid"
)

// JWT 密钥类型。
const (
	// JWTKeyKindHMAC 是 HMAC 共享密钥。
	JWTKeyKindHMAC = "hmac"
	// JWTKeyKindRSA 是 RSA 公钥。
	JWTKeyKindRSA = "rsa"
	// JWTKeyKindEC 是 EC 公钥。
	JWTKeyKindEC = "ec"
	// JWTKeyKindSM2 是 SM2 公钥。
	JWTKeyKindSM2 = "sm2"
)

// JWTAlgorithm 返回受支持的签名算法（顺序稳定）。
func JWTAlgorithm() []string {
	return []string{
		JWTHS256, JWTHS384, JWTHS512,
		JWTRS256, JWTRS384, JWTRS512,
		JWTPS256, JWTPS384, JWTPS512,
		JWTES256,
	}
}

// JWTCodecRequest 是 jwt-codec 工具的请求。
type JWTCodecRequest struct {
	// Operation 是 decode、encode 或 verify。
	Operation string `json:"operation"`
	// Token 是令牌文本；decode 与 verify 时必填。
	Token string `json:"token"`
	// Header 是头部；encode 时必填。
	Header map[string]any `json:"header"`
	// Payload 是载荷；encode 时必填。
	Payload map[string]any `json:"payload"`
	// Secret 是 HMAC 密钥；encode 时必填，verify 时用于 HS 系列。
	Secret string `json:"secret"`
	// PublicKey 是公钥 PEM；verify 时用于 RS / PS / ES 系列。
	PublicKey string `json:"publicKey"`
	// Algorithm 是签名算法；默认 HS256。
	Algorithm string `json:"algorithm"`
}

// JWTStatus 是令牌的时间状态（兼容字段）。
type JWTStatus struct {
	// Expired 为真表示令牌已过期。
	Expired bool `json:"expired"`
	// NotYetValid 为真表示令牌尚未生效。
	NotYetValid bool `json:"notYetValid"`
}

// JWTVerification 是验签结论。
//
// 它是**结论**而不是错误：密钥缺失、算法不支持、密钥类型不符
// 都写在这里，由前端按语言展示。
type JWTVerification struct {
	// Attempted 为真表示真的做了验签尝试。
	Attempted bool `json:"attempted"`
	// Outcome 是结论：valid / invalid / notAttempted /
	// algorithmUnsupported / keyUnavailable。
	Outcome string `json:"outcome"`
	// Reason 是原因稳定码；前端按语言组装文案。
	Reason string `json:"reason"`
	// Algorithm 是签名头里的算法串（归一化后的大写形式）。
	Algorithm string `json:"algorithm"`
	// KeyKind 是密钥类型（hmac / rsa / ec / sm2）；
	// 没有用到密钥时为空串。
	KeyKind string `json:"keyKind"`
}

// JWTTime 是载荷的时间声明与状态。
type JWTTime struct {
	// Status 是时间状态：none / expired / notYetValid。
	Status string `json:"status"`
	// Iat 是签发时间（Unix 秒）；载荷没有则为 0。
	Iat int64 `json:"iat"`
	// Exp 是过期时间（Unix 秒）；载荷没有则为 0。
	Exp int64 `json:"exp"`
	// Nbf 是生效时间（Unix 秒）；载荷没有则为 0。
	Nbf int64 `json:"nbf"`
	// Now 是服务端当前时间（Unix 秒）。
	Now int64 `json:"now"`
}

// JWTHeaderAlg 是头部 alg 的识别结果。
type JWTHeaderAlg struct {
	// Known 为真表示算法在受支持集合内。
	//
	// 未知算法与 alg:none 都是 false：前者没法定算法，
	// 后者根本没有签名可验。
	Known bool `json:"known"`
	// Value 是归一化后的算法串；头部没有 alg 时为空串。
	Value string `json:"value"`
}

// JWTCodecResult 是 jwt-codec 工具的响应。
type JWTCodecResult struct {
	// Header 是头部。
	Header map[string]any `json:"header,omitempty"`
	// Payload 是载荷。
	Payload map[string]any `json:"payload,omitempty"`
	// Signature 是签名（base64url，无填充）。
	Signature string `json:"signature,omitempty"`
	// Token 是生成的完整令牌。
	Token string `json:"token,omitempty"`
	// Valid 是验签结论（兼容字段）；只在真的做了验签尝试时出现。
	Valid *bool `json:"valid,omitempty"`
	// Status 是时间状态（兼容字段）；仅载荷含 exp / nbf 时出现。
	Status *JWTStatus `json:"status,omitempty"`
	// Verification 是验签结论。
	Verification JWTVerification `json:"verification"`
	// Time 是载荷的时间声明与状态。
	Time JWTTime `json:"time"`
	// HeaderAlg 是头部 alg 的识别结果。
	HeaderAlg JWTHeaderAlg `json:"headerAlg"`
}

// JWTCodec 执行 JWT 的解析、生成与校验。
//
// **只**支持 HS 系列令牌的**生成**；**校验**额外支持 RS / PS / ES 系列，
// 它们复用 cryptosvc 的验签能力（不重复实现验签）。
func JWTCodec(_ context.Context, req *JWTCodecRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	switch req.Operation {
	case JWTDecode:
		return jwtDecode(req.Token)
	case JWTEncode:
		return jwtEncode(req)
	case JWTVerify:
		return jwtVerify(req)
	default:
		return tools.Result{}, tools.InvalidField("operation",
			[]string{JWTDecode, JWTEncode, JWTVerify}, req.Operation)
	}
}

// Validate 做字段级校验。
func (r *JWTCodecRequest) Validate() error {
	switch r.Operation {
	case JWTDecode, JWTEncode, JWTVerify:
	default:
		return tools.InvalidField("operation",
			[]string{JWTDecode, JWTEncode, JWTVerify}, r.Operation)
	}

	switch r.Algorithm {
	case "", JWTHS256, JWTHS384, JWTHS512,
		JWTRS256, JWTRS384, JWTRS512,
		JWTPS256, JWTPS384, JWTPS512,
		JWTES256:
	default:
		return tools.UnsupportedAlgorithm(r.Algorithm, JWTAlgorithm())
	}

	switch r.Operation {
	case JWTDecode:
		if strings.TrimSpace(r.Token) == "" {
			return tools.MissingField("token")
		}
	case JWTEncode:
		if r.Header == nil {
			return tools.MissingField("header")
		}
		if r.Payload == nil {
			return tools.MissingField("payload")
		}
		if r.Secret == "" {
			return tools.MissingField("secret")
		}
	case JWTVerify:
		if strings.TrimSpace(r.Token) == "" {
			return tools.MissingField("token")
		}
		// 密钥不在这里强制：HS 系列用 Secret，RS / PS / ES 系列用公钥，
		// 实际用哪个由令牌头部的 alg 决定，而 alg 只有解析令牌后才知道。
		// 缺密钥是**结论**（keyUnavailable），不是请求错误。
	}

	return nil
}

// jwtDecode 解析令牌。
func jwtDecode(token string) (tools.Result, error) {
	header, payload, signature, err := splitJWT(token)
	if err != nil {
		return tools.Result{}, err
	}

	now := time.Now().Unix()
	alg := jwtHeaderAlg(header)

	return tools.Result{Data: JWTCodecResult{
		Header:    header,
		Payload:   payload,
		Signature: base64.RawURLEncoding.EncodeToString(signature),
		Status:    jwtStatus(payload, now),
		// 解析不做验签尝试：结论是「未检测」，**不是**「签名无效」。
		Verification: JWTVerification{
			Attempted: false,
			Outcome:   JWTOutcomeNotAttempted,
			Reason:    JWTReasonNotAttempted,
			Algorithm: alg.Value,
		},
		Time:      jwtTime(payload, now),
		HeaderAlg: alg,
	}}, nil
}

// jwtEncode 生成令牌。
func jwtEncode(req *JWTCodecRequest) (tools.Result, error) {
	algorithm := req.algorithm()

	header := make(map[string]any, len(req.Header)+2)
	for k, v := range req.Header {
		header[k] = v
	}
	if declared, ok := header["alg"].(string); ok && !strings.EqualFold(declared, algorithm) {
		return tools.Result{}, tools.InvalidField("header.alg",
			[]string{algorithm}, declared)
	}
	header["alg"] = algorithm
	if _, ok := header["typ"]; !ok {
		header["typ"] = "JWT"
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":  "header",
			"reason": "header is not serializable",
		})
	}
	payloadJSON, err := json.Marshal(req.Payload)
	if err != nil {
		return tools.Result{}, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":  "payload",
			"reason": "payload is not serializable",
		})
	}

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(payloadJSON)

	sig, err := signJWT(algorithm, req.Secret, signingInput)
	if err != nil {
		return tools.Result{}, err
	}

	now := time.Now().Unix()

	return tools.Result{Data: JWTCodecResult{
		Header:    header,
		Payload:   req.Payload,
		Signature: base64.RawURLEncoding.EncodeToString(sig),
		Token:     signingInput + "." + base64.RawURLEncoding.EncodeToString(sig),
		// 生成不验签：结论是「未检测」。
		Verification: JWTVerification{
			Attempted: false,
			Outcome:   JWTOutcomeNotAttempted,
			Reason:    JWTReasonNotAttempted,
			Algorithm: algorithm,
		},
		Time:      jwtTime(req.Payload, now),
		HeaderAlg: JWTHeaderAlg{Known: true, Value: algorithm},
	}}, nil
}

// jwtVerify 校验令牌的签名。
//
// HS 系列用共享密钥，RS / PS / ES 系列用公钥；后者复用
// cryptosvc 的 Verify（**不**重复实现验签）。
//
// 验签过程中的问题（缺密钥、算法不支持、密钥类型不符、签名结构非法）
// 都是**结论**而不是请求错误：它们写进 verification 字段，
// 响应仍是 200。
func jwtVerify(req *JWTCodecRequest) (tools.Result, error) {
	header, payload, signature, err := splitJWT(req.Token)
	if err != nil {
		return tools.Result{}, err
	}

	now := time.Now().Unix()
	alg := jwtHeaderAlg(header)

	verification := JWTVerification{
		Attempted: false,
		Outcome:   JWTOutcomeNotAttempted,
		Reason:    JWTReasonNotAttempted,
		Algorithm: alg.Value,
	}

	switch {
	case alg.Value == "":
		// 头部没有 alg：无从判断用什么算法验签。
		verification.Outcome = JWTOutcomeAlgorithmUnsupported
		verification.Reason = JWTReasonAlgorithmMissing
	case alg.Value == jwtAlgNone:
		// alg:none 的令牌根本没有签名。
		verification.Outcome = JWTOutcomeAlgorithmUnsupported
		verification.Reason = JWTReasonAlgorithmNone
	case !isSupportedAlgorithm(alg.Value):
		verification.Outcome = JWTOutcomeAlgorithmUnsupported
		verification.Reason = JWTReasonAlgorithmUnsupported
	default:
		// 显式指定的算法必须与头部一致：否则等于允许算法混淆。
		// 此时 alg.Value 必是受支持的枚举值，回显它是安全的。
		if req.Algorithm != "" && !strings.EqualFold(req.Algorithm, alg.Value) {
			return tools.Result{}, tools.InvalidField("algorithm",
				[]string{alg.Value}, req.Algorithm)
		}
		verification = jwtVerifySignature(req, alg.Value, signature, verification)
	}

	result := JWTCodecResult{
		Header:       header,
		Payload:      payload,
		Signature:    base64.RawURLEncoding.EncodeToString(signature),
		Status:       jwtStatus(payload, now),
		Verification: verification,
		Time:         jwtTime(payload, now),
		HeaderAlg:    alg,
	}
	if verification.Attempted {
		valid := verification.Outcome == JWTOutcomeValid
		result.Valid = &valid
	}

	return tools.Result{Data: result}, nil
}

// jwtVerifySignature 按算法族执行验签。
//
// 密钥缺失、密钥类型不符、签名结构非法都**不是**请求错误：
// 它们是**结论**（keyUnavailable / invalid），写进 verification 返回。
func jwtVerifySignature(req *JWTCodecRequest, algorithm string, signature []byte,
	verification JWTVerification) JWTVerification {
	parts := strings.Split(strings.TrimSpace(req.Token), ".")
	if len(parts) != 3 {
		// splitJWT 已经保证过三段；这里只是防御。
		return verification
	}
	signingInput := parts[0] + "." + parts[1]

	if isHSAlgorithm(algorithm) {
		if req.Secret == "" {
			verification.Outcome = JWTOutcomeKeyUnavailable
			verification.Reason = JWTReasonKeyMissing
			return verification
		}
		expected, err := signJWT(algorithm, req.Secret, signingInput)
		if err != nil {
			verification.Outcome = JWTOutcomeKeyUnavailable
			verification.Reason = JWTReasonKeyInvalid
			return verification
		}
		verification.Attempted = true
		verification.KeyKind = JWTKeyKindHMAC
		if cryptosvc.MACEqual(expected, signature) {
			verification.Outcome = JWTOutcomeValid
			verification.Reason = JWTReasonSignatureValid
		} else {
			verification.Outcome = JWTOutcomeInvalid
			verification.Reason = JWTReasonSignatureMismatch
		}
		return verification
	}

	// 非对称：先判定密钥类型，再验签。
	//
	// 密钥类型与算法不匹配时**不**去调用底层验签：
	// 那里的报错只说明「这把钥匙开不了这把锁」，
	// 属于密钥不可用，而不是「签名无效」。
	if !isAsymmetricAlgorithm(algorithm) {
		verification.Outcome = JWTOutcomeAlgorithmUnsupported
		verification.Reason = JWTReasonAlgorithmUnsupported
		return verification
	}
	if req.PublicKey == "" {
		verification.Outcome = JWTOutcomeKeyUnavailable
		verification.Reason = JWTReasonKeyMissing
		return verification
	}

	kind, keyType, ok := inspectJWTKey(req.PublicKey)
	if !ok {
		verification.Outcome = JWTOutcomeKeyUnavailable
		verification.Reason = JWTReasonKeyInvalid
		return verification
	}
	verification.KeyKind = kind
	if keyType != pkisvc.KeyTypePublic {
		verification.Outcome = JWTOutcomeKeyUnavailable
		verification.Reason = JWTReasonKeyInvalid
		return verification
	}
	if kind != jwtKeyKindForAlgorithm(algorithm) {
		verification.Outcome = JWTOutcomeKeyUnavailable
		verification.Reason = JWTReasonKeyTypeMismatch
		return verification
	}

	signAlgorithm, hash, padding, ok := jwtAsymmetricMapping(algorithm)
	if !ok {
		verification.Outcome = JWTOutcomeAlgorithmUnsupported
		verification.Reason = JWTReasonAlgorithmUnsupported
		return verification
	}

	// 这里是**独立加载**的公钥（不是私钥导出的共享句柄视图），
	// 持有自己的原生句柄，必须显式释放（AGENTS §7/§8）。
	pub, err := cryptosvc.LoadPublicKey([]byte(req.PublicKey))
	if err != nil {
		verification.Outcome = JWTOutcomeKeyUnavailable
		verification.Reason = JWTReasonKeyInvalid
		return verification
	}
	defer func() { _ = pub.Close() }()

	raw := signature
	if signAlgorithm == cryptosvc.SignECDSA {
		// JWS 的 ECDSA 签名是裸 r‖s，底层验签要 DER：
		// 这里只转换**表示格式**（转调上游，不自行拼装签名编码）。
		converted, err := cryptosvc.JWSRawSignatureToDER(signature)
		if err != nil {
			verification.Attempted = true
			verification.Outcome = JWTOutcomeInvalid
			verification.Reason = JWTReasonSignatureMalformed
			return verification
		}
		raw = converted
	}

	verification.Attempted = true
	valid, err := cryptosvc.Verify(signAlgorithm, hash, padding, pub,
		[]byte(signingInput), raw, "")
	if err != nil {
		// 签名结构非法：结论是「签名无效」，不是请求失败。
		verification.Outcome = JWTOutcomeInvalid
		verification.Reason = JWTReasonSignatureMalformed
		return verification
	}
	if !valid {
		verification.Outcome = JWTOutcomeInvalid
		verification.Reason = JWTReasonSignatureMismatch
		return verification
	}

	verification.Outcome = JWTOutcomeValid
	verification.Reason = JWTReasonSignatureValid
	return verification
}

// inspectJWTKey 判定公钥的密钥类型与公私属性。
//
// 走 pkisvc 的只读查看（Inspect）：它能区分公钥 / 私钥与算法族，
// 且不持有需要释放的原生句柄。
func inspectJWTKey(publicKeyPEM string) (kind string, keyType string, ok bool) {
	info, _, err := pkisvc.Inspect([]byte(publicKeyPEM), true, "")
	if err != nil {
		return "", "", false
	}
	return jwtKeyKindOf(info.Algorithm), info.KeyType, true
}

// jwtKeyKindOf 把 PKI 层的算法名映射成验签用的密钥类型。
func jwtKeyKindOf(algorithm string) string {
	switch strings.ToUpper(algorithm) {
	case "RSA":
		return JWTKeyKindRSA
	case "EC":
		return JWTKeyKindEC
	case "SM2":
		return JWTKeyKindSM2
	default:
		return ""
	}
}

// jwtKeyKindForAlgorithm 给出算法需要的密钥类型。
func jwtKeyKindForAlgorithm(algorithm string) string {
	switch strings.ToUpper(algorithm) {
	case JWTHS256, JWTHS384, JWTHS512:
		return JWTKeyKindHMAC
	case JWTRS256, JWTRS384, JWTRS512,
		JWTPS256, JWTPS384, JWTPS512:
		return JWTKeyKindRSA
	case JWTES256:
		return JWTKeyKindEC
	default:
		return ""
	}
}

// algorithm 返回归一化后的签名算法；缺省为 HS256。
func (r *JWTCodecRequest) algorithm() string {
	if r.Algorithm == "" {
		return JWTHS256
	}
	return strings.ToUpper(r.Algorithm)
}

// isHSAlgorithm 报告算法是否属于受支持的 HMAC-SHA 族。
func isHSAlgorithm(alg string) bool {
	switch strings.ToUpper(alg) {
	case JWTHS256, JWTHS384, JWTHS512:
		return true
	default:
		return false
	}
}

// isAsymmetricAlgorithm 报告算法是否属于受支持的非对称签名族。
func isAsymmetricAlgorithm(alg string) bool {
	switch strings.ToUpper(alg) {
	case JWTRS256, JWTRS384, JWTRS512,
		JWTPS256, JWTPS384, JWTPS512,
		JWTES256:
		return true
	default:
		return false
	}
}

// isSupportedAlgorithm 报告算法是否在受支持集合内。
func isSupportedAlgorithm(alg string) bool {
	for _, supported := range JWTAlgorithm() {
		if supported == alg {
			return true
		}
	}
	return false
}

// jwtAsymmetricMapping 把 JWT 算法名映射到 cryptosvc 的签名参数。
//
// 返回值依次是：签名算法、摘要算法、填充方式、是否受支持。
//
// ES384 **不支持**：cryptosvc 的 ECDSA 摘要固定为 SHA-256，
// 用 SHA-384 验签会与其它实现不互通；按 AGENTS §15 该缺口走上游，
// 不自行实现变通。
func jwtAsymmetricMapping(algorithm string) (string, string, string, bool) {
	switch strings.ToUpper(algorithm) {
	case JWTRS256:
		return cryptosvc.SignRSA, cryptosvc.HashSHA256, cryptosvc.RSAPaddingPKCS1, true
	case JWTRS384:
		return cryptosvc.SignRSA, cryptosvc.HashSHA384, cryptosvc.RSAPaddingPKCS1, true
	case JWTRS512:
		return cryptosvc.SignRSA, cryptosvc.HashSHA512, cryptosvc.RSAPaddingPKCS1, true
	case JWTPS256:
		return cryptosvc.SignRSA, cryptosvc.HashSHA256, cryptosvc.RSAPaddingPSS, true
	case JWTPS384:
		return cryptosvc.SignRSA, cryptosvc.HashSHA384, cryptosvc.RSAPaddingPSS, true
	case JWTPS512:
		return cryptosvc.SignRSA, cryptosvc.HashSHA512, cryptosvc.RSAPaddingPSS, true
	case JWTES256:
		// ECDSA 的摘要由底层固定为 SHA-256：这里**不能**传摘要名
		// （cryptosvc 的 resolveSignDigest 会拒绝带摘要的 ECDSA）。
		return cryptosvc.SignECDSA, "", "", true
	default:
		return "", "", "", false
	}
}

// signJWT 计算 HMAC 签名。
func signJWT(algorithm, secret, signingInput string) ([]byte, error) {
	macName, ok := jwtMACName(algorithm)
	if !ok {
		return nil, tools.UnsupportedAlgorithm(algorithm,
			[]string{JWTHS256, JWTHS384, JWTHS512})
	}
	sig, err := cryptosvc.MAC(macName, []byte(secret), []byte(signingInput))
	if err != nil {
		return nil, err
	}
	return sig, nil
}

// jwtMACName 把 JWT 算法名映射到 cryptosvc 的 MAC 算法名。
func jwtMACName(algorithm string) (string, bool) {
	switch strings.ToUpper(algorithm) {
	case JWTHS256:
		return "HMAC-SHA256", true
	case JWTHS384:
		return "HMAC-SHA384", true
	case JWTHS512:
		return "HMAC-SHA512", true
	default:
		return "", false
	}
}

// jwtHeaderAlg 识别头部里的 alg。
//
// known 表示算法是否在受支持集合内：未知算法与 alg:none 都会被显式标注
// （known 为 false），前端据此提示「未检测」而不是「签名无效」。
func jwtHeaderAlg(header map[string]any) JWTHeaderAlg {
	raw, _ := header["alg"].(string)
	value := jwtNormalizeAlg(raw)
	return JWTHeaderAlg{
		Known: isSupportedAlgorithm(value),
		Value: value,
	}
}

// jwtNormalizeAlg 归一化头部里的 alg。
//
// JOSE 的算法名是大写形式（RS256 / HS256）；none 保留 JOSE 的写法。
// 归一化只用于比较与展示，不改变令牌本身。
func jwtNormalizeAlg(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.EqualFold(trimmed, jwtAlgNone) {
		return jwtAlgNone
	}
	return strings.ToUpper(trimmed)
}

// splitJWT 拆分令牌并解码头部、载荷与签名。
func splitJWT(token string) (map[string]any, map[string]any, []byte, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return nil, nil, nil, toolerr.Newf(toolerr.CodeInvalidJWT, map[string]any{
			"reason": "malformed token",
		})
	}

	header, err := decodeJWTPart(parts[0])
	if err != nil {
		return nil, nil, nil, err
	}
	payload, err := decodeJWTPart(parts[1])
	if err != nil {
		return nil, nil, nil, err
	}
	signature, err := decodeBase64URL(parts[2])
	if err != nil {
		return nil, nil, nil, err
	}

	return header, payload, signature, nil
}

// decodeJWTPart 解码并解析令牌的 JSON 段。
func decodeJWTPart(part string) (map[string]any, error) {
	raw, err := decodeBase64URL(part)
	if err != nil {
		return nil, err
	}

	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, toolerr.Newf(toolerr.CodeInvalidJWT, map[string]any{
			"reason": "segment is not a JSON object",
		})
	}
	return out, nil
}

// decodeBase64URL 解码 base64url 文本。
//
// 容忍标准 base64 的 `+` / `/` 字符与 `=` 填充：现实中不少实现并不严格。
func decodeBase64URL(s string) ([]byte, error) {
	normalized := strings.TrimRight(strings.ReplaceAll(
		strings.ReplaceAll(s, "+", "-"), "/", "_"), "=")

	raw, err := base64.RawURLEncoding.DecodeString(normalized)
	if err != nil {
		return nil, toolerr.Newf(toolerr.CodeInvalidJWT, map[string]any{
			"reason": "segment is not valid base64url",
		})
	}
	return raw, nil
}

// jwtStatus 从载荷的 exp / nbf 推出时间状态（兼容字段）。
//
// 过期与未生效都是**结论**而不是错误：令牌本身仍然可解析。
func jwtStatus(payload map[string]any, now int64) *JWTStatus {
	exp, hasExp := numericClaim(payload, "exp")
	nbf, hasNbf := numericClaim(payload, "nbf")
	if !hasExp && !hasNbf {
		return nil
	}

	status := &JWTStatus{}
	if hasExp && exp < now {
		status.Expired = true
	}
	if hasNbf && nbf > now {
		status.NotYetValid = true
	}
	return status
}

// jwtTime 从载荷推出时间声明与状态。
//
// status 只有三态：none（没有有效期声明）/ expired（已过期）/
// notYetValid（尚未生效）。同时过期与未生效时以 expired 为准：
// 过期的令牌永远不可用。
func jwtTime(payload map[string]any, now int64) JWTTime {
	out := JWTTime{Status: JWTTimeStatusNone, Now: now}

	if iat, ok := numericClaim(payload, "iat"); ok {
		out.Iat = iat
	}
	exp, hasExp := numericClaim(payload, "exp")
	if hasExp {
		out.Exp = exp
	}
	nbf, hasNbf := numericClaim(payload, "nbf")
	if hasNbf {
		out.Nbf = nbf
	}

	switch {
	case hasExp && exp < now:
		out.Status = JWTTimeStatusExpired
	case hasNbf && nbf > now:
		out.Status = JWTTimeStatusNotYetValid
	}
	return out
}

// numericClaim 读取载荷中的数值型声明。
func numericClaim(payload map[string]any, name string) (int64, bool) {
	raw, ok := payload[name]
	if !ok {
		return 0, false
	}

	switch v := raw.(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}
