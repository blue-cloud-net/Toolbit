package pkisvc

import (
	"strconv"
	"strings"

	"github.com/blue-cloud-net/tongsuo-go/asn1"
	"github.com/blue-cloud-net/tongsuo-go/x509"
)

// csrKeyUsageNames 是 RFC 5280 §4.2.1.3 的 9 个密钥用途位名。
//
// 位序低→高依次对应：digitalSignature、nonRepudiation、keyEncipherment、
// dataEncipherment、keyAgreement、keyCertSign、cRLSign、encipherOnly、
// decipherOnly。
var csrKeyUsageNames = []string{
	"digitalSignature",
	"nonRepudiation",
	"keyEncipherment",
	"dataEncipherment",
	"keyAgreement",
	"keyCertSign",
	"cRLSign",
	"encipherOnly",
	"decipherOnly",
}

// ekuOIDShortNames 是扩展密钥用途的点分 OID → 短名映射。
//
// 只收录 CA 生态里常见的用途；其余 OID 直接以点分形式呈现
// （与上游 `Certificate.ExtendedKeyUsage()` 的行为一致）。
var ekuOIDShortNames = map[string]string{
	"1.3.6.1.5.5.7.3.1":  "serverAuth",
	"1.3.6.1.5.5.7.3.2":  "clientAuth",
	"1.3.6.1.5.5.7.3.3":  "codeSigning",
	"1.3.6.1.5.5.7.3.4":  "emailProtection",
	"1.3.6.1.5.5.7.3.5":  "ipsecEndSystem",
	"1.3.6.1.5.5.7.3.6":  "ipsecTunnel",
	"1.3.6.1.5.5.7.3.7":  "ipsecUser",
	"1.3.6.1.5.5.7.3.8":  "timeStamping",
	"1.3.6.1.5.5.7.3.9":  "OCSPSigning",
	"1.3.6.1.5.5.7.3.10": "dvcs",
}

// CSRKeyUsage 返回 CSR 请求扩展里的密钥用途位名（按位序）。
//
// CSR 侧上游**没有** KeyUsage() 方法（只有 Certificate 有），
// 因此这里自己从扩展的 DER 值解析。
//
// 没有该扩展时返回空切片。
func CSRKeyUsage(extensions []x509.Extension) []string {
	for _, ext := range extensions {
		if ext.OID != oidKeyUsage && ext.Field != "keyUsage" {
			continue
		}
		return keyUsageFromDER(ext.Data)
	}
	return []string{}
}

// keyUsageFromDER 从 keyUsage 扩展的 DER 值解出位名。
//
// DER 值是 BIT STRING：首字节是最后一个字节的未用位数，其后是位数据
// （高位在前）。解不出时返回空切片。
func keyUsageFromDER(der []byte) []string {
	root, err := asn1.Parse(der)
	if err != nil || root.Number != asn1.TagBitString {
		return []string{}
	}
	// content 的首字节是未用位数，位数据从第二个字节开始。
	if len(root.Value) < 2 {
		return []string{}
	}
	bits := root.Value[1:]

	out := make([]string, 0, len(csrKeyUsageNames))
	for i, name := range csrKeyUsageNames {
		byteIndex := i / 8
		if byteIndex >= len(bits) {
			break
		}
		// 位序从最高位开始：0 位是 digitalSignature。
		mask := byte(1) << (7 - uint(i%8))
		if bits[byteIndex]&mask != 0 {
			out = append(out, name)
		}
	}
	return out
}

// CSRExtKeyUsage 返回 CSR 请求扩展里的扩展密钥用途（短名或点分 OID）。
//
// CSR 侧上游**没有** ExtendedKeyUsage() 方法，因此自己从 DER 解析。
//
// 没有该扩展时返回空切片。
func CSRExtKeyUsage(extensions []x509.Extension) []string {
	for _, ext := range extensions {
		if ext.OID != oidExtKeyUsage && ext.Field != "extendedKeyUsage" {
			continue
		}
		return extKeyUsageFromDER(ext.Data)
	}
	return []string{}
}

// extKeyUsageFromDER 从 extendedKeyUsage 扩展的 DER 值解出用途列表。
//
// DER 值是 SEQUENCE OF OBJECT IDENTIFIER；解不出时返回空切片。
func extKeyUsageFromDER(der []byte) []string {
	root, err := asn1.Parse(der)
	if err != nil || root.Number != asn1.TagSequence {
		return []string{}
	}

	out := make([]string, 0, len(root.Children))
	for _, child := range root.Children {
		if child.Number != asn1.TagOID {
			continue
		}
		oid := formatOID(child.Value)
		if name, ok := ekuOIDShortNames[oid]; ok {
			out = append(out, name)
			continue
		}
		if name, ok := ekuOIDNames[oid]; ok {
			out = append(out, name)
			continue
		}
		out = append(out, oid)
	}
	return out
}

// CSRBasicConstraints 返回 CSR 请求扩展里的基本约束。
//
// present 报告是否存在该扩展；pathLen 在扩展未声明路径长度时为 -1。
func CSRBasicConstraints(extensions []x509.Extension) (isCA bool, pathLen int, present bool) {
	for _, ext := range extensions {
		if ext.OID != oidBasicConstraints && ext.Field != "basicConstraints" {
			continue
		}
		ca, len, ok := basicConstraintsFromDER(ext.Data)
		return ca, len, ok
	}
	return false, -1, false
}

// basicConstraintsFromDER 从 basicConstraints 扩展的 DER 值解出约束。
//
// DER 值是 SEQUENCE { BOOLEAN ca DEFAULT FALSE, INTEGER pathLen OPTIONAL }。
func basicConstraintsFromDER(der []byte) (bool, int, bool) {
	root, err := asn1.Parse(der)
	if err != nil || root.Number != asn1.TagSequence {
		return false, -1, false
	}

	isCA := false
	pathLen := -1
	for _, child := range root.Children {
		switch child.Number {
		case asn1.TagBoolean:
			isCA = len(child.Value) > 0 && child.Value[0] != 0
		case asn1.TagInteger:
			pathLen = intFromDERInteger(child.Value)
		}
	}
	return isCA, pathLen, true
}

// intFromDERInteger 把 DER INTEGER 的内容字节解成 int。
//
// 只处理非负且在 int 范围内的值；其余返回 0。
func intFromDERInteger(value []byte) int {
	if len(value) == 0 {
		return 0
	}
	out := 0
	for _, b := range value {
		out = out<<8 | int(b)
	}
	return out
}

// BasicConstraintsInfo 是 basicConstraints 扩展的元信息。
type BasicConstraintsInfo struct {
	// IsCA 报告是否为 CA。
	IsCA bool `json:"isCa"`
	// PathLen 是路径长度约束；-1 表示未声明。
	PathLen int `json:"pathLen"`
}

// basicConstraintsInfoOf 从扩展列表里读取 basicConstraints。
//
// 扩展不存在时返回 nil。
func basicConstraintsInfoOf(extensions []x509.Extension) *BasicConstraintsInfo {
	isCA, pathLen, present := CSRBasicConstraints(extensions)
	if !present {
		return nil
	}
	return &BasicConstraintsInfo{IsCA: isCA, PathLen: pathLen}
}

// basicConstraintsValue 渲染 basicConstraints 的扩展配置串。
//
// 形如 `critical,CA:true,pathlen:0`；critical 只在 IsCA 为真时带上
// （与上游 `AddBasicConstraints` 的行为一致）。
//
// pathLen 为负时**不**写 pathlen（不声明路径长度约束）。
func basicConstraintsValue(opts *BasicConstraintsOption) string {
	if opts == nil {
		return ""
	}
	parts := make([]string, 0, 3)
	if opts.IsCA {
		parts = append(parts, "critical")
	}
	if opts.IsCA {
		parts = append(parts, "CA:true")
	} else {
		parts = append(parts, "CA:false")
	}
	if opts.PathLen >= 0 {
		parts = append(parts, "pathlen:"+strconv.Itoa(opts.PathLen))
	}
	return strings.Join(parts, ",")
}
