package pki

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkicli"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// CSR 生成模式。
const (
	// CSRModeNew 是新建模式：按参数生成密钥并签出 CSR。
	CSRModeNew = "new"
	// CSRModeFromCert 是「由证书导出」模式：复用证书的主体与 SAN，
	// 用匹配的私钥重新签出 CSR（等价 `openssl x509 -x509toreq`）。
	CSRModeFromCert = "from-cert"
)

// CSR 私钥输出格式。
const (
	// PrivateKeyFormatPKCS8 是明文 PKCS#8 私钥。
	PrivateKeyFormatPKCS8 = "pkcs8"
	// PrivateKeyFormatPKCS8Encrypted 是口令加密的 PKCS#8 私钥。
	PrivateKeyFormatPKCS8Encrypted = "pkcs8-encrypted"
)

// CSRModes 返回受支持的生成模式（顺序稳定）。
func CSRModes() []string {
	return []string{CSRModeNew, CSRModeFromCert}
}

// CSRGenRequest 是 CSR 生成工具的请求。
type CSRGenRequest struct {
	// Mode 是生成模式；为空时按 new 处理。
	Mode string `json:"mode"`
	// CertType 是用途预设标识；为空时按 server 处理。
	CertType string `json:"certType"`
	// Subject 是主体 DN。
	//
	// from-cert 模式下留空表示沿用证书主体；填写的字段**覆盖**证书里的同名字段。
	Subject SubjectInput `json:"subject"`
	// Key 是密钥生成参数；与 ExistingPrivateKey 二选一。
	Key KeyGenInput `json:"key"`
	// ExistingPrivateKey 是已有私钥；提供时不生成新密钥，也不返回私钥。
	ExistingPrivateKey *KeyInput `json:"existingPrivateKey"`
	// Certificate 是 from-cert 模式下的源证书；该模式下必填。
	Certificate *PemBundle `json:"certificate"`
	// Sans 是主体备用名条目。
	//
	// from-cert 模式下留空表示沿用证书的 SAN；非空则**整体覆盖**。
	Sans []pkisvc.SANEntry `json:"sans"`
	// ChallengePassword 是挑战口令；响应只报告存在性。
	ChallengePassword string `json:"challengePassword"`
	// Digest 是签名摘要（OpenSSL 短名）；为空时按密钥类型自动选择。
	//
	// 取值域见 `pkisvc.SigningDigests`；与密钥算法不兼容时直接报错
	// （SM2 只接受 SM3，Ed25519 / Ed448 没有摘要概念）。
	Digest string `json:"digest"`
	// KeyUsages 是密钥用途位名；为空时按 CertType 取默认值。
	KeyUsages []string `json:"keyUsages"`
	// ExtKeyUsages 是扩展密钥用途；为空时按 CertType 取默认值。
	ExtKeyUsages []string `json:"extKeyUsages"`
	// BasicConstraints 是基本约束；为空时按 CertType 取默认值。
	BasicConstraints *BasicConstraintsInput `json:"basicConstraints"`
	// PrivateKeyPassphrase 是返回私钥时的加密口令；为空表示输出明文 PKCS#8。
	//
	// 该口令**绝不**出现在响应或日志里。
	PrivateKeyPassphrase string `json:"privateKeyPassphrase"`
	// PrivateKeyCipher 是私钥加密算法；为空时取默认（AES-256-CBC）。
	PrivateKeyCipher string `json:"privateKeyCipher"`
}

// CSRGenResult 是 CSR 生成工具的响应。
type CSRGenResult struct {
	// Mode 是本次实际走的生成模式。
	Mode string `json:"mode"`
	// CsrPem 是 CSR 的 PEM。
	CsrPem string `json:"csrPem"`
	// PrivateKeyPem 是新生成时的私钥 PEM；使用已有私钥时为空。
	PrivateKeyPem string `json:"privateKeyPem"`
	// PrivateKeyFormat 是私钥的输出格式（pkcs8 / pkcs8-encrypted）。
	//
	// 没有返回私钥时为空串。
	PrivateKeyFormat string `json:"privateKeyFormat"`
	// KeyType / KeyBits / KeyCurve 是密钥参数。
	KeyType  string `json:"keyType"`
	KeyBits  int    `json:"keyBits"`
	KeyCurve string `json:"keyCurve"`
	// Info 是刚生成的 CSR 的元信息。
	Info CSRInfoOutput `json:"info"`
	// Digest 是本次实际使用的签名摘要；为空表示按密钥类型自动选择。
	Digest string `json:"digest"`
	// TextView 是 CSR 的文本视图（OpenSSL `req -text` 体例）。
	//
	// 它由 Tongsuo 命令行工具生成（挑战口令值已脱敏）；
	// 命令行工具不可用时为空串。
	TextView string `json:"textView"`
	// PublicKeyFingerprint 是 CSR 公钥的 SPKI SHA-256 指纹。
	PublicKeyFingerprint string `json:"publicKeyFingerprint"`
}

// CSRInfoOutput 是 CSR 元信息的输出形态。
type CSRInfoOutput struct {
	// SubjectText 是主体的单行文本。
	SubjectText string `json:"subjectText"`
	// Sans 是主体备用名条目（结构化）。
	Sans []pkisvc.SANEntry `json:"sans"`
	// KeyUsage 是密钥用途位名。
	KeyUsage []string `json:"keyUsage"`
	// ExtendedKeyUsage 是扩展密钥用途。
	ExtendedKeyUsage []string `json:"extendedKeyUsage"`
	// BasicConstraints 是基本约束；请求里没有该扩展时为空。
	BasicConstraints *pkisvc.BasicConstraintsInfo `json:"basicConstraints"`
	// PublicKey 是公钥元信息。
	PublicKey PublicKeyOutput `json:"publicKey"`
	// SignatureAlgorithm 是签名算法短名。
	SignatureAlgorithm string `json:"signatureAlgorithm"`
	// ChallengePasswordPresent 报告是否携带挑战口令。
	ChallengePasswordPresent bool `json:"challengePasswordPresent"`
	// SignatureValid 报告自签名是否校验通过。
	SignatureValid bool `json:"signatureValid"`
	// FingerprintSha256 是 CSR 的 SHA-256 指纹。
	FingerprintSha256 string `json:"fingerprintSha256"`
}

// Validate 做字段级校验。
func (r *CSRGenRequest) Validate() error {
	if r.Mode == "" {
		r.Mode = CSRModeNew
	}
	if !containsString(CSRModes(), r.Mode) {
		return tools.InvalidField("mode", CSRModes(), r.Mode)
	}
	if r.CertType == "" {
		r.CertType = CSRPresetServer
	}
	if csrPreset(r.CertType) == nil {
		return tools.InvalidField("certType", CSRPresetIDs(), r.CertType)
	}
	if err := pkisvc.ValidateSANEntries(r.Sans, "sans"); err != nil {
		return err
	}
	if r.Mode == CSRModeFromCert {
		if r.Certificate == nil {
			return tools.MissingField("certificate")
		}
		if err := r.Certificate.Validate("certificate"); err != nil {
			return err
		}
		// from-cert 必须复用与证书配对的私钥：没有私钥就无从签名。
		if r.ExistingPrivateKey == nil {
			return tools.MissingField("existingPrivateKey")
		}
	}
	if err := r.Key.Validate(); err != nil {
		return err
	}
	if r.ExistingPrivateKey != nil {
		if err := r.ExistingPrivateKey.Validate("existingPrivateKey"); err != nil {
			return err
		}
	}
	if r.PrivateKeyCipher != "" && !containsString(pkisvc.PBECiphers(), r.PrivateKeyCipher) {
		return tools.InvalidField("privateKeyCipher", pkisvc.PBECiphers(), r.PrivateKeyCipher)
	}
	// 摘要的**取值域**校验（与密钥算法的兼容性要看实际签名密钥，
	// 因此留到密钥材料解析之后再查）。
	if r.Digest != "" && !containsString(pkisvc.SigningDigests(), r.Digest) {
		return tools.InvalidField("digest", pkisvc.SigningDigests(), r.Digest)
	}
	return nil
}

// CSRGen 生成 PKCS#10 证书签名请求。
//
// cli 用于生成 OpenSSL 风格文本视图；为 nil 时该字段为空串。
//
// 重操作：生成密钥与签名都走 Session 的重操作许可（并发上限 2）。
func CSRGen(ctx context.Context, cli *pkicli.CLI, req *CSRGenRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	release, err := tools.AcquireHeavy(ctx, "csr-gen")
	if err != nil {
		return tools.Result{}, err
	}
	defer release()

	material, err := resolveKeyMaterial(req.Key, req.ExistingPrivateKey)
	if err != nil {
		return tools.Result{}, err
	}
	defer func() { _ = material.Key.Close() }()

	// 摘要与**实际签名密钥**的兼容性：SM2 只接受 SM3，
	// Ed25519 / Ed448 没有摘要概念。
	if err := pkisvc.ValidateSigningDigest(req.Digest, material.Info.Algorithm); err != nil {
		return tools.Result{}, err
	}

	preset := csrPreset(req.CertType)
	keyUsage, extKeyUsage := csrUsages(req, preset)
	basicConstraints := csrBasicConstraints(req, preset)

	opts := pkisvc.CSRGenOptions{
		Subject:           req.Subject.entries(),
		SANEntries:        req.Sans,
		KeyUsage:          keyUsage,
		ExtendedKeyUsage:  extKeyUsage,
		BasicConstraints:  basicConstraints.option(),
		ChallengePassword: req.ChallengePassword,
		Digest:            req.Digest,
	}

	var out *pkisvc.CSRGenResult
	if req.Mode == CSRModeFromCert {
		out, err = generateFromCertificate(req, opts, material)
	} else {
		out, err = pkisvc.CreateCSR(opts, material.Key)
	}
	if err != nil {
		return tools.Result{}, err
	}

	privatePem, privateFormat, err := privateKeyOutput(
		material.PrivatePem,
		req.PrivateKeyPassphrase,
		req.PrivateKeyCipher,
	)
	if err != nil {
		return tools.Result{}, err
	}

	result := &CSRGenResult{
		Mode:                 req.Mode,
		CsrPem:               string(out.PEM),
		PrivateKeyPem:        privatePem,
		PrivateKeyFormat:     privateFormat,
		KeyType:              material.Info.Algorithm,
		KeyBits:              material.Info.Bits,
		KeyCurve:             material.Info.Curve,
		Info:                 csrInfoOutput(out.Info),
		PublicKeyFingerprint: out.PublicKeyFingerprint,
		Digest:               req.Digest,
	}

	// 文本视图：命令行工具不可用时降级为空串（附警告），不影响结构化结果。
	textView, viewWarnings := tools.TextView(ctx, cli, func(ctx context.Context, c *pkicli.CLI) (string, error) {
		return c.CSRText(ctx, out.PEM)
	})
	result.TextView = textView

	return tools.Result{Data: result, Warnings: viewWarnings}, nil
}

// generateFromCertificate 走「由证书导出」路径。
//
// 步骤：解析证书 → 校验私钥与证书配对 → 合并主体 → 生成 CSR。
func generateFromCertificate(
	req *CSRGenRequest,
	opts pkisvc.CSRGenOptions,
	material *KeyMaterial,
) (*pkisvc.CSRGenResult, error) {
	certPEM, err := certificatePEM(req.Certificate)
	if err != nil {
		return nil, err
	}

	cert, err := pkisvc.LoadCertificate(certPEM, true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cert.Close() }()

	// 私钥必须与证书配对，否则签出的 CSR 与证书对不上。
	certFingerprint, err := pkisvc.PublicKeyFingerprintOf(cert)
	if err != nil {
		return nil, err
	}
	if certFingerprint != material.Fingerprint {
		return nil, toolerr.Newf(toolerr.CodeKeyMismatch, map[string]any{
			"field":  "existingPrivateKey",
			"reason": "private key does not match certificate",
		})
	}

	// 主体按**字段级**合并：证书里的字段打底，用户填的字段覆盖。
	opts.Subject = mergeSubject(pkisvc.SubjectEntriesOf(cert), opts.Subject)

	// SAN：用户显式给了就整体覆盖，否则沿用证书的。
	if len(opts.SANEntries) == 0 {
		opts.SANEntries = pkisvc.SANEntriesOf(cert)
	}

	return pkisvc.CreateCSRFromCertificate(certPEM, opts, material.Key)
}

// certificatePEM 把证书输入归一为 PEM 文本。
func certificatePEM(bundle *PemBundle) ([]byte, error) {
	if bundle == nil {
		return nil, tools.MissingField("certificate")
	}
	data, isPEM, err := bundle.Resolve()
	if err != nil {
		return nil, err
	}
	if isPEM {
		return data, nil
	}
	return codecsvc.ToPEM(data, codecsvc.BlockCertificate)
}

// privateKeyOutput 按口令整理要返回的私钥文本。
//
// passphrase 为空时输出**明文** PKCS#8（format = "pkcs8"）；
// 非空时按 PBE 加密输出（format = "pkcs8-encrypted"）。
//
// pemText 为空（使用已有私钥）时不返回任何私钥。
func privateKeyOutput(pemText, passphrase, cipher string) (string, string, error) {
	if pemText == "" {
		return "", "", nil
	}
	if passphrase == "" {
		return pemText, PrivateKeyFormatPKCS8, nil
	}
	encrypted, err := pkisvc.EncryptPrivateKey([]byte(pemText), passphrase, cipher)
	if err != nil {
		return "", "", err
	}
	return string(encrypted), PrivateKeyFormatPKCS8Encrypted, nil
}

// csrUsages 返回本次请求生效的密钥用途。
//
// 显式传入的用途优先；未传时按预设取一组默认值。
func csrUsages(req *CSRGenRequest, preset *CSRPreset) (keyUsage, extKeyUsage []string) {
	keyUsage = req.KeyUsages
	extKeyUsage = req.ExtKeyUsages
	if len(keyUsage) == 0 && preset != nil {
		keyUsage = preset.KeyUsage
	}
	if len(extKeyUsage) == 0 && preset != nil {
		extKeyUsage = preset.ExtKeyUsage
	}
	return keyUsage, extKeyUsage
}

// csrBasicConstraints 返回本次请求生效的基本约束。
//
// 显式传入时以请求为准；未传时按预设取默认值：
// 只有**声明为 CA** 的预设才会带上该扩展（叶证书预设不带）。
// 这样前端在「基础模式」下不提交该字段时，服务端仍能按用途预设给出正确结果。
func csrBasicConstraints(req *CSRGenRequest, preset *CSRPreset) *BasicConstraintsInput {
	if req.BasicConstraints != nil {
		return req.BasicConstraints
	}
	if preset == nil || (!preset.IsCA && preset.PathLen < 0) {
		return nil
	}
	return &BasicConstraintsInput{IsCA: preset.IsCA, PathLen: preset.PathLen}
}

// csrInfoOutput 把 CSR 元信息转成输出形态。
func csrInfoOutput(info *pkisvc.CSRInfo) CSRInfoOutput {
	if info == nil {
		return CSRInfoOutput{}
	}
	return CSRInfoOutput{
		SubjectText:              info.SubjectText,
		Sans:                     info.SAN,
		KeyUsage:                 info.KeyUsage,
		ExtendedKeyUsage:         info.ExtendedKeyUsage,
		BasicConstraints:         info.BasicConstraints,
		PublicKey:                publicKeyOutput(info.PublicKey),
		SignatureAlgorithm:       info.SignatureAlgorithm,
		ChallengePasswordPresent: info.ChallengePasswordPresent,
		SignatureValid:           info.SignatureValid,
		FingerprintSha256:        info.FingerprintSHA256,
	}
}

// KeyMaterial 是密钥材料的解析结果。
type KeyMaterial struct {
	// Key 是私钥句柄。
	Key *pkisvc.PrivateKey
	// PrivatePem 是新生成私钥时的 PEM 文本（**未加密**）；使用已有私钥时为空。
	PrivatePem string
	// Info 是密钥元信息。
	Info pkisvc.PublicKeyInfo
	// Fingerprint 是私钥配对公钥的 SPKI SHA-256 指纹（小写十六进制）。
	Fingerprint string
}

// resolveKeyMaterial 按「已有私钥优先，否则新建」解析密钥材料。
//
// 已有私钥支持 PEM / DER / base64 / hex：非 PEM 形式先归一为 PEM。
//
// 返回值中的 Key 由调用方负责 Close。
func resolveKeyMaterial(gen KeyGenInput, existing *KeyInput) (*KeyMaterial, error) {
	if existing != nil && existing.Data != "" {
		key, err := loadExistingPrivateKey(existing)
		if err != nil {
			return nil, err
		}
		info, err := pkisvc.DescribePrivateKey(key)
		if err != nil {
			_ = key.Close()
			return nil, err
		}
		return &KeyMaterial{
			Key:         key,
			Info:        publicKeyInfoOf(info),
			Fingerprint: info.FingerprintSHA256,
		}, nil
	}

	pair, err := pkisvc.Generate(gen.algorithm(), gen.Bits, gen.Curve)
	if err != nil {
		return nil, err
	}
	// 公钥句柄独立持有，这里用不到，立即释放；私钥转移给调用方。
	_ = pair.Public.Close()

	pemBytes, err := pair.Private.MarshalPKCS8PEM()
	if err != nil {
		_ = pair.Private.Close()
		return nil, err
	}
	info, err := pkisvc.DescribePrivateKey(pair.Private)
	if err != nil {
		_ = pair.Private.Close()
		return nil, err
	}
	return &KeyMaterial{
		Key:         pair.Private,
		PrivatePem:  string(pemBytes),
		Info:        publicKeyInfoOf(info),
		Fingerprint: info.FingerprintSHA256,
	}, nil
}

// loadExistingPrivateKey 解析已有私钥输入。
//
// PEM 直接加载；DER / base64 / hex 先经 pkisvc.Convert 归一为 PEM。
func loadExistingPrivateKey(in *KeyInput) (*pkisvc.PrivateKey, error) {
	source, isPEM, err := in.Resolve()
	if err != nil {
		return nil, err
	}

	pemBytes := source
	if !isPEM {
		converted, err := pkisvc.Convert(pkisvc.ConvertOptions{
			Source:      source,
			SourceIsPEM: false,
			Passphrase:  in.Passphrase,
			From:        pkisvc.FormatDER,
			To:          pkisvc.FormatPEM,
		})
		if err != nil {
			return nil, err
		}
		pemBytes = converted.PEM
	}

	return pkisvc.LoadPrivateKey(pemBytes, in.Passphrase)
}

// publicKeyInfoOf 从密钥元信息里取公钥参数。
func publicKeyInfoOf(info *pkisvc.KeyInfo) pkisvc.PublicKeyInfo {
	if info == nil {
		return pkisvc.PublicKeyInfo{}
	}
	return pkisvc.PublicKeyInfo{
		Algorithm: info.Algorithm,
		Bits:      info.Bits,
		Curve:     info.Curve,
	}
}
