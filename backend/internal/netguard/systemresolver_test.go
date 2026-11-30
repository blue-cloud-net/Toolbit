package netguard

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"testing"
)

// stubServer 起一个本地桩监听，返回它的地址与端口。
//
// 只监听回环，不依赖外网。
func stubServer(t *testing.T, network string) (string, int) {
	t.Helper()
	var (
		addr net.Addr
		err  error
	)
	if network == "udp" {
		var pc net.PacketConn
		pc, err = (&net.ListenConfig{}).ListenPacket(context.Background(), "udp", "127.0.0.1:0")
		if err == nil {
			t.Cleanup(func() { _ = pc.Close() })
			addr = pc.LocalAddr()
		}
	} else {
		var ln net.Listener
		ln, err = (&net.ListenConfig{}).Listen(context.Background(), network, "127.0.0.1:0")
		if err == nil {
			t.Cleanup(func() { _ = ln.Close() })
			addr = ln.Addr()
		}
	}
	if err != nil {
		t.Fatalf("起本地桩监听失败：%v", err)
	}
	host, portText, err := net.SplitHostPort(addr.String())
	if err != nil {
		t.Fatalf("解析桩监听地址失败：%v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("解析桩监听端口失败：%v", err)
	}
	return host, port
}

// mustAddr 解析测试用的 IP 字面量。
func mustAddr(t *testing.T, raw string) netip.Addr {
	t.Helper()
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		t.Fatalf("解析测试地址 %s 失败：%v", raw, err)
	}
	return addr
}

// TestDialSystemResolverAllowsLoopbackStub 断言系统解析器通道放行环回地址。
//
// 这是本次修复的核心行为：容器与桌面环境里系统解析器常常就是回环上的桩解析器，
// 走通用路径会被判成 SSRF。
func TestDialSystemResolverAllowsLoopbackStub(t *testing.T) {
	t.Parallel()

	for _, network := range []string{"udp", "tcp"} {
		host, port := stubServer(t, network)
		g := New(Config{Enabled: true, ExtraPorts: []int{port}})
		conn, err := g.DialSystemResolver(
			context.Background(), network, net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			t.Fatalf("%s：系统解析器通道应当放行环回地址，实际 %v", network, err)
		}
		_ = conn.Close()
	}
}

// TestDialSystemResolverAllowsDockerEmbeddedDNS 断言 Docker 内嵌 DNS（127.0.0.11）
// 这类地址不会被策略层拦截。
func TestDialSystemResolverAllowsDockerEmbeddedDNS(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	conn, err := g.DialSystemResolver(context.Background(), "udp", "127.0.0.11:53")
	if err != nil {
		// 只允许「非策略拒绝」的失败（例如环境里没有该地址）；
		// 任何策略拒绝都说明这条通道漏掉了私网校验。
		var ngErr *Error
		if errors.As(err, &ngErr) {
			t.Fatalf("系统解析器通道不应做私网校验，实际 %v", err)
		}
		return
	}
	_ = conn.Close()
}

// TestDialSystemResolverRejectsPortOutsideWhitelist 断言端口白名单仍然生效。
func TestDialSystemResolverRejectsPortOutsideWhitelist(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	_, err := g.DialSystemResolver(context.Background(), "udp", "127.0.0.1:3306")
	var ngErr *Error
	if !errors.As(err, &ngErr) || ngErr.Reason != ReasonPort {
		t.Fatalf("期望 port-not-allowed，实际 %v", err)
	}
}

// TestDialSystemResolverRejectsDisabledGuard 断言出网总开关仍然生效。
func TestDialSystemResolverRejectsDisabledGuard(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: false})
	_, err := g.DialSystemResolver(context.Background(), "udp", "127.0.0.11:53")
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("期望 ErrDisabled，实际 %v", err)
	}
}

// TestDialSystemResolverRejectsHostName 断言这条通道**只接受 IP 字面量**。
//
// 一旦允许解析，旁路就退化成了「任意主机名都能连」的通道。
func TestDialSystemResolverRejectsHostName(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	for _, addr := range []string{"example.com:53", "dns.internal:53", "localhost:53"} {
		_, err := g.DialSystemResolver(context.Background(), "udp", addr)
		var ngErr *Error
		if !errors.As(err, &ngErr) || ngErr.Reason != ReasonHost {
			t.Errorf("%s：主机名应当被拒绝，实际 %v", addr, err)
		}
	}
}

// TestDialSystemResolverRejectsAddressWithoutPort 断言缺端口的地址被拒绝。
func TestDialSystemResolverRejectsAddressWithoutPort(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	_, err := g.DialSystemResolver(context.Background(), "udp", "127.0.0.11")
	var ngErr *Error
	if !errors.As(err, &ngErr) || ngErr.Reason != ReasonHost {
		t.Fatalf("期望 invalid-host，实际 %v", err)
	}
}

// TestUserSuppliedResolverStillBlocked 断言**用户输入**路径仍然被严格拦截。
//
// 系统解析器通道不得削弱面向用户输入的那条路径：私网与环回地址一律拒绝。
func TestUserSuppliedResolverStillBlocked(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	blocked := []string{
		"127.0.0.1:53", "127.0.0.11:53", "10.0.0.1:53",
		"172.16.0.1:53", "192.168.1.1:53", "169.254.169.254:53",
	}
	for _, addr := range blocked {
		_, err := g.DialContext(context.Background(), "udp", addr)
		var ngErr *Error
		if !errors.As(err, &ngErr) || ngErr.Reason != ReasonAddress {
			t.Errorf("%s：用户输入路径应当被私网校验拦截，实际 %v", addr, err)
		}
	}
}

// TestDialIPStillRejectsPrivateAddresses 断言已校验地址的拨号入口没有放宽。
func TestDialIPStillRejectsPrivateAddresses(t *testing.T) {
	t.Parallel()

	g := New(Config{Enabled: true})
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1"} {
		if _, err := g.DialIP(context.Background(), "tcp", mustAddr(t, raw), 53); err == nil {
			t.Errorf("%s：私有地址应当被拒绝", raw)
		}
	}
}
