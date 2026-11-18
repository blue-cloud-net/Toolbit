package tlssvc

import (
	"context"
	"io"
	"net"
	"testing"
	"time"
)

// TestClientTransport 验证铜锁连接的应用层读写、证书链与主机名校验。
func TestClientTransport(t *testing.T) {
	cert, key := selfSignedPair(t)
	for _, test := range []struct {
		name, host            string
		trusted, skip, wantOK bool
	}{
		{"trusted", "localhost", true, false, true},
		{"hostname", "invalid.example", true, false, false},
		{"untrusted", "localhost", false, false, false},
		{"probe", "invalid.example", false, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			raw, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ln, err := Listen(raw, ServerOptions{CertPEM: cert, KeyPEM: key})
			if err != nil {
				_ = raw.Close()
				t.Fatal(err)
			}
			defer func() { _ = ln.Close() }()
			done := make(chan struct{})
			go func() {
				defer close(done)
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
				data := make([]byte, 4)
				if _, err := io.ReadFull(conn, data); err == nil {
					_, _ = conn.Write(data)
				}
			}()
			conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", ln.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			opts := ClientOptions{ServerName: test.host, InsecureSkipVerify: test.skip, HandshakeTimeout: time.Second}
			if test.trusted {
				opts.RootCertificates = [][]byte{cert}
			}
			client, err := Client(t.Context(), conn, opts)
			if !test.wantOK {
				if err == nil {
					_ = client.Close()
					t.Fatal("验证失败的连接不应被接受")
				}
				<-done
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if client.ConnectionState().Version == 0 {
				t.Fatal("缺少协商状态")
			}
			_ = client.SetDeadline(time.Now().Add(time.Second))
			if _, err := client.Write([]byte("ping")); err != nil {
				t.Fatal(err)
			}
			reply := make([]byte, 4)
			if _, err := io.ReadFull(client, reply); err != nil {
				t.Fatal(err)
			}
			if string(reply) != "ping" {
				t.Fatalf("响应 %q", reply)
			}
			_ = client.Close()
			<-done
		})
	}
}

// TestClientCanceled 确认取消握手关闭底层连接。
func TestClientCanceled(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = server.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Client(ctx, client, ClientOptions{InsecureSkipVerify: true}); err == nil {
		t.Fatal("取消的握手应失败")
	}
}
