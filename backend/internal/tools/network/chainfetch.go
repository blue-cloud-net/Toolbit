package network

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// ChainFetchRequest 是证书链获取工具的请求。
type ChainFetchRequest struct {
	// Host 是目标主机。
	Host string `json:"host"`
	// Port 是目标端口，默认 443。
	Port int `json:"port"`
	// ServerName 是 SNI；为空时用 Host。
	ServerName string `json:"serverName"`
	// TimeoutMs 是超时。
	TimeoutMs int `json:"timeoutMs"`
	// Depth 是链深度上限；0 表示默认（5）。
	Depth int `json:"depth"`
	// Probes 是要探测的凭据画像；空表示全部。
	//
	// 合法取值见 ProbeIDs()。
	Probes []string `json:"probes"`
}

// ChainSummary 是证书链的摘要。
type ChainSummary struct {
	// Count 是链上证书数量。
	Count int `json:"count"`
	// Subject 是叶证书主体。
	Subject string `json:"subject"`
	// Issuer 是叶证书签发者。
	Issuer string `json:"issuer"`
	// NotBefore 是叶证书生效时间（RFC3339）。
	NotBefore string `json:"notBefore"`
	// NotAfter 是叶证书失效时间（RFC3339）。
	NotAfter string `json:"notAfter"`
	// SelfSigned 报告叶证书是否自签名。
	SelfSigned bool `json:"selfSigned"`
	// ChainValid 报告链是否通过验证。
	ChainValid bool `json:"chainValid"`
	// ChainErrors 是链验证错误。
	ChainErrors []string `json:"chainErrors"`
	// Verified 报告是否用系统信任根完成验证。
	Verified bool `json:"verified"`
}

// ChainFetchResult 是证书链获取工具的响应。
type ChainFetchResult struct {
	// Host 是目标主机。
	Host string `json:"host"`
	// Port 是目标端口。
	Port int `json:"port"`
	// ChainPem 是全部链的 PEM 拼接（叶证书在前）。
	ChainPem string `json:"chainPem"`
	// Chains 是抓到的全部证书链。
	//
	// 单证书站点恒为 1 条；多算法部署（nginx 的 RSA + ECDSA + SM2 并存）
	// 每种算法各一条；NTLS 站点有两条（签名链 + 加密链）。
	Chains []FetchedChain `json:"chains"`
	// ChainSummary 是**首条链**的摘要（兼容字段）。
	ChainSummary ChainSummary `json:"chainSummary"`
	// Probes 是各画像的探测结论。
	Probes []ProbeOutcome `json:"probes"`
}

// Validate 做字段级校验。
func (r *ChainFetchRequest) Validate() error {
	if err := ValidateTLSProbe(&TLSProbeOptions{
		Host: r.Host, Port: r.Port, SNI: r.ServerName, TimeoutMs: r.TimeoutMs,
		Depth: r.Depth,
	}); err != nil {
		return err
	}
	if _, err := ValidateProbeIDs(r.Probes); err != nil {
		return err
	}
	return nil
}

// ChainFetch 从目标主机抓取证书链。
//
// 它按**凭据画像**分别握手：同一站点可能同时提供 RSA / ECDSA / SM2
// 多张单证书（nginx 的多算法部署），也可能提供 NTLS 的签名 + 加密双证书。
// 只有分别握手才能把它们全部取到。
//
// 兼容字段（`chainPem` / `chainSummary`）取**第一条链**，
// 与旧版「一次握手拿到的链」保持同一语义；全部链见 `chains`。
func ChainFetch(ctx context.Context, g *netguard.Guard, req *ChainFetchRequest) (tools.Result, error) {
	if err := requireNetwork(g); err != nil {
		return tools.Result{}, err
	}
	host, err := normalizeHost(req.Host)
	if err != nil {
		return tools.Result{}, err
	}
	port, err := normalizePort(req.Port, 443)
	if err != nil {
		return tools.Result{}, err
	}

	chains, outcomes, err := ProbeCredentials(ctx, g, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       req.ServerName,
		Depth:     req.Depth,
		Probes:    req.Probes,
		TimeoutMs: req.TimeoutMs,
	})
	if err != nil {
		return tools.Result{}, err
	}

	result := ChainFetchResult{
		Host:         host,
		Port:         port,
		Probes:       outcomes,
		Chains:       chains,
		ChainSummary: ChainSummary{ChainErrors: []string{}},
	}
	if result.Probes == nil {
		result.Probes = []ProbeOutcome{}
	}

	// 兼容字段：取第一条链。
	primary := chains[0]
	result.ChainPem = primary.ChainPem
	result.ChainSummary = chainSummaryOf(primary)

	warnings := chainWarnings(primary, host)
	return tools.Result{Data: result, Warnings: warnings}, nil
}

// chainSummaryOf 从链的叶证书摘要导出兼容用的链摘要。
func chainSummaryOf(chain FetchedChain) ChainSummary {
	cert := chain.Certificate
	summary := ChainSummary{
		Count:       0,
		Subject:     cert.Subject,
		Issuer:      cert.Issuer,
		NotBefore:   cert.NotBefore,
		NotAfter:    cert.NotAfter,
		SelfSigned:  cert.SelfSigned,
		ChainValid:  cert.ChainValid,
		ChainErrors: cert.ChainErrors,
		Verified:    cert.Verified,
	}
	if chain.Chain != nil {
		summary.Count = chain.Chain.Count
	}
	if summary.ChainErrors == nil {
		summary.ChainErrors = []string{}
	}
	return summary
}
