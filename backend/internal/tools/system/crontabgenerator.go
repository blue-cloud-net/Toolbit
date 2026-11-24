package system

import (
	"strconv"
	"strings"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// Crontab 预设。
const (
	// PresetEveryMinute 每分钟。
	PresetEveryMinute = "every-minute"
	// PresetEveryFiveMinutes 每 5 分钟。
	PresetEveryFiveMinutes = "every-5-minutes"
	// PresetHourly 每小时。
	PresetHourly = "hourly"
	// PresetDaily 每天午夜。
	PresetDaily = "daily"
	// PresetWeekly 每周日午夜。
	PresetWeekly = "weekly"
	// PresetMonthly 每月 1 日午夜。
	PresetMonthly = "monthly"
	// PresetYearly 每年 1 月 1 日午夜。
	PresetYearly = "yearly"
)

// CrontabPresets 返回受支持的预设（顺序稳定）。
func CrontabPresets() []string {
	return []string{
		PresetEveryMinute, PresetEveryFiveMinutes, PresetHourly,
		PresetDaily, PresetWeekly, PresetMonthly, PresetYearly,
	}
}

// crontab 输入模式。
const (
	// CronModeFields 逐字段模式（缺省）。
	CronModeFields = "fields"
	// CronModePaste 粘贴模式：输入整行 crontab 文本。
	CronModePaste = "paste"
)

// CronModes 返回受支持的输入模式（顺序稳定）。
func CronModes() []string {
	return []string{CronModeFields, CronModePaste}
}

// cronFieldCount 是五段式 crontab 表达式的字段数。
const cronFieldCount = 5

// cronFieldCountWithSecond 是带秒字段的六段式表达式字段数。
const cronFieldCountWithSecond = 6

// maxCronOccurrences 是预览的触发时间条数上限。
const maxCronOccurrences = 10

// maxCronExpressionBytes 是粘贴模式表达式文本的上限。
const maxCronExpressionBytes = 1024

// maxCronCommandBytes 是命令部分文本的上限。
const maxCronCommandBytes = 1024

// cronFieldNames 是五段式表达式的字段名（顺序与表达式一致）。
var cronFieldNames = []string{"minute", "hour", "dayOfMonth", "month", "dayOfWeek"}

// cronFieldNamesWithSecond 是六段式表达式的字段名（首段为秒）。
var cronFieldNamesWithSecond = []string{"second", "minute", "hour", "dayOfMonth", "month", "dayOfWeek"}

// cronMacroReboot 是开机即执行的宏：没有可计算的表达式。
const cronMacroReboot = "@reboot"

// cronMacros 是可展开为五段式表达式的 crontab 宏。
var cronMacros = map[string][]string{
	"@hourly":  {"0", "*", "*", "*", "*"},
	"@daily":   {"0", "0", "*", "*", "*"},
	"@weekly":  {"0", "0", "*", "*", "0"},
	"@monthly": {"0", "0", "1", "*", "*"},
	"@yearly":  {"0", "0", "1", "1", "*"},
}

// CrontabGeneratorRequest 是 crontab-generator 工具的请求。
type CrontabGeneratorRequest struct {
	// Preset 是预设名；给出时忽略五个字段（粘贴模式下不使用）。
	Preset string `json:"preset"`
	// Minute 是分钟字段。
	Minute string `json:"minute"`
	// Hour 是小时字段。
	Hour string `json:"hour"`
	// DayOfMonth 是日字段。
	DayOfMonth string `json:"dayOfMonth"`
	// Month 是月字段。
	Month string `json:"month"`
	// DayOfWeek 是星期字段。
	DayOfWeek string `json:"dayOfWeek"`
	// Timezone 是 IANA 时区名；缺省 UTC。
	Timezone string `json:"timezone"`
	// Count 是预览的触发次数；默认 5。
	Count int `json:"count"`
	// Mode 是输入模式：fields（逐字段，缺省）或 paste（粘贴整行）。
	Mode string `json:"mode"`
	// Expression 是粘贴模式下的整行 crontab 文本。
	Expression string `json:"expression"`
	// Command 是命令部分：只透传，不执行。
	Command string `json:"command"`
}

// CronOccurrence 是一次触发时间。
type CronOccurrence struct {
	// Time 是触发时刻（RFC 3339）。
	Time string `json:"time"`
}

// CronField 是表达式的一个字段。
type CronField struct {
	// Name 是字段名（second/minute/hour/dayOfMonth/month/dayOfWeek）。
	Name string `json:"name"`
	// Raw 是字段原文。
	Raw string `json:"raw"`
	// Normalized 是归一化后的字段文本。
	Normalized string `json:"normalized"`
}

// CrontabGeneratorResult 是 crontab-generator 工具的响应。
type CrontabGeneratorResult struct {
	// Expression 是表达式原文（按字段顺序拼接）。
	Expression string `json:"expression"`
	// Mode 是本次使用的输入模式。
	Mode string `json:"mode"`
	// Normalized 是归一化后的表达式。
	Normalized string `json:"normalized"`
	// Macro 是命中的宏名；未使用宏时为空。
	Macro string `json:"macro"`
	// Fields 是逐段解析结果。
	Fields []CronField `json:"fields"`
	// Command 是命令部分；只透传不执行。
	Command string `json:"command"`
	// Occurrences 是接下来的触发时间。
	Occurrences []CronOccurrence `json:"occurrences"`
	// Timezone 是使用的时区。
	Timezone string `json:"timezone"`
}

// CrontabGenerator 生成 crontab 表达式并预览触发时间。
//
// 本工具**不**解释命令部分，也不做任何安全评估。
func CrontabGenerator(req *CrontabGeneratorRequest) (CrontabGeneratorResult, error) {
	return crontabGeneratorAt(req, time.Now())
}

// crontabGeneratorAt 是可注入时钟的版本（供测试用）。
func crontabGeneratorAt(req *CrontabGeneratorRequest, now time.Time) (CrontabGeneratorResult, error) {
	if err := req.Validate(); err != nil {
		return CrontabGeneratorResult{}, err
	}

	loc, err := req.location()
	if err != nil {
		return CrontabGeneratorResult{}, err
	}

	mode := req.mode()
	fields := []CronField{}
	command := ""
	macro := ""

	if mode == CronModePaste {
		fields, command, macro, err = parseCronPaste(req)
		if err != nil {
			return CrontabGeneratorResult{}, err
		}
	} else {
		raw, fieldErr := req.fields()
		if fieldErr != nil {
			return CrontabGeneratorResult{}, fieldErr
		}
		fields = cronFieldsFromRaw(raw)
	}

	result := CrontabGeneratorResult{
		Mode:        mode,
		Macro:       macro,
		Fields:      fields,
		Command:     command,
		Timezone:    loc.String(),
		Expression:  joinCronFields(fields, false),
		Normalized:  joinCronFields(fields, true),
		Occurrences: []CronOccurrence{},
	}

	// @reboot 没有可计算的表达式：不产出预览。
	if macro == cronMacroReboot {
		return result, nil
	}

	schedule, err := parseCron(cronRawFields(fields))
	if err != nil {
		return CrontabGeneratorResult{}, err
	}

	count := req.Count
	if count <= 0 {
		count = 5
	}
	if count > maxCronOccurrences {
		count = maxCronOccurrences
	}

	now = now.In(loc)
	// 游标从**当前时刻**开始：推进只发生在 next() 内部。
	//
	// 此前外层先推进到下一个整分，next() 内部又推进一次：
	// 每分钟任务的首个命中被跳过，且之后**持续**隔一次漏一次。
	cursor := now
	for i := 0; i < count; i++ {
		next, ok := schedule.next(cursor)
		if !ok {
			break
		}
		result.Occurrences = append(result.Occurrences, CronOccurrence{
			Time: next.Format(time.RFC3339),
		})
		// 下一次从**上一次命中时刻**往后找。
		cursor = next
	}

	return result, nil
}

// mode 返回输入模式；缺省为逐字段模式。
func (r *CrontabGeneratorRequest) mode() string {
	if r.Mode == CronModePaste {
		return CronModePaste
	}
	return CronModeFields
}

// Validate 做字段级校验。
func (r *CrontabGeneratorRequest) Validate() error {
	switch r.Mode {
	case "", CronModeFields, CronModePaste:
	default:
		return tools.InvalidField("mode", CronModes(), r.Mode)
	}

	if r.Count < 0 || r.Count > maxCronOccurrences {
		return tools.InvalidField("count", []int{0, maxCronOccurrences}, r.Count)
	}

	if r.Preset != "" {
		switch r.Preset {
		case PresetEveryMinute, PresetEveryFiveMinutes, PresetHourly,
			PresetDaily, PresetWeekly, PresetMonthly, PresetYearly:
		default:
			return tools.InvalidField("preset", CrontabPresets(), r.Preset)
		}
	}

	if r.mode() == CronModePaste {
		if strings.TrimSpace(r.Expression) == "" {
			return tools.MissingField("expression")
		}
		if len(r.Expression) > maxCronExpressionBytes {
			return tools.InvalidField("expression", maxCronExpressionBytes, len(r.Expression))
		}
		if len(r.Command) > maxCronCommandBytes {
			return tools.InvalidField("command", maxCronCommandBytes, len(r.Command))
		}
		return nil
	}

	if r.Preset != "" {
		return nil
	}

	if r.Minute == "" && r.Hour == "" && r.DayOfMonth == "" &&
		r.Month == "" && r.DayOfWeek == "" {
		return tools.MissingField("minute")
	}
	return nil
}

// fields 返回五个字段。
//
// 给出预设时用预设值；否则用请求里的字段，缺省为 `*`。
func (r *CrontabGeneratorRequest) fields() ([]string, error) {
	if r.Preset != "" {
		return presetFields(r.Preset), nil
	}

	fields := []string{
		orDefault(r.Minute, "*"),
		orDefault(r.Hour, "*"),
		orDefault(r.DayOfMonth, "*"),
		orDefault(r.Month, "*"),
		orDefault(r.DayOfWeek, "*"),
	}
	if len(fields) != cronFieldCount {
		return nil, invalidCronField("expression")
	}
	return fields, nil
}

// orDefault 返回 value 或缺省值。
func orDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

// presetFields 返回预设对应的五个字段。
func presetFields(preset string) []string {
	switch preset {
	case PresetEveryFiveMinutes:
		return []string{"*/5", "*", "*", "*", "*"}
	case PresetHourly:
		return []string{"0", "*", "*", "*", "*"}
	case PresetDaily:
		return []string{"0", "0", "*", "*", "*"}
	case PresetWeekly:
		return []string{"0", "0", "*", "*", "0"}
	case PresetMonthly:
		return []string{"0", "0", "1", "*", "*"}
	case PresetYearly:
		return []string{"0", "0", "1", "1", "*"}
	default:
		return []string{"*", "*", "*", "*", "*"}
	}
}

// location 返回时区。
//
// 缺省 UTC；时区名非法返回 INVALID_TIME。
//
// 只回显字段标识，不回显用户输入的时区名。
func (r *CrontabGeneratorRequest) location() (*time.Location, error) {
	if r.Timezone == "" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(r.Timezone)
	if err != nil {
		return nil, toolerr.Newf(toolerr.CodeInvalidTime, map[string]any{
			"value": "timezone",
		})
	}
	return loc, nil
}

// parseCronPaste 解析粘贴模式下的整行 crontab 文本。
//
// 返回逐段结果、命令部分与命中的宏名。
func parseCronPaste(req *CrontabGeneratorRequest) ([]CronField, string, string, error) {
	line := firstCronLine(req.Expression)
	if line == "" {
		return nil, "", "", tools.MissingField("expression")
	}

	// 宏：@daily 等。
	if strings.HasPrefix(line, "@") {
		name := line
		if parts := strings.Fields(line); len(parts) > 0 {
			name = parts[0]
		}
		if name == cronMacroReboot {
			return []CronField{}, "", name, nil
		}
		expanded, ok := cronMacros[name]
		if !ok {
			return nil, "", "", invalidCronField("expression")
		}
		return cronFieldsFromRaw(expanded), "", name, nil
	}

	raw, command, err := splitCronLine(line)
	if err != nil {
		return nil, "", "", err
	}
	// 请求里显式给出的命令优先于从表达式里拆出的部分。
	if strings.TrimSpace(req.Command) != "" {
		command = strings.TrimSpace(req.Command)
	}
	return cronFieldsFromRaw(raw), command, "", nil
}

// firstCronLine 取首个有效行：跳过空行与 `#` 注释行。
func firstCronLine(text string) string {
	for _, raw := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return trimmed
	}
	return ""
}

// splitCronLine 把一行 crontab 文本拆成表达式字段与命令部分。
//
// 六段时按「秒级六段式」解释；第六段不是合法字段时视为命令部分。
func splitCronLine(line string) ([]string, string, error) {
	tokens := strings.Fields(line)
	if len(tokens) < cronFieldCount {
		return nil, "", invalidCronField("expression")
	}
	if len(tokens) == cronFieldCount {
		return tokens, "", nil
	}
	if isCronFieldToken(tokens[5]) {
		fields := tokens[:cronFieldCountWithSecond]
		command := ""
		if len(tokens) > cronFieldCountWithSecond {
			command = strings.Join(tokens[6:], " ")
		}
		return fields, command, nil
	}
	return tokens[:cronFieldCount], strings.Join(tokens[5:], " "), nil
}

// isCronFieldToken 判断一个片段是否可能是 crontab 字段。
func isCronFieldToken(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		switch {
		case r >= '0' && r <= '9':
		case r == '*' || r == '-' || r == ',' || r == '/':
		default:
			return false
		}
	}
	return true
}

// cronFieldsFromRaw 按字段顺序构造逐段结果。
func cronFieldsFromRaw(raw []string) []CronField {
	names := cronFieldNames
	if len(raw) == cronFieldCountWithSecond {
		names = cronFieldNamesWithSecond
	}
	out := make([]CronField, 0, len(raw))
	for i, value := range raw {
		name := ""
		if i < len(names) {
			name = names[i]
		}
		out = append(out, CronField{
			Name:       name,
			Raw:        strings.TrimSpace(value),
			Normalized: normalizeCronField(value),
		})
	}
	return out
}

// cronRawFields 返回字段的原始文本。
func cronRawFields(fields []CronField) []string {
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		out = append(out, field.Raw)
	}
	return out
}

// joinCronFields 拼接字段文本。
func joinCronFields(fields []CronField, normalized bool) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		if normalized {
			parts = append(parts, field.Normalized)
			continue
		}
		parts = append(parts, field.Raw)
	}
	return strings.Join(parts, " ")
}

// normalizeCronField 归一化字段文本：去掉空白与数字的前导零。
func normalizeCronField(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "*"
	}
	if value, err := strconv.Atoi(trimmed); err == nil {
		return strconv.Itoa(value)
	}
	return trimmed
}

// cronSchedule 是解析后的定时规则。
type cronSchedule struct {
	// second 是秒取值集合；五段式恒为 0。
	second map[int]bool
	// minute 是分钟取值集合。
	minute map[int]bool
	// hour 是小时取值集合。
	hour map[int]bool
	// dayOfMonth 是日取值集合。
	dayOfMonth map[int]bool
	// month 是月取值集合。
	month map[int]bool
	// dayOfWeek 是星期取值集合。
	dayOfWeek map[int]bool
	// dayOfMonthAny 表示日字段未限定。
	dayOfMonthAny bool
	// dayOfWeekAny 表示星期字段未限定。
	dayOfWeekAny bool
	// withSecond 表示表达式带秒字段。
	withSecond bool
}

// next 返回**严格晚于** from 的下一个触发时刻。
//
// 边界语义只在这里定义一处：调用方**不得**再自行推进游标。
func (s *cronSchedule) next(from time.Time) (time.Time, bool) {
	// 最多向后找 5 年：五年内没有任何匹配时视为无解。
	limit := from.AddDate(5, 0, 0)

	cursor := from.Truncate(time.Minute).Add(time.Minute)
	if s.withSecond {
		cursor = from.Truncate(time.Second).Add(time.Second)
	}
	for cursor.Before(limit) {
		if !s.month[int(cursor.Month())] {
			cursor = time.Date(cursor.Year(), cursor.Month(), 1, 0, 0, 0, 0, cursor.Location()).
				AddDate(0, 1, 0)
			continue
		}
		if !s.matchesDay(cursor) {
			cursor = time.Date(cursor.Year(), cursor.Month(), cursor.Day(), 0, 0, 0, 0, cursor.Location()).
				AddDate(0, 0, 1)
			continue
		}
		if !s.hour[cursor.Hour()] {
			cursor = time.Date(cursor.Year(), cursor.Month(), cursor.Day(), cursor.Hour(), 0, 0, 0, cursor.Location()).
				Add(time.Hour)
			continue
		}
		if !s.minute[cursor.Minute()] {
			cursor = cursor.Add(time.Minute)
			continue
		}
		if !s.second[cursor.Second()] {
			cursor = cursor.Add(time.Second)
			continue
		}
		return cursor, true
	}
	return time.Time{}, false
}

// matchesDay 判断日期是否满足日与星期的约束。
//
// 日与星期都限定时按 crontab 的传统语义：**两者取并集**。
func (s *cronSchedule) matchesDay(t time.Time) bool {
	domMatch := s.dayOfMonth[t.Day()]
	dowMatch := s.dayOfWeek[int(t.Weekday())]

	switch {
	case s.dayOfMonthAny && s.dayOfWeekAny:
		return true
	case s.dayOfMonthAny:
		return dowMatch
	case s.dayOfWeekAny:
		return domMatch
	default:
		return domMatch || dowMatch
	}
}

// parseCron 解析五段式或六段式 crontab 表达式。
func parseCron(fields []string) (*cronSchedule, error) {
	offset := 0
	second := map[int]bool{0: true}
	switch len(fields) {
	case cronFieldCount:
	case cronFieldCountWithSecond:
		offset = 1
		parsed, err := parseCronField(fields[0], 0, 59, "second")
		if err != nil {
			return nil, err
		}
		second = parsed
	default:
		return nil, invalidCronField("expression")
	}

	minute, err := parseCronField(fields[offset], 0, 59, "minute")
	if err != nil {
		return nil, err
	}
	hour, err := parseCronField(fields[offset+1], 0, 23, "hour")
	if err != nil {
		return nil, err
	}
	dom, err := parseCronField(fields[offset+2], 1, 31, "dayOfMonth")
	if err != nil {
		return nil, err
	}
	month, err := parseCronField(fields[offset+3], 1, 12, "month")
	if err != nil {
		return nil, err
	}
	dow, err := parseCronField(fields[offset+4], 0, 7, "dayOfWeek")
	if err != nil {
		return nil, err
	}

	// 星期字段的 7 与 0 都表示周日。
	if dow[7] {
		dow[0] = true
	}

	return &cronSchedule{
		second:        second,
		minute:        minute,
		hour:          hour,
		dayOfMonth:    dom,
		month:         month,
		dayOfWeek:     dow,
		dayOfMonthAny: fields[offset+2] == "*",
		dayOfWeekAny:  fields[offset+4] == "*",
		withSecond:    len(fields) == cronFieldCountWithSecond,
	}, nil
}

// parseCronField 解析一个 crontab 字段。
//
// 支持 `*`、`a`、`a-b`、`*/n`、`a-b/n` 与逗号列表。
func parseCronField(field string, min, max int, name string) (map[int]bool, error) {
	out := map[int]bool{}

	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, invalidCronField(name)
		}

		step := 1
		if idx := strings.Index(part, "/"); idx >= 0 {
			parsed, err := strconv.Atoi(part[idx+1:])
			if err != nil || parsed <= 0 {
				return nil, invalidCronField(name)
			}
			step = parsed
			part = part[:idx]
		}

		start, end := min, max
		switch {
		case part == "*":
		case strings.Contains(part, "-"):
			bounds := strings.SplitN(part, "-", 2)
			low, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
			if err != nil {
				return nil, invalidCronField(name)
			}
			high, err := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err != nil {
				return nil, invalidCronField(name)
			}
			start, end = low, high
		default:
			value, err := strconv.Atoi(part)
			if err != nil {
				return nil, invalidCronField(name)
			}
			start, end = value, value
		}

		if start < min || end > max || start > end {
			return nil, invalidCronField(name)
		}

		for v := start; v <= end; v += step {
			out[v] = true
		}
	}

	if len(out) == 0 {
		return nil, invalidCronField(name)
	}
	return out, nil
}

// invalidCronField 构造 crontab 表达式非法的错误。
//
// 只回显字段名，不回显表达式原文。
func invalidCronField(name string) error {
	return toolerr.Newf(toolerr.CodeInvalidCron, map[string]any{
		"field": name,
	})
}
