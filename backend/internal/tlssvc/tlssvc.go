// Package tlssvc 是**传输层**（TLS / NTLS）能力层。
//
// 职责边界：
//
//   - 本包是 `tongsuo-go` 的第三个、也是唯一的传输层封装点；
//     其余包（除 `cryptosvc` / `pkisvc`）一律不得直接 import `tongsuo-go/tls`。
//   - 本包**不拨号**：只接受调用方已经建立并校验过的 `net.Conn`。
//     出网解析、私网校验与钉 IP 一律由 `netguard` 负责，SSRF 防护只有一处实现。
//
// 对外暴露的结构体只含 DER / 字符串 / 枚举，不出现上游类型。
package tlssvc

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/blue-cloud-net/tongsuo-go/meta"
	tsTLS "github.com/blue-cloud-net/tongsuo-go/tls"
	tsX509 "github.com/blue-cloud-net/tongsuo-go/x509"
)

// 协议版本（IANA wire 值）。
const (
	// VersionTLS10 是 TLS 1.0。
	VersionTLS10 uint16 = 0x0301
	// VersionTLS11 是 TLS 1.1。
	VersionTLS11 uint16 = 0x0302
	// VersionTLS12 是 TLS 1.2。
	VersionTLS12 uint16 = 0x0303
	// VersionTLS13 是 TLS 1.3。
	VersionTLS13 uint16 = 0x0304

	// VersionSSL30 是 SSL 3.0 的 wire 值。
	//
	// 它**仅用于对外说明**：Tongsuo 基于 OpenSSL 3.x 兼容层，协议本身已被移除，
	// 无法作为探测目标。见 docs/api/tools/network.md 的「不覆盖的能力」。
	VersionSSL30 uint16 = 0x0300

	// VersionNTLS 是 NTLS（TLCP，国密双证书）的 wire 值。
	//
	// 它**不是** IANA 分配的 TLS 版本号，而是铜锁自定义的协议标识；
	// 数值小于所有 TLS 版本，因此**不能**与 TLS 版本混用同一个
	// MinVersion / MaxVersion 区间。
	VersionNTLS uint16 = 0x0101
)

// Mode 是一次握手的协议模式。
//
// 三种模式互斥：RFC 8998 严格模式只允许 TLS 1.3 单证书，
// 与 NTLS 双证书在语义上冲突（上游同样禁止两者同时开启）。
type Mode uint8

const (
	// ModeTLS 是普通 TLS（TLS 1.0 – TLS 1.3，单证书）。
	ModeTLS Mode = iota
	// ModeNTLS 是 NTLS（TLCP，国密双证书：签名证书 + 加密证书）。
	ModeNTLS
	// ModeRFC8998 是国密 TLS 1.3 严格模式（RFC 8998）。
	//
	// 该模式固定 TLS 1.3、SM4 套件（TLS_SM4_GCM_SM3 / TLS_SM4_CCM_SM3）、
	// curveSM2 密钥交换组与 sm2sig_sm3 签名算法，并要求单张 SM2 证书。
	ModeRFC8998
)

// String 返回模式的展示名。
func (m Mode) String() string {
	switch m {
	case ModeNTLS:
		return "NTLS"
	case ModeRFC8998:
		return "RFC8998"
	default:
		return "TLS"
	}
}

// defaultHandshakeTimeout 是单次握手的默认超时。
const defaultHandshakeTimeout = 5 * time.Second

// Version 是一个协议版本的展示形态。
type Version struct {
	// Wire 是 IANA wire 值。
	Wire uint16
	// Name 是短名，如 `TLS1.2`。
	Name string
}

// Versions 返回可探测的 TLS 协议版本（由高到低，顺序稳定）。
//
// 它**不包含** NTLS：NTLS 的 wire 值远小于全部 TLS 版本，
// 混入版本区间会让「MinVersion / MaxVersion」折叠出错误区间。
// NTLS 与 RFC 8998 各自是独立的握手模式，见 Mode。
func Versions() []Version {
	return []Version{
		{Wire: VersionTLS13, Name: "TLS1.3"},
		{Wire: VersionTLS12, Name: "TLS1.2"},
		{Wire: VersionTLS11, Name: "TLS1.1"},
		{Wire: VersionTLS10, Name: "TLS1.0"},
	}
}

// VersionName 把 wire 值转成短名；未知版本返回空串。
//
// NTLS 有独立的短名 `NTLS1.1`。
func VersionName(wire uint16) string {
	if wire == VersionNTLS {
		return "NTLS1.1"
	}
	for _, v := range Versions() {
		if v.Wire == wire {
			return v.Name
		}
	}
	return ""
}

// Suite 是一个密码套件的展示形态。
type Suite struct {
	// Name 是 OpenSSL / IANA 名称。
	Name string
	// ID 是 16 位 wire 值。
	ID uint16
}

// EnumerateSuites 枚举指定协议版本下本机可用的全部密码套件。
//
// 返回值顺序由上游决定，调用方不应依赖；未知版本返回空切片。
func EnumerateSuites(wire uint16) []Suite {
	infos := tsTLS.CipherSuites(wire)
	out := make([]Suite, 0, len(infos))
	for _, info := range infos {
		out = append(out, Suite{Name: info.Name, ID: info.ID})
	}
	return out
}

// HasSuite 报告某个套件名是否被本机识别。
func HasSuite(name string) bool {
	_, err := tsTLS.CipherSuiteByName(name)
	return err == nil
}

// AvailableGroups 返回本机构建支持的密钥交换组名。
//
// 组名是 OpenSSL 的命名组（如 `X25519`、`P-256`、`P-384`）。
// 旧版 Tongsuo 可能不支持组枚举，此时返回空切片 —— 调用方据此把
// 依赖具体组名的画像降级为「不裁剪组」。
func AvailableGroups() []string {
	groups := meta.TLSGroups()
	out := make([]string, 0, len(groups))
	out = append(out, groups...)
	return out
}

// HasGroup 报告某个组名是否被本机支持。
func HasGroup(name string) bool {
	for _, group := range AvailableGroups() {
		if group == name {
			return true
		}
	}
	return false
}

// Options 是一次握手探测的参数。
type Options struct {
	// ServerName 是 SNI；为空时不发送 SNI（由上游从对端地址推导并丢弃 IP 字面量）。
	ServerName string
	// MinVersion 是协议版本下限；0 表示不限制。
	//
	// 它只在 ModeTLS 下有意义：ModeNTLS 由上游强制 NTLS 版本，
	// ModeRFC8998 由上游强制 TLS 1.3。
	MinVersion uint16
	// MaxVersion 是协议版本上限；0 表示不限制。
	MaxVersion uint16
	// CipherSuites 是套件白名单（OpenSSL 名）；为空表示用库默认。
	//
	// TLS 1.3 的套件用 `TLS_` 前缀名，走 `set_ciphersuites`；
	// 经典名走 `set_cipher_list`。两者可混用。
	CipherSuites []string
	// CipherList 是**原样的** OpenSSL cipher list 字符串（如 `aRSA` / `aECDSA`）。
	//
	// 它用于「按算法族筛套件」的探测场景：族名不是具体套件名，
	// 无法按名反查，因此单独走一条通道。与 CipherSuites 同时存在时，
	// 两者都会下发给原生层。
	CipherList string
	// Curves 是密钥交换组白名单；为空表示用库默认。
	Curves []string
	// SignatureAlgorithms 是签名算法白名单；为空表示用库默认。
	SignatureAlgorithms []string
	// NextProtos 是 ALPN 协议列表。
	NextProtos []string
	// HandshakeTimeout 是握手超时；0 表示用默认值。
	HandshakeTimeout time.Duration
	// SessionCache 是**跨连接**的客户端会话缓存；nil 表示禁用会话恢复。
	//
	// 要观察会话恢复，必须把**同一个**缓存实例传给两次握手。
	SessionCache *SessionCache
	// RequestOCSP 请求服务端装订 OCSP 响应。
	//
	// 装订响应的**验证**由调用方用 `pkisvc` 完成（本包不做信任判定）。
	RequestOCSP bool
	// Mode 是协议模式；零值是普通 TLS。
	Mode Mode
}

// State 是一次**成功**握手的观测快照。
//
// 它不持有任何原生句柄，可以安全地长期保存与跨 goroutine 传递。
type State struct {
	// Version 是协商出的协议版本 wire 值。
	Version uint16
	// VersionName 是版本短名（如 `TLS1.2`、`NTLS1.1`）。
	VersionName string
	// CipherSuite 是协商出的套件 wire 值。
	CipherSuite uint16
	// CipherName 是协商出的套件名。
	CipherName string
	// ALPN 是 ALPN 协商结果；未协商时为空。
	ALPN string
	// KeyExchangeGroup 是密钥交换组名；上游未报告时为空。
	KeyExchangeGroup string
	// PeerSignatureAlgorithm 是对端握手签名算法；上游未报告时为空。
	PeerSignatureAlgorithm string
	// PeerCertificates 是对端证书链的 DER（叶 → 根）。
	//
	// NTLS 下它是**签名证书链**；加密证书链见 PeerEncCertificates。
	PeerCertificates [][]byte
	// PeerEncCertificates 是 NTLS 对端**加密证书链**的 DER（叶 → 根）。
	//
	// 非 NTLS 连接恒为空切片。
	PeerEncCertificates [][]byte
	// NTLS 报告本次连接是否协商成 NTLS。
	NTLS bool
	// Protocol 是协议模式名（`TLS` / `NTLS` / `RFC8998`）。
	Protocol string
	// SecureRenegotiation 是原生 RFC 5746 安全重协商标志。
	//
	// 它表示「原生层报告支持」，**不**表示服务端接受主动重协商。
	SecureRenegotiation bool
	// SignedCertificateTimestamps 是 TLS 扩展携带的 SCT wire 编码。
	SignedCertificateTimestamps [][]byte
	// SessionReused 报告本次握手**实际**恢复了会话。
	//
	// 它是「真的复用了」而不是「第二次握手成功了」：
	// 上游在原生层确认复用时才置位。
	SessionReused bool
	// OCSPStapled 报告本次客户端握手是否收到了装订响应。
	OCSPStapled bool
	// OCSPResponse 是装订响应的**独立 DER 副本**。
	//
	// 它只依赖字节内容，连接关闭后仍可交给 `pkisvc` 验证。
	// **存在不代表有效** —— 响应是否可信由调用方自行判定。
	OCSPResponse []byte
	// OCSPFromSession 报告装订响应是否来自会话缓存。
	OCSPFromSession bool
}

// FailureReason 是握手失败的语义分类。
type FailureReason string

const (
	// ReasonNoCommonVersion 表示协议版本无交集。
	ReasonNoCommonVersion FailureReason = "noCommonVersion"
	// ReasonNoCommonCipher 表示密码套件无交集。
	ReasonNoCommonCipher FailureReason = "noCommonCipher"
	// ReasonRejected 表示对端主动拒绝（alert），原因见 Detail。
	ReasonRejected FailureReason = "handshakeFailure"
	// ReasonNetwork 表示建连或传输层故障。
	ReasonNetwork FailureReason = "network"
	// ReasonTimeout 表示握手超时。
	ReasonTimeout FailureReason = "timeout"
)

// HandshakeError 是一个可分类的握手失败。
type HandshakeError struct {
	// Reason 是语义分类。
	Reason FailureReason
	// Detail 是上游给出的原因文本，**仅用于展示**，不得用于分支判断。
	Detail string
	// Err 是底层错误。
	Err error
}

// Error 实现 error。
func (e *HandshakeError) Error() string {
	if e == nil {
		return ""
	}
	if e.Detail != "" {
		return string(e.Reason) + ": " + e.Detail
	}
	if e.Err != nil {
		return string(e.Reason) + ": " + e.Err.Error()
	}
	return string(e.Reason)
}

// Unwrap 返回底层错误。
func (e *HandshakeError) Unwrap() error { return e.Err }

// Session 是一条已完成握手的连接。
type Session struct {
	// conn 是上游连接。
	conn *tsTLS.Conn
	// state 是握手快照。
	state State
}

// State 返回握手快照。
func (s *Session) State() State { return s.state }

// Close 关闭连接。幂等。
func (s *Session) Close() error {
	if s == nil || s.conn == nil {
		return nil
	}
	return s.conn.Close()
}

// Handshake 在**已建立的连接**上完成一次 TLS / NTLS 握手。
//
// 成功时返回的 Session 接管 raw 的所有权，调用方只需 Close 它。
// 失败时 raw 已被关闭，Session 为 nil。
//
// 对端证书**不在握手期校验**（`VerifyNone`）：探测工具必须能读到无效证书的细节，
// 链验证由 `pkisvc` 在拿到证书后另行完成。
//
// opts.Mode 决定协议：
//
//   - ModeTLS：普通 TLS，版本范围由 opts.MinVersion / MaxVersion 决定；
//   - ModeNTLS：国密 TLCP 双证书，版本由上游强制为 NTLS；
//   - ModeRFC8998：国密 TLS 1.3 严格模式（RFC 8998），参数由上游强制。
func Handshake(ctx context.Context, raw net.Conn, opts Options) (*Session, error) {
	if raw == nil {
		return nil, &HandshakeError{Reason: ReasonNetwork, Err: errors.New("nil connection")}
	}

	timeout := opts.HandshakeTimeout
	if timeout <= 0 {
		timeout = defaultHandshakeTimeout
	}

	cfg := &tsTLS.Config{
		Protocol:            tsTLS.ProtocolTLS,
		MinVersion:          opts.MinVersion,
		MaxVersion:          opts.MaxVersion,
		CipherSuites:        opts.CipherSuites,
		CurvePreferences:    opts.Curves,
		SignatureAlgorithms: opts.SignatureAlgorithms,
		NextProtos:          opts.NextProtos,
		ServerName:          opts.ServerName,
		// 显式策略：只做协议层握手，不评估信任链。
		Verification: tsTLS.VerifyNone,
		// 装订验证**不**交给上游：上游的客户端验证策略要求严格链验证，
		// 而探测工具必须能读到无效证书的细节。
		// 这里只请求装订并取回原始 DER，验证由 `pkisvc` 在工具层完成。
		RequestOCSP: opts.RequestOCSP,
	}
	if opts.SessionCache != nil && opts.SessionCache.inner != nil {
		cfg.SessionCache = opts.SessionCache.inner
		// 上游默认按**配置实例**隔离会话作用域；本包每次握手都新建配置，
		// 必须显式给出共享作用域，否则缓存永远命中不了。
		cfg.SessionPolicyID = opts.SessionCache.policyID
	}
	if list := strings.TrimSpace(opts.CipherList); list != "" {
		// 族名走经典 cipher list 通道；上游按 `TLS_` 前缀区分两条通道。
		cfg.CipherSuites = append(cfg.CipherSuites, list)
	}
	switch opts.Mode {
	case ModeNTLS:
		// NTLS 只能以 NTLS 版本握手；上游要求版本上下界为 0 或 NTLSVersion。
		cfg.Protocol = tsTLS.ProtocolNTLS
		cfg.MinVersion = tsTLS.NTLSVersion
		cfg.MaxVersion = tsTLS.NTLSVersion
	case ModeRFC8998:
		// 上游会强制 TLS 1.3 + SM4 套件 + curveSM2 + sm2sig_sm3 + 单证书，
		// 并拒绝与 NTLS 双证书字段混用，因此这里不预设任何版本或套件。
		cfg.RFC8998 = true
	}

	conn, err := tsTLS.Client(raw, cfg)
	if err != nil {
		_ = raw.Close()
		return nil, classifyConfig(err)
	}

	hsCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if hsErr := conn.HandshakeContext(hsCtx); hsErr != nil {
		_ = conn.Close()
		return nil, classify(hsErr)
	}

	return &Session{conn: conn, state: snapshot(conn, opts.Mode)}, nil
}

// snapshot 把上游状态转成本包的快照。
//
// NTLS 的签名链与加密链分别取自上游的两个访问器：上游按角色定位叶证书并
// 逐级上溯成 leaf→root，因此这里拿到的已经是**按签发顺序排好**的链。
func snapshot(conn *tsTLS.Conn, mode Mode) State {
	raw := conn.ConnectionState()
	state := State{
		Version:                     raw.Version,
		VersionName:                 VersionName(raw.Version),
		CipherSuite:                 raw.CipherSuite,
		CipherName:                  raw.CipherName,
		ALPN:                        raw.NegotiatedProtocol,
		KeyExchangeGroup:            raw.NegotiatedGroup,
		PeerSignatureAlgorithm:      raw.PeerSignatureAlgorithm,
		PeerCertificates:            raw.PeerCertificates,
		PeerEncCertificates:         [][]byte{},
		NTLS:                        raw.NTLS,
		Protocol:                    mode.String(),
		SecureRenegotiation:         raw.SecureRenegotiation,
		SignedCertificateTimestamps: raw.SignedCertificateTimestamps,
		SessionReused:               raw.SessionReused,
		OCSPStapled:                 raw.OCSPStapled,
		OCSPResponse:                append([]byte(nil), raw.OCSPResponse...),
		OCSPFromSession:             raw.OCSPFromSession,
	}
	if state.VersionName == "" {
		// 上游在本机未识别的版本上用 CipherName 兜底不了，保留 wire 值即可。
		state.VersionName = raw.CipherName
	}
	if !raw.NTLS {
		return state
	}

	// NTLS：上游的原始 DER 栈是「签名叶 + 加密叶 + 共享中间证书」，
	// 不能直接当作一条链。改用两个公开访问器，它们按角色重建 leaf→root。
	signChain, signErr := conn.PeerCertificates()
	if signErr == nil {
		state.PeerCertificates = derOfCertificates(signChain)
	}
	closeCertificateHandles(signChain)

	encChain, encErr := conn.PeerEncCertificates()
	if encErr == nil {
		state.PeerEncCertificates = derOfCertificates(encChain)
	}
	closeCertificateHandles(encChain)
	return state
}

// derOfCertificates 把上游证书句柄转成独立 DER 副本。
//
// 输入切片中的句柄由调用方负责关闭；本函数只读不接管。
func derOfCertificates(certs []*tsX509.Certificate) [][]byte {
	out := make([][]byte, 0, len(certs))
	for _, cert := range certs {
		if cert == nil {
			continue
		}
		der, err := cert.MarshalDER()
		if err != nil {
			continue
		}
		out = append(out, der)
	}
	return out
}

// closeCertificateHandles 释放上游证书句柄。
func closeCertificateHandles(certs []*tsX509.Certificate) {
	for _, cert := range certs {
		if cert != nil {
			_ = cert.Close()
		}
	}
}

// classifyConfig 把**配置期**失败（尚未发包）映射为语义分类。
//
// 配置期失败意味着「本机根本发不出这个 ClientHello」：
// 套件名不被本机识别，或协议版本范围非法。这类失败与对端的拒绝无关。
func classifyConfig(err error) *HandshakeError {
	out := &HandshakeError{Detail: err.Error(), Err: err}
	switch {
	case errors.Is(err, tsTLS.ErrNoSharedCipher):
		out.Reason = ReasonNoCommonCipher
		return out
	case errors.Is(err, tsTLS.ErrVersionNotSupported):
		out.Reason = ReasonNoCommonVersion
		return out
	default:
		out.Reason = ReasonRejected
		return out
	}
}

// classify 把上游错误映射为语义分类。
func classify(err error) *HandshakeError {
	out := &HandshakeError{Detail: err.Error(), Err: err}
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		out.Reason = ReasonTimeout
		return out
	case errors.Is(err, tsTLS.ErrVersionNotSupported):
		out.Reason = ReasonNoCommonVersion
		return out
	case errors.Is(err, tsTLS.ErrNoSharedCipher):
		out.Reason = ReasonNoCommonCipher
		return out
	case errors.Is(err, tsTLS.ErrNetwork):
		out.Reason = ReasonNetwork
		return out
	}

	var hsErr *tsTLS.HandshakeError
	if errors.As(err, &hsErr) {
		switch hsErr.Kind {
		case tsTLS.HandshakeErrorVersion:
			out.Reason = ReasonNoCommonVersion
			return out
		case tsTLS.HandshakeErrorCipher:
			out.Reason = ReasonNoCommonCipher
			return out
		case tsTLS.HandshakeErrorNetwork:
			out.Reason = ReasonNetwork
			return out
		}
	}

	out.Reason = ReasonRejected
	return out
}
