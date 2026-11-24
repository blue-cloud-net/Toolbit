package pki

import (
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 链连接的判定依据。
//
// 依据是**可本地化的稳定码**：前端按码取文案，不解析自由文本。
const (
	// linkBasisNameSignature 表示名字哈希与签名都成立。
	linkBasisNameSignature = "name+signature"
	// linkBasisName 表示只有名字哈希成立。
	linkBasisName = "name"
	// linkBasisSignature 表示只有签名成立。
	linkBasisSignature = "signature"
	// linkBasisNone 表示两者都不成立。
	linkBasisNone = "none"
)

// linkVerdict 是主链上一对相邻证书（子 → 父）的连接结论。
type linkVerdict struct {
	// Basis 是该连接实际成立的判定依据。
	Basis string
	// NameLinked 报告子证书的签发者与父证书的主题是否一致。
	NameLinked bool
	// SignatureVerified 报告子证书的签名能否被父证书的公钥验证。
	SignatureVerified bool
	// Reason 是验签失败的稳定码；两项都通过时为空。
	Reason string
	// Ok 报告这一对是否完全成立。
	Ok bool
}

// mainChainView 是一次主链拆解的结果。
type mainChainView struct {
	// Certs 是主链（叶 → 根）的证书句柄。
	Certs []*pkisvc.Certificate
	// PEM 是主链的 PEM 文本（叶 → 根，逐块拼接）。
	PEM string
}

// mainChain 拆出主链（叶 → 根）。
//
// 主链之外的「多余证书」（无法接入链的那些）被排除：
// 把无关证书算进连接会让结论变得不可解释。
//
// 句柄取自 SplitChain；排序结果里的证书与句柄一一对应
// （SplitChain 只会跳过空句柄），数量对不上说明链结构异常，
// 直接报错而不是给出一个可疑的结论。
func mainChain(info *pkisvc.ChainInfo) (mainChainView, error) {
	if info == nil || len(info.Chain) == 0 {
		return mainChainView{}, toolerr.Newf(toolerr.CodeInvalidCert, map[string]any{
			"reason": "empty certificate chain",
		})
	}

	mainLen := 0
	for _, item := range info.Chain {
		if item.Role == pkisvc.ChainRoleUnlinked {
			break
		}
		mainLen++
	}

	leaf, rest := pkisvc.SplitChain(info)
	if leaf == nil || len(rest)+1 != len(info.Chain) {
		return mainChainView{}, toolerr.Newf(toolerr.CodeInvalidCert, map[string]any{
			"reason": "inconsistent certificate chain",
		})
	}

	certs := make([]*pkisvc.Certificate, 0, mainLen)
	certs = append(certs, leaf)
	certs = append(certs, rest[:mainLen-1]...)

	blocks := make([]string, 0, mainLen)
	for _, item := range info.Chain[:mainLen] {
		blocks = append(blocks, item.PEM)
	}

	return mainChainView{Certs: certs, PEM: joinChainPem(blocks)}, nil
}

// verifyChainLinks 逐对验证主链上相邻证书的连接。
//
// 返回的切片长度 = 主链长度 - 1：第 i 项描述第 i+1 张与第 i 张的连接
// （第 i 张是子，第 i+1 张是父）。
//
// 验签失败是**业务结果**：不报错，只把结论带出去。
func verifyChainLinks(certs []*pkisvc.Certificate) ([]linkVerdict, error) {
	out := make([]linkVerdict, 0, len(certs))
	for i := 0; i+1 < len(certs); i++ {
		res, err := pkisvc.VerifyLink(certs[i], certs[i+1])
		if err != nil {
			return nil, err
		}
		out = append(out, linkVerdictOf(res))
	}
	return out, nil
}

// linkVerdictOf 把服务层的连接结论转成内部形态。
func linkVerdictOf(res pkisvc.LinkResult) linkVerdict {
	verdict := linkVerdict{
		NameLinked:        res.NameLinked,
		SignatureVerified: res.SignatureVerified,
		Reason:            res.Reason,
	}
	switch {
	case res.NameLinked && res.SignatureVerified:
		verdict.Basis = linkBasisNameSignature
		verdict.Ok = true
	case res.NameLinked:
		verdict.Basis = linkBasisName
	case res.SignatureVerified:
		verdict.Basis = linkBasisSignature
	default:
		verdict.Basis = linkBasisNone
	}
	return verdict
}

// chainLinkBasis 给出整条链的连接判定依据。
//
// 链上所有相邻连接都按「名字哈希 + 签名」判定通过时，依据是 name+signature；
// 存在连接但没能判定通过时，依据是**第一条未通过**的连接实际成立的那一项
// （name / signature / none）；
// 链上只有一张证书（没有任何连接）时为空字符串。
func chainLinkBasis(links []linkVerdict) string {
	if len(links) == 0 {
		return ""
	}
	for _, link := range links {
		if !link.Ok {
			return link.Basis
		}
	}
	return linkBasisNameSignature
}

// signaturesVerifiedCount 数出验签通过的连接数。
func signaturesVerifiedCount(links []linkVerdict) int {
	count := 0
	for _, link := range links {
		if link.SignatureVerified {
			count++
		}
	}
	return count
}

// linksVerified 报告链上所有相邻连接是否都成立。
//
// 没有可判定的连接时为假：**没验过不等于验过了**。
func linksVerified(links []linkVerdict) bool {
	if len(links) == 0 {
		return false
	}
	for _, link := range links {
		if !link.Ok {
			return false
		}
	}
	return true
}

// joinChainPem 把 PEM 文本块拼成一份链文件。
//
// 每块去掉首尾空白后以换行结尾，整体以换行收尾。
func joinChainPem(blocks []string) string {
	var builder strings.Builder
	for _, block := range blocks {
		text := strings.TrimSpace(block)
		if text == "" {
			continue
		}
		builder.WriteString(text)
		builder.WriteString("\n")
	}
	return builder.String()
}
