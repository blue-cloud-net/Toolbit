package system

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestCrontabGeneratorPresets 断言预设生成正确的表达式。
func TestCrontabGeneratorPresets(t *testing.T) {
	cases := []struct {
		preset string
		want   string
	}{
		{PresetEveryMinute, "* * * * *"},
		{PresetEveryFiveMinutes, "*/5 * * * *"},
		{PresetHourly, "0 * * * *"},
		{PresetDaily, "0 0 * * *"},
		{PresetWeekly, "0 0 * * 0"},
		{PresetMonthly, "0 0 1 * *"},
		{PresetYearly, "0 0 1 1 *"},
	}
	for _, tc := range cases {
		t.Run(tc.preset, func(t *testing.T) {
			result, err := CrontabGenerator(&CrontabGeneratorRequest{Preset: tc.preset})
			if err != nil {
				t.Fatalf("生成失败：%v", err)
			}
			if result.Expression != tc.want {
				t.Errorf("表达式 = %q，期望 %q", result.Expression, tc.want)
			}
			if len(result.Occurrences) != 5 {
				t.Errorf("预览条数 = %d，期望 5", len(result.Occurrences))
			}
		})
	}
}

// TestCrontabGeneratorCustomFields 断言自定义字段被解析。
func TestCrontabGeneratorCustomFields(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Minute:     "30",
		Hour:       "2",
		DayOfMonth: "15",
		Month:      "*",
		DayOfWeek:  "*",
		Count:      3,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Expression != "30 2 15 * *" {
		t.Errorf("表达式 = %q", result.Expression)
	}
	if len(result.Occurrences) != 3 {
		t.Errorf("预览条数 = %d，期望 3", len(result.Occurrences))
	}
}

// TestCrontabGeneratorStepList 断言步长与列表语法。
func TestCrontabGeneratorStepList(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Minute: "0,30",
		Hour:   "*/6",
		Count:  4,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Expression != "0,30 */6 * * *" {
		t.Errorf("表达式 = %q", result.Expression)
	}
}

// TestCrontabGeneratorInvalidExpression 断言非法表达式报 INVALID_CRON。
func TestCrontabGeneratorInvalidExpression(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{
		Minute: "99",
	})
	assertCode(t, err, toolerr.CodeInvalidCron)
}

// TestCrontabGeneratorInvalidPreset 断言未知预设报 INVALID_FIELD。
func TestCrontabGeneratorInvalidPreset(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{Preset: "nope"})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCrontabGeneratorInvalidTimezone 断言非法时区报 INVALID_TIME。
func TestCrontabGeneratorInvalidTimezone(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{
		Preset:   PresetHourly,
		Timezone: "Not/AZone",
	})
	assertCode(t, err, toolerr.CodeInvalidTime)
}

// TestCrontabGeneratorTimezone 断言时区被应用到预览。
func TestCrontabGeneratorTimezone(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Preset:   PresetHourly,
		Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Timezone != "Asia/Shanghai" {
		t.Errorf("时区 = %q", result.Timezone)
	}
	if !strings.Contains(result.Occurrences[0].Time, "+08:00") {
		t.Errorf("触发时间未体现时区：%s", result.Occurrences[0].Time)
	}
}

// TestParseCronField 断言字段解析。
func TestParseCronField(t *testing.T) {
	set, err := parseCronField("*/15", 0, 59, "minute")
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(set) != 4 {
		t.Fatalf("取值数 = %d，期望 4", len(set))
	}
	for _, v := range []int{0, 15, 30, 45} {
		if !set[v] {
			t.Errorf("缺少取值 %d", v)
		}
	}
}

// TestCrontabGeneratorPaste 断言粘贴模式拆分表达式与命令。
func TestCrontabGeneratorPaste(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "30 4 * * * /usr/bin/backup.sh",
		Count:      3,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Mode != CronModePaste {
		t.Errorf("模式 = %q，期望 %q", result.Mode, CronModePaste)
	}
	if result.Normalized != "30 4 * * *" {
		t.Errorf("归一化表达式 = %q", result.Normalized)
	}
	if result.Command != "/usr/bin/backup.sh" {
		t.Errorf("命令 = %q", result.Command)
	}
	if len(result.Fields) != cronFieldCount {
		t.Fatalf("字段数 = %d，期望 %d", len(result.Fields), cronFieldCount)
	}
	if result.Fields[0].Name != "minute" || result.Fields[0].Raw != "30" {
		t.Errorf("首字段 = %+v", result.Fields[0])
	}
	if len(result.Occurrences) != 3 {
		t.Errorf("预览条数 = %d，期望 3", len(result.Occurrences))
	}
}

// TestCrontabGeneratorPasteSkipsComments 断言空行与注释行被跳过。
func TestCrontabGeneratorPasteSkipsComments(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "# 每天凌晨\n\n0 3 * * *\n",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Normalized != "0 3 * * *" {
		t.Errorf("归一化表达式 = %q", result.Normalized)
	}
}

// TestCrontabGeneratorPasteMacro 断言宏被展开。
func TestCrontabGeneratorPasteMacro(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "@daily",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Macro != "@daily" {
		t.Errorf("宏 = %q", result.Macro)
	}
	if result.Normalized != "0 0 * * *" {
		t.Errorf("归一化表达式 = %q", result.Normalized)
	}
}

// TestCrontabGeneratorPasteReboot 断言 @reboot 不产生预览。
func TestCrontabGeneratorPasteReboot(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "@reboot",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Macro != "@reboot" {
		t.Errorf("宏 = %q", result.Macro)
	}
	if result.Normalized != "" {
		t.Errorf("归一化表达式 = %q，期望空", result.Normalized)
	}
	if len(result.Occurrences) != 0 {
		t.Errorf("预览条数 = %d，期望 0", len(result.Occurrences))
	}
}

// TestCrontabGeneratorPasteWithSecond 断言六段式按秒级解析。
func TestCrontabGeneratorPasteWithSecond(t *testing.T) {
	result, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "0 30 4 * * *",
		Count:      2,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if len(result.Fields) != cronFieldCountWithSecond {
		t.Fatalf("字段数 = %d，期望 %d", len(result.Fields), cronFieldCountWithSecond)
	}
	if result.Fields[0].Name != "second" {
		t.Errorf("首字段名 = %q", result.Fields[0].Name)
	}
	if len(result.Occurrences) != 2 {
		t.Fatalf("预览条数 = %d，期望 2", len(result.Occurrences))
	}
	if !strings.HasSuffix(result.Occurrences[0].Time, "T04:30:00Z") {
		t.Errorf("触发时间未落在整秒：%s", result.Occurrences[0].Time)
	}
}

// TestCrontabGeneratorInvalidPaste 断言非法粘贴报 INVALID_CRON 且只回显字段名。
func TestCrontabGeneratorInvalidPaste(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: "bad expr",
	})
	assertCode(t, err, toolerr.CodeInvalidCron)

	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("错误类型 = %T", err)
	}
	if toolErr.Params["field"] != "expression" {
		t.Errorf("字段名 = %v", toolErr.Params["field"])
	}
	if _, has := toolErr.Params["reason"]; has {
		t.Errorf("参数不应包含 reason：%v", toolErr.Params)
	}
}

// TestCrontabGeneratorInvalidMode 断言未知模式报 INVALID_FIELD。
func TestCrontabGeneratorInvalidMode(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{Mode: "nope"})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCrontabGeneratorInvalidExpressionTooLong 断言超长表达式被拒。
func TestCrontabGeneratorInvalidExpressionTooLong(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{
		Mode:       CronModePaste,
		Expression: strings.Repeat("a", maxCronExpressionBytes+1),
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCrontabGeneratorInvalidCronFieldName 断言逐字段模式回显段名。
func TestCrontabGeneratorInvalidCronFieldName(t *testing.T) {
	_, err := CrontabGenerator(&CrontabGeneratorRequest{Hour: "99"})
	assertCode(t, err, toolerr.CodeInvalidCron)

	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("错误类型 = %T", err)
	}
	if toolErr.Params["field"] != "hour" {
		t.Errorf("字段名 = %v", toolErr.Params["field"])
	}
}
