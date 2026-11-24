package cryptosvc

import (
	"github.com/blue-cloud-net/tongsuo-go/asym"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// JWS 签名表示转换。
//
// JWS（RFC 7515）的 ECDSA 签名是 r‖s 拼接的**裸**格式，
// 而底层 ECDSA 验签要求 ASN.1 DER 编码（`SEQUENCE { INTEGER r, INTEGER s }`）。
// 两者只差一层**表示**格式：转换转调上游 `asym.FormatSignature`，
// 不在 Toolbit 侧自行拼装签名编码（AGENTS.md §4.15）。
//
// 适用范围仅 SM2 与 ECDSA：RSA 的签名本身就是裸字节串，
// Ed25519 / Ed448 恒为定长裸签名，两者都不适用这组转换。

// JWS 签名的表示形式。
const (
	// JWSSignatureDER 是 ASN.1 DER 编码（底层验签要求的格式）。
	JWSSignatureDER = "der"
	// JWSSignatureRaw 是定长裸 r‖s（JWS 的标准格式）。
	JWSSignatureRaw = "raw"
)

// ConvertJWSSignature 在 JWS 签名的 "der" 与 "raw" 表示之间转换。
//
// from / to 取 JWSSignatureDER 或 JWSSignatureRaw。
// width 是**每个分量**的字节数（P-256 = 32）：
// 从 "der" 转 "raw" 时必须显式给出（DER 不携带曲线信息，无法推断）；
// 从 "raw" 转 "der" 时传 0 表示按入参长度的一半推断。
//
// 签名表示非法时返回 SIGNATURE_INVALID（结构非法的结论，不是请求错误）。
func ConvertJWSSignature(sig []byte, from, to string, width int) ([]byte, error) {
	out, err := asym.FormatSignature(sig, from, to, width)
	if err != nil {
		return nil, toolerr.Newf(toolerr.CodeSignatureInvalid, map[string]any{
			"field": "signature",
			"from":  from,
			"to":    to,
		})
	}
	return out, nil
}

// JWSRawSignatureToDER 把 JWS 的裸 r‖s 签名转成底层验签要求的 DER 编码。
//
// 已经是 DER 的签名原样返回（兼容少数实现直接给出 DER 的令牌）。
// 裸签名按左右各半推断分量宽度（P-256：64 字节 → 32 + 32）。
//
// 签名为空或不是合法的裸签名时返回 SIGNATURE_INVALID。
func JWSRawSignatureToDER(sig []byte) ([]byte, error) {
	if len(sig) == 0 {
		return nil, toolerr.Newf(toolerr.CodeSignatureInvalid, map[string]any{
			"field": "signature",
		})
	}
	// 已经是 DER（SEQUENCE）时原样返回。
	if _, _, err := asym.SignatureParts(sig); err == nil {
		return sig, nil
	}
	return ConvertJWSSignature(sig, JWSSignatureRaw, JWSSignatureDER, 0)
}

// JWSDERSignatureToRaw 把 DER 签名转成定长裸 r‖s。
//
// width 是**每个分量**的字节数（P-256 = 32）：
// DER 不携带曲线信息，必须由调用方给出。
func JWSDERSignatureToRaw(sig []byte, width int) ([]byte, error) {
	return ConvertJWSSignature(sig, JWSSignatureDER, JWSSignatureRaw, width)
}
