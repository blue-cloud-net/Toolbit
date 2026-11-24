package pkisvc

import (
	"encoding/pem"
)

// RoundTripResult 是「转换后回读校验」的结果。
//
// 回读校验回答的问题是：**转换有没有改变密钥本身**。
// 判据取公钥 SPKI 指纹——私钥与其配对公钥的指纹相同，
// 因此私钥与公钥之间的转换同样适用。
type RoundTripResult struct {
	// OK 报告回读产物的公钥指纹是否与源密钥一致。
	OK bool
	// Format 是回读时识别到的产物编码（pkcs1 / pkcs8 / spki）。
	//
	// 产物无法回读时为空。
	Format string
	// FingerprintSHA256 是回读产物的公钥 SPKI 指纹（小写十六进制）。
	//
	// 产物无法回读时为空。
	FingerprintSHA256 string
}

// ConvertRoundTrip 转换密钥，并对产物做**回读校验**。
//
// 回读 = 把产物当作**新输入**重新解析，再比对公钥指纹：
// 指纹一致说明转换只换了封装，没有换钥匙。
//
// 回读不通过**不会**让转换失败：产物本身已经成形，
// 回读结论作为附加信号返回，由调用方决定如何呈现。
func ConvertRoundTrip(opts ConvertOptions) (*ConvertResult, *RoundTripResult, error) {
	converted, err := Convert(opts)
	if err != nil {
		return nil, nil, err
	}
	return converted, VerifyRoundTrip(converted, opts.Passphrase), nil
}

// VerifyRoundTrip 对已转换的产物做回读校验。
//
// 产物无法回读时返回 ok=false 的结果（不是错误）：
// 「产物读不回来」本身就是校验结论的一部分。
func VerifyRoundTrip(converted *ConvertResult, passphrase string) *RoundTripResult {
	result := &RoundTripResult{}
	if converted == nil {
		return result
	}
	info, err := reparseProduct(converted, passphrase)
	if err != nil {
		return result
	}
	result.Format = info.Format
	result.FingerprintSHA256 = info.FingerprintSHA256
	result.OK = info.FingerprintSHA256 != "" && info.FingerprintSHA256 == converted.FingerprintSHA256
	return result
}

// reparseProduct 把转换产物当作新输入重新解析。
//
// DER 产物本身不带标签，这里按产物的密钥类型与编码补上 PEM 标签后再解析；
// 标签缺失会让「加密私钥的 DER」读不回来
// （DER 试加载候选表里没有 ENCRYPTED PRIVATE KEY）。
func reparseProduct(converted *ConvertResult, passphrase string) (*KeyInfo, error) {
	if len(converted.DER) > 0 {
		wrapped := pem.EncodeToMemory(&pem.Block{
			Type:  productLabel(converted),
			Bytes: converted.DER,
		})
		info, _, err := Inspect(wrapped, true, passphrase)
		return info, err
	}
	if len(converted.PEM) > 0 {
		info, _, err := Inspect(converted.PEM, true, passphrase)
		return info, err
	}
	return nil, toolerrInvalidKey("converted key is empty")
}

// productLabel 给出 DER 产物的 PEM 标签。
func productLabel(converted *ConvertResult) string {
	if converted.KeyType == KeyTypePublic {
		return "PUBLIC KEY"
	}
	if converted.Encrypted {
		return "ENCRYPTED PRIVATE KEY"
	}
	if converted.Format == FormatPKCS1 {
		return "RSA PRIVATE KEY"
	}
	return "PRIVATE KEY"
}
