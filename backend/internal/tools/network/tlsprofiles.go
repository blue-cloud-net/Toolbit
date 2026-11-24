package network

import (
	"context"
	"encoding/pem"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 凭据画像标识。
//
// 一个「画像」= 一种「服务端出示哪张证书」的握手参数组合。
// nginx 的多算法单证书部署（RSA + ECDSA + SM2 并存）必须**分别握手**
// 才能逐张取到；NTLS 更是要走独立协议才有双证书。
const (
	// ProbeTLSDefault 是不加约束的 TLS 基线画像。
	//
	// 它保留「服务端按自己的偏好选证书」的行为，是兼容字段的来源；
	// 其它画像在它的基础上**收窄**算法，用于发现同一站点上的其它证书。
	ProbeTLSDefault = "tls-default"
	// ProbeTLSRSA 是 RSA 单证书画像。
	ProbeTLSRSA = "tls-rsa"
	// ProbeTLSECDSA 是 ECC 单证书画像。
	ProbeTLSECDSA = "tls-ecdsa"
	// ProbeRFC8998 是国密 TLS 1.3 严格模式画像（RFC 8998，单 SM2 证书）。
	ProbeRFC8998 = "rfc8998"
	// ProbeNTLS 是国密 TLCP 双证书画像（签名证书 + 加密证书）。
	ProbeNTLS = "ntls"
)

// 凭据角色。
const (
	// RoleLeaf 是普通单证书的叶子证书。
	RoleLeaf = "leaf"
	// RoleSign 是 NTLS 的签名证书。
	RoleSign = "sign"
	// RoleEnc 是 NTLS 的加密证书。
	RoleEnc = "enc"
)

// 画像并发探测的并发度与超时。
const (
	// profileProbeWorkers 是画像并发数。
	profileProbeWorkers = 5
	// profileProbeTimeout 是单个画像的握手超时。
	profileProbeTimeout = 8 * time.Second
)

// rsaSignatureAlgorithms 是 RSA 画像使用的签名算法白名单。
//
// 它同时作用于两处：客户端 `signature_algorithms` 扩展（TLS 1.3 选证书）
// 与服务端对客户端签名的接受范围。
var rsaSignatureAlgorithms = []string{
	"rsa_pss_rsae_sha256",
	"rsa_pss_rsae_sha384",
	"rsa_pss_rsae_sha512",
	"rsa_pkcs1_sha256",
	"rsa_pkcs1_sha384",
	"rsa_pkcs1_sha512",
}

// ecdsaSignatureAlgorithms 是 ECC 画像使用的签名算法白名单。
var ecdsaSignatureAlgorithms = []string{
	"ecdsa_secp256r1_sha256",
	"ecdsa_secp384r1_sha384",
	"ecdsa_secp521r1_sha512",
}

// credentialProfile 是一个凭据画像的握手参数。
type credentialProfile struct {
	// id 是画像标识。
	id string
	// mode 是协议模式。
	mode tlssvc.Mode
	// cipherList 是原样的 OpenSSL cipher list 字符串；空表示不限制。
	cipherList string
	// signatures 是签名算法白名单；空表示不限制。
	signatures []string
}

// credentialProfiles 是全部画像。
//
// 顺序稳定：基线画像在前（它决定兼容字段的取值），收窄画像在后。
var credentialProfiles = []credentialProfile{
	{id: ProbeTLSDefault, mode: tlssvc.ModeTLS},
	{id: ProbeTLSRSA, mode: tlssvc.ModeTLS, cipherList: "aRSA", signatures: rsaSignatureAlgorithms},
	{id: ProbeTLSECDSA, mode: tlssvc.ModeTLS, cipherList: "aECDSA", signatures: ecdsaSignatureAlgorithms},
	{id: ProbeRFC8998, mode: tlssvc.ModeRFC8998},
	{id: ProbeNTLS, mode: tlssvc.ModeNTLS},
}

// ProbeIDs 返回全部凭据画像标识（顺序稳定）。
func ProbeIDs() []string {
	ids := make([]string, 0, len(credentialProfiles))
	for _, profile := range credentialProfiles {
		ids = append(ids, profile.id)
	}
	return ids
}

// probeProfileByID 按标识取画像；不存在返回 false。
func probeProfileByID(id string) (credentialProfile, bool) {
	for _, profile := range credentialProfiles {
		if profile.id == id {
			return profile, true
		}
	}
	return credentialProfile{}, false
}

// ValidateProbeIDs 校验画像标识集合。
//
// 空集合表示「全部画像」；出现未知标识时返回 INVALID_FIELD，
// **不**静默忽略。
func ValidateProbeIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return ProbeIDs(), nil
	}
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if _, ok := probeProfileByID(id); !ok {
			return nil, tools.InvalidField("probes", ProbeIDs(), id)
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

// ProbeOutcome 是单个画像的探测结论。
type ProbeOutcome struct {
	// Id 是画像标识。
	Id string `json:"id"`
	// Supported 报告该画像是否握手成功并取到证书。
	Supported bool `json:"supported"`
	// Reason 是失败归因；成功时为空。
	//
	// 取值与 `ssl-check` 的客户端归因一致：`noCommonVersion`
	// `noCommonCipher` `handshakeFailure` `network` `timeout`。
	Reason string `json:"reason,omitempty"`
	// Protocol 是协商出的协议名；成功时才有值。
	Protocol string `json:"protocol,omitempty"`
	// Cipher 是协商出的套件名；成功时才有值。
	Cipher string `json:"cipher,omitempty"`
	// Version 是协商出的版本短名；成功时才有值。
	Version string `json:"version,omitempty"`
}

// FetchedChain 是抓到的一条证书链。
//
// 它是「链」这一层的基本单位，**不**再包一层「凭据集」：
// 一个画像可能产出多条链（NTLS 的签名链与加密链），
// 多个画像也可能命中同一张叶证书（已去重）。
type FetchedChain struct {
	// Id 是来源画像标识。
	Id string `json:"id"`
	// Protocol 是协议模式名（TLS / NTLS / RFC8998）。
	Protocol string `json:"protocol"`
	// Version 是协商出的版本短名。
	Version string `json:"version"`
	// Cipher 是协商出的套件名。
	Cipher string `json:"cipher"`
	// Role 是链的角色（见 RoleLeaf / RoleSign / RoleEnc）。
	Role string `json:"role"`
	// ChainPem 是该链的 PEM（叶证书在前）。
	ChainPem string `json:"chainPem"`
	// Chain 是链的解析结果（与 `cert-chain-parse` 同构）。
	Chain *pkisvc.ChainInfo `json:"chain"`
	// Certificate 是叶证书摘要与链验证结论。
	Certificate ScanCertificate `json:"certificate"`

	// leafKey 是叶证书的去重键。
	//
	// 它**不**对外暴露。
	leafKey string `json:"-"`
}

// CredentialProbeOptions 是凭据画像探测的参数。
type CredentialProbeOptions struct {
	// Host 是目标主机。
	Host string
	// Port 是目标端口。
	Port int
	// SNI 是服务器名字指示；为空时用 Host。
	SNI string
	// Depth 是链深度上限。
	Depth int
	// Probes 是要探测的画像标识；空表示全部。
	Probes []string
	// TimeoutMs 是单个画像的超时；0 表示用默认值。
	TimeoutMs int
}

// ProbeCredentials 按画像并发探测目标主机，返回抓到的证书链与各画像结论。
//
// 结论与链**分开**返回：某个画像失败不代表整体失败，
// 调用方据此判断「站点是否提供该算法」。
//
// 返回的链已按叶证书去重：同一张证书被多个画像命中时只保留一份，
// 且优先保留**更具体**的画像标识（`tls-rsa` 优于 `tls-default`）。
//
// **所有**画像都失败时返回错误：此时没有任何凭据可报。
func ProbeCredentials(
	ctx context.Context, g *netguard.Guard, opts CredentialProbeOptions,
) ([]FetchedChain, []ProbeOutcome, error) {
	if err := requireNetwork(g); err != nil {
		return nil, nil, err
	}
	host, err := normalizeHost(opts.Host)
	if err != nil {
		return nil, nil, err
	}
	port, err := normalizePort(opts.Port, 443)
	if err != nil {
		return nil, nil, err
	}
	ids, err := ValidateProbeIDs(opts.Probes)
	if err != nil {
		return nil, nil, err
	}

	timeout := profileProbeTimeout
	if opts.TimeoutMs > 0 {
		timeout = time.Duration(opts.TimeoutMs) * time.Millisecond
	}
	sni := trimOr(opts.SNI, host)

	chains := make([]FetchedChain, 0, len(ids))
	outcomes := make([]ProbeOutcome, len(ids))
	failures := make([]error, len(ids))

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, profileProbeWorkers)
	for i, id := range ids {
		profile, _ := probeProfileByID(id)
		wg.Add(1)
		go func(index int, profile credentialProfile) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			probeCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			probed, outcome, probeErr := probeCredentialProfile(probeCtx, g, profile, host, port, sni, opts.Depth)
			outcomes[index] = outcome
			failures[index] = probeErr
			if len(probed) == 0 {
				return
			}
			mu.Lock()
			chains = append(chains, probed...)
			mu.Unlock()
		}(i, profile)
	}
	wg.Wait()

	kept := dedupeFetchedChains(chains)
	if len(kept) == 0 {
		return nil, outcomes, pickProfileError(failures)
	}
	return kept, outcomes, nil
}

// pickProfileError 从各画像的失败里挑一个最有代表性的错误。
//
// 策略类错误（SSRF_BLOCKED / NETWORK_DISABLED）优先返回：它们说明
// 「请求本身不被允许」，与「站点不支持该算法」是两种完全不同的结论。
func pickProfileError(errs []error) error {
	var fallback error
	for _, err := range errs {
		if err == nil {
			continue
		}
		var toolErr *toolerr.Error
		if errors.As(err, &toolErr) {
			switch toolErr.Code {
			case toolerr.CodeSSRFBlocked, toolerr.CodeNetworkDisabled:
				return err
			}
		}
		if fallback == nil {
			fallback = err
		}
	}
	return fallback
}

// dedupeFetchedChains 按叶证书去重，并保留更具体的画像标识。
func dedupeFetchedChains(chains []FetchedChain) []FetchedChain {
	out := make([]FetchedChain, 0, len(chains))
	index := make(map[string]int, len(chains))
	for _, chain := range chains {
		if chain.Id == "" {
			continue
		}
		key := chain.leafKey
		if key == "" {
			out = append(out, chain)
			continue
		}
		at, ok := index[key]
		if !ok {
			index[key] = len(out)
			out = append(out, chain)
			continue
		}
		// 已存在同一张叶证书：具体的画像标识信息量更大，替换基线画像。
		if out[at].Id == ProbeTLSDefault && chain.Id != ProbeTLSDefault {
			out[at] = chain
		}
	}
	return out
}

// AdditionalProbeIDs 返回除基线画像以外的全部画像标识（顺序稳定）。
//
// 基线画像由调用方自己的那次握手提供，不重复探测。
func AdditionalProbeIDs() []string {
	ids := make([]string, 0, len(credentialProfiles))
	for _, profile := range credentialProfiles {
		if profile.id == ProbeTLSDefault {
			continue
		}
		ids = append(ids, profile.id)
	}
	return ids
}

// FetchedChainsOfProbe 把一次底层探测结果整理成链列表。
//
// 它让调用方可以复用**已有**的探测结果构造基线链，
// 避免为了拿「默认链」再握手一次。
//
// NTLS 的两条链角色不同：第一条是**签名**证书，第二条是**加密**证书；
// 普通 TLS 只有一条链，角色是**叶**证书。
func FetchedChainsOfProbe(id string, probe *TLSProbeResult, host string) []FetchedChain {
	leafRole := RoleLeaf
	if len(probe.EncCertificates) > 0 {
		leafRole = RoleSign
	}
	chains := []FetchedChain{{
		Id:          id,
		Protocol:    probe.Protocol,
		Version:     probe.NegotiatedVersion,
		Cipher:      probe.CipherSuite,
		Role:        leafRole,
		ChainPem:    joinChainPEM(probe.Certificates),
		Chain:       chainInfoOfDER(probe.ChainDER),
		Certificate: certificateOf(probe.Certificates, probe.ChainValid, probe.Verified, probe.ImplicitTrust, probe.ChainErrors, host),
		leafKey:     leafKeyOf(probe.Certificates),
	}}
	if len(probe.EncCertificates) > 0 {
		encValid, encVerified, _, encErrors := verifyPeerChain(probe.EncChainDER, host, nil)
		chains = append(chains, FetchedChain{
			Id:          id,
			Protocol:    probe.Protocol,
			Version:     probe.NegotiatedVersion,
			Cipher:      probe.CipherSuite,
			Role:        RoleEnc,
			ChainPem:    joinChainPEM(probe.EncCertificates),
			Chain:       chainInfoOfDER(probe.EncChainDER),
			Certificate: certificateOf(probe.EncCertificates, encValid, encVerified, false, encErrors, host),
			leafKey:     leafKeyOf(probe.EncCertificates),
		})
	}
	return chains
}

// probeCredentialProfile 对单个画像做一次握手并整理链。
func probeCredentialProfile(
	ctx context.Context, g *netguard.Guard, profile credentialProfile,
	host string, port int, sni string, depth int,
) ([]FetchedChain, ProbeOutcome, error) {
	outcome := ProbeOutcome{Id: profile.id}

	probe, err := TLSProbe(ctx, g, TLSProbeOptions{
		Host:       host,
		Port:       port,
		SNI:        sni,
		Depth:      depth,
		TimeoutMs:  timeoutMilliseconds(ctx),
		Mode:       profile.mode,
		CipherList: profile.cipherList,
		Signatures: profile.signatures,
	}, nil)
	if err != nil {
		outcome.Reason = reasonOf(err)
		return nil, outcome, err
	}

	outcome.Supported = true
	outcome.Protocol = probe.Protocol
	outcome.Cipher = probe.CipherSuite
	outcome.Version = probe.NegotiatedVersion

	return FetchedChainsOfProbe(profile.id, probe, host), outcome, nil
}

// leafKeyOf 计算叶证书的去重键。
//
// 用叶证书的 PEM 原文：同一张证书在不同画像下拿到的是**同一份字节**，
// 因此无需再算摘要（摘要运算也不允许在工具层做）。
func leafKeyOf(certs []TLSChainCert) string {
	if len(certs) == 0 {
		return ""
	}
	return certs[0].Pem
}

// joinChainPEM 把证书链拼成 PEM 文本。
func joinChainPEM(certs []TLSChainCert) string {
	var builder strings.Builder
	for _, cert := range certs {
		builder.WriteString(strings.TrimRight(cert.Pem, "\n"))
		builder.WriteString("\n")
	}
	return builder.String()
}

// chainInfoOfDER 把 DER 链整理成 `pkisvc.ChainInfo`。
//
// 链的解析**完全复用** `pkisvc.OrderChain`：输出与 `cert-chain-parse`
// 的响应是同一份结构，前端因此可以复用同一个链梯组件。
//
// 解析失败时返回 nil（**不**返回空对象）：调用方据此知道「这条链没解析出来」。
func chainInfoOfDER(ders [][]byte) *pkisvc.ChainInfo {
	if len(ders) == 0 {
		return nil
	}
	certs, err := pkisvc.ParseCertificates(joinPEMDER(ders), true)
	if err != nil || len(certs) == 0 {
		return nil
	}
	defer closeCertificates(certs)

	ordered, orderErr := pkisvc.OrderChain(certs, nil)
	if orderErr != nil {
		return nil
	}
	return ordered
}

// joinPEMDER 把 DER 链拼成 PEM 文本。
func joinPEMDER(ders [][]byte) []byte {
	var builder strings.Builder
	for _, der := range ders {
		block := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		builder.Write(block)
	}
	return []byte(builder.String())
}

// timeoutMilliseconds 从上下文推导剩余预算（毫秒）。
//
// 画像探测共享调用方的总预算：单个画像最多用它剩下的时间，
// 但不超过 profileProbeTimeout。
func timeoutMilliseconds(ctx context.Context) int {
	deadline, ok := ctx.Deadline()
	if !ok {
		return int(profileProbeTimeout / time.Millisecond)
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 1
	}
	if remaining > profileProbeTimeout {
		remaining = profileProbeTimeout
	}
	return int(remaining / time.Millisecond)
}
