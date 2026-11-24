package network

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestCertificateScoreImplicitTrust 覆盖「没有信任库」时的评分语义。
//
// 隐式信任意味着验签**没做**：那是「未检测」，
// 不能当成「不可信」把分数归零（E05）。
func TestCertificateScoreImplicitTrust(t *testing.T) {
	issues := make([]GradeIssue, 0, 4)
	score := certificateScore(ScanCertificate{
		ChainValid:     true,
		ImplicitTrust:  true,
		SanMatchesHost: true,
		DaysRemaining:  200,
		KeyAlgorithm:   "RSA",
		KeyBits:        2048,
	}, &issues)
	if score == 0 {
		t.Errorf("没有信任库时不应归零，实际 %d", score)
	}
	if len(issues) != 1 || issues[0].Id != "certNoTrustStore" {
		t.Fatalf("issues = %+v，期望一条 certNoTrustStore", issues)
	}
	if issues[0].Impact != "unknown" {
		t.Errorf("影响 = %s，期望 unknown", issues[0].Impact)
	}
}

// TestCertificateScoreUntrusted 覆盖真实验签失败：分数归零并记严重问题。
func TestCertificateScoreUntrusted(t *testing.T) {
	issues := make([]GradeIssue, 0, 4)
	score := certificateScore(ScanCertificate{
		ChainValid:     false,
		ImplicitTrust:  false,
		SanMatchesHost: true,
		DaysRemaining:  200,
		KeyAlgorithm:   "RSA",
		KeyBits:        2048,
	}, &issues)
	if score != 0 {
		t.Errorf("验签失败应归零，实际 %d", score)
	}
	if len(issues) != 1 || issues[0].Id != "certUntrusted" {
		t.Fatalf("issues = %+v，期望一条 certUntrusted", issues)
	}
}

// TestGradeCapsImplicitTrust 覆盖档位上限：隐式信任不封顶 T。
func TestGradeCapsImplicitTrust(t *testing.T) {
	implicit := &ScanResult{
		Certificate: ScanCertificate{ChainValid: true, ImplicitTrust: true},
	}
	issues := make([]GradeIssue, 0, 4)
	caps := gradeCaps(implicit, &issues)
	for _, cap := range caps {
		if cap == "untrusted" {
			t.Errorf("隐式信任不应封顶 untrusted，实际 caps = %v", caps)
		}
	}

	untrusted := &ScanResult{
		Certificate: ScanCertificate{ChainValid: false, ImplicitTrust: false},
	}
	issues = make([]GradeIssue, 0, 4)
	caps = gradeCaps(untrusted, &issues)
	if len(caps) == 0 || caps[0] != "untrusted" {
		t.Errorf("验签失败应封顶 untrusted，实际 caps = %v", caps)
	}
}

// TestGradeScanNoSkippedIssues 覆盖「没跑」不再混进 issues。
//
// 未启用的检查项由响应里的 checks 数组单独表达；
// issues 里不该再出现 skipped: 前缀的条目。
func TestGradeScanNoSkippedIssues(t *testing.T) {
	result := &ScanResult{
		Certificate: ScanCertificate{
			ChainValid:     true,
			Verified:       true,
			SanMatchesHost: true,
			DaysRemaining:  200,
			KeyAlgorithm:   "RSA",
			KeyBits:        2048,
		},
		Negotiated: ScanNegotiated{Cipher: "ECDHE-RSA-AES128-GCM-SHA256", KeyExchangeGroup: "X25519"},
		Protocols: []ProtocolResult{
			{Version: "TLS1.3", Supported: true},
		},
	}
	grade := gradeScan(result, map[string]bool{CheckCert: true, CheckProtocols: true})
	for _, issue := range grade.Issues {
		if strings.HasPrefix(issue.Id, "skipped:") {
			t.Errorf("issues 不应再包含 skipped: 条目，实际 %v", grade.Issues)
		}
	}
}

// TestCheckStatuses 覆盖检查项三态。
func TestCheckStatuses(t *testing.T) {
	statuses := checkStatuses(
		map[string]bool{CheckCert: true, CheckProtocols: false, CheckRevocation: true},
		map[string]string{CheckRevocation: "noRevocationUrl"},
	)
	byID := make(map[string]CheckStatus, len(statuses))
	for _, item := range statuses {
		byID[item.ID] = item
	}
	if byID[CheckCert].Status != CheckStatusRan {
		t.Errorf("cert 状态 = %s，期望 ran", byID[CheckCert].Status)
	}
	if byID[CheckProtocols].Status != CheckStatusSkipped {
		t.Errorf("protocols 状态 = %s，期望 skipped", byID[CheckProtocols].Status)
	}
	if byID[CheckRevocation].Status != CheckStatusUnsupported {
		t.Errorf("revocation 状态 = %s，期望 unsupported", byID[CheckRevocation].Status)
	}
	if byID[CheckRevocation].Reason != "noRevocationUrl" {
		t.Errorf("revocation 原因 = %s", byID[CheckRevocation].Reason)
	}
}

// TestValidateScanOptionsTrustedRoots 覆盖显式信任根的长度上限。
func TestValidateScanOptionsTrustedRoots(t *testing.T) {
	opts := ScanOptions{Host: "example.com", Port: 443}
	if err := ValidateScanOptions(&opts); err != nil {
		t.Fatalf("合法参数被拒：%v", err)
	}

	opts.TrustedRoots = []byte(strings.Repeat("a", maxTrustedRootsBytes+1))
	err := ValidateScanOptions(&opts)
	if err == nil {
		t.Fatal("超长信任根应被拒")
	}
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestParseRootBundleInvalid 覆盖非法 PEM：解析不出证书时返回空列表。
func TestParseRootBundleInvalid(t *testing.T) {
	roots, closeRoots := parseRootBundle([]byte("not a pem"))
	defer closeRoots()
	if len(roots) != 0 {
		t.Errorf("非法 PEM 不应解析出证书，实际 %d 张", len(roots))
	}
}

// TestTrustSummaryImplicit 覆盖信任来源的判定。
//
// 容器里通常有系统信任库，因此只断言「来源与计数自洽」：
// 有根 → system 且计数大于 0；没根 → implicit 且计数为 0。
func TestTrustSummaryImplicit(t *testing.T) {
	source, count := trustSummary(nil)
	switch source {
	case TrustSourceSystem:
		if count == 0 {
			t.Errorf("系统信任来源的计数不应为 0")
		}
	case TrustSourceImplicit:
		if count != 0 {
			t.Errorf("隐式信任的计数应为 0，实际 %d", count)
		}
	default:
		t.Errorf("信任来源 = %s", source)
	}
}
