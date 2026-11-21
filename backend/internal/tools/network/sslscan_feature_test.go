package network

import (
	"context"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
)

// findFeature 按标识取一条特性结论。
func findFeature(t *testing.T, features []FeatureResult, id string) FeatureResult {
	t.Helper()
	for _, item := range features {
		if item.Id == id {
			return item
		}
	}
	t.Fatalf("未找到特性 %q", id)
	return FeatureResult{}
}

// TestScanTLSDetectsSessionResumption 验证会话恢复是**真实探测**出来的。
//
// 断言的关键：结论必须来自「第二次连接实际复用了会话」，
// 而不是「第二次握手成功了」—— 两者在服务端不支持恢复时长得一样。
func TestScanTLSDetectsSessionResumption(t *testing.T) {
	host, port, cleanup := selfSignedServer(t, tlssvc.VersionTLS12)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	resumption := findFeature(t, result.Features, "sessionResumption")
	if resumption.Status != FeatureSupported {
		t.Errorf("会话恢复结论 = %s（%s），期望 %s",
			resumption.Status, resumption.Detail, FeatureSupported)
	}
	// 结论必须能区分「实际恢复」与「尝试未恢复」。
	if resumption.Detail == "" {
		t.Error("会话恢复结论缺少说明")
	}
}

// TestScanTLSReportsOCSPStapling 验证装订能力是**真实探测**出来的。
//
// 本地服务端不装订，因此结论必须是 not_supported（而不是 unavailable）：
// 握手成功但服务端没给装订，属于「服务端不支持」，不是「无法判定」。
func TestScanTLSReportsOCSPStapling(t *testing.T) {
	host, port, cleanup := selfSignedServer(t, tlssvc.VersionTLS12)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	stapling := findFeature(t, result.Features, "ocspStapling")
	if stapling.Status != FeatureNotSupported {
		t.Errorf("装订结论 = %s（%s），期望 %s",
			stapling.Status, stapling.Detail, FeatureNotSupported)
	}

	// 装订结论必须与主动查询**分开**呈现。
	if result.Revocation.Stapled != nil {
		t.Errorf("服务端未装订时不应给出装订内容：%+v", result.Revocation.Stapled)
	}
}

// TestScanTLSStaplingSeparateFromActiveQuery 验证装订与主动 OCSP 查询互不覆盖。
func TestScanTLSStaplingSeparateFromActiveQuery(t *testing.T) {
	host, port, cleanup := selfSignedServer(t, tlssvc.VersionTLS12)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures, CheckRevocation},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	// 主动查询列表仍然是数组（可能为空），装订是独立字段。
	if result.Revocation.Ocsp == nil || result.Revocation.Crl == nil {
		t.Errorf("主动查询结果应恒为数组：%+v", result.Revocation)
	}
	if result.Revocation.Stapled != nil {
		t.Errorf("服务端未装订时不应给出装订内容：%+v", result.Revocation.Stapled)
	}
}

// TestScanTLSFeaturesSkippedWithoutCheck 验证未启用特性检查时不做额外探测。
func TestScanTLSFeaturesSkippedWithoutCheck(t *testing.T) {
	host, port, cleanup := selfSignedServer(t, tlssvc.VersionTLS12)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckProtocols},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	for _, item := range result.Features {
		if item.Id == "sessionResumption" || item.Id == "ocspStapling" {
			t.Errorf("未启用特性检查时不应出现 %q", item.Id)
		}
	}
	if result.Revocation.Stapled != nil {
		t.Errorf("未启用特性检查时不应给出装订内容：%+v", result.Revocation.Stapled)
	}
}

// TestScanTLSFeatureProbeIsBounded 验证特性探测不会超出扫描预算。
func TestScanTLSFeatureProbeIsBounded(t *testing.T) {
	host, port, cleanup := selfSignedServer(t, tlssvc.VersionTLS12)
	defer cleanup()

	guard := newScanGuard(t, port)
	started := time.Now()
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}
	if elapsed := time.Since(started); elapsed > 30*time.Second {
		t.Errorf("扫描耗时 = %v，超出预算", elapsed)
	}
	if len(result.Features) == 0 {
		t.Error("特性结论为空")
	}
}

// TestScanTLSDetectsStapledResponse 验证「服务端装订了」能被识别出来。
//
// 本地服务端附带的装订字节与本地证书链不匹配，因此**解析**必然失败 ——
// 这里要验证的正是：识别与解析是**两件事**，
// 解析失败不得把「服务端支持装订」误判成「不支持」。
func TestScanTLSDetectsStapledResponse(t *testing.T) {
	host, port, cleanup := selfSignedServerWithStaple(t, tlssvc.VersionTLS12, stapleGarbage)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	stapling := findFeature(t, result.Features, "ocspStapling")
	if stapling.Status != FeatureSupported {
		t.Errorf("装订结论 = %s（%s），期望 %s",
			stapling.Status, stapling.Detail, FeatureSupported)
	}

	// 装订内容必须单独呈现，且解析失败要有明确说明。
	if result.Revocation.Stapled == nil {
		t.Fatal("缺少装订内容")
	}
	if !result.Revocation.Stapled.Received {
		t.Error("装订内容应标记为已收到")
	}
	if result.Revocation.Stapled.Error == "" {
		t.Error("无法解析的装订响应应给出错误说明")
	}
	// 未验证时不得声称已验证。
	if result.Revocation.Stapled.SignatureVerified {
		t.Error("探测工具不持有信任根，不应声称签名已验证")
	}
}

// TestScanTLSReportsStapledStatus 验证响应级失败**不得**被当成「证书正常」。
//
// `responseStatus = 1`（malformedRequest）是**结构合法**但语义失败的响应：
// 上游在响应级失败时把 `CertStatus` 留为零值 —— 而零值恰好是「正常」。
// 因此这里断言状态落到 unknown，且给出响应级失败的说明。
func TestScanTLSReportsStapledStatus(t *testing.T) {
	host, port, cleanup := selfSignedServerWithStaple(t, tlssvc.VersionTLS12, stapleMalformed)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, _, err := ScanTLS(context.Background(), guard, ScanOptions{
		Host:     host,
		Port:     port,
		SNI:      "localhost",
		Mode:     ScanModeFull,
		Checks:   []string{CheckFeatures},
		BudgetMs: 30000,
	}, nil)
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}

	stapled := result.Revocation.Stapled
	if stapled == nil {
		t.Fatal("缺少装订内容")
	}
	if !stapled.Received {
		t.Error("装订内容应标记为已收到")
	}
	if stapled.Status != "unknown" {
		t.Errorf("证书状态 = %q，期望 unknown", stapled.Status)
	}
	if stapled.Error == "" {
		t.Error("响应级失败应给出说明")
	}
}

// stapleGarbage 是**非法 DER**，用于验证解析失败的降级路径。
var stapleGarbage = []byte{0xff, 0xfe, 0xfd}

// stapleMalformed 是结构合法但语义失败的 OCSP 响应（responseStatus = 1）。
var stapleMalformed = []byte{0x30, 0x03, 0x0a, 0x01, 0x01}
