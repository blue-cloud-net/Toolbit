package network

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// DNSSEC 的三类记录类型。
//
// 与 `dnsRecordTypes` 里的查询类型一一对应；
// 「DNS 查询」与「DNSSEC 检查」共用这里的解析口径。
const (
	// dnssecTypeDS 是委派签名者记录（父域指向子域的信任锚）。
	dnssecTypeDS = "DS"
	// dnssecTypeDNSKEY 是公钥记录（子域自己的密钥）。
	dnssecTypeDNSKEY = "DNSKEY"
	// dnssecTypeRRSIG 是签名记录（某条 RRset 的签名）。
	dnssecTypeRRSIG = "RRSIG"
)

// dnssecRecords 是一次应答里解析出的 DNSSEC 记录。
type dnssecRecords struct {
	// DS 是委派签名者记录。
	DS []*dns.DS
	// DNSKEY 是公钥记录。
	DNSKEY []*dns.DNSKEY
	// RRSIG 是签名记录。
	RRSIG []*dns.RRSIG
}

// dnssecRecordDetails 提取单条 DNSSEC 记录的关键字段。
//
// 只处理 DS / DNSKEY / RRSIG；其余记录没有额外字段，返回 (nil, nil)。
//
// 记录结构不合法时（摘要不是十六进制、公钥不是 base64、
// 签名人为空、被覆盖类型未知等）返回带 `DNS_ERROR` 码的错误：
// 数据来自上游，解析不了就说明上游给了坏数据，
// 不能当成「没有这条记录」而静默吞掉。
//
// ⚠️ 不计算 DNSKEY 的 key tag：DNSKEY 记录本身**不带**该字段
// （RFC 4034 附录 B 的计算规则要自行实现，且算法 1 另有一套），
// 需要对照时看 DS / RRSIG 里自带的 key tag。
func dnssecRecordDetails(rr dns.RR) (map[string]string, error) {
	switch v := rr.(type) {
	case *dns.DS:
		digest := strings.ToUpper(strings.TrimSpace(v.Digest))
		if digest == "" {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		if _, err := hex.DecodeString(digest); err != nil {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		return map[string]string{
			"keyTag":     strconv.FormatUint(uint64(v.KeyTag), 10),
			"algorithm":  strconv.FormatUint(uint64(v.Algorithm), 10),
			"digestType": strconv.FormatUint(uint64(v.DigestType), 10),
			"digest":     digest,
		}, nil
	case *dns.DNSKEY:
		key := strings.TrimSpace(v.PublicKey)
		if key == "" {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		if _, err := base64.StdEncoding.DecodeString(key); err != nil {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		return map[string]string{
			"flags":     strconv.FormatUint(uint64(v.Flags), 10),
			"protocol":  strconv.FormatUint(uint64(v.Protocol), 10),
			"algorithm": strconv.FormatUint(uint64(v.Algorithm), 10),
			"publicKey": key,
		}, nil
	case *dns.RRSIG:
		covered := dns.TypeToString[v.TypeCovered]
		if covered == "" {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		signer := strings.TrimSuffix(strings.TrimSpace(v.SignerName), ".")
		if signer == "" {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		if _, err := base64.StdEncoding.DecodeString(v.Signature); err != nil {
			return nil, toolerr.New(toolerr.CodeDNSError)
		}
		return map[string]string{
			"typeCovered": covered,
			"algorithm":   strconv.FormatUint(uint64(v.Algorithm), 10),
			"labels":      strconv.FormatUint(uint64(v.Labels), 10),
			"origTtl":     strconv.FormatUint(uint64(v.OrigTtl), 10),
			"expiration":  dns.TimeToString(v.Expiration),
			"inception":   dns.TimeToString(v.Inception),
			"keyTag":      strconv.FormatUint(uint64(v.KeyTag), 10),
			"signer":      signer,
		}, nil
	default:
		return nil, nil
	}
}

// parseDNSSECRecords 从应答里挑出 DNSSEC 记录。
//
// 校验复用 `dnssecRecordDetails`：两个工具对同一类记录只有一套解析口径，
// 不会出现「DNS 查询能解析、DNSSEC 检查解析不了」的分歧。
func parseDNSSECRecords(rrs []dns.RR) (dnssecRecords, error) {
	var out dnssecRecords
	for _, rr := range rrs {
		switch v := rr.(type) {
		case *dns.DS:
			if _, err := dnssecRecordDetails(v); err != nil {
				return out, err
			}
			out.DS = append(out.DS, v)
		case *dns.DNSKEY:
			if _, err := dnssecRecordDetails(v); err != nil {
				return out, err
			}
			out.DNSKEY = append(out.DNSKEY, v)
		case *dns.RRSIG:
			if _, err := dnssecRecordDetails(v); err != nil {
				return out, err
			}
			out.RRSIG = append(out.RRSIG, v)
		}
	}
	return out, nil
}

// queryDNSSECRecords 查询一台服务器上某域名的 DNSSEC 记录。
//
// 传输错误与「查不到」都返回错误，由调用方按工具语义区分：
// DNSSEC 检查把 DNSKEY / RRSIG 的查询失败当作「不存在」，
// 而 DS 查询失败会让整个检查失败。
func queryDNSSECRecords(
	ctx context.Context, g *netguard.Guard, srv DNSServerInput,
	host string, qtype uint16, timeout time.Duration,
) (dnssecRecords, error) {
	resp, err := queryDNSServer(ctx, g, srv, host, qtype, timeout)
	if err != nil {
		return dnssecRecords{}, err
	}
	if resp == nil {
		return dnssecRecords{}, toolerr.New(toolerr.CodeDNSError)
	}
	if resp.Rcode != dns.RcodeSuccess {
		return dnssecRecords{}, toolerr.New(toolerr.CodeDNSError)
	}
	return parseDNSSECRecords(resp.Answer)
}
