// Package keys 实现密钥类工具。
//
// 本包**不**实现算法：只做「解码输入 → 校验字段 → 调用 pkisvc → 编码 DTO」。
//
// 所有密码学运算都经 pkisvc 转调 Tongsuo；本包**不得**直接 import tongsuo-go，
// 也**不得**用标准库 crypto/* 拼装密码学运算。
package keys

import (
	"encoding/base64"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 密钥输入格式（复用 tools 包的共享定义）。
const (
	// FormatAuto 自动识别。
	FormatAuto = tools.FormatAuto
	// FormatPEM 是 PEM 文本。
	FormatPEM = tools.FormatPEM
	// FormatDER 是 DER 二进制的 base64 表示。
	FormatDER = tools.FormatDER
)

// 私钥输出格式。
const (
	// PrivateFormatPKCS8 是 PKCS#8 私钥（默认）。
	PrivateFormatPKCS8 = pkisvc.FormatPKCS8
	// PrivateFormatPKCS1 是 PKCS#1 私钥（仅 RSA）。
	PrivateFormatPKCS1 = pkisvc.FormatPKCS1
)

// 公钥输出格式。
const (
	// PublicFormatSPKI 是 SubjectPublicKeyInfo 公钥（默认）。
	PublicFormatSPKI = pkisvc.FormatSPKI
	// PublicFormatPKCS1 是 PKCS#1 公钥。
	//
	// ⚠️ 底层库**不提供** PKCS#1 公钥的导出入口，本项目不自研兜底，
	// 因此该取值恒返回 UNSUPPORTED_FORMAT
	// （见 docs/upstream/tongsuo-go-issues.md I-14）。
	PublicFormatPKCS1 = pkisvc.FormatPKCS1
)

// KeyInput 是密钥输入（复用 tools 包的共享类型）。
type KeyInput = tools.KeyInput

// PEMOutput 是 PEM 形式的输出。
type PEMOutput struct {
	// PEM 是 PEM 文本。
	PEM string `json:"pem"`
	// DERBase64 是 DER 二进制的 base64 表示；仅目标格式为 der 时有值。
	DERBase64 string `json:"derBase64,omitempty"`
}

// DetectedInfo 是识别到的密钥元信息。
type DetectedInfo struct {
	// Algorithm 是算法标识。
	Algorithm string `json:"algorithm"`
	// Format 是识别到的编码（pkcs1 / pkcs8 / spki）。
	Format string `json:"format"`
	// Encrypted 报告是否为加密私钥。
	Encrypted bool `json:"encrypted"`
	// Bits 是 RSA 位数；非 RSA 为 0。
	Bits int `json:"bits"`
	// Curve 是曲线名；非椭圆曲线为空。
	Curve string `json:"curve"`
}

// 密钥参数族标识。
const (
	// ParamsTypeRSA 是 RSA 参数族。
	ParamsTypeRSA = "rsa"
	// ParamsTypeEC 是椭圆曲线参数族。
	ParamsTypeEC = "ec"
	// ParamsTypeRaw 是原始字节参数族。
	ParamsTypeRaw = "raw"
)

// KeyParamsOutput 是密钥参数的输出形态。
//
// 形如 `{ "type": "rsa", "rsa": { ... } }`：`type` 是参数族，
// 只有对应族的对象有值，其余字段省略。
//
// 私钥含私钥分量；公钥只含公开分量。
type KeyParamsOutput struct {
	// Type 是参数族：rsa / ec / raw。
	Type string `json:"type"`
	// RSA 是 RSA 参数；type 为 rsa 时有值。
	RSA *RSAParamsOutput `json:"rsa,omitempty"`
	// EC 是椭圆曲线参数；type 为 ec 时有值。
	EC *ECParamsOutput `json:"ec,omitempty"`
	// Raw 是原始字节参数；type 为 raw 时有值。
	Raw *RawParamsOutput `json:"raw,omitempty"`
}

// RSAParamsOutput 是 RSA 参数的输出形态。
//
// 公钥只含 n 与 e；私钥含全部分量。
type RSAParamsOutput struct {
	// N 是模数（十六进制）。
	N string `json:"n"`
	// E 是公钥指数（十六进制）。
	E string `json:"e"`
	// D 是私钥指数（十六进制）；公钥为空。
	D string `json:"d,omitempty"`
	// P 是素因子 p（十六进制）；公钥为空。
	P string `json:"p,omitempty"`
	// Q 是素因子 q（十六进制）；公钥为空。
	Q string `json:"q,omitempty"`
	// Dp 是 CRT 系数 d mod (p-1)（十六进制）；公钥为空。
	Dp string `json:"dp,omitempty"`
	// Dq 是 CRT 系数 d mod (q-1)（十六进制）；公钥为空。
	Dq string `json:"dq,omitempty"`
	// Qi 是 CRT 系数 q⁻¹ mod p（十六进制）；公钥为空。
	Qi string `json:"qi,omitempty"`
}

// ECParamsOutput 是椭圆曲线参数的输出形态。
//
// 坐标与私钥标量都是**定宽**十六进制（宽度由曲线决定）。
type ECParamsOutput struct {
	// Curve 是曲线名（P-256 / P-384 / P-521 / SM2）。
	Curve string `json:"curve"`
	// X 是公钥点 X 坐标（十六进制）。
	X string `json:"x"`
	// Y 是公钥点 Y 坐标（十六进制）。
	Y string `json:"y"`
	// D 是私钥标量（十六进制）；公钥为空。
	D string `json:"d,omitempty"`
}

// RawParamsOutput 是 Ed / X 系列原始字节参数的输出形态。
type RawParamsOutput struct {
	// Private 是原始私钥字节（十六进制）；公钥为空。
	Private string `json:"private,omitempty"`
	// Public 是原始公钥字节（十六进制）。
	Public string `json:"public"`
}

// encodeDER 把 DER 字节编码为 base64 文本。
func encodeDER(der []byte) string {
	return base64.StdEncoding.EncodeToString(der)
}

// encodePEM 把 PEM 字节按 UTF-8 文本返回。
func encodePEM(pemBytes []byte) string {
	return string(pemBytes)
}

// decodeInput 把传输层的输入解码为字节，并报告它是 PEM 还是 DER。
func decodeInput(in KeyInput) (data []byte, isPEM bool, err error) {
	return in.Resolve()
}
