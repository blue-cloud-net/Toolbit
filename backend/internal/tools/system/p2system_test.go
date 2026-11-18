package system

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestCrontabPreviewDoesNotSkipMinute 覆盖「Cron 预览在调用方和 next 中
// 重复推进一分钟」：每分钟任务在 12:00:10 下应依次给出
// 12:01、12:02、12:03。
func TestCrontabPreviewDoesNotSkipMinute(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 10, 0, time.UTC)
	result, err := crontabGeneratorAt(&CrontabGeneratorRequest{
		Minute:     "*",
		Hour:       "*",
		DayOfMonth: "*",
		Month:      "*",
		DayOfWeek:  "*",
		Count:      3,
		Timezone:   "UTC",
	}, now)
	if err != nil {
		t.Fatalf("生成 crontab 失败：%v", err)
	}
	want := []string{
		"2024-01-01T12:01:00Z",
		"2024-01-01T12:02:00Z",
		"2024-01-01T12:03:00Z",
	}
	if len(result.Occurrences) != len(want) {
		t.Fatalf("触发次数 = %d，期望 %d", len(result.Occurrences), len(want))
	}
	for i, occurrence := range result.Occurrences {
		if occurrence.Time != want[i] {
			t.Errorf("第 %d 次触发 = %q，期望 %q", i, occurrence.Time, want[i])
		}
	}
}

// TestComposeNetworkSwitchIsNotInverted 覆盖「Compose 网络开关逻辑倒置
// 导致引用未声明网络」。
func TestComposeNetworkSwitchIsNotInverted(t *testing.T) {
	enabled := composeOutput(t, true)
	// 启用时：服务加入网络，且顶层声明它。
	if !strings.Contains(enabled, "networks: [demo_default]") {
		t.Errorf("启用时服务未加入自定义网络：\n%s", enabled)
	}
	if !strings.Contains(enabled, "networks:\n  demo_default:") {
		t.Errorf("启用时顶层未声明自定义网络：\n%s", enabled)
	}

	disabled := composeOutput(t, false)
	// 关闭时：既不加 networks，也不声明顶层网络。
	if strings.Contains(disabled, "networks:") {
		t.Errorf("关闭时仍引用了网络：\n%s", disabled)
	}
}

// composeOutput 生成指定开关的 compose 文本。
func composeOutput(t *testing.T, includeNetwork bool) string {
	t.Helper()
	result, err := DockerComposeGen(context.Background(), &DockerComposeRequest{
		ProjectName:    "demo",
		IncludeNetwork: includeNetwork,
		Services: []ComposeService{
			{Name: "app", Image: "nginx:alpine"},
		},
	})
	if err != nil {
		t.Fatalf("生成 compose 失败：%v", err)
	}
	return result.Data.(DockerComposeResult).Compose
}

// TestComposeDeclaresNamedVolumes 覆盖「Compose 命名卷开关未声明任何实际
// 命名卷」。
func TestComposeDeclaresNamedVolumes(t *testing.T) {
	result, err := DockerComposeGen(context.Background(), &DockerComposeRequest{
		ProjectName:    "demo",
		IncludeVolumes: true,
		Services: []ComposeService{
			{Name: "app", Image: "nginx:alpine", Volumes: []string{"data:/var/lib/data"}},
			{Name: "db", Image: "postgres:16", Volumes: []string{"data:/var/lib/data"}},
		},
	})
	if err != nil {
		t.Fatalf("生成 compose 失败：%v", err)
	}
	compose := result.Data.(DockerComposeResult).Compose
	if !strings.Contains(compose, "volumes:\n  data:") {
		t.Errorf("compose 未声明命名卷 data：\n%s", compose)
	}
	// 重复引用的卷只声明一次。
	if strings.Count(compose, "  data:") != 1 {
		t.Errorf("命名卷 data 被重复声明：\n%s", compose)
	}
}

// TestComposeDoesNotTreatBindMountAsVolume 覆盖「bind mount 不误建卷」。
func TestComposeDoesNotTreatBindMountAsVolume(t *testing.T) {
	result, err := DockerComposeGen(context.Background(), &DockerComposeRequest{
		ProjectName:    "demo",
		IncludeVolumes: true,
		Services: []ComposeService{
			{Name: "app", Image: "nginx:alpine", Volumes: []string{"/host/data:/data"}},
			{Name: "web", Image: "nginx:alpine", Volumes: []string{"./site:/usr/share/nginx/html"}},
		},
	})
	if err != nil {
		t.Fatalf("生成 compose 失败：%v", err)
	}
	compose := result.Data.(DockerComposeResult).Compose
	if strings.Contains(compose, "volumes:\n  /host/data:") ||
		strings.Contains(compose, "volumes:\n  ./site:") {
		t.Errorf("bind mount 被误建成命名卷：\n%s", compose)
	}
}

// TestFirewallRejectsInvalidPortRange 覆盖「校验也接受 0、999999 或倒序范围」。
func TestFirewallRejectsInvalidPortRange(t *testing.T) {
	for _, port := range []string{"0", "999999", "8100-8000", "-1"} {
		_, err := FirewallRules(context.Background(), &FirewallRulesRequest{
			Tool:  FirewallToolUFW,
			Ports: []string{port},
		})
		if err == nil {
			t.Errorf("端口 %q 应被拒绝", port)
		}
	}
}

// TestFirewallAcceptsValidPortRange 覆盖合法范围仍被接受。
func TestFirewallAcceptsValidPortRange(t *testing.T) {
	result, err := FirewallRules(context.Background(), &FirewallRulesRequest{
		Tool:  FirewallToolUFW,
		Ports: []string{"8000-8100"},
	})
	if err != nil {
		t.Fatalf("合法端口范围应被接受：%v", err)
	}
	commands := result.Data.(FirewallRulesResult).Commands
	joined := strings.Join(commands, "\n")
	if !strings.Contains(joined, "port 8000:8100") && !strings.Contains(joined, "port 8000-8100") {
		t.Errorf("端口范围未出现在命令里：\n%s", joined)
	}
}

// TestFirewallUFWUsesCorrectSyntax 覆盖「UFW 规则语法与端口范围没有按
// 目标工具生成」：协议与端口必须用 to 连接。
func TestFirewallUFWUsesCorrectSyntax(t *testing.T) {
	result, err := FirewallRules(context.Background(), &FirewallRulesRequest{
		Tool:     FirewallToolUFW,
		Scenario: FirewallScenarioHTTPS,
	})
	if err != nil {
		t.Fatalf("生成防火墙规则失败：%v", err)
	}
	joined := strings.Join(result.Data.(FirewallRulesResult).Commands, "\n")
	if !strings.Contains(joined, "ufw allow proto tcp from any to any port 443") {
		t.Errorf("UFW 命令语法不正确：\n%s", joined)
	}
}

// TestFirewallTargetSyntax 覆盖各工具的范围、来源地址与 rich rule 协议位置。
func TestFirewallTargetSyntax(t *testing.T) {
	for _, test := range []struct{ tool, want string }{
		{FirewallToolUFW, "ufw allow proto tcp from 2001:db8::/32 to any port 8000:8100"},
		{FirewallToolIPTables, "--dport 8000:8100"},
		{FirewallToolFirewalld, `rule family="ipv6" source address="2001:db8::/32" port port="8000-8100" protocol="tcp" accept`},
		{FirewallToolNFTables, "tcp dport 8000-8100 ip6 saddr 2001:db8::/32 accept"},
	} {
		result, err := FirewallRules(t.Context(), &FirewallRulesRequest{Tool: test.tool, Ports: []string{"8000-8100"}, Protocol: "tcp", Source: "2001:db8::/32"})
		if err != nil {
			t.Fatal(err)
		}
		output := strings.Join(result.Data.(FirewallRulesResult).Commands, "\n")
		if !strings.Contains(output, test.want) {
			t.Errorf("%s: %s", test.tool, output)
		}
	}
}

// TestFirewallSourceValidation 拒绝不能作为地址写入命令的来源字符串。
func TestFirewallSourceValidation(t *testing.T) {
	_, err := FirewallRules(t.Context(), &FirewallRulesRequest{Source: "invalid-source"})
	if err == nil {
		t.Fatal("非法来源地址应被拒绝")
	}
	rule := FirewallRule{Action: "allow", Port: "any", Protocol: "any", Source: "192.0.2.0/24"}
	output := strings.Join(buildFirewalldCommands([]FirewallRule{rule}), "\n")
	if strings.Contains(output, "set-target=ACCEPT") || !strings.Contains(output, `source address="192.0.2.0/24"`) {
		t.Fatalf("来源限制丢失：%s", output)
	}
}
