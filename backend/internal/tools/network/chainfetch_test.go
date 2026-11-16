package network

import (
	"context"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestChainFetchReturnsChains 断言抓取结果带链列表与画像结论。
func TestChainFetchReturnsChains(t *testing.T) {
	host, port, cleanup := algServer(t, "EC")
	defer cleanup()

	guard := newScanGuard(t, port)
	result, err := ChainFetch(context.Background(), guard, &ChainFetchRequest{
		Host:       host,
		Port:       port,
		ServerName: "localhost",
		TimeoutMs:  5000,
	})
	if err != nil {
		t.Fatalf("抓取失败：%v", err)
	}

	fetch, ok := result.Data.(ChainFetchResult)
	if !ok {
		t.Fatalf("响应类型 = %T", result.Data)
	}
	if len(fetch.Chains) == 0 {
		t.Fatal("未返回证书链")
	}
	if len(fetch.Probes) != len(ProbeIDs()) {
		t.Errorf("画像结论数 = %d，期望 %d", len(fetch.Probes), len(ProbeIDs()))
	}
	// 兼容字段必须与首条链一致。
	primary := fetch.Chains[0]
	if fetch.ChainPem != primary.ChainPem {
		t.Error("chainPem 与首条链不一致")
	}
	if fetch.ChainSummary.Count != primary.Chain.Count {
		t.Errorf("chainSummary 链长 = %d，期望 %d", fetch.ChainSummary.Count, primary.Chain.Count)
	}
	if fetch.ChainSummary.Subject != primary.Certificate.Subject {
		t.Error("chainSummary 主体与首条链不一致")
	}
	// 每条链都带角色与链解析结果。
	for _, chain := range fetch.Chains {
		if chain.Role == "" {
			t.Error("链缺少角色")
		}
		if chain.Chain == nil || chain.Chain.Count == 0 {
			t.Errorf("链缺少解析结果：%+v", chain)
		}
	}
}

// TestChainFetchRejectsUnknownProbe 断言未知画像标识被拒绝。
func TestChainFetchRejectsUnknownProbe(t *testing.T) {
	err := (&ChainFetchRequest{Host: "example.com", Probes: []string{"no-such-probe"}}).Validate()
	if err == nil {
		t.Fatal("期望校验失败")
	}
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestChainFetchAllProbesFail 断言全部画像失败时透传原始错误。
func TestChainFetchAllProbesFail(t *testing.T) {
	// 回环地址必须被出网防护拦截：守卫**不**放行 127.0.0.1。
	guard := netguard.New(netguard.Config{Enabled: true})
	_, err := ChainFetch(context.Background(), guard, &ChainFetchRequest{
		Host:      "127.0.0.1",
		Probes:    []string{ProbeTLSRSA},
		TimeoutMs: 1000,
	})
	if err == nil {
		t.Fatal("期望失败")
	}
	// 回环地址被出网防护拦截：必须是 SSRF_BLOCKED，而不是笼统的字段错误。
	assertCode(t, err, toolerr.CodeSSRFBlocked)
}
