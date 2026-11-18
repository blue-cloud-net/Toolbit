package tlssvc

import (
	"context"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"time"

	tsTLS "github.com/blue-cloud-net/tongsuo-go/tls"
	tsX509 "github.com/blue-cloud-net/tongsuo-go/x509"
)

// ClientOptions 是持续传输连接的握手参数；默认强制链与主机名验证。
type ClientOptions struct {
	ServerName             string
	MinVersion, MaxVersion uint16
	CipherSuites           []string
	NextProtos             []string
	InsecureSkipVerify     bool
	HandshakeTimeout       time.Duration
	// RootCertificates 是可选的 PEM 信任根；为空时读取系统证书包。
	RootCertificates [][]byte
}

// ClientConn 只暴露 net.Conn 与不含句柄的握手快照；调用方必须 Close。
type ClientConn struct {
	net.Conn
	state State
}

// ConnectionState 返回握手时的状态快照。
func (c *ClientConn) ConnectionState() State { return c.state }

// Client 在调用方已校验并建立的连接上握手，不执行拨号。
// 成功后由返回值接管 raw；失败时关闭 raw 与全部原生句柄。
func Client(ctx context.Context, raw net.Conn, opts ClientOptions) (*ClientConn, error) {
	if raw == nil {
		return nil, errors.New("nil connection")
	}
	if !opts.InsecureSkipVerify && opts.ServerName == "" {
		_ = raw.Close()
		return nil, errors.New("TLS server name required")
	}
	policy := tsTLS.VerifyStrict
	var roots []*tsX509.Certificate
	if opts.InsecureSkipVerify {
		policy = tsTLS.VerifyNone
	} else {
		bundles := opts.RootCertificates
		if len(bundles) == 0 {
			bundles = systemRootBundles()
		}
		for _, bundle := range bundles {
			for len(bundle) > 0 {
				block, rest := pem.Decode(bundle)
				bundle = rest
				if block == nil {
					break
				}
				if block.Type != "CERTIFICATE" {
					continue
				}
				cert, err := tsX509.LoadCertificateDER(block.Bytes)
				if err != nil {
					for _, root := range roots {
						_ = root.Close()
					}
					_ = raw.Close()
					return nil, err
				}
				roots = append(roots, cert)
			}
		}
	}
	if !opts.InsecureSkipVerify && len(opts.RootCertificates) > 0 && len(roots) == 0 {
		_ = raw.Close()
		return nil, errors.New("TLS trust roots contain no certificates")
	}
	defer func() {
		for _, root := range roots {
			_ = root.Close()
		}
	}()
	minVersion := opts.MinVersion
	if minVersion == 0 {
		minVersion = VersionTLS12
	}
	cfg := &tsTLS.Config{ServerName: opts.ServerName, MinVersion: minVersion,
		MaxVersion: opts.MaxVersion, CipherSuites: opts.CipherSuites, NextProtos: opts.NextProtos,
		Verification: policy, RootCAs: roots}
	conn, err := tsTLS.Client(raw, cfg)
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	timeout := opts.HandshakeTimeout
	if timeout <= 0 {
		timeout = defaultHandshakeTimeout
	}
	hsCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := conn.HandshakeContext(hsCtx); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &ClientConn{Conn: conn, state: snapshot(conn, ModeTLS)}, nil
}

// systemRootBundles 使用操作系统安装的证书包；缺失时由铜锁默认信任路径处理。
func systemRootBundles() [][]byte {
	if path := os.Getenv("SSL_CERT_FILE"); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			return [][]byte{data}
		}
		return nil
	}
	for _, path := range []string{
		"/etc/ssl/certs/ca-certificates.crt", "/etc/pki/tls/certs/ca-bundle.crt",
		"/etc/ssl/ca-bundle.pem", "/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem",
	} {
		if data, err := os.ReadFile(path); err == nil {
			return [][]byte{data}
		}
	}
	return nil
}
