package network

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// DNS 查询协议取值。
const (
	// DNSProtoUDP 是明文 UDP。
	DNSProtoUDP = "udp"
	// DNSProtoTCP 是明文 TCP。
	DNSProtoTCP = "tcp"
	// DNSProtoDoT 是 DNS over TLS。
	DNSProtoDoT = "dot"
	// DNSProtoDoH 是 DNS over HTTPS。
	DNSProtoDoH = "doh"
)

// DNS 查询的报文尺寸约定。
const (
	// dnsUDPBufferSize 是查询通告的 EDNS0 缓冲（字节）。
	//
	// 不通告 EDNS0 时上游按历史上的 512 字节上限截断应答（TC=1）：
	// 多条 A/AAAA 与长 TXT 会被切掉，记录数偏少，
	// 跨服务器比对时就会出现「某一台少了几条记录」的**假差异**。
	dnsUDPBufferSize = dns.DefaultMsgSize
	// dnsDefaultPort 是明文 DNS 的默认端口。
	dnsDefaultPort = 53
)

// DNSProtos 返回受支持的查询协议（顺序稳定）。
func DNSProtos() []string {
	return []string{DNSProtoUDP, DNSProtoTCP, DNSProtoDoT, DNSProtoDoH}
}

// DNSRecordTypes 返回受支持的记录类型（顺序稳定）。
//
// DS / DNSKEY / RRSIG 是 DNSSEC 的三类记录：
// 渲染层一直支持，只是此前没有放行查询；
// 现在放开后可以单独查某一类 DNSSEC 记录。
func DNSRecordTypes() []string {
	return []string{
		"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "SRV", "CAA", "PTR",
		dnssecTypeDS, dnssecTypeDNSKEY, dnssecTypeRRSIG,
		"ANY",
	}
}

// dnsRecordTypes 是记录类型到查询类型的映射。
var dnsRecordTypes = map[string]uint16{
	"A":     dns.TypeA,
	"AAAA":  dns.TypeAAAA,
	"CNAME": dns.TypeCNAME,
	"MX":    dns.TypeMX,
	"TXT":   dns.TypeTXT,
	"NS":    dns.TypeNS,
	"SOA":   dns.TypeSOA,
	"SRV":   dns.TypeSRV,
	"CAA":   dns.TypeCAA,
	"PTR":   dns.TypePTR,
	"ANY":   dns.TypeANY,
	// DNSSEC 记录。
	dnssecTypeDS:     dns.TypeDS,
	dnssecTypeDNSKEY: dns.TypeDNSKEY,
	dnssecTypeRRSIG:  dns.TypeRRSIG,
}

// DNSServerInput 是一台自定义 DNS 服务器。
type DNSServerInput struct {
	// Proto 是查询协议：udp / tcp / dot / doh。
	Proto string `json:"proto"`
	// Addr 是服务器地址；DoH 时是完整 URL。
	Addr string `json:"addr"`
}

// dnsTarget 是一次 DNS 查询的目标。
//
// 它在对外的 DNSServerInput 之外补充**来源**标记：
//
//   - 来源是**系统解析器**（`/etc/resolv.conf`，属运维配置）时，走 netguard 的
//     受控旁路：容器与桌面环境里系统解析器常常就是回环上的桩解析器
//     （Docker 内嵌 DNS 为 127.0.0.11），走通用路径会被判成 SSRF；
//   - 来源是**用户输入**（工具请求体里的 servers / resolvers）时，
//     仍走严格路径（解析 → 私网校验 → 钉 IP）。
//
// 标记放在**内部类型**上，不动请求体 DTO，因此不影响任何用户可见的 JSON 契约。
// 零值即「用户输入」，方向上是**收紧**的：漏标记只会回到严格路径。
type dnsTarget struct {
	DNSServerInput
	// system 报告该服务器是否来自系统配置。
	system bool
}

// userDNSTarget 构造**用户指定**服务器的查询目标（走严格路径）。
func userDNSTarget(srv DNSServerInput) dnsTarget {
	return dnsTarget{DNSServerInput: srv}
}

// systemDNSTarget 构造**系统解析器**的查询目标（走受控旁路）。
//
// 全仓库只有 systemDNSServers 会调用它：来源由 /etc/resolv.conf 决定，
// 与用户输入无关。
func systemDNSTarget(srv DNSServerInput) dnsTarget {
	return dnsTarget{DNSServerInput: srv, system: true}
}

// DNSAnswer 是一条解析结果。
type DNSAnswer struct {
	// Name 是记录名。
	Name string `json:"name"`
	// Type 是记录类型。
	Type string `json:"type"`
	// TTL 是生存时间（秒）。
	TTL uint32 `json:"ttl"`
	// Value 是记录值的文本形式。
	Value string `json:"value"`
	// Details 是该记录类型的特有字段（DS / DNSKEY / RRSIG）。
	//
	// 常规记录（A / MX / TXT …）没有额外字段，此处为空并**不参与序列化**。
	Details map[string]string `json:"details,omitempty"`
}

// DNSServerError 是单台服务器的查询错误。
type DNSServerError struct {
	// Code 是错误码。
	Code string `json:"code"`
	// Message 是错误描述（不含用户输入）。
	Message string `json:"message"`
	// rcode 是应答的 DNS 返回码；没有应答时为 0。
	//
	// 该字段**不参与序列化**：它是内部判定依据，
	// 用来区分「域名确实不存在」（NXDOMAIN）与「查询失败」，
	// 不进对外契约。
	rcode int
}

// DNSServerResult 是单台服务器的查询结果。
type DNSServerResult struct {
	// Server 是服务器标识。
	Server string `json:"server"`
	// Proto 是查询协议。
	Proto string `json:"proto"`
	// LatencyMs 是查询耗时（毫秒）。
	LatencyMs int64 `json:"latencyMs"`
	// Answers 是解析结果。
	Answers []DNSAnswer `json:"answers"`
	// Error 是查询错误；成功时为 null。
	Error *DNSServerError `json:"error"`
}

// DNSLookupResult 是 DNS 查询工具的响应。
type DNSLookupResult struct {
	// Host 是查询的域名。
	Host string `json:"host"`
	// Type 是记录类型。
	Type string `json:"type"`
	// PerServer 是逐服务器的结果。
	PerServer []DNSServerResult `json:"perServer"`
}

// DNSLookupRequest 是 DNS 查询工具的请求。
type DNSLookupRequest struct {
	// Host 是域名。
	Host string `json:"host"`
	// Type 是记录类型。
	Type string `json:"type"`
	// Servers 是自定义服务器；为空时使用系统配置的解析器。
	Servers []DNSServerInput `json:"servers"`
	// TimeoutMs 是单服务器超时。
	TimeoutMs int `json:"timeoutMs"`
}

// Validate 做字段级校验。
func (r *DNSLookupRequest) Validate() error {
	if _, err := normalizeHost(r.Host); err != nil {
		return err
	}
	typ := strings.ToUpper(strings.TrimSpace(r.Type))
	if typ == "" {
		return tools.MissingField("type")
	}
	if _, ok := dnsRecordTypes[typ]; !ok {
		return tools.InvalidField("type", DNSRecordTypes(), typ)
	}
	if len(r.Servers) > maxServers {
		return toolerrTooMany("servers", len(r.Servers), maxServers)
	}
	for _, srv := range r.Servers {
		if err := validateDNSServer(srv); err != nil {
			return err
		}
	}
	return nil
}

// validateDNSServer 校验一台自定义服务器。
func validateDNSServer(srv DNSServerInput) error {
	proto := strings.ToLower(strings.TrimSpace(srv.Proto))
	if proto == "" {
		return tools.MissingField("servers.proto")
	}
	if !containsString(DNSProtos(), proto) {
		return tools.InvalidField("servers.proto", DNSProtos(), proto)
	}
	addr := strings.TrimSpace(srv.Addr)
	if addr == "" {
		return tools.MissingField("servers.addr")
	}
	if proto == DNSProtoDoH {
		u, err := url.Parse(addr)
		if err != nil || u.Host == "" {
			return tools.InvalidField("servers.addr", "完整的 https URL", addr)
		}
		if strings.ToLower(u.Scheme) != "https" {
			return tools.InvalidField("servers.addr", "https", u.Scheme)
		}
		return nil
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return tools.InvalidField("servers.addr", "host:port", addr)
	}
	return nil
}

// DNSLookup 执行 DNS 查询。
func DNSLookup(ctx context.Context, g *netguard.Guard, req *DNSLookupRequest) (tools.Result, error) {
	if err := requireNetwork(g); err != nil {
		return tools.Result{}, err
	}
	host, err := normalizeHost(req.Host)
	if err != nil {
		return tools.Result{}, err
	}
	typ := strings.ToUpper(strings.TrimSpace(req.Type))
	qtype := dnsRecordTypes[typ]

	timeout, err := resolveTimeout(req.TimeoutMs, defaultTimeoutMs)
	if err != nil {
		return tools.Result{}, err
	}

	servers := make([]dnsTarget, 0, len(req.Servers))
	for _, srv := range req.Servers {
		// 用户显式指定的服务器：走严格路径，**不得**绕过私网校验。
		servers = append(servers, userDNSTarget(srv))
	}
	if len(servers) == 0 {
		system, sysErr := systemDNSServers()
		if sysErr != nil {
			return tools.Result{}, sysErr
		}
		servers = system
	}

	out := DNSLookupResult{Host: host, Type: typ, PerServer: make([]DNSServerResult, len(servers))}

	// 逐台并发查询：8 台 × 5s 的顺序查询会超出工具 20s 的预算，
	// 并发上限取 4，兼顾总时限与对上游的礼貌程度。
	// 结果按下标回填，保持与请求顺序一致。
	sem := make(chan struct{}, maxParallelQueries)
	var wg sync.WaitGroup
	for index, srv := range servers {
		wg.Add(1)
		go func(index int, server dnsTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out.PerServer[index] = queryOneServer(ctx, g, server, host, qtype, typ, timeout)
		}(index, srv)
	}
	wg.Wait()

	return tools.Result{Data: out}, nil
}

// queryOneServer 查询单台服务器，错误记录在结果里而不是整体失败。
func queryOneServer(
	ctx context.Context, g *netguard.Guard, srv dnsTarget,
	host string, qtype uint16, typ string, timeout time.Duration,
) DNSServerResult {
	start := time.Now()
	result := DNSServerResult{
		Server:  srv.Addr,
		Proto:   srv.Proto,
		Answers: []DNSAnswer{},
	}

	resp, err := queryDNSServer(ctx, g, srv, host, qtype, timeout)
	result.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		mapped := mapNetError(err)
		result.Error = &DNSServerError{Code: string(mapped.Code), Message: mapped.Error()}
		return result
	}
	if resp == nil {
		result.Error = &DNSServerError{Code: "DNS_ERROR", Message: "empty response"}
		return result
	}
	if resp.Rcode != dns.RcodeSuccess {
		result.Error = &DNSServerError{
			Code:    "DNS_ERROR",
			Message: dns.RcodeToString[resp.Rcode],
			rcode:   resp.Rcode,
		}
		return result
	}
	answers, renderErr := renderAnswers(resp.Answer, typ)
	if renderErr != nil {
		// 记录本身解析不了（上游给了坏数据）：
		// 归到这台服务器头上，而不是让整次查询失败。
		code := toolerr.From(renderErr)
		result.Error = &DNSServerError{Code: string(code.Code), Message: code.Error()}
		return result
	}
	result.Answers = answers
	return result
}

// queryDNSServer 查询一台服务器并返回应答报文。
//
// 只负责传输层：应答的 rcode 由调用方判定 ——
// 不同工具对「域名不存在」（NXDOMAIN）的结论不同，
// DNS 查询把它记成单台服务器的错误，
// DNSSEC 检查则把它当成「查不到该记录」。
func queryDNSServer(
	ctx context.Context, g *netguard.Guard, srv dnsTarget,
	host string, qtype uint16, timeout time.Duration,
) (*dns.Msg, error) {
	msg := buildDNSQuery(host, qtype)

	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := exchangeDNS(queryCtx, g, srv, msg)
	if err == nil && resp != nil && resp.Truncated && srv.Proto == DNSProtoUDP {
		// 应答被截断：回退 TCP 重取一次完整结果。
		resp = retryOverTCP(queryCtx, g, srv, msg, resp)
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// buildDNSQuery 构造查询报文。
//
// 通告 EDNS0 缓冲（4096 字节）：不通告时上游按历史上的 512 字节上限
// 截断应答（TC=1），多条 A/AAAA 与长 TXT 会被切掉，
// 记录数偏少、跨服务器比对时出现「假差异」。
func buildDNSQuery(host string, qtype uint16) *dns.Msg {
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(host), qtype)
	msg.RecursionDesired = true
	msg.SetEdns0(dnsUDPBufferSize, false)
	return msg
}

// retryOverTCP 在 UDP 应答被截断时用 TCP 再取一次完整应答。
//
// 回退失败（或回退得到的应答不是成功应答）时保留原来的截断应答，
// 不让一次回退失败覆盖已经拿到的真实结果。
func retryOverTCP(
	ctx context.Context, g *netguard.Guard, srv dnsTarget, msg *dns.Msg, truncated *dns.Msg,
) *dns.Msg {
	full, err := exchangeStream(ctx, g, srv, dnsDefaultPort, false, msg)
	if err != nil || full == nil || full.Rcode != dns.RcodeSuccess {
		return truncated
	}
	return full
}

// exchangeDNS 按协议发起一次查询。
//
// 所有建连都经 netguard；用户指定的服务器同样要做私网校验。
func exchangeDNS(ctx context.Context, g *netguard.Guard, srv dnsTarget, msg *dns.Msg) (*dns.Msg, error) {
	switch srv.Proto {
	case DNSProtoDoH:
		return exchangeDoH(ctx, g, srv.Addr, msg)
	case DNSProtoDoT:
		return exchangeStream(ctx, g, srv, 853, true, msg)
	case DNSProtoTCP:
		return exchangeStream(ctx, g, srv, dnsDefaultPort, false, msg)
	default:
		return exchangePacket(ctx, g, srv, msg)
	}
}

// exchangePacket 走 UDP。
func exchangePacket(ctx context.Context, g *netguard.Guard, srv dnsTarget, msg *dns.Msg) (*dns.Msg, error) {
	conn, err := dialDNS(ctx, g, srv, dnsDefaultPort, "udp")
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	co := &dns.Conn{Conn: conn}
	// 接收缓冲要与通告的 EDNS0 缓冲一致：缓冲过小会把超长应答
	// 截在读缓冲里，报文直接解析失败。
	co.UDPSize = dnsUDPBufferSize
	if deadline, ok := ctx.Deadline(); ok {
		_ = co.SetDeadline(deadline)
	}
	if writeErr := co.WriteMsg(msg); writeErr != nil {
		return nil, writeErr
	}
	return co.ReadMsg()
}

// exchangeStream 走 TCP 或 TLS。
func exchangeStream(ctx context.Context, g *netguard.Guard, srv dnsTarget, defPort int, useTLS bool, msg *dns.Msg) (*dns.Msg, error) {
	conn, err := dialDNS(ctx, g, srv, defPort, "tcp")
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	if useTLS {
		host, _, _ := net.SplitHostPort(addrWithDefaultPort(srv.Addr, defPort))
		tlsConn, hsErr := tlssvc.Client(ctx, conn, tlssvc.ClientOptions{ServerName: host})
		if hsErr != nil {
			return nil, hsErr
		}
		defer func() { _ = tlsConn.Close() }()
		conn = tlsConn
	}

	co := &dns.Conn{Conn: conn}
	if deadline, ok := ctx.Deadline(); ok {
		_ = co.SetDeadline(deadline)
	}
	if writeErr := co.WriteMsg(msg); writeErr != nil {
		return nil, writeErr
	}
	return co.ReadMsg()
}

// exchangeDoH 走 DNS over HTTPS。
func exchangeDoH(ctx context.Context, g *netguard.Guard, rawURL string, msg *dns.Msg) (*dns.Msg, error) {
	packed, err := msg.Pack()
	if err != nil {
		return nil, err
	}
	client := g.HTTPClient(netguard.HTTPOptions{})
	req, err := newDoHRequest(ctx, rawURL, packed)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("doh status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, dns.MaxMsgSize))
	if err != nil {
		return nil, err
	}
	out := new(dns.Msg)
	if err := out.Unpack(body); err != nil {
		return nil, err
	}
	return out, nil
}

// dialDNS 经 netguard 建立到 DNS 服务器的连接。
//
// 两条通道按**来源**分流：
//
//   - 用户指定的服务器（工具请求体里的 servers / resolvers）走 DialContext：
//     解析 → 私网校验 → 钉 IP，私网与环回地址一律拒绝；
//   - 系统解析器（`/etc/resolv.conf`）走 DialSystemResolver：地址来自运维配置
//     而非用户输入，因此不做私网校验——容器里它们常常是 127.0.0.11 这类桩解析器。
//
// 端口白名单与出网总开关在两条通道上都生效。
func dialDNS(ctx context.Context, g *netguard.Guard, srv dnsTarget, defPort int, network string) (net.Conn, error) {
	full := addrWithDefaultPort(srv.Addr, defPort)
	if srv.system {
		return g.DialSystemResolver(ctx, network, full)
	}
	return g.DialContext(ctx, network, full)
}

// addrWithDefaultPort 在缺少端口时补默认端口。
func addrWithDefaultPort(addr string, defPort int) string {
	addr = strings.TrimSpace(addr)
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), strconv.Itoa(defPort))
}

// systemDNSServers 读取系统配置的解析器。
//
// 这些服务器来自 `/etc/resolv.conf`（运维配置，非用户输入），
// 因此**不**做私网校验 —— 容器与桌面环境里它们常常就是回环上的桩解析器。
// 该承诺由 netguard 的受控旁路（Guard.DialSystemResolver）兑现：
// 标记为 system 的目标才会走那条通道，用户输入的服务器仍走严格路径。
func systemDNSServers() ([]dnsTarget, error) {
	cfg, err := dns.ClientConfigFromFile("/etc/resolv.conf")
	if err != nil || len(cfg.Servers) == 0 {
		return nil, toolerr.New(toolerr.CodeDNSError)
	}
	out := make([]dnsTarget, 0, len(cfg.Servers))
	for _, s := range cfg.Servers {
		out = append(out, systemDNSTarget(DNSServerInput{
			Proto: DNSProtoUDP,
			Addr:  net.JoinHostPort(s, cfg.Port),
		}))
	}
	return out, nil
}

// renderAnswers 把资源记录渲染为对外结构。
//
// DNSSEC 记录（DS / DNSKEY / RRSIG）会附带该类型特有的关键字段；
// 记录结构不合法时返回错误（错误码见 dnssecRecordDetails）。
func renderAnswers(rrs []dns.RR, fallbackType string) ([]DNSAnswer, error) {
	out := make([]DNSAnswer, 0, len(rrs))
	for _, rr := range rrs {
		typ, value := renderRR(rr)
		if typ == "" {
			continue
		}
		if fallbackType != "ANY" && typ != fallbackType {
			continue
		}
		details, err := dnssecRecordDetails(rr)
		if err != nil {
			return nil, err
		}
		header := rr.Header()
		out = append(out, DNSAnswer{
			Name:    strings.TrimSuffix(header.Name, "."),
			Type:    typ,
			TTL:     header.Ttl,
			Value:   value,
			Details: details,
		})
	}
	return out, nil
}

// renderRR 渲染单条记录。
func renderRR(rr dns.RR) (string, string) {
	switch v := rr.(type) {
	case *dns.A:
		return "A", v.A.String()
	case *dns.AAAA:
		return "AAAA", v.AAAA.String()
	case *dns.CNAME:
		return "CNAME", strings.TrimSuffix(v.Target, ".")
	case *dns.PTR:
		return "PTR", strings.TrimSuffix(v.Ptr, ".")
	case *dns.NS:
		return "NS", strings.TrimSuffix(v.Ns, ".")
	case *dns.MX:
		return "MX", fmt.Sprintf("%d %s", v.Preference, strings.TrimSuffix(v.Mx, "."))
	case *dns.TXT:
		return "TXT", strings.Join(v.Txt, "")
	case *dns.SOA:
		return "SOA", fmt.Sprintf("%s %s %d %d %d %d %d",
			strings.TrimSuffix(v.Ns, "."), strings.TrimSuffix(v.Mbox, "."),
			v.Serial, v.Refresh, v.Retry, v.Expire, v.Minttl)
	case *dns.SRV:
		return "SRV", fmt.Sprintf("%d %d %d %s", v.Priority, v.Weight, v.Port, strings.TrimSuffix(v.Target, "."))
	case *dns.CAA:
		return "CAA", fmt.Sprintf("%d %s %q", v.Flag, v.Tag, v.Value)
	case *dns.DS:
		return "DS", fmt.Sprintf("%d %d %d %s", v.KeyTag, v.Algorithm, v.DigestType, strings.ToUpper(v.Digest))
	case *dns.DNSKEY:
		return "DNSKEY", fmt.Sprintf("%d %d %d", v.Flags, v.Protocol, v.Algorithm)
	case *dns.RRSIG:
		return "RRSIG", fmt.Sprintf("%s %d %d %d", dns.TypeToString[v.TypeCovered], v.Algorithm, v.KeyTag, v.OrigTtl)
	default:
		return "", ""
	}
}

// newDoHRequest 构造 DoH 的 POST 请求。
func newDoHRequest(ctx context.Context, rawURL string, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	return req, nil
}
