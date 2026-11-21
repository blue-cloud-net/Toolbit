package pki

import (
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
)

// CSR 用途预设标识。
//
// 预设只是**默认值集合**（密钥用途、扩展密钥用途、密钥参数），
// 显示名与描述属于前端 i18n 词条（见 AGENTS.md §4.2）。
const (
	// CSRPresetServer 是服务端证书（serverAuth）。
	CSRPresetServer = "server"
	// CSRPresetClient 是客户端证书（clientAuth）。
	CSRPresetClient = "client"
	// CSRPresetEmail 是邮件证书（emailProtection）。
	CSRPresetEmail = "email"
	// CSRPresetCodeSigning 是代码签名证书（codeSigning）。
	CSRPresetCodeSigning = "code-signing"
	// CSRPresetCA 是根 CA 证书（可签发下级）。
	CSRPresetCA = "ca"
	// CSRPresetIntermediateCA 是中间 CA 证书（带路径长度约束）。
	CSRPresetIntermediateCA = "intermediate-ca"
)

// CSRPreset 是一个 CSR 用途预设。
type CSRPreset struct {
	// ID 是预设标识（机器可读）；取值见 CSRPresets。
	ID string `json:"id"`
	// KeyUsage 是默认的密钥用途位名。
	KeyUsage []string `json:"keyUsage"`
	// ExtKeyUsage 是默认的扩展密钥用途；为空表示不添加该扩展。
	ExtKeyUsage []string `json:"extKeyUsage"`
	// IsCA 报告默认是否把证书标记为 CA。
	IsCA bool `json:"isCa"`
	// PathLen 是默认的路径长度约束；负数表示不指定。
	PathLen int `json:"pathLen"`
	// KeyAlgorithm 是默认的密钥算法。
	KeyAlgorithm string `json:"keyAlgorithm"`
	// KeyBits 是默认的 RSA 位数；非 RSA 为 0。
	KeyBits int `json:"keyBits"`
	// KeyCurve 是默认的曲线；非椭圆曲线为空。
	KeyCurve string `json:"keyCurve"`
	// SANFromCN 报告是否默认把 CN 复制进 SAN。
	SANFromCN bool `json:"sanFromCn"`
}

// CSRPresets 返回全部 CSR 用途预设（顺序稳定）。
//
// 前端用它渲染「用途预设」下拉框；后端用它推导默认的密钥用途与扩展用途。
// 新增预设必须同时补齐前后端词条（工具元数据与显示名分离，见 AGENTS.md §4.2）。
func CSRPresets() []CSRPreset {
	serverKU := []string{"critical", "digitalSignature", "keyEncipherment"}
	leafKU := []string{"critical", "digitalSignature"}
	caKU := []string{"critical", "keyCertSign", "cRLSign"}

	return []CSRPreset{
		{
			ID:           CSRPresetServer,
			KeyUsage:     serverKU,
			ExtKeyUsage:  []string{"serverAuth"},
			PathLen:      -1,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    true,
		},
		{
			ID:           CSRPresetClient,
			KeyUsage:     leafKU,
			ExtKeyUsage:  []string{"clientAuth"},
			PathLen:      -1,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    true,
		},
		{
			ID:           CSRPresetEmail,
			KeyUsage:     leafKU,
			ExtKeyUsage:  []string{"emailProtection"},
			PathLen:      -1,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    false,
		},
		{
			ID:           CSRPresetCodeSigning,
			KeyUsage:     leafKU,
			ExtKeyUsage:  []string{"codeSigning"},
			PathLen:      -1,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    false,
		},
		{
			ID:           CSRPresetCA,
			KeyUsage:     caKU,
			ExtKeyUsage:  []string{},
			IsCA:         true,
			PathLen:      -1,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    false,
		},
		{
			ID:           CSRPresetIntermediateCA,
			KeyUsage:     caKU,
			ExtKeyUsage:  []string{},
			IsCA:         true,
			PathLen:      0,
			KeyAlgorithm: pkisvc.AlgEC,
			KeyCurve:     pkisvc.CurveP256,
			SANFromCN:    false,
		},
	}
}

// CSRPresetIDs 返回全部预设标识（顺序稳定）。
func CSRPresetIDs() []string {
	presets := CSRPresets()
	ids := make([]string, 0, len(presets))
	for _, preset := range presets {
		ids = append(ids, preset.ID)
	}
	return ids
}

// CSRDigestCatalog 是签名摘要的取值目录。
//
// 前端用它渲染「签名摘要」下拉框：摘要与密钥算法**兼容性不同**
// （SM2 只接受 SM3、Ed25519 / Ed448 与后量子签名没有摘要概念），
// 因此必须由后端给出「算法 → 可用摘要」的映射，前端不得自行推断。
//
// 没有摘要概念的算法其值为**空数组**（不是 null）：
// 前端据此判定「该算法不可选摘要」，不得回退成全部摘要。
type CSRDigestCatalog struct {
	// All 是全部受支持的摘要标识（顺序稳定）。
	All []string `json:"all"`
	// ByAlgorithm 是「密钥算法 → 可用摘要」的映射（顺序稳定）。
	ByAlgorithm map[string][]string `json:"byAlgorithm"`
}

// CSRDigests 返回签名摘要的取值目录。
func CSRDigests() CSRDigestCatalog {
	byAlgorithm := make(map[string][]string)
	for _, algorithm := range pkisvc.SigningKeyAlgorithms() {
		byAlgorithm[algorithm] = pkisvc.SigningDigestsFor(algorithm)
	}
	return CSRDigestCatalog{
		All:         pkisvc.SigningDigests(),
		ByAlgorithm: byAlgorithm,
	}
}

// csrPreset 按标识查找预设；找不到返回 nil。
func csrPreset(id string) *CSRPreset {
	for _, preset := range CSRPresets() {
		if preset.ID == id {
			found := preset
			return &found
		}
	}
	return nil
}
