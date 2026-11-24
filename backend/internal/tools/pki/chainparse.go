package pki

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// ChainParseRequest 是证书链解析工具的请求。
type ChainParseRequest struct {
	// Bundle 是证书链材料（可含多张证书）。
	Bundle PemBundle `json:"bundle"`
	// Fingerprints 是要计算的指纹算法；为空时只算 SHA-256。
	Fingerprints []string `json:"fingerprints"`
}

// ChainParseResult 是证书链解析工具的响应。
type ChainParseResult struct {
	// Count 是证书总数。
	Count int `json:"count"`
	// Chain 是排好序的证书（叶 → 根）。
	Chain []ChainCertOutput `json:"chain"`
	// Ordered 报告输入是否已经是有序的。
	Ordered bool `json:"ordered"`
	// MissingRoot 报告链尾是否缺少根证书。
	MissingRoot bool `json:"missingRoot"`
	// SelfSigned 报告链尾证书是否自签名。
	SelfSigned bool `json:"selfSigned"`
	// LinkBasis 是链连接的判定依据（name+signature / name / signature / none）。
	//
	// 只有一张证书（没有任何连接）时为空字符串。
	LinkBasis string `json:"linkBasis"`
	// SignaturesVerified 是验签通过的连接数。
	SignaturesVerified int `json:"signaturesVerified"`
	// LinkVerified 报告链上所有相邻连接是否都成立。
	//
	// 没有可判定的连接时为假：**没验过不等于验过了**。
	LinkVerified bool `json:"linkVerified"`
}

// ChainCertOutput 是链上一张证书的输出形态。
type ChainCertOutput struct {
	// Pem 是证书的 PEM 文本。
	Pem string `json:"pem"`
	// Info 是证书元信息。
	Info CertInfoOutput `json:"info"`
	// Role 是证书在链中的角色（leaf / intermediate / root / unlinked）。
	Role string `json:"role"`
	// Link 是该证书与其上一级的连接诊断。
	Link ChainLinkOutput `json:"link"`
	// Validity 是该证书的有效性判定。
	Validity ValidityOutput `json:"validity"`
	// Fingerprints 是该证书的指纹列表（按请求的算法顺序）。
	Fingerprints []FingerprintOutput `json:"fingerprints"`
	// PublicKey 是该证书公钥的展开视图。
	PublicKey *PublicKeyDetailOutput `json:"publicKey"`
}

// Validate 做字段级校验。
func (r *ChainParseRequest) Validate() error {
	if err := r.Bundle.Validate("bundle"); err != nil {
		return err
	}
	for _, alg := range r.Fingerprints {
		if !containsString(pkisvc.FingerprintAlgorithms(), alg) {
			return tools.UnsupportedAlgorithm(alg, pkisvc.FingerprintAlgorithms())
		}
	}
	return nil
}

// ChainParse 解析并排序证书链。
//
// 排序依据是 **AKID ↔ SKID**，退回 subject / issuer 文本；
// 同一层有多个候选时按输入顺序取第一个（稳定排序）。
func ChainParse(_ context.Context, req *ChainParseRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	source, isPEM, err := req.Bundle.Resolve()
	if err != nil {
		return tools.Result{}, err
	}

	certs, err := pkisvc.ParseCertificates(source, isPEM)
	if err != nil {
		return tools.Result{}, err
	}
	defer closeAll(certs)

	info, err := pkisvc.OrderChain(certs, req.Fingerprints)
	if err != nil {
		return tools.Result{}, err
	}

	// 主链上的相邻证书逐对验签：名字哈希 + 签名。
	//
	// 验签失败是业务结果（进 linkVerified / 每条的 link），不是错误。
	chain, err := mainChain(info)
	if err != nil {
		return tools.Result{}, err
	}
	links, err := verifyChainLinks(chain.Certs)
	if err != nil {
		return tools.Result{}, err
	}

	result := &ChainParseResult{
		Count:              info.Count,
		Chain:              chainOutput(info.Chain, links),
		Ordered:            info.Ordered,
		MissingRoot:        info.MissingRoot,
		SelfSigned:         info.SelfSigned,
		LinkBasis:          chainLinkBasis(links),
		SignaturesVerified: signaturesVerifiedCount(links),
		LinkVerified:       linksVerified(links),
	}

	return tools.Result{Data: result}, nil
}

// chainOutput 把链转成输出形态。
//
// links 是主链上相邻证书的连接结论（长度 = 主链长度 - 1）：
// 第 i 张证书的连接结论取 links[i-1]（它与上一级的关系）。
// 链首没有上一级，多余证书不参与连接，两者都留空结论。
func chainOutput(chain []pkisvc.ChainCertificate, links []linkVerdict) []ChainCertOutput {
	out := make([]ChainCertOutput, 0, len(chain))
	for i, item := range chain {
		link := chainLinkOutput(item.Link)
		if i > 0 && i-1 < len(links) {
			verdict := links[i-1]
			link.Basis = verdict.Basis
			link.NameLinked = verdict.NameLinked
			link.SignatureVerified = verdict.SignatureVerified
			link.Verified = verdict.Ok
			link.VerifyReason = verdict.Reason
		}
		out = append(out, ChainCertOutput{
			Pem:          item.PEM,
			Info:         certInfoOutput(item.Info),
			Role:         item.Role,
			Link:         link,
			Validity:     validityOutput(item.Validity),
			Fingerprints: fingerprintsOutput(item.Fingerprints),
			PublicKey:    publicKeyDetailOutput(item.PublicKey),
		})
	}
	return out
}

// closeAll 关闭一组证书句柄（忽略错误）。
func closeAll(certs []*pkisvc.Certificate) {
	for _, cert := range certs {
		_ = cert.Close()
	}
}
