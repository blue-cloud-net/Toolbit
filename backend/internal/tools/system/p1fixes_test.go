package system

import (
	"context"
	"strings"
	"testing"
)

// firewallCommands 生成命令列表。
func firewallCommands(t *testing.T, req *FirewallRulesRequest) []string {
	t.Helper()
	result, err := FirewallRules(context.Background(), req)
	if err != nil {
		t.Fatalf("防火墙规则生成失败：%v", err)
	}
	return result.Data.(FirewallRulesResult).Commands
}

// TestFirewallRulesUFWDoesNotReset 覆盖「普通放行场景的 UFW 命令首先清空
// 现有规则」：默认只生成增量规则。
func TestFirewallRulesUFWDoesNotReset(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:     FirewallToolUFW,
		Scenario: FirewallScenarioHTTPS,
	})
	joined := strings.Join(commands, "\n")
	if strings.Contains(joined, "reset") {
		t.Errorf("UFW 命令包含清空规则的操作：\n%s", joined)
	}
	if !strings.Contains(joined, "ufw allow proto tcp from any to any port 443") {
		t.Errorf("UFW 命令缺少放行规则：\n%s", joined)
	}
}

// TestFirewallRulesUFWInitializeIsExplicit 覆盖「确需初始化时作为明确独立模式」。
func TestFirewallRulesUFWInitializeIsExplicit(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:       FirewallToolUFW,
		Scenario:   FirewallScenarioHTTPS,
		Initialize: true,
	})
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "ufw --force reset") {
		t.Errorf("初始化模式应包含 reset：\n%s", joined)
	}
}

// TestFirewallRulesFirewalldKeepsSource 覆盖「firewalld 生成命令丢失来源限制
// 却声称已限制」：带来源的规则必须用 rich rule 表达。
func TestFirewallRulesFirewalldKeepsSource(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:     FirewallToolFirewalld,
		Scenario: FirewallScenarioHTTPS,
		Source:   "203.0.113.1",
	})
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "203.0.113.1") {
		t.Errorf("firewalld 命令丢失了来源限制：\n%s", joined)
	}
	if !strings.Contains(joined, "--add-rich-rule=") {
		t.Errorf("firewalld 命令未使用 rich rule：\n%s", joined)
	}
	// 不能出现「对整个 zone 开放」的端口命令。
	if strings.Contains(joined, "--add-port=443/tcp") {
		t.Errorf("firewalld 命令同时包含无来源限制的端口放行：\n%s", joined)
	}
}

// TestFirewallRulesFirewalldDenyAll 覆盖「denyAll/allowAll 也跳过，仅 reload」。
func TestFirewallRulesFirewalldDenyAll(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:     FirewallToolFirewalld,
		Scenario: FirewallScenarioDenyAll,
	})
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "-j DROP") {
		t.Errorf("firewalld 的 denyAll 未生成有效规则：\n%s", joined)
	}
}

// TestFirewallRulesNFTablesDenyAll 覆盖「nftables 拒绝全部入站场景实际仍使用
// accept 策略」：链策略必须真的变成 drop。
func TestFirewallRulesNFTablesDenyAll(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:     FirewallToolNFTables,
		Scenario: FirewallScenarioDenyAll,
	})
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "policy drop;") {
		t.Errorf("nftables 的 denyAll 未使用 drop 策略：\n%s", joined)
	}
	if strings.Contains(joined, "policy accept;") {
		t.Errorf("nftables 的 denyAll 同时含 accept 策略：\n%s", joined)
	}
	// 策略改为 drop 后必须保留已建立连接与本地回环。
	if !strings.Contains(joined, "ct state established,related accept") {
		t.Errorf("nftables 的 denyAll 未保留已建立连接：\n%s", joined)
	}
	if !strings.Contains(joined, "iif lo accept") {
		t.Errorf("nftables 的 denyAll 未保留本地回环：\n%s", joined)
	}
}

// TestFirewallRulesNFTablesAllowAll 覆盖普通场景仍然用 accept 策略。
func TestFirewallRulesNFTablesAllowAll(t *testing.T) {
	commands := firewallCommands(t, &FirewallRulesRequest{
		Tool:     FirewallToolNFTables,
		Scenario: FirewallScenarioHTTPS,
	})
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "policy accept;") {
		t.Errorf("nftables 的普通场景应使用 accept 策略：\n%s", joined)
	}
}
