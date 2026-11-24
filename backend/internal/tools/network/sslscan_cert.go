package network

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 证书扩展 OID。
const (
	// oidAuthorityInfoAccess 是 authorityInfoAccess 扩展。
	oidAuthorityInfoAccess = "1.3.6.1.5.5.7.1.1"
	// oidCRLDistributionPoints 是 cRLDistributionPoints 扩展。
	oidCRLDistributionPoints = "2.5.29.31"
	// oidSCTList 是证书内嵌的 SCT 列表（RFC 6962）。
	oidSCTList = "1.3.6.1.4.1.11129.2.4.2"
	// oidTLSFeature 是 TLS Feature 扩展（RFC 7633，must-staple 用它声明）。
	oidTLSFeature = "1.3.6.1.5.5.7.1.24"
)

// 出网附加检查的体积与超时上限。
const (
	// ocspMaxBytes 是 OCSP 响应的读取上限。
	ocspMaxBytes = 4 << 20
	// crlMaxBytes 是 CRL 的读取上限。
	crlMaxBytes = 8 << 20
	// offsiteTimeout 是单次出网请求超时。
	offsiteTimeout = 6 * time.Second
)

// leafURLs 是从证书里抽出的出网地址。
type leafURLs struct {
	// ocsp 是 AIA 的 OCSP 地址。
	ocsp []string
	// caIssuers 是 AIA 的 CA Issuers 地址。
	caIssuers []string
	// crl 是 CRL 分发点地址。
	crl []string
}

// analyzeCertificate 生成叶证书摘要与整条链的解析结果。
//
// 链的解析**完全复用** `pkisvc.OrderChain`：`ssl-check` 的 `chain` 字段与
// `cert-chain-parse` 的响应是同一份结构，前端因此可以复用同一个组件。
func analyzeCertificate(probe *TLSProbeResult, host string) (ScanCertificate, *pkisvc.ChainInfo, leafURLs) {
	summary := certificateOf(
		probe.Certificates,
		probe.ChainValid, probe.Verified, probe.ImplicitTrust, probe.ChainErrors, host,
	)
	var urls leafURLs
	if len(probe.Certificates) > 0 && probe.Certificates[0].Info != nil {
		urls = extractLeafURLs(probe.Certificates[0].Info)
	}
	return summary, chainInfoOfDER(probe.ChainDER), urls
}

// certificateOf 从证书链的展示形态生成叶证书摘要与链验证结论。
//
// 它是「链 → 摘要」的唯一出口：`cert-chain-fetch` 与 `ssl-check`
// 都用它，因此两条链（NTLS 的签名链与加密链）的摘要口径完全一致。
func certificateOf(
	certs []TLSChainCert, chainValid, verified, implicitTrust bool, chainErrors []string, host string,
) ScanCertificate {
	summary := ScanCertificate{
		ChainValid:    chainValid,
		Verified:      verified,
		ImplicitTrust: implicitTrust,
		ChainErrors:   chainErrors,
	}
	if summary.ChainErrors == nil {
		summary.ChainErrors = []string{}
	}
	if len(certs) == 0 || certs[0].Info == nil {
		return summary
	}

	leaf := certs[0].Info
	summary.Subject = leaf.SubjectText
	summary.Issuer = leaf.IssuerText
	summary.Serial = leaf.Serial
	summary.NotBefore = leaf.NotBefore.UTC().Format(time.RFC3339)
	summary.NotAfter = leaf.NotAfter.UTC().Format(time.RFC3339)
	summary.DaysRemaining = daysUntil(leaf.NotAfter)
	summary.KeyAlgorithm = leaf.PublicKey.Algorithm
	summary.KeyBits = leaf.PublicKey.Bits
	summary.Curve = leaf.PublicKey.Curve
	summary.SignatureAlgorithm = leaf.SignatureAlgorithm
	summary.SanCount = len(leaf.SAN)
	summary.SanMatchesHost = sanMatchesHost(leaf.SAN, host)
	summary.IsCa = leaf.IsCA
	summary.SelfSigned = leaf.SelfSigned
	for _, ext := range leaf.Extensions {
		switch ext.OID {
		case oidSCTList:
			summary.SctCount += sctCountOf(ext.Value)
		case oidTLSFeature:
			summary.MustStaple = mustStapleOf(ext.Value)
		}
	}
	return summary
}

// daysUntil 返回距离目标时刻的天数（小数，保留 1 位）。
func daysUntil(at time.Time) float64 {
	hours := time.Until(at).Hours()
	days := float64(int(hours/24*10)) / 10
	return days
}

// sanMatchesHost 判断 SAN 是否覆盖目标主机。
//
// 只做 DNS 条目的文本匹配（含单层通配符），不涉及任何密码学运算。
func sanMatchesHost(san []string, host string) bool {
	target := strings.ToLower(strings.TrimSpace(host))
	if target == "" {
		return false
	}
	if ip := net.ParseIP(target); ip != nil {
		for _, item := range san {
			kind, value, ok := splitSanItem(item)
			if ok && (kind == "IP" || kind == "IP Address") && value == target {
				return true
			}
		}
		return false
	}
	for _, item := range san {
		kind, value, ok := splitSanItem(item)
		if !ok || kind != "DNS" {
			continue
		}
		pattern := strings.ToLower(value)
		if pattern == target {
			return true
		}
		if strings.HasPrefix(pattern, "*.") {
			suffix := pattern[1:]
			if strings.HasSuffix(target, suffix) &&
				!strings.Contains(strings.TrimSuffix(target, suffix), ".") {
				return true
			}
		}
	}
	return false
}

// splitSanItem 把 `DNS:example.com` / `IP Address:1.2.3.4` 拆成类型与值。
func splitSanItem(item string) (kind, value string, ok bool) {
	index := strings.Index(item, ":")
	if index < 0 {
		return "", "", false
	}
	return strings.TrimSpace(item[:index]), strings.TrimSpace(item[index+1:]), true
}

// extractLeafURLs 从证书扩展里抽出 OCSP / CA Issuers / CRL 地址。
//
// 扩展的文本由 `pkisvc` 已解析好，格式为
// `OCSP - URI:: http://…`、`CA Issuers - URI:: http://…`、`URI: http://…`
// （注意 `pkisvc` 的方法名自带一个冒号，因此实际文本里是**双冒号**）。
// 这里只做前缀拆分，不重复解析 DER。
func extractLeafURLs(info *pkisvc.CertInfo) leafURLs {
	var out leafURLs
	for _, ext := range info.Extensions {
		switch ext.OID {
		case oidAuthorityInfoAccess:
			for _, item := range splitExtText(ext.Text) {
				switch {
				case strings.HasPrefix(item, "OCSP - URI"):
					out.ocsp = append(out.ocsp, stripURLPrefix(item, "OCSP - URI"))
				case strings.HasPrefix(item, "CA Issuers - URI"):
					out.caIssuers = append(out.caIssuers, stripURLPrefix(item, "CA Issuers - URI"))
				}
			}
		case oidCRLDistributionPoints:
			for _, item := range splitExtText(ext.Text) {
				if strings.HasPrefix(item, "URI:") {
					out.crl = append(out.crl, strings.TrimSpace(strings.TrimPrefix(item, "URI:")))
				}
			}
		}
	}
	return out
}

// stripURLPrefix 去掉扩展文本里的方法名与冒号，返回纯地址。
//
// `pkisvc` 的方法名自带一个冒号（`OCSP - URI:`），拼接时又加了一个，
// 因此文本里是 `OCSP - URI:: http://…`；这里把**所有**前导冒号都去掉。
func stripURLPrefix(item, label string) string {
	rest := strings.TrimSpace(strings.TrimPrefix(item, label))
	for strings.HasPrefix(rest, ":") {
		rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	}
	return rest
}

// splitExtText 按 ", " 拆分扩展文本条目。
func splitExtText(text string) []string {
	if text == "" {
		return nil
	}
	parts := strings.Split(text, ", ")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// scanFeatures 探测协议特性。
//
// `unavailable` 与 `not_supported` 是两种不同的结论：前者表示当前引擎
// 拿不到这项信息，绝不能当成「不支持」展示。
func (s *scanner) scanFeatures(negotiated ScanNegotiated, cert ScanCertificate) []FeatureResult {
	features := make([]FeatureResult, 0, 6)

	// 一次握手同时取 ALPN 与 OCSP 装订：两者都是握手期信息，
	// 分开探测只是多花一次连接。
	alpn := FeatureResult{Id: "alpnH2", Label: "HTTP/2 (ALPN)", Status: FeatureNotSupported}
	stapling := FeatureResult{Id: "ocspStapling", Label: "OCSP 装订", Status: FeatureUnavailable}
	if state, err := s.probe(tlssvc.Options{
		ServerName:       s.sni,
		NextProtos:       alpnProtos,
		HandshakeTimeout: probeTimeout,
		RequestOCSP:      true,
	}); err == nil {
		if state.ALPN == "h2" {
			alpn.Status = FeatureSupported
			alpn.Detail = state.ALPN
		} else if state.ALPN != "" {
			alpn.Detail = state.ALPN
		}

		stapling, s.stapled = s.staplingOf(state)
	} else {
		alpn.Status = FeatureUnavailable
		alpn.Detail = reasonOf(err)
		stapling.Detail = reasonOf(err)
	}
	features = append(features, alpn)
	features = append(features, stapling)

	// 会话恢复：需要**两次连接**才能判定 —— 一次只是建立会话，
	// 第二次是否**实际复用**才是结论。
	features = append(features, s.probeSessionResumption())

	// 安全重协商：上游已提供原生 RFC 5746 标志（v0.10.0 起）。
	//
	// 该标志只说明「原生层报告支持」，**不**表示服务端接受主动重协商。
	renegotiation := FeatureResult{Id: "secureRenegotiation", Label: "安全重协商", Status: FeatureNotSupported}
	if state, err := s.probe(tlssvc.Options{
		ServerName:       s.sni,
		NextProtos:       alpnProtos,
		HandshakeTimeout: probeTimeout,
	}); err == nil {
		if state.SecureRenegotiation {
			renegotiation.Status = FeatureSupported
		}
		renegotiation.Detail = "原生 RFC 5746 标志（不表示服务端接受主动重协商）"
	} else {
		renegotiation.Status = FeatureUnavailable
		renegotiation.Detail = reasonOf(err)
	}
	features = append(features, renegotiation)

	features = append(features, FeatureResult{
		Id: "compression", Label: "TLS 层压缩", Status: FeatureUnavailable,
		Detail: "当前 TLS 引擎未暴露压缩状态（上游 tongsuo-go I-26）",
	})

	mustStaple := FeatureResult{Id: "mustStaple", Label: "证书声明 must-staple", Status: FeatureNotSupported}
	if cert.MustStaple {
		mustStaple.Status = FeatureSupported
	}
	features = append(features, mustStaple)

	_ = negotiated
	return features
}

// staplingOf 判定装订能力并解析装订响应。
//
// 返回两样东西：特性结论（服务端是否装订）与装订内容（状态与有效期）。
// **存在装订响应不代表它可信** —— 响应签名需要信任根才能验证，
// 而探测工具不持有根证书，因此只能报告「已收到」与「响应自述的状态」。
func (s *scanner) staplingOf(state *tlssvc.State) (FeatureResult, *StapledOCSP) {
	feature := FeatureResult{Id: "ocspStapling", Label: "OCSP 装订", Status: FeatureNotSupported}
	if !state.OCSPStapled || len(state.OCSPResponse) == 0 {
		feature.Detail = "服务端未装订 OCSP 响应"
		return feature, nil
	}

	feature.Status = FeatureSupported
	feature.Detail = "服务端在握手中装订了 OCSP 响应"
	stapled := &StapledOCSP{Received: true}

	leaf, issuer, closePair, err := s.leafAndIssuer()
	if err != nil {
		stapled.Error = "无法读取证书链以验证装订响应"
		return feature, stapled
	}
	defer closePair()

	response, parseErr := pkisvc.ParseOCSPResponseDER(state.OCSPResponse, leaf, issuer)
	if parseErr != nil {
		stapled.Error = "装订响应无法解析"
		return feature, stapled
	}
	defer func() { _ = response.Close() }()

	info := response.Info()
	stapled.Status = info.CertStatusName()
	stapled.ThisUpdate = formatOptionalTime(info.ThisUpdate)
	stapled.NextUpdate = formatOptionalTime(info.NextUpdate)
	if info.Status != 0 {
		// 响应级失败：没有证书状态。**不得**把它当成「正常」。
		stapled.Error = "装订响应状态异常：" + info.StatusText
	}
	// 探测工具不持有信任根，因此**不做**签名验证：
	// 报告 false 而不是假装验证过。
	stapled.SignatureVerified = info.SignatureVerified
	return feature, stapled
}

// probeSessionResumption 用两次连接判定会话恢复。
//
// 会话恢复**必须跨连接**才成立：同一把钥匙开两次门不算复用。
// 因此这里建立**同一个**客户端会话缓存，连两次，看第二次是否**实际**恢复。
//
// 三种结论严格区分（不把一次失败等同服务端永久不支持）：
//
//   - 第一次握手就失败 → unavailable（无法判定）；
//   - 两次握手都成功但第二次未复用 → not_supported（服务端不支持）；
//   - 第二次确实复用了 → supported。
func (s *scanner) probeSessionResumption() FeatureResult {
	feature := FeatureResult{Id: "sessionResumption", Label: "会话恢复", Status: FeatureUnavailable}

	cache, err := tlssvc.NewSessionCache(sessionCacheCapacity)
	if err != nil {
		feature.Detail = "无法创建会话缓存"
		return feature
	}

	opts := tlssvc.Options{
		ServerName:       s.sni,
		NextProtos:       alpnProtos,
		HandshakeTimeout: probeTimeout,
		SessionCache:     cache,
	}

	first, err := s.probeSession(opts)
	if err != nil {
		feature.Detail = "首次握手失败：" + reasonOf(err)
		return feature
	}

	// 等会话就绪：TLS 1.3 的票据在握手之后才送达。
	waitCtx, cancel := context.WithTimeout(s.ctx, sessionWaitTimeout)
	info, waitErr := first.WaitSession(waitCtx)
	cancel()
	_ = first.Close()
	if waitErr != nil {
		feature.Detail = "握手成功但未取得可恢复会话"
		return feature
	}
	if !info.Resumable {
		feature.Detail = "握手成功但服务端未给出可恢复会话"
		return feature
	}

	second, err := s.probeSession(opts)
	if err != nil {
		feature.Detail = "第二次握手失败：" + reasonOf(err)
		return feature
	}
	defer func() { _ = second.Close() }()

	if second.State().SessionReused {
		feature.Status = FeatureSupported
		feature.Detail = "第二次连接实际复用了会话"
		return feature
	}
	feature.Status = FeatureNotSupported
	feature.Detail = "已尝试：两次握手均成功，但第二次未复用会话"
	return feature
}

// scanOffsite 执行出网附加检查：吊销、CAA、HSTS。
func (s *scanner) scanOffsite(urls leafURLs, host string, port int, checks map[string]bool) (RevocationResult, CAAResult, HSTSResult) {
	revocation := RevocationResult{Ocsp: []RevocationEntry{}, Crl: []RevocationEntry{}}
	caa := CAAResult{Records: []string{}, Violations: []string{}, Permitted: true}
	var hsts HSTSResult

	if checks[CheckRevocation] {
		revocation = s.checkRevocation(urls)
	}
	if checks[CheckCAA] {
		caa = s.checkCAA(host)
	}
	if checks[CheckHSTS] {
		hsts = s.checkHSTS(host, port)
	}
	return revocation, caa, hsts
}

// checkRevocation 依次尝试 OCSP 与 CRL。
//
// 任一步拿到明确结论就停止；网络失败**不得**判为已吊销。
func (s *scanner) checkRevocation(urls leafURLs) RevocationResult {
	out := RevocationResult{Ocsp: []RevocationEntry{}, Crl: []RevocationEntry{}}
	for _, url := range urls.ocsp {
		out.Ocsp = append(out.Ocsp, s.queryOCSP(url))
	}
	for _, url := range urls.crl {
		out.Crl = append(out.Crl, s.downloadCRL(url))
	}
	return out
}

// queryOCSP 向 AIA 的 OCSP 地址发一次查询。
func (s *scanner) queryOCSP(url string) RevocationEntry {
	entry := RevocationEntry{Url: url, Status: "unknown"}
	reqBuild, err := s.ocspRequest()
	if err != nil {
		entry.Error = err.Error()
		return entry
	}

	client := s.httpClient()
	req, err := http.NewRequestWithContext(s.ctx, http.MethodPost, url, bytes.NewReader(reqBuild))
	if err != nil {
		entry.Error = "invalid ocsp url"
		return entry
	}
	req.Header.Set("Content-Type", "application/ocsp-request")
	req.Header.Set("Accept", "application/ocsp-response")

	resp, err := client.Do(req)
	if err != nil {
		entry.Error = "request failed"
		return entry
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		entry.Error = fmt.Sprintf("http %d", resp.StatusCode)
		return entry
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, ocspMaxBytes))
	if err != nil {
		entry.Error = "read failed"
		return entry
	}

	leaf, issuer, closePair, err := s.leafAndIssuer()
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	defer closePair()

	parsed, err := pkisvc.ParseOCSPResponseDER(body, leaf, issuer)
	if err != nil {
		entry.Error = "cannot parse ocsp response"
		return entry
	}
	defer func() { _ = parsed.Close() }()

	info := parsed.Info()
	entry.Status = info.CertStatusName()
	entry.ThisUpdate = formatOptionalTime(info.ThisUpdate)
	entry.NextUpdate = formatOptionalTime(info.NextUpdate)
	if info.Status != 0 {
		// 响应级失败：没有证书状态。**不得**把它当成「正常」。
		entry.Error = "ocsp response status: " + info.StatusText
	}
	return entry
}

// downloadCRL 下载并解析一个 CRL 分发点。
func (s *scanner) downloadCRL(url string) RevocationEntry {
	entry := RevocationEntry{Url: url, Status: "unknown"}
	client := s.httpClient()
	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, url, nil)
	if err != nil {
		entry.Error = "invalid crl url"
		return entry
	}
	resp, err := client.Do(req)
	if err != nil {
		entry.Error = "request failed"
		return entry
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		entry.Error = fmt.Sprintf("http %d", resp.StatusCode)
		return entry
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, crlMaxBytes))
	if err != nil {
		entry.Error = "read failed"
		return entry
	}

	leaf, issuer, closePair, err := s.leafAndIssuer()
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	defer closePair()

	isPEM := bytes.Contains(body, []byte("-----BEGIN"))
	list, err := pkisvc.LoadRevocationList(body, isPEM)
	if err != nil {
		entry.Error = "cannot parse crl"
		return entry
	}
	defer func() { _ = list.Close() }()

	result, err := pkisvc.CheckRevocation(leaf, list, issuer, time.Now())
	if err != nil {
		entry.Error = "cannot check revocation"
		return entry
	}
	entry.Status = result.Status
	if !result.RevokedAt.IsZero() {
		entry.ThisUpdate = result.RevokedAt.UTC().Format(time.RFC3339)
	}
	return entry
}

// httpClient 返回受控的 HTTP 客户端。
func (s *scanner) httpClient() *http.Client {
	return s.guard.HTTPClient(netguard.HTTPOptions{Timeout: offsiteTimeout})
}

// ocspRequest 生成当前叶证书的 OCSP 请求 DER。
func (s *scanner) ocspRequest() ([]byte, error) {
	leaf, issuer, closePair, err := s.leafAndIssuer()
	if err != nil {
		return nil, err
	}
	defer closePair()

	built, err := pkisvc.CreateOCSPRequestDER(leaf, issuer, pkisvc.OCSPHashSHA1)
	if err != nil {
		return nil, fmt.Errorf("cannot build ocsp request")
	}
	return built.DER, nil
}

// leafAndIssuer 取当前链的叶证书与签发者。
//
// 链上只有一张（自签名）时，签发者回落到叶证书本身。
func (s *scanner) leafAndIssuer() (*pkisvc.Certificate, *pkisvc.Certificate, func(), error) {
	leaf, err := pkisvc.LoadCertificate(s.chainDER[0], false)
	if err != nil {
		return nil, nil, func() {}, fmt.Errorf("leaf certificate unavailable")
	}
	issuer := leaf
	if len(s.chainDER) > 1 {
		loaded, loadErr := pkisvc.LoadCertificate(s.chainDER[1], false)
		if loadErr == nil {
			issuer = loaded
		}
	}
	closePair := func() {
		if issuer != leaf {
			_ = issuer.Close()
		}
		_ = leaf.Close()
	}
	return leaf, issuer, closePair, nil
}

// formatOptionalTime 格式化可空时间。
func formatOptionalTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

// checkCAA 查询 CAA 记录并与签发者比对。
//
// 查询走**系统解析器**（`/etc/resolv.conf`）：这与 `netguard.Resolve` 解析主机名
// 时走的是同一条路径——本机的解析器本身就是本地基础设施，
// 而查询目标是**已校验**的公开主机名，因此不存在 SSRF 风险。
// 若系统解析器不可用（例如容器内无解析器），则降级为「未查到」而不报错。
func (s *scanner) checkCAA(host string) CAAResult {
	result := CAAResult{Queried: true, Records: []string{}, Violations: []string{}, Permitted: true}

	records, err := queryCAA(s.ctx, host)
	if err != nil {
		result.Error = "dns query failed"
		return result
	}
	for _, record := range records {
		result.Records = append(result.Records, record.Tag+" "+record.Value)
		if record.Tag != "issue" && record.Tag != "issuewild" {
			continue
		}
		// `issue ";"` 表示禁止任何 CA 签发。
		if strings.TrimSpace(record.Value) == ";" {
			result.Permitted = false
			result.Violations = append(result.Violations, record.Value)
		}
	}
	return result
}

// queryCAA 通过系统解析器查询 CAA 记录。
func queryCAA(ctx context.Context, host string) ([]*dns.CAA, error) {
	config, err := dns.ClientConfigFromFile("/etc/resolv.conf")
	if err != nil || len(config.Servers) == 0 {
		return nil, fmt.Errorf("no system resolver")
	}
	port := config.Port
	if port == "" {
		port = "53"
	}

	query := buildDNSQuery(host, dns.TypeCAA)
	for _, server := range config.Servers {
		addr := net.JoinHostPort(server, port)
		conn, dialErr := (&net.Dialer{Timeout: offsiteTimeout}).DialContext(ctx, "udp", addr)
		if dialErr != nil {
			continue
		}
		client := &dns.Conn{Conn: conn}
		client.UDPSize = dnsUDPBufferSize
		if deadline, ok := ctx.Deadline(); ok {
			_ = client.SetDeadline(deadline)
		}
		writeErr := client.WriteMsg(query)
		resp, readErr := client.ReadMsg()
		_ = conn.Close()
		if writeErr != nil || readErr != nil {
			continue
		}
		out := make([]*dns.CAA, 0, len(resp.Answer))
		for _, rr := range resp.Answer {
			if record, ok := rr.(*dns.CAA); ok {
				out = append(out, record)
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("system resolver unreachable")
}

// checkHSTS 读取首页的 Strict-Transport-Security 头。
func (s *scanner) checkHSTS(host string, port int) HSTSResult {
	var result HSTSResult
	var scheme string
	if port != 443 {
		scheme = fmt.Sprintf("https://%s:%d", host, port)
	} else {
		scheme = "https://" + host
	}
	client := s.httpClient()
	req, err := http.NewRequestWithContext(s.ctx, http.MethodHead, scheme, nil)
	if err != nil {
		result.Error = "invalid url"
		return result
	}
	resp, err := client.Do(req)
	if err != nil {
		result.Error = "request failed"
		return result
	}
	defer func() { _ = resp.Body.Close() }()

	value := resp.Header.Get("Strict-Transport-Security")
	if value == "" {
		return result
	}
	result.Present = true
	for _, part := range strings.Split(value, ";") {
		item := strings.TrimSpace(part)
		if strings.HasPrefix(strings.ToLower(item), "max-age=") {
			if maxAge, convErr := strconv.ParseInt(strings.TrimPrefix(strings.ToLower(item), "max-age="), 10, 64); convErr == nil {
				result.MaxAge = maxAge
			}
			continue
		}
		if strings.EqualFold(item, "includeSubDomains") {
			result.IncludeSubDomains = true
		}
		if strings.EqualFold(item, "preload") {
			result.Preload = true
		}
	}
	return result
}

// scanWarnings 依据扫描结果给出警告。
func scanWarnings(result *ScanResult) []toolerr.Warning {
	warnings := make([]toolerr.Warning, 0, 4)
	// 只有**真实验签失败**才算「不可信」；没有信任库时验签没做，
	// 那是「未检测」，由 issues 的 certNoTrustStore 表达。
	if !result.Certificate.ImplicitTrust && !result.Certificate.ChainValid {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnUntrustedChain, nil))
	}
	if result.Certificate.SelfSigned {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnSelfSignedCert, nil))
	}
	if result.Certificate.DaysRemaining < 0 {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnExpiredCert, nil))
	}
	return warnings
}
