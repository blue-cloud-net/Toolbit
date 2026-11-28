package network

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// dkimTestPublicKey 是 2048 位 RSA 公钥的 base64 SPKI。
//
// 取自仓库既有的证书夹具，只作**结构解析**测试向量。
const dkimTestPublicKey = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAwYgULNOryjMs+Z8ihSAz4NQbuvxJefy2" +
	"qdLyMxM06YJskVAIBvCdE1x3H9dtEeLGt27IUgQBr8k+9kTWAqiiaRGU0NZlIMjnR+E643ymbsgHrR6Lu9Cgn4E/jHzi3BECTdxor2S1G2" +
	"kzOGsIfQRkv0NlUTmPq6BOIH+atIpG9MMZIwgyzDFqRyADG48qkfWAlh1vx+UPffL8LccbkA8r0P/xfvIAYbifhOhNBdRsZxAscCNnqNb0B0XNVPgHB" +
	"vWd7LH2D8ew6gRQDsVPU4y0ZQZrz90qpiCbsJENHdEKTco5PavX7LMCQGIlp5goh+bfI6qn5Dk3WkBPoax5p4AIPwIDAQAB"

// assertMailCode 断言错误码。
func assertMailCode(t *testing.T, err error, code toolerr.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("期望错误 %s，实际为 nil", code)
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望 *toolerr.Error，实际为 %T", err)
	}
	if toolErr.Code != code {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, code)
	}
}

// TestParseMailSPF 断言 SPF 记录的解析结果。
func TestParseMailSPF(t *testing.T) {
	cases := []struct {
		name        string
		record      string
		wantErr     bool
		wantAll     string
		wantInclude int
		wantLookup  int
	}{
		{name: "标准记录", record: "v=spf1 ip4:192.0.2.1 -all", wantAll: "-"},
		{name: "软失败", record: "v=spf1 include:example.com ~all", wantAll: "~", wantInclude: 1, wantLookup: 1},
		{name: "中立", record: "v=spf1 ?all", wantAll: "?"},
		{name: "缺少 all", record: "v=spf1 ip4:192.0.2.1", wantAll: ""},
		{name: "redirect", record: "v=spf1 redirect=example.com", wantAll: "", wantLookup: 1},
		{name: "a 与 mx 计入查询", record: "v=spf1 a mx -all", wantAll: "-", wantLookup: 2},
		{name: "版本号错误", record: "spf1 -all", wantErr: true},
		{name: "未知机制", record: "v=spf1 bogus -all", wantErr: true},
		{name: "include 缺参数", record: "v=spf1 include: -all", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := parseMailSPF(tc.record)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望解析失败，实际成功：%+v", parsed)
				}
				return
			}
			if err != nil {
				t.Fatalf("解析失败：%v", err)
			}
			if parsed.All != tc.wantAll {
				t.Errorf("all 限定符 = %q，期望 %q", parsed.All, tc.wantAll)
			}
			if len(parsed.Includes) != tc.wantInclude {
				t.Errorf("include 数 = %d，期望 %d", len(parsed.Includes), tc.wantInclude)
			}
			if parsed.LookupCount != tc.wantLookup {
				t.Errorf("查询次数 = %d，期望 %d", parsed.LookupCount, tc.wantLookup)
			}
		})
	}
}

// TestParseMailDMARC 断言 DMARC 记录的解析结果。
func TestParseMailDMARC(t *testing.T) {
	cases := []struct {
		name      string
		record    string
		wantErr   bool
		wantPol   string
		wantAlign string
		wantPct   int
		wantRua   int
	}{
		{name: "标准记录", record: "v=DMARC1; p=reject; rua=mailto:a@example.com", wantPol: "reject", wantAlign: "relaxed", wantPct: 100, wantRua: 1},
		{name: "严格对齐", record: "v=DMARC1; p=none; adkim=s; aspf=s", wantPol: "none", wantAlign: "strict", wantPct: 100},
		{name: "子域策略", record: "v=DMARC1; p=quarantine; sp=reject", wantPol: "quarantine", wantAlign: "relaxed", wantPct: 100},
		{name: "百分比", record: "v=DMARC1; p=reject; pct=50", wantPol: "reject", wantAlign: "relaxed", wantPct: 50},
		{name: "缺少 p", record: "v=DMARC1; rua=mailto:a@example.com", wantErr: true},
		{name: "非法 p", record: "v=DMARC1; p=block", wantErr: true},
		{name: "非法 pct", record: "v=DMARC1; p=reject; pct=150", wantErr: true},
		{name: "版本错误", record: "v=DMARC2; p=reject", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := parseMailDMARC(tc.record)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望解析失败，实际成功：%+v", parsed)
				}
				return
			}
			if err != nil {
				t.Fatalf("解析失败：%v", err)
			}
			if parsed.Policy != tc.wantPol {
				t.Errorf("策略 = %q，期望 %q", parsed.Policy, tc.wantPol)
			}
			if parsed.Alignment != tc.wantAlign {
				t.Errorf("对齐 = %q，期望 %q", parsed.Alignment, tc.wantAlign)
			}
			if parsed.Pct != tc.wantPct {
				t.Errorf("百分比 = %d，期望 %d", parsed.Pct, tc.wantPct)
			}
			if len(parsed.ReportURIs) != tc.wantRua {
				t.Errorf("报告地址数 = %d，期望 %d", len(parsed.ReportURIs), tc.wantRua)
			}
		})
	}
}

// TestParseMailDKIM 断言 DKIM 记录的解析结果。
func TestParseMailDKIM(t *testing.T) {
	parsed, err := parseMailDKIM("v=DKIM1; k=rsa; h=sha256; p=" + dkimTestPublicKey)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if parsed.KeyType != "rsa" {
		t.Errorf("密钥类型 = %q，期望 rsa", parsed.KeyType)
	}
	if len(parsed.Hashes) != 1 || parsed.Hashes[0] != "sha256" {
		t.Errorf("哈希算法 = %v，期望 [sha256]", parsed.Hashes)
	}
	if parsed.PublicKey != dkimTestPublicKey {
		t.Error("公钥应原样保留")
	}

	if _, err := parseMailDKIM("v=DKIM2; p=abc"); err == nil {
		t.Error("版本错误应解析失败")
	}
}

// TestMailDKIMKeyBits 断言公钥位数解析。
func TestMailDKIMKeyBits(t *testing.T) {
	bits, err := mailDKIMKeyBits("rsa", dkimTestPublicKey)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if bits != 2048 {
		t.Errorf("位数 = %d，期望 2048", bits)
	}
	if _, err := mailDKIMKeyBits("rsa", "not-base64!!"); err == nil {
		t.Error("非法 base64 应报错")
	}
}

// TestParseMailMXRecords 断言 MX 记录解析。
func TestParseMailMXRecords(t *testing.T) {
	records := parseMailMXRecords([]DNSAnswer{
		{Type: "MX", Value: "20 mail2.example.com"},
		{Type: "MX", Value: "10 mail1.example.com"},
		{Type: "MX", Value: "坏记录"},
	})
	if len(records) != 2 {
		t.Fatalf("记录数 = %d，期望 2", len(records))
	}
	if records[0].Priority != 10 || records[0].Host != "mail1.example.com" {
		t.Errorf("首条记录 = %+v，期望优先级 10 的 mail1", records[0])
	}
}

// TestMailDomainCheckValidate 断言请求校验。
func TestMailDomainCheckValidate(t *testing.T) {
	_, err := MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{})
	assertMailCode(t, err, toolerr.CodeMissingField)

	_, err = MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{
		Domain: "example.com",
	})
	assertMailCode(t, err, toolerr.CodeMissingField)

	_, err = MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{
		Domain:    "example.com",
		Selectors: []string{"s1", "s2", "s3", "s4"},
	})
	assertMailCode(t, err, toolerr.CodeTooManyItems)

	_, err = MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{
		Domain:    "example.com",
		Selectors: []string{"bad selector"},
	})
	assertMailCode(t, err, toolerr.CodeInvalidField)

	_, err = MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{
		Domain:    "example.com",
		Selectors: []string{"-lead"},
	})
	assertMailCode(t, err, toolerr.CodeInvalidField)
}

// TestMailDomainCheckRequiresNetwork 断言出网关闭时报错。
func TestMailDomainCheckRequiresNetwork(t *testing.T) {
	_, err := MailDomainCheck(t.Context(), offlineGuard(), &MailDomainCheckRequest{
		Domain:    "example.com",
		Selectors: []string{"sel"},
	})
	assertMailCode(t, err, toolerr.CodeNetworkDisabled)
}

// mailTestDNSHandler 是本地假 DNS 服务器的应答逻辑。
func mailTestDNSHandler() dns.HandlerFunc {
	return func(w dns.ResponseWriter, req *dns.Msg) {
		msg := new(dns.Msg)
		msg.SetReply(req)
		for _, question := range req.Question {
			name := strings.ToLower(question.Name)
			switch {
			case question.Qtype == dns.TypeMX && name == "example.test.":
				rr, _ := dns.NewRR("example.test. 300 IN MX 10 mail1.example.test.")
				msg.Answer = append(msg.Answer, rr)
			case question.Qtype == dns.TypeTXT && name == "example.test.":
				rr, _ := dns.NewRR(`example.test. 300 IN TXT "v=spf1 include:_spf.example.test ip4:192.0.2.1 -all"`)
				msg.Answer = append(msg.Answer, rr)
			case question.Qtype == dns.TypeTXT && name == "_dmarc.example.test.":
				rr, _ := dns.NewRR(`_dmarc.example.test. 300 IN TXT "v=DMARC1; p=reject; rua=mailto:dmarc@example.test"`)
				msg.Answer = append(msg.Answer, rr)
			case question.Qtype == dns.TypeTXT && name == "sel._domainkey.example.test.":
				rr, _ := dns.NewRR(`sel._domainkey.example.test. 300 IN TXT "v=DKIM1; k=rsa; p=` + dkimTestPublicKey + `"`)
				msg.Answer = append(msg.Answer, rr)
			case question.Qtype == dns.TypeTXT && name == "_spf.example.test.":
				rr, _ := dns.NewRR(`_spf.example.test. 300 IN TXT "v=spf1 ip4:198.51.100.0 -all"`)
				msg.Answer = append(msg.Answer, rr)
			}
		}
		_ = w.WriteMsg(msg)
	}
}

// startMailTestDNS 启动本地假 DNS 服务器，返回地址与守卫。
func startMailTestDNS(t *testing.T) (string, *netguard.Guard) {
	t.Helper()
	return startMailTestDNSWith(t, mailTestDNSHandler())
}

// startMailTestDNSWith 用指定应答逻辑启动本地假 DNS 服务器。
func startMailTestDNSWith(t *testing.T, handler dns.HandlerFunc) (string, *netguard.Guard) {
	t.Helper()
	conn, err := (&net.ListenConfig{}).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	server := &dns.Server{PacketConn: conn, Handler: handler}
	started := make(chan struct{})
	server.NotifyStartedFunc = func() { close(started) }
	go func() { _ = server.ActivateAndServe() }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("假 DNS 服务器启动超时")
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	addr := conn.LocalAddr().String()
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("解析监听地址失败：%v", err)
	}
	port := 0
	for _, r := range portText {
		if r < '0' || r > '9' {
			t.Fatalf("端口非法：%q", portText)
		}
		port = port*10 + int(r-'0')
	}
	guard := netguard.New(netguard.Config{
		Enabled:    true,
		Allowlist:  []string{host},
		ExtraPorts: []int{port},
	})
	return addr, guard
}

// TestMailDomainCheckAgainstLocalServer 断言完整检查流程。
func TestMailDomainCheckAgainstLocalServer(t *testing.T) {
	addr, guard := startMailTestDNS(t)

	result, err := MailDomainCheck(t.Context(), guard, &MailDomainCheckRequest{
		Domain:    "example.test",
		Selectors: []string{"sel"},
		Servers: []DNSServerInput{
			{Proto: DNSProtoUDP, Addr: addr},
		},
		TimeoutMs: 3000,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(MailDomainCheckResult)
	if len(data.PerServer) != 1 {
		t.Fatalf("服务器数 = %d，期望 1", len(data.PerServer))
	}
	report := data.PerServer[0]
	if report.Error != nil {
		t.Fatalf("查询出错：%+v", report.Error)
	}
	if report.MX == nil || report.MX.Status != mailStatusOK {
		t.Fatalf("MX 结果异常：%+v", report.MX)
	}
	if len(report.MX.Records) != 1 || report.MX.Records[0].Host != "mail1.example.test" {
		t.Errorf("MX 记录异常：%+v", report.MX.Records)
	}
	if report.SPF == nil || report.SPF.Status != mailStatusOK {
		t.Fatalf("SPF 结果异常：%+v", report.SPF)
	}
	if len(report.SPF.Includes) != 1 || report.SPF.Includes[0] != "_spf.example.test" {
		t.Errorf("include 列表异常：%v", report.SPF.Includes)
	}
	if report.SPF.All != "-" {
		t.Errorf("all 限定符 = %q，期望 -", report.SPF.All)
	}
	if report.DMARC == nil || report.DMARC.Policy != "reject" {
		t.Fatalf("DMARC 结果异常：%+v", report.DMARC)
	}
	if len(report.DKIM) != 1 {
		t.Fatalf("DKIM 结果数 = %d，期望 1", len(report.DKIM))
	}
	if report.DKIM[0].KeyBits != 2048 {
		t.Errorf("DKIM 公钥位数 = %d，期望 2048", report.DKIM[0].KeyBits)
	}
	if report.DKIM[0].KeyType != "rsa" {
		t.Errorf("DKIM 公钥类型 = %q，期望 rsa", report.DKIM[0].KeyType)
	}
	if data.Budget == nil || data.Budget.QueriesUsed == 0 {
		t.Errorf("查询用量异常：%+v", data.Budget)
	}
	if data.Consistency == nil || data.Consistency.Status != mailNotApplicable {
		t.Errorf("一致性结论异常：%+v", data.Consistency)
	}
}

// TestMailQuerierBudget 断言查询预算用完后不再发请求。
func TestMailQuerierBudget(t *testing.T) {
	addr, guard := startMailTestDNS(t)
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("解析监听地址失败：%v", err)
	}
	port := 0
	for _, r := range portText {
		port = port*10 + int(r-'0')
	}
	_ = port
	_ = host

	q := &mailQuerier{
		ctx:     context.Background(),
		guard:   guard,
		server:  userDNSTarget(DNSServerInput{Proto: DNSProtoUDP, Addr: addr}),
		timeout: 2 * time.Second,
		limit:   1,
	}
	if _, state := q.query("example.test", dns.TypeMX, "MX"); state != mailQueryOK {
		t.Errorf("首次查询状态 = %v，期望 %v", state, mailQueryOK)
	}
	if _, state := q.query("example.test", dns.TypeTXT, "TXT"); state != mailQueryBudget {
		t.Errorf("预算用完后状态 = %v，期望 %v", state, mailQueryBudget)
	}
	if !q.exhausted {
		t.Error("应标记预算耗尽")
	}
}

// TestCompareMailServers 断言多台服务器的差异比对。
func TestCompareMailServers(t *testing.T) {
	sel := []string{"sel"}
	reports := []MailServerReport{
		{
			MX:    &MailMXResult{Status: mailStatusOK, Records: []MailMXRecord{{Priority: 10, Host: "mail1"}}},
			SPF:   &MailSPFResult{Status: mailStatusOK, Record: "v=spf1 -all"},
			DMARC: &MailDMARCResult{Status: mailStatusOK, Record: "v=DMARC1; p=reject"},
			DKIM:  []MailDKIMResult{{Selector: "sel", Status: mailStatusOK, Record: "v=DKIM1; p=abc"}},
		},
		{
			MX:    &MailMXResult{Status: mailStatusOK, Records: []MailMXRecord{{Priority: 10, Host: "mail2"}}},
			SPF:   &MailSPFResult{Status: mailStatusOK, Record: "v=spf1 -all"},
			DMARC: &MailDMARCResult{Status: mailStatusOK, Record: "v=DMARC1; p=reject"},
			DKIM:  []MailDKIMResult{{Selector: "sel", Status: mailStatusOK, Record: "v=DKIM1; p=abc"}},
		},
	}
	out := compareMailServers(reports, sel)
	if out.Status != mailDifferent {
		t.Errorf("一致性 = %q，期望 %s", out.Status, mailDifferent)
	}
	if len(out.Fields) != 1 || out.Fields[0] != "mx" {
		t.Errorf("差异项 = %v，期望 [mx]", out.Fields)
	}

	single := compareMailServers(reports[:1], sel)
	if single.Status != mailNotApplicable {
		t.Errorf("一致性 = %q，期望 %s", single.Status, mailNotApplicable)
	}
}

// mailTestFailingDNSHandler 恒定返回 SERVFAIL。
func mailTestFailingDNSHandler() dns.HandlerFunc {
	return func(w dns.ResponseWriter, req *dns.Msg) {
		msg := new(dns.Msg)
		msg.SetRcode(req, dns.RcodeServerFailure)
		_ = w.WriteMsg(msg)
	}
}

// mailTestNXDOMAINHandler 恒定返回 NXDOMAIN。
func mailTestNXDOMAINHandler() dns.HandlerFunc {
	return func(w dns.ResponseWriter, req *dns.Msg) {
		msg := new(dns.Msg)
		msg.SetRcode(req, dns.RcodeNameError)
		_ = w.WriteMsg(msg)
	}
}

// mailTestSubNameNXDOMAINHandler 只对 `_dmarc.` 子名字返回 NXDOMAIN。
//
// 用于区分「域名不存在」与「某个子名字没有记录」。
func mailTestSubNameNXDOMAINHandler() dns.HandlerFunc {
	return func(w dns.ResponseWriter, req *dns.Msg) {
		msg := new(dns.Msg)
		msg.SetReply(req)
		for _, question := range req.Question {
			if strings.HasPrefix(strings.ToLower(question.Name), "_dmarc.") {
				msg.Rcode = dns.RcodeNameError
			}
		}
		_ = w.WriteMsg(msg)
	}
}

// mailHasFinding 报告结论列表里是否含指定代码。
func mailHasFinding(findings []MailFinding, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

// TestMailDomainCheckQueryFailureIsUnknown 断言查询失败不会被说成「未配置」。
//
// SERVFAIL 是**查询失败**，不是「记录不存在」：结论必须是「无法判定」。
func TestMailDomainCheckQueryFailureIsUnknown(t *testing.T) {
	addr, guard := startMailTestDNSWith(t, mailTestFailingDNSHandler())

	result, err := MailDomainCheck(t.Context(), guard, &MailDomainCheckRequest{
		Domain:    "example.test",
		Selectors: []string{"sel"},
		Servers:   []DNSServerInput{{Proto: DNSProtoUDP, Addr: addr}},
		TimeoutMs: 3000,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(MailDomainCheckResult)
	report := data.PerServer[0]

	if report.MX.Status != mailStatusUnknown {
		t.Errorf("MX 状态 = %q，期望 %q", report.MX.Status, mailStatusUnknown)
	}
	if report.SPF.Status != mailStatusUnknown {
		t.Errorf("SPF 状态 = %q，期望 %q", report.SPF.Status, mailStatusUnknown)
	}
	if report.DMARC.Status != mailStatusUnknown {
		t.Errorf("DMARC 状态 = %q，期望 %q", report.DMARC.Status, mailStatusUnknown)
	}
	if report.DKIM[0].Status != mailStatusUnknown {
		t.Errorf("DKIM 状态 = %q，期望 %q", report.DKIM[0].Status, mailStatusUnknown)
	}
	if mailHasFinding(report.MX.Findings, "mx-missing") {
		t.Error("查询失败不应报告成「没有 MX 记录」")
	}
	if !mailHasFinding(report.MX.Findings, "mx-unknown") {
		t.Error("应报告「MX 无法判定」")
	}
}

// TestMailDomainCheckDomainNotFound 断言域名不存在时的结论。
//
// 域名本身不存在是**确定的否定**：记录确实没有，
// 但要额外给出域名级提示，避免把域名写错误读成「什么都没配」。
func TestMailDomainCheckDomainNotFound(t *testing.T) {
	addr, guard := startMailTestDNSWith(t, mailTestNXDOMAINHandler())

	result, err := MailDomainCheck(t.Context(), guard, &MailDomainCheckRequest{
		Domain:    "example.test",
		Selectors: []string{"sel"},
		Servers:   []DNSServerInput{{Proto: DNSProtoUDP, Addr: addr}},
		TimeoutMs: 3000,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(MailDomainCheckResult)
	report := data.PerServer[0]

	if report.MX.Status != mailStatusMissing {
		t.Errorf("MX 状态 = %q，期望 %q", report.MX.Status, mailStatusMissing)
	}
	if !mailHasFinding(report.Findings, "domain-not-found") {
		t.Errorf("应给出域名级结论，实际：%+v", report.Findings)
	}
}

// TestMailDomainCheckSubNameNotFoundIsMissing 断言子名字不存在不等于域名不存在。
func TestMailDomainCheckSubNameNotFoundIsMissing(t *testing.T) {
	addr, guard := startMailTestDNSWith(t, mailTestSubNameNXDOMAINHandler())

	result, err := MailDomainCheck(t.Context(), guard, &MailDomainCheckRequest{
		Domain:    "example.test",
		Selectors: []string{"sel"},
		Servers:   []DNSServerInput{{Proto: DNSProtoUDP, Addr: addr}},
		TimeoutMs: 3000,
	})
	if err != nil {
		t.Fatalf("检查失败：%v", err)
	}
	data := result.Data.(MailDomainCheckResult)
	report := data.PerServer[0]

	if report.DMARC.Status != mailStatusMissing {
		t.Errorf("DMARC 状态 = %q，期望 %q", report.DMARC.Status, mailStatusMissing)
	}
	if mailHasFinding(report.Findings, "domain-not-found") {
		t.Error("子名字不存在不应推出「域名不存在」")
	}
}
