package pkisvc

import (
	"encoding/hex"
	"strings"

	"github.com/blue-cloud-net/tongsuo-go/asym"
	"github.com/blue-cloud-net/tongsuo-go/digest"
	"github.com/blue-cloud-net/tongsuo-go/x509"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// CSRGenOptions 是生成证书签名请求的参数。
type CSRGenOptions struct {
	// Subject 是主体的 RDN 条目。
	Subject []NameEntryInfo
	// SANEntries 是主体备用名条目（结构化）。
	//
	// 为空表示不写入 SAN 扩展；非空时按顺序写入单条 subjectAltName 扩展。
	SANEntries []SANEntry
	// KeyUsage 是密钥用途位名。
	KeyUsage []string
	// ExtendedKeyUsage 是扩展密钥用途。
	ExtendedKeyUsage []string
	// BasicConstraints 是基本约束；nil 表示不添加该扩展。
	BasicConstraints *BasicConstraintsOption
	// ChallengePassword 是挑战口令；为空表示不添加。
	//
	// 口令值**不会**出现在响应里（只用 ChallengePasswordPresent 报告存在性）。
	ChallengePassword string
	// Digest 是签名摘要的 OpenSSL 短名（如 `SHA-384`）。
	//
	// 为空表示按密钥类型自动选择（RSA / EC → SHA-256、SM2 → SM3、
	// Ed25519 / Ed448 → 各自的原生算法）。
	//
	// 非空时透传给上游 `SignWithDigest`；摘要与密钥不兼容时**直接报错**，
	// 不做静默回落（Ed25519 / Ed448 没有摘要概念，SM2 只接受 SM3）。
	Digest string
}

// 签名摘要的对外标识（OpenSSL 摘要短名）。
const (
	// DigestSHA256 是 SHA-256 摘要。
	DigestSHA256 = "SHA-256"
	// DigestSHA384 是 SHA-384 摘要。
	DigestSHA384 = "SHA-384"
	// DigestSHA512 是 SHA-512 摘要。
	DigestSHA512 = "SHA-512"
	// DigestSM3 是国密 SM3 摘要。
	DigestSM3 = "SM3"
)

// SigningDigests 返回受支持的签名摘要标识（顺序稳定）。
//
// 该列表是**对外取值域**：接口里的 `digest` 字段取值必须落在其中。
// 取值用 OpenSSL 的摘要短名，与上游 `SignWithDigest` 的入参一致。
func SigningDigests() []string {
	return []string{DigestSHA256, DigestSHA384, DigestSHA512, DigestSM3}
}

// SigningDigestsFor 返回某个密钥算法可用的签名摘要（顺序稳定）。
//
// 兼容性由上游决定，这里只把**已知不兼容**的组合提前排除：
//
//   - SM2 只接受 SM3（国密签名对，SHA-2 与之不兼容）；
//   - Ed25519 / Ed448 没有摘要概念，只能用其原生算法（返回空列表）；
//   - 后量子签名（ML-DSA / SLH-DSA）走无摘要签名路径，
//     ML-KEM 只能封装——都没有可指定的签名摘要（返回空列表）。
//
// RSA / EC 接受三种 SHA-2 摘要；**SM3 与 RSA / EC 不兼容**，
// 因此不出现在它们的取值域里。
//
// 无摘要概念的算法返回的是**空切片**（不是 nil）：它 JSON 序列化为 `[]`
// 而不是 `null`，客户端据此判定「该算法不可选摘要」，
// 而不是把它回退成全部摘要。
func SigningDigestsFor(algorithm string) []string {
	switch {
	case algorithm == AlgSM2:
		return []string{DigestSM3}
	case algorithm == AlgEd25519 || algorithm == AlgEd448:
		return []string{}
	case IsPQCAlgorithm(algorithm):
		return []string{}
	default:
		return []string{DigestSHA256, DigestSHA384, DigestSHA512}
	}
}

// ValidateSigningDigest 校验摘要与密钥算法是否兼容。
//
// digest 为空表示「按密钥类型自动」，一律通过。
func ValidateSigningDigest(digestName, algorithm string) error {
	if digestName == "" {
		return nil
	}
	if !containsString(SigningDigests(), digestName) {
		return toolerr.Newf(toolerr.CodeUnsupportedAlgorithm, map[string]any{
			"algorithm": digestName,
			"supported": SigningDigests(),
		})
	}
	for _, allowed := range SigningDigestsFor(algorithm) {
		if allowed == digestName {
			return nil
		}
	}
	return toolerr.Newf(toolerr.CodeUnsupportedAlgorithm, map[string]any{
		"algorithm": digestName,
		"supported": SigningDigestsFor(algorithm),
	})
}

// CSRGenResult 是生成证书签名请求的结果。
type CSRGenResult struct {
	// PEM 是 CSR 的 PEM 文本。
	PEM []byte
	// Info 是刚生成的 CSR 的公开元信息（与 csr-parse 的字段一致）。
	Info *CSRInfo
	// PublicKeyFingerprint 是 CSR 公钥的 SPKI SHA-256 指纹（小写十六进制）。
	//
	// 它只依赖公钥，因此与对应私钥的公钥指纹相同，可用于配对判断。
	PublicKeyFingerprint string
}

// CreateCSR 用给定私钥生成证书签名请求。
//
// 走 `NewEmptyCertificateRequest` 的分步构建：上游的 `NewCertificateRequest`
// 是「立即签名」的便捷版，签名之后再加扩展会让请求内容与签名不匹配。
//
// 返回的 PEM 已自签名，可通过 ParseCSR 的 `signatureValid` 复核。
func CreateCSR(opts CSRGenOptions, signer *PrivateKey) (*CSRGenResult, error) {
	if signer == nil || signer.key == nil {
		return nil, toolerrInvalidKey("signer key unavailable")
	}

	subject, err := BuildName(opts.Subject, "subject")
	if err != nil {
		return nil, err
	}

	pub := signerPublicKey(signer)
	if pub == nil {
		return nil, toolerrInvalidKey("public key unavailable")
	}

	req := x509.NewEmptyCertificateRequest()
	if err := req.SetSubject(subject); err != nil {
		return nil, toolerrInvalidCSR("cannot set subject")
	}
	if err := req.SetPublicKey(pub); err != nil {
		return nil, toolerrInvalidCSR("cannot set public key")
	}
	if opts.ChallengePassword != "" {
		if err := req.SetChallengePassword(opts.ChallengePassword); err != nil {
			return nil, toolerrInvalidCSR("cannot set challenge password")
		}
	}
	if err := addCSRExtensions(req, opts); err != nil {
		return nil, err
	}
	// 摘要非空时显式指定；为空时按密钥类型自动选择。
	// 上游在「摘要与密钥不兼容」时直接报错，这里不做静默回落。
	if err := req.SignWithDigest(signer.key, opts.Digest); err != nil {
		return nil, toolerrInvalidCSR("cannot sign certificate request")
	}

	pemBytes, err := req.MarshalPEM()
	if err != nil {
		return nil, toolerrInvalidCSR("cannot export certificate request")
	}

	info, err := describeCSR(req, pub)
	if err != nil {
		return nil, err
	}

	fingerprint, err := publicFingerprint(signer)
	if err != nil {
		return nil, err
	}

	return &CSRGenResult{
		PEM:                  pemBytes,
		Info:                 info,
		PublicKeyFingerprint: fingerprint,
	}, nil
}

// CreateCSRFromCertificate 由已有证书导出证书签名请求。
//
// 语义对齐 `openssl x509 -x509toreq`：取证书的**主体**与**主体备用名**，
// 但**不**迁移原证书的密钥用途 / 扩展密钥用途 / 基本约束 —— 那些仍由
// 预设或显式参数决定（CA 侧通常按自己的策略覆盖）。
//
// 覆盖规则：
//
//   - opts.Subject 非空时**覆盖**证书主体；
//   - opts.SANEntries 非空时**覆盖**证书的 SAN。
//
// certPEM 是证书的 PEM 文本；signer 是用来签名的私钥。
func CreateCSRFromCertificate(certPEM []byte, opts CSRGenOptions, signer *PrivateKey) (*CSRGenResult, error) {
	if len(certPEM) == 0 {
		return nil, toolerr.Newf(toolerr.CodeMissingField, map[string]any{"field": "certificate.data"})
	}

	cert, err := LoadCertificate(certPEM, true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cert.Close() }()

	if len(opts.Subject) == 0 {
		opts.Subject = nameEntries(cert.cert.SubjectEntries())
	}
	if len(opts.SANEntries) == 0 {
		opts.SANEntries = SANEntriesFromExtensions(cert.cert.Extensions())
	}

	return CreateCSR(opts, signer)
}

// addCSRExtensions 按顺序写入 CSR 扩展（须在 Sign 之前调用）。
func addCSRExtensions(req *x509.CertificateRequest, opts CSRGenOptions) error {
	fail := func() error {
		return toolerrInvalidCSR("cannot apply request extension")
	}

	if len(opts.SANEntries) > 0 {
		if err := req.AddSubjectAltName(FormatSANEntries(opts.SANEntries)); err != nil {
			return fail()
		}
	}
	if len(opts.KeyUsage) > 0 {
		if err := req.AddKeyUsage(strings.Join(opts.KeyUsage, ",")); err != nil {
			return fail()
		}
	}
	if len(opts.ExtendedKeyUsage) > 0 {
		if err := req.AddExtendedKeyUsage(strings.Join(opts.ExtendedKeyUsage, ",")); err != nil {
			return fail()
		}
	}
	if opts.BasicConstraints != nil {
		// 走按名扩展入口：上游的 `AddBasicConstraints` 只认 IsCA，
		// 写不出 pathlen（路径长度约束），而 CA 场景需要它。
		if err := req.AddExtensionByName("basicConstraints", basicConstraintsValue(opts.BasicConstraints)); err != nil {
			return fail()
		}
	}
	return nil
}

// describeCSR 直接从已构建的请求生成元信息。
//
// 这里**不**把 PEM 重新解析一遍：每次解析都会多持有一个上游 CSR 句柄，
// 而该句柄**没有**公开的 Close（见 I-15），重复解析等于放大泄漏面。
func describeCSR(req *x509.CertificateRequest, pub asym.PublicKey) (*CSRInfo, error) {
	info := &CSRInfo{
		Subject:                  nameEntries(req.SubjectEntries()),
		SubjectText:              req.SubjectText(),
		SAN:                      SANEntriesFromExtensions(req.Extensions()),
		KeyUsage:                 CSRKeyUsage(req.Extensions()),
		ExtendedKeyUsage:         CSRExtKeyUsage(req.Extensions()),
		BasicConstraints:         basicConstraintsInfoOf(req.Extensions()),
		SignatureAlgorithm:       req.SignatureAlgorithm(),
		SignatureAlgorithmOID:    req.SignatureAlgorithmOID(),
		Extensions:               extensionInfos(req.Extensions()),
		ChallengePasswordPresent: req.ChallengePassword() != "",
	}

	// 刚由本函数签名，校验通过才算产物可用。
	if err := req.Verify(); err == nil {
		info.SignatureValid = true
	}

	der, err := req.MarshalDER()
	if err != nil {
		return nil, toolerrInvalidCSR("cannot export certificate request")
	}
	sum, err := digest.Sum("SHA256", der)
	if err != nil {
		return nil, toolerrInvalidCSR("cannot compute fingerprint")
	}
	info.FingerprintSHA256 = hex.EncodeToString(sum)

	info.PublicKey = describeUpstreamPublicKey(pub)
	return info, nil
}

// PublicKeyFromCSR 取出证书签名请求里的公钥。
//
// 返回的是**独立持有**的句柄（上游 `CertificateRequest.PublicKey()` 已做 Dup），
// 调用方必须显式 Close。
func PublicKeyFromCSR(source []byte, isPEM bool) (*PublicKey, error) {
	if len(source) == 0 {
		return nil, toolerr.Newf(toolerr.CodeMissingField, map[string]any{"field": "input.data"})
	}
	var (
		csr *x509.CertificateRequest
		err error
	)
	if isPEM {
		csr, err = x509.LoadCertificateRequestPEM(source)
	} else {
		csr, err = x509.LoadCertificateRequestDER(source)
	}
	if err != nil {
		return nil, toolerrInvalidCSR("cannot parse certificate request")
	}
	pub, err := csr.PublicKey()
	if err != nil {
		return nil, toolerrInvalidCSR("cannot read public key")
	}
	return &PublicKey{key: pub}, nil
}
