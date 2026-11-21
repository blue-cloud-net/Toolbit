package pkisvc

import (
	"encoding/hex"
	"math/big"

	"github.com/blue-cloud-net/tongsuo-go/asym"
	"github.com/blue-cloud-net/tongsuo-go/digest"
)

// KeyInfo 是密钥的公开元信息快照。
//
// 它是 pkisvc 对外的**唯一**元信息出口：本包的公开签名不出现
// tongsuo-go 的类型，因此上层拿不到底层库的 `*big.Int` 等结构。
type KeyInfo struct {
	// Algorithm 是算法标识（RSA / SM2 / EC / Ed25519 / Ed448 / X25519 / X448）。
	Algorithm string
	// KeyType 是密钥类型（private / public）。
	KeyType string
	// Format 是识别到的编码（pkcs1 / pkcs8 / spki）；仅 Inspect 填充。
	Format string
	// Encrypted 报告是否为加密私钥；仅 Inspect 填充。
	Encrypted bool
	// Bits 是 RSA 密钥位数；非 RSA 为 0。
	Bits int
	// Curve 是曲线名（P-256 / P-384 / P-521 / SM2）；非椭圆曲线为空。
	Curve string
	// FingerprintSHA256 是公钥 SPKI DER 的 SHA-256 指纹（小写十六进制）。
	FingerprintSHA256 string
	// RSA 是 RSA 参数；算法为 RSA 时有值。
	//
	// 私钥含全部分量（n / e / d / p / q / dp / dq / qi）；
	// 公钥只含公开分量（n / e），私钥分量为空。
	RSA *RSAParams
	// EC 是椭圆曲线参数；算法为 EC / SM2 时有值。
	//
	// 私钥含私钥标量 d；公钥只含公开分量（曲线名与公钥点 x / y）。
	EC *ECParams
	// Raw 是原始字节参数；算法为 Ed25519 / Ed448 / X25519 / X448 时有值。
	//
	// 私钥含原始私钥字节（种子 / 标量）；公钥只含原始公钥字节。
	Raw *RawParams
}

// RSAParams 是 RSA 密钥的参数视图。
//
// 各值都是**小写十六进制**（不带 0x 前缀），便于与 `openssl` 的输出对照。
// 私钥视图含全部分量；公钥视图只含公开分量（模数与公钥指数）。
type RSAParams struct {
	// N 是模数。
	N string
	// E 是公钥指数。
	E string
	// D 是私钥指数。
	D string
	// P 是素因子 p。
	P string
	// Q 是素因子 q。
	Q string
	// Dp 是 CRT 系数 d mod (p-1)。
	Dp string
	// Dq 是 CRT 系数 d mod (q-1)。
	Dq string
	// Qi 是 CRT 系数 q⁻¹ mod p。
	Qi string
}

// ECParams 是椭圆曲线密钥的参数视图。
//
// 坐标与私钥标量都是**定宽小写十六进制**（宽度由曲线决定），
// 与 `openssl ec -text` 的呈现一致，便于逐字节对照。
type ECParams struct {
	// Curve 是曲线名（P-256 / P-384 / P-521 / SM2）。
	Curve string
	// X 是公钥点 X 坐标（十六进制）。
	X string
	// Y 是公钥点 Y 坐标（十六进制）。
	Y string
	// D 是私钥标量（十六进制）；公钥视图为空。
	D string
}

// RawParams 是 Ed / X 系列的原始字节参数视图。
//
// 这类算法没有可分解的数值分量，参数就是原始字节。
type RawParams struct {
	// Private 是原始私钥字节（十六进制）；公钥视图为空。
	Private string
	// Public 是原始公钥字节（十六进制）。
	Public string
}

// describeKey 读取私钥的元信息。
func describeKey(priv *PrivateKey) (*KeyInfo, error) {
	if priv == nil || priv.key == nil {
		return nil, toolerrInvalidKey("key already closed")
	}
	params, err := asym.Params(priv.key)
	if err != nil {
		return nil, MapError(err)
	}

	info := &KeyInfo{
		Algorithm: priv.Algorithm(),
		KeyType:   KeyTypePrivate,
	}
	if params != nil {
		info.Bits = rsaBits(params)
		info.Curve = curveFromUpstream(params.Curve)
		switch params.Type {
		case "RSA":
			info.RSA = &RSAParams{
				N:  hexInt(params.N),
				E:  hexInt(params.E),
				D:  hexInt(params.D),
				P:  hexInt(params.P),
				Q:  hexInt(params.Q),
				Dp: hexInt(params.Dmp1),
				Dq: hexInt(params.Dmq1),
				Qi: hexInt(params.Iqmp),
			}
		case "EC", "SM2":
			size := curveFieldSize(params.Curve)
			info.EC = &ECParams{
				Curve: info.Curve,
				X:     hexFixed(params.X, size),
				Y:     hexFixed(params.Y, size),
				D:     hexFixed(params.D, size),
			}
		}
	}

	if isRawAlgorithm(info.Algorithm) {
		raw, err := rawParamsOfPrivate(priv)
		if err != nil {
			return nil, err
		}
		info.Raw = raw
	}

	fp, err := publicFingerprint(priv)
	if err != nil {
		return nil, err
	}
	info.FingerprintSHA256 = fp

	return info, nil
}

// describePublicKey 读取公钥的元信息。
func describePublicKey(pub *PublicKey) (*KeyInfo, error) {
	if pub == nil || pub.key == nil {
		return nil, toolerrInvalidKey("key already closed")
	}
	params, err := asym.Params(pub.key)
	if err != nil {
		return nil, MapError(err)
	}

	info := &KeyInfo{
		Algorithm: pub.Algorithm(),
		KeyType:   KeyTypePublic,
	}
	if params != nil {
		info.Bits = rsaBits(params)
		info.Curve = curveFromUpstream(params.Curve)
		switch params.Type {
		case "RSA":
			info.RSA = &RSAParams{
				N: hexInt(params.N),
				E: hexInt(params.E),
			}
		case "EC", "SM2":
			size := curveFieldSize(params.Curve)
			info.EC = &ECParams{
				Curve: info.Curve,
				X:     hexFixed(params.X, size),
				Y:     hexFixed(params.Y, size),
			}
		}
	}

	if isRawAlgorithm(info.Algorithm) {
		raw, err := pub.RawBytes()
		if err != nil {
			return nil, err
		}
		info.Raw = &RawParams{Public: raw}
	}

	fp, err := publicFingerprintFromPEM(mustPublicPEM(pub))
	if err != nil {
		return nil, err
	}
	info.FingerprintSHA256 = fp

	return info, nil
}

// publicFingerprint 计算私钥配对公钥的指纹。
func publicFingerprint(priv *PrivateKey) (string, error) {
	pemBytes, err := priv.MarshalPublicKeyPEM()
	if err != nil {
		return "", err
	}
	return publicFingerprintFromPEM(pemBytes)
}

// publicFingerprintFromPEM 计算 SPKI PEM 的 SHA-256 指纹。
//
// 指纹算在 **SPKI DER** 上：它只依赖公钥，因此私钥与它的公钥指纹相同，
// 可直接用来判断「是不是同一把钥匙」。
func publicFingerprintFromPEM(pemBytes []byte) (string, error) {
	der, err := pemToDER(pemBytes)
	if err != nil {
		return "", err
	}
	sum, err := digest.Sum("SHA256", der)
	if err != nil {
		return "", MapError(err)
	}
	return hex.EncodeToString(sum), nil
}

// mustPublicPEM 导出公钥 PEM；失败时返回空切片。
//
// 调用方（describePublicKey）已经确认公钥句柄有效，
// 因此这里的失败只可能是底层导出异常，交给上层按空值处理。
func mustPublicPEM(pub *PublicKey) []byte {
	out, err := pub.MarshalPEM()
	if err != nil {
		return nil
	}
	return out
}

// rsaBits 计算 RSA 密钥位数；非 RSA 返回 0。
func rsaBits(params *asym.KeyParams) int {
	if params == nil || params.Type != "RSA" || params.N == nil {
		return 0
	}
	return params.N.BitLen()
}

// hexInt 把大整数渲染为小写十六进制；nil 返回空串。
func hexInt(v *big.Int) string {
	if v == nil {
		return ""
	}
	return v.Text(16)
}

// hexFixed 把大整数渲染为**定宽**小写十六进制。
//
// width 是字节宽度；0 表示按自然长度输出（与 hexInt 一致）。
// 定宽是为了让 EC 坐标的字节长度可判定（宽度不足时左侧补零）。
func hexFixed(v *big.Int, width int) string {
	if v == nil {
		return ""
	}
	if width <= 0 {
		return v.Text(16)
	}
	raw := v.Bytes()
	if len(raw) > width {
		return v.Text(16)
	}
	buf := make([]byte, width)
	copy(buf[width-len(raw):], raw)
	return hex.EncodeToString(buf)
}

// curveFieldSize 返回曲线域的字节长度；未知曲线返回 0。
//
// 同时接受对外友好名与底层库的 OpenSSL 曲线名。
func curveFieldSize(curve string) int {
	switch curve {
	case CurveP256, CurveSM2, "prime256v1", "sm2p256v1":
		return 32
	case CurveP384, "secp384r1":
		return 48
	case CurveP521, "secp521r1":
		return 66
	default:
		return 0
	}
}

// isRawAlgorithm 判断算法是否以原始字节表达参数。
func isRawAlgorithm(alg string) bool {
	switch alg {
	case AlgEd25519, AlgEd448, AlgX25519, AlgX448:
		return true
	default:
		return false
	}
}

// rawParamsOfPrivate 读取 Ed / X 私钥的原始字节参数。
//
// 私钥侧给原始私钥字节（种子 / 标量），公钥侧由私钥派生后取原始公钥字节。
func rawParamsOfPrivate(priv *PrivateKey) (*RawParams, error) {
	seed, err := priv.RawBytes()
	if err != nil {
		return nil, err
	}
	out := &RawParams{Private: seed}

	pub, err := PublicKeyFromPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	defer func() { _ = pub.Close() }()

	raw, err := pub.RawBytes()
	if err != nil {
		return nil, err
	}
	out.Public = raw
	return out, nil
}

// DescribePrivateKey 读取私钥句柄的元信息。
//
// 供「已经持有句柄」的调用方（如签发流程）使用：
// 与 Inspect 的区别是**不**重新解析输入，因此不会多持有一个句柄。
func DescribePrivateKey(priv *PrivateKey) (*KeyInfo, error) {
	if priv == nil || priv.key == nil {
		return nil, toolerrInvalidKey("key already closed")
	}
	return describeKey(priv)
}

// DescribePublicKey 读取公钥句柄的元信息。
//
// 供「已经持有句柄」的调用方使用：与 Inspect 的区别是**不**重新解析输入。
func DescribePublicKey(pub *PublicKey) (*KeyInfo, error) {
	info, err := describePublicKey(pub)
	if err != nil {
		return nil, err
	}
	return info, nil
}
