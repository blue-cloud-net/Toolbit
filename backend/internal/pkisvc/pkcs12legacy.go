package pkisvc

import (
	"strings"

	"github.com/blue-cloud-net/tongsuo-go/asn1"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 旧版 PKCS#12 加密方案（legacy PBE）的算法 OID。
//
// 这些算法由 OpenSSL 的 **legacy provider** 提供；
// 铜锁（tongsuo-go）**不启用**该 provider，
// 因此用它们加密的容器无法解密
// （见 docs/upstream/tongsuo-go-issues.md）。
//
// 本仓库**不做**自研兜底解密：遇到这类容器一律给出「不支持」的结论。
const (
	// oidPBESHA1And128BitRC4 是 pbeWithSHA1And128BitRC4。
	oidPBESHA1And128BitRC4 = "1.2.840.113549.1.12.1.1"
	// oidPBESHA1And128BitRC2CBC 是 pbeWithSHA1And128BitRC2-CBC。
	oidPBESHA1And128BitRC2CBC = "1.2.840.113549.1.12.1.2"
	// oidPBESHA1And40BitRC2CBC 是 pbeWithSHA1And40BitRC2-CBC。
	oidPBESHA1And40BitRC2CBC = "1.2.840.113549.1.12.1.6"
)

// legacyPBEAlgorithms 是「旧版加密方案」的算法 OID 集合。
var legacyPBEAlgorithms = map[string]bool{
	oidPBESHA1And128BitRC4:    true,
	oidPBESHA1And128BitRC2CBC: true,
	oidPBESHA1And40BitRC2CBC:  true,
}

// LegacyPKCS12Format 是「旧版 PKCS#12 加密方案」在错误参数里使用的格式标识。
//
// 该标识只用于错误提示，不对外承诺为稳定契约。
const LegacyPKCS12Format = "pkcs12-legacy-pbe"

// legacyPBEMaxDepth 是旧版算法探测的最大下降深度。
const legacyPBEMaxDepth = 64

// DetectLegacyPBE 判断 PKCS#12 容器是否使用旧版（legacy provider）加密方案。
//
// 判据是**结构化**的：容器的算法标识里出现 legacy PBE 的 OID。
// 算法标识藏在 SafeContents 的 OCTET STRING 里，
// 因此这里递归下降 OCTET STRING 再解析。
//
// 第二个判据是底层错误描述里的「unknown pbe algorithm」片段，
// 只在结构判据失效（容器结构本身不可解析）时作为补充。
//
// 该判定**不依赖口令**：容器用了旧版方案，即使口令正确也无法解密，
// 因此结论与口令是否正确无关。
func DetectLegacyPBE(der []byte, err error) bool {
	if len(der) > 0 && hasLegacyPBEAlgorithm(der, 0) {
		return true
	}
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unknown pbe algorithm")
}

// hasLegacyPBEAlgorithm 在 DER 结构里寻找 legacy PBE 的算法 OID。
func hasLegacyPBEAlgorithm(der []byte, depth int) bool {
	if depth > legacyPBEMaxDepth {
		return false
	}
	root, err := asn1.Parse(der)
	if err != nil {
		return false
	}
	return walkLegacyPBE(root, depth)
}

// walkLegacyPBE 遍历 ASN.1 树，寻找 legacy PBE 的算法 OID。
//
// OCTET STRING 的内容可能本身是一段 DER（PKCS#12 的 SafeContents 就是如此），
// 因此这里对其内容再解析一次并继续下降。
func walkLegacyPBE(node *asn1.Node, depth int) bool {
	if node == nil || depth > legacyPBEMaxDepth {
		return false
	}
	if node.Class == asn1.ClassUniversal && node.Number == asn1.TagOID {
		if legacyPBEAlgorithms[formatOID(node.Value)] {
			return true
		}
	}
	if node.Class == asn1.ClassUniversal && node.Number == asn1.TagOctetString {
		if inner, err := asn1.Parse(node.Value); err == nil {
			if walkLegacyPBE(inner, depth+1) {
				return true
			}
		}
	}
	for _, child := range node.Children {
		if walkLegacyPBE(child, depth+1) {
			return true
		}
	}
	return false
}

// toolerrUnsupportedLegacyPKCS12 构造「旧版 PKCS#12 加密方案不受支持」错误。
//
// 该错误码已登记（HTTP 400，无参数）：
// 中文「不支持的旧版 PKCS#12 加密方案」，
// 英文「unsupported legacy PKCS#12 encryption」。
func toolerrUnsupportedLegacyPKCS12() *toolerr.Error {
	return toolerr.New(toolerr.CodeUnsupportedPKCS12Legacy)
}
