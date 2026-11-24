package network

import (
	"context"
	"strings"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// maxDNSSECLevels 是向上追溯 DS 的层数上限。
const maxDNSSECLevels = 3

// DNSSECInfo 是 DNSSEC 检查结果。
type DNSSECInfo struct {
	// Supported 报告该域名是否可以启用 DNSSEC。
	Supported bool `json:"supported"`
	// DNSSECEnabled 报告当前是否**已签名**（存在 RRSIG）。
	//
	// ⚠️ 本工具**不做**密码学验证：它只观测部署证据，
	// 不证明签名正确、信任链完整或密钥未过期。
	DNSSECEnabled bool `json:"dnssecEnabled"`
	// DSPresent 报告是否存在 DS 记录。
	DSPresent bool `json:"dsPresent"`
	// DNSKEYPresent 报告是否存在 DNSKEY 记录（**部署了**密钥）。
	//
	// 与 SigPresent 分开：只有 DNSKEY 没有 RRSIG 说明密钥已部署，
	// 但数据**没有被签名**。
	DNSKEYPresent bool `json:"dnskeyPresent"`
	// SigPresent 报告是否存在 RRSIG 记录（数据**已被签名**）。
	SigPresent bool `json:"sigPresent"`
	// ChainOfTrust 是逐级 DS 的结果，形如 `example.com: DS 存在`。
	ChainOfTrust []string `json:"chainOfTrust"`
}

// DNSSECCheckRequest 是 dnssec-check 工具的请求。
type DNSSECCheckRequest struct {
	// Domain 是要检查的域名。
	Domain string `json:"domain"`
	// TimeoutMs 是超时。
	TimeoutMs int `json:"timeoutMs"`
}

// DNSSECCheckResult 是 dnssec-check 工具的响应。
type DNSSECCheckResult struct {
	// Domain 是被检查的域名。
	Domain string `json:"domain"`
	// DNSSEC 是检查结果。
	DNSSEC *DNSSECInfo `json:"dnssec"`
}

// DNSSECCheck 检查域名的 DNSSEC 部署情况。
//
// 检查项：是否存在 DS 记录、响应是否带 RRSIG，以及逐级向上追溯的信任链。
func DNSSECCheck(ctx context.Context, g *netguard.Guard, req *DNSSECCheckRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}
	if err := requireNetwork(g); err != nil {
		return tools.Result{}, err
	}
	timeout, err := resolveTimeout(req.TimeoutMs, 20000)
	if err != nil {
		return tools.Result{}, err
	}

	domain, domainErr := normalizeHost(req.Domain)
	if domainErr != nil {
		return tools.Result{}, domainErr
	}

	info, dnssecErr := checkDNSSEC(ctx, g, domain, timeout)
	if dnssecErr != nil {
		return tools.Result{}, mapNetError(dnssecErr)
	}
	return tools.Result{Data: DNSSECCheckResult{Domain: domain, DNSSEC: info}}, nil
}

// Validate 做字段级校验。
func (r *DNSSECCheckRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return tools.MissingField("domain")
	}
	if _, err := normalizeHost(r.Domain); err != nil {
		return err
	}
	return nil
}

// checkDNSSEC 检查 DNSSEC 部署情况。
//
// DS / DNSKEY / RRSIG 的查询与解析复用 `dnssec.go`：
// 与「DNS 查询」共用同一套传输与解析口径，两处结论不会打架。
func checkDNSSEC(ctx context.Context, g *netguard.Guard, domain string, timeout time.Duration) (*DNSSECInfo, error) {
	servers, err := systemDNSServers()
	if err != nil {
		return nil, err
	}
	server := servers[0]

	dsRecords, dsErr := queryDNSSECRecords(ctx, g, server, domain, dns.TypeDS, timeout)
	if dsErr != nil {
		return nil, toolerr.New(toolerr.CodeDNSError)
	}
	// DNSKEY / RRSIG 查询失败按「不存在」处理：
	// 结论上「查不到签名」与「没有签名」一样（都没有签名证据）。
	keyRecords, keyErr := queryDNSSECRecords(ctx, g, server, domain, dns.TypeDNSKEY, timeout)
	// RRSIG 才是「签名存在」的证据：
	// 只有 DNSKEY 只能说明**部署了**密钥，不能说明有签名。
	sigRecords, sigErr := queryDNSSECRecords(ctx, g, server, domain, dns.TypeRRSIG, timeout)

	info := &DNSSECInfo{
		DSPresent:     len(dsRecords.DS) > 0,
		DNSKEYPresent: keyErr == nil && len(keyRecords.DNSKEY) > 0,
		SigPresent:    sigErr == nil && len(sigRecords.RRSIG) > 0,
		ChainOfTrust:  []string{},
	}
	// 「已启用 DNSSEC」同样以**签名**为准：
	// 只有 DS 或只有 DNSKEY 都不构成可验证的部署。
	info.DNSSECEnabled = info.SigPresent
	info.Supported = info.DNSSECEnabled

	// 逐级向父域看 DS：有 DS 才算「链上有锚点」。
	labels := strings.Split(domain, ".")
	for level := 0; level < maxDNSSECLevels; level++ {
		if len(labels) <= 1 {
			break
		}
		current := strings.Join(labels, ".")
		records, queryErr := queryDNSSECRecords(ctx, g, server, current, dns.TypeDS, timeout)
		switch {
		case queryErr != nil:
			info.ChainOfTrust = append(info.ChainOfTrust, current+": 查询失败")
		case len(records.DS) > 0:
			info.ChainOfTrust = append(info.ChainOfTrust, current+": 存在 DS")
		default:
			info.ChainOfTrust = append(info.ChainOfTrust, current+": 无 DS")
		}
		labels = labels[1:]
	}
	return info, nil
}
