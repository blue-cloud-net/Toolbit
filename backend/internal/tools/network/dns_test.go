package network

import (
	"context"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
)

// startSystemStubDNS 启动本地假 DNS 服务器，返回它的地址与守卫。
//
// 与 maildomain 测试的差别在于：这里**刻意不配 Allowlist**，
// 以便验证系统来源的解析器确实走的是 netguard 的受控旁路，
// 而不是靠放行名单绕过的。
func startSystemStubDNS(t *testing.T) (string, *netguard.Guard) {
	t.Helper()
	conn, err := (&net.ListenConfig{}).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, req *dns.Msg) {
		msg := new(dns.Msg)
		msg.SetReply(req)
		for _, question := range req.Question {
			if question.Qtype == dns.TypeA && question.Name == "example.test." {
				rr, _ := dns.NewRR("example.test. 300 IN A 192.0.2.1")
				msg.Answer = append(msg.Answer, rr)
			}
		}
		_ = w.WriteMsg(msg)
	})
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
	_, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("解析监听地址失败：%v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("解析监听端口失败：%v", err)
	}
	guard := netguard.New(netguard.Config{
		Enabled:    true,
		ExtraPorts: []int{port},
	})
	return addr, guard
}

// TestSystemDNSTargetQueriesLocalStub 断言**系统来源**的解析器能真正完成一次查询。
//
// 这是本次修复的核心行为：容器里系统解析器常常就在回环上
// （Docker 内嵌 DNS 为 127.0.0.11），走通用路径会被判成 SSRF。
func TestSystemDNSTargetQueriesLocalStub(t *testing.T) {
	addr, guard := startSystemStubDNS(t)

	target := systemDNSTarget(DNSServerInput{Proto: DNSProtoUDP, Addr: addr})
	resp, err := queryDNSServer(t.Context(), guard, target, "example.test", dns.TypeA, 3*time.Second)
	if err != nil {
		t.Fatalf("系统解析器通道查询失败：%v", err)
	}
	if resp == nil || len(resp.Answer) == 0 {
		t.Fatalf("应答为空")
	}
}

// TestUserDNSTargetStillBlocked 断言**用户来源**的解析器仍被私网校验拦截。
//
// 同一个地址、两种来源标记、两种结论：
// 这是「用户输入路径没有被放松」的直接证据。
func TestUserDNSTargetStillBlocked(t *testing.T) {
	addr, guard := startSystemStubDNS(t)

	for _, raw := range []string{addr, "127.0.0.11:53", "10.0.0.1:53", "192.168.1.1:53"} {
		target := userDNSTarget(DNSServerInput{Proto: DNSProtoUDP, Addr: raw})
		_, err := dialDNS(t.Context(), guard, target, 53, "udp")
		var ngErr *netguard.Error
		if !errors.As(err, &ngErr) || ngErr.Reason != netguard.ReasonAddress {
			t.Errorf("%s：用户指定的解析器应当被私网校验拦截，实际 %v", raw, err)
		}
	}
}

// TestDialDNSSystemTargetKeepsPortPolicy 断言系统来源也受端口白名单约束。
func TestDialDNSSystemTargetKeepsPortPolicy(t *testing.T) {
	guard := netguard.New(netguard.Config{Enabled: true})

	_, err := dialDNS(t.Context(), guard,
		systemDNSTarget(DNSServerInput{Proto: DNSProtoUDP, Addr: "127.0.0.11:3306"}), 53, "udp")
	var ngErr *netguard.Error
	if !errors.As(err, &ngErr) || ngErr.Reason != netguard.ReasonPort {
		t.Fatalf("端口不在白名单时应当被拒绝，实际 %v", err)
	}
}

// TestDialDNSSystemTargetHonorsDisabledGuard 断言系统来源也受出网总开关约束。
func TestDialDNSSystemTargetHonorsDisabledGuard(t *testing.T) {
	guard := netguard.New(netguard.Config{Enabled: false})

	_, err := dialDNS(t.Context(), guard,
		systemDNSTarget(DNSServerInput{Proto: DNSProtoUDP, Addr: "127.0.0.11:53"}), 53, "udp")
	if !errors.Is(err, netguard.ErrDisabled) {
		t.Fatalf("出网关闭时应当返回 ErrDisabled，实际 %v", err)
	}
}
