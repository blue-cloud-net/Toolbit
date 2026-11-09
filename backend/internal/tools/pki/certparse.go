package pki

import (
	"context"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkicli"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// CertParseRequest 是证书解析工具的请求。
type CertParseRequest struct {
	// Input 是待解析的证书。
	Input PemBundle `json:"input"`
	// AtTime 是判断有效性的时刻（RFC3339）；为空时按当前时间。
	AtTime string `json:"atTime"`
	// Fingerprints 是要计算的指纹算法；为空时只算 SHA-256。
	Fingerprints []string `json:"fingerprints"`
}

// CertParseResult 是证书解析工具的响应。
type CertParseResult struct {
	// Certificate 是证书元信息。
	Certificate CertInfoOutput `json:"certificate"`
	// Validity 是有效性判定。
	Validity ValidityOutput `json:"validity"`
	// Fingerprints 是计算出的指纹。
	Fingerprints []FingerprintOutput `json:"fingerprints"`
	// SelfSigned 报告是否自签名。
	SelfSigned bool `json:"selfSigned"`
	// RawDerBase64 是证书的原始 DER（base64）。
	RawDerBase64 string `json:"rawDerBase64"`
	// Pem 是证书的 PEM 文本。
	Pem string `json:"pem"`
	// PublicKey 是证书公钥的展开视图。
	PublicKey *PublicKeyDetailOutput `json:"publicKey"`
	// TextView 是证书的文本视图（OpenSSL `x509 -text` 体例）。
	//
	// 它由 Tongsuo 命令行工具生成，与 `openssl x509 -text` **逐字一致**；
	// 命令行工具不可用时为空串（并给出 CLI_UNAVAILABLE 警告）。
	TextView string `json:"textView"`
}

// Validate 做字段级校验。
func (r *CertParseRequest) Validate() error {
	if err := r.Input.Validate("input"); err != nil {
		return err
	}
	for _, alg := range r.Fingerprints {
		if !containsString(pkisvc.FingerprintAlgorithms(), alg) {
			return tools.UnsupportedAlgorithm(alg, pkisvc.FingerprintAlgorithms())
		}
	}
	return nil
}

// CertParse 解析一张证书。
//
// 输入可以是 PEM 文本或 DER 二进制；PEM bundle 时只取第一块证书。
//
// cli 用于生成 OpenSSL 风格文本视图；为 nil 时该字段为空串。
func CertParse(ctx context.Context, cli *pkicli.CLI, req *CertParseRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	at, err := parseAtTime(req.AtTime)
	if err != nil {
		return tools.Result{}, err
	}

	source, isPEM, err := req.Input.Resolve()
	if err != nil {
		return tools.Result{}, err
	}

	cert, err := pkisvc.LoadCertificate(source, isPEM)
	if err != nil {
		return tools.Result{}, err
	}
	defer func() { _ = cert.Close() }()

	info, err := pkisvc.Describe(cert, at, req.Fingerprints)
	if err != nil {
		return tools.Result{}, err
	}

	fps, err := pkisvc.Fingerprints(cert, req.Fingerprints)
	if err != nil {
		return tools.Result{}, err
	}

	der, err := cert.MarshalDER()
	if err != nil {
		return tools.Result{}, err
	}

	pemBytes, err := cert.MarshalPEM()
	if err != nil {
		return tools.Result{}, err
	}

	publicKey, err := pkisvc.PublicKeyDetailOf(cert)
	if err != nil {
		return tools.Result{}, err
	}

	result := &CertParseResult{
		Certificate:  certInfoOutput(info),
		Validity:     validityOutput(pkisvc.CheckValidity(cert, at)),
		Fingerprints: fingerprintsOutput(fps),
		SelfSigned:   info.SelfSigned,
		RawDerBase64: encodeDER(der),
		Pem:          string(pemBytes),
		PublicKey:    publicKeyDetailOutput(publicKey),
	}

	// 文本视图：命令行工具不可用时降级为空串（附警告），不影响结构化结果。
	textView, viewWarnings := tools.TextView(ctx, cli, func(ctx context.Context, c *pkicli.CLI) (string, error) {
		return c.CertText(ctx, pemBytes)
	})
	result.TextView = textView

	warnings := certWarnings(cert, info, at)
	warnings = append(warnings, viewWarnings...)

	return tools.Result{Data: result, Warnings: warnings}, nil
}

// validityOutput 把有效性判定转成输出形态。
func validityOutput(info pkisvc.ValidityInfo) ValidityOutput {
	return ValidityOutput{
		Status:        info.Status,
		DaysRemaining: info.DaysRemaining,
	}
}

// fingerprintsOutput 把指纹列表转成输出形态。
func fingerprintsOutput(fps []pkisvc.FingerprintInfo) []FingerprintOutput {
	out := make([]FingerprintOutput, 0, len(fps))
	for _, fp := range fps {
		out = append(out, FingerprintOutput{Algorithm: fp.Algorithm, Value: fp.Value})
	}
	return out
}

// certWarnings 汇总与证书状态相关的警告。
//
// 警告**不**改变 HTTP 状态：证书已过期仍然是「解析成功」。
func certWarnings(cert *pkisvc.Certificate, info *pkisvc.CertInfo, at time.Time) []toolerr.Warning {
	var warnings []toolerr.Warning

	validity := pkisvc.CheckValidity(cert, at)
	switch validity.Status {
	case pkisvc.ValidityExpired:
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnExpiredCert, nil))
	case pkisvc.ValidityNotYetValid:
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnNotYetValid, nil))
	}

	if info != nil && info.SelfSigned {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnSelfSignedCert, nil))
	}

	return warnings
}
