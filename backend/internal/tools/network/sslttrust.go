package network

import (
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
)

// 信任来源。
const (
	// TrustSourceSystem 表示用系统信任库完成验签。
	TrustSourceSystem = "system"
	// TrustSourceUser 表示用调用方显式提供的信任根完成验签。
	TrustSourceUser = "user"
	// TrustSourceImplicit 表示**没有**可用信任库，验签退化为「链内自洽」。
	//
	// 这不是「不可信」，而是「没检测」：评级不能因此封顶。
	TrustSourceImplicit = "implicit"
)

// 检查项状态。
const (
	// CheckStatusRan 表示检查项已执行。
	CheckStatusRan = "ran"
	// CheckStatusSkipped 表示检查项按参数未启用。
	CheckStatusSkipped = "skipped"
	// CheckStatusUnsupported 表示检查项在当前目标上无法执行。
	CheckStatusUnsupported = "unsupported"
)

// TrustInfo 说明本次验签用的是哪套信任根。
type TrustInfo struct {
	// Source 是信任来源：system / user / implicit。
	Source string `json:"source"`
	// RootCount 是参与验签的信任根数量。
	RootCount int `json:"rootCount"`
}

// CheckStatus 是单个检查项的结论。
//
// 它取代了旧做法——把「没跑」塞进 issues 并用 `skipped:` 前缀冒充：
// 「没检测」要能被明确读出来，而不是混在问题清单里。
type CheckStatus struct {
	// ID 是检查项 id。
	ID string `json:"id"`
	// Status 是状态：ran / skipped / unsupported。
	Status string `json:"status"`
	// Reason 是无法执行的原因（稳定码）；状态为 ran 时为空。
	Reason string `json:"reason,omitempty"`
}

// parseRootBundle 把 PEM 文本解析成信任根列表。
//
// 第二个返回值是释放函数：证书句柄必须显式释放（AGENTS.md §4.7）。
func parseRootBundle(data []byte) ([]*pkisvc.Certificate, func()) {
	noop := func() {}
	if len(data) == 0 {
		return nil, noop
	}
	parsed, err := pkisvc.ParseCertificates(data, true)
	if err == nil && len(parsed) > 0 {
		return parsed, func() { closeCertificates(parsed) }
	}
	// 单文件解析失败时逐张尝试，容忍个别条目的格式差异。
	certs := make([]*pkisvc.Certificate, 0, 8)
	for _, block := range splitPEMBlocks(data) {
		cert, loadErr := pkisvc.LoadCertificate(block, true)
		if loadErr != nil {
			continue
		}
		certs = append(certs, cert)
	}
	if len(certs) == 0 {
		return nil, noop
	}
	return certs, func() { closeCertificates(certs) }
}

// trustRoots 取出本次验签要用的信任根。
//
// 显式提供的信任根**替代**系统信任库；没提供时用系统信任库。
//
// 返回的第二个值是释放函数。
func trustRoots(userRoots []byte) ([]*pkisvc.Certificate, func()) {
	if len(userRoots) > 0 {
		return parseRootBundle(userRoots)
	}
	return systemRoots()
}

// trustSummary 给出信任来源与信任根数量。
//
// 它只读系统信任库的文件，**不做**密码学运算；
// 显式提供的信任根优先计数。
func trustSummary(userRoots []byte) (string, int) {
	if len(userRoots) > 0 {
		roots, closeRoots := parseRootBundle(userRoots)
		defer closeRoots()
		if len(roots) > 0 {
			return TrustSourceUser, len(roots)
		}
	}
	roots, closeRoots := systemRoots()
	defer closeRoots()
	if len(roots) > 0 {
		return TrustSourceSystem, len(roots)
	}
	return TrustSourceImplicit, 0
}

// unsupportedChecks 给出「启用了但在当前目标上做不到」的检查项。
//
// 原因用**稳定码**：文案由前端按语言组装。
func unsupportedChecks(result *ScanResult) map[string]string {
	out := map[string]string{}
	if len(result.Revocation.Ocsp) == 0 && len(result.Revocation.Crl) == 0 {
		out[CheckRevocation] = "noRevocationUrl"
	}
	return out
}

// checkStatuses 汇总各检查项的结论。
//
// 未启用的检查项记 skipped；启用了但目标上做不到的记 unsupported
// （reason 是稳定码）；其余记 ran。
func checkStatuses(checks map[string]bool, unsupported map[string]string) []CheckStatus {
	statuses := make([]CheckStatus, 0, len(AllChecks()))
	for _, id := range AllChecks() {
		switch {
		case !checks[id]:
			statuses = append(statuses, CheckStatus{ID: id, Status: CheckStatusSkipped})
		case unsupported != nil && unsupported[id] != "":
			statuses = append(statuses, CheckStatus{
				ID:     id,
				Status: CheckStatusUnsupported,
				Reason: unsupported[id],
			})
		default:
			statuses = append(statuses, CheckStatus{ID: id, Status: CheckStatusRan})
		}
	}
	return statuses
}
