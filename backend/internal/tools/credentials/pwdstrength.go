package credentials

import (
	"context"
	"math"
	"unicode/utf8"

	"github.com/eljamo/zxcvbn"
	"github.com/eljamo/zxcvbn/match"
	"github.com/eljamo/zxcvbn/scoring"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// password-strength 的参数边界。
const (
	// MaxStrengthPasswordLength 是口令的最大字符数。
	MaxStrengthPasswordLength = 128
	// MaxStrengthUserInputs 是附加词的个数上限。
	MaxStrengthUserInputs = 8
	// MaxStrengthUserInputLength 是单个附加词的字符数上限。
	MaxStrengthUserInputLength = 64
)

// password-strength 的强度等级。
const (
	// StrengthLevelVeryWeak 表示极弱。
	StrengthLevelVeryWeak = "very_weak"
	// StrengthLevelWeak 表示弱。
	StrengthLevelWeak = "weak"
	// StrengthLevelFair 表示一般。
	StrengthLevelFair = "fair"
	// StrengthLevelStrong 表示强。
	StrengthLevelStrong = "strong"
	// StrengthLevelVeryStrong 表示很强。
	StrengthLevelVeryStrong = "very_strong"
)

// password-strength 的破解场景。
//
// 场景只说明**假设的攻击速率**，不代表真实攻击者的能力。
const (
	// StrengthScenarioOnlineThrottled 表示在线尝试且有频率限制。
	StrengthScenarioOnlineThrottled = "online_throttled_100_per_hour"
	// StrengthScenarioOnlineUnthrottled 表示在线尝试且无频率限制。
	StrengthScenarioOnlineUnthrottled = "online_unthrottled_10_per_second"
	// StrengthScenarioOfflineSlow 表示离线爆破慢哈希（如加盐 SHA-1）。
	StrengthScenarioOfflineSlow = "offline_slow_hashing_1e4_per_second"
	// StrengthScenarioOfflineFast 表示离线爆破快哈希（如 MD5）。
	StrengthScenarioOfflineFast = "offline_fast_hashing_1e10_per_second"
)

// 模型的已知局限（稳定码，由前端渲染文案）。
const (
	// LimitationEnglishOnly 表示词表只覆盖英文。
	LimitationEnglishOnly = "english_dictionaries_only"
	// LimitationNoChinesePatterns 表示不识别中文与拼音口令模式。
	LimitationNoChinesePatterns = "no_chinese_patterns"
	// LimitationEstimateOnly 表示结果是估计值，不是保证。
	LimitationEstimateOnly = "estimate_not_guarantee"
)

// PasswordStrengthRequest 是口令强度评估工具的请求。
type PasswordStrengthRequest struct {
	// Password 是待评估的口令；必填。
	Password string `json:"password"`
	// UserInputs 是附加词（站点名、用户名、邮箱前缀等）。
	//
	// 出现在附加词里的片段会被**重点**惩罚。
	UserInputs []string `json:"userInputs"`
}

// StrengthPattern 是口令里的一段可猜测模式。
//
// 它**不包含**匹配到的原文：只给出位置、类型与猜测量级。
type StrengthPattern struct {
	// Type 是模式类型：dictionary | spatial | repeat | sequence | regexp | date | bruteforce。
	Type string `json:"type"`
	// Start 是起始位置（字符下标，0-based）。
	Start int `json:"start"`
	// End 是结束位置（字符下标，不含）。
	End int `json:"end"`
	// Length 是该段的长度（字符数）。
	Length int `json:"length"`
	// GuessesLog10 是该段的猜测量级（以 10 为底的对数）。
	GuessesLog10 float64 `json:"guessesLog10"`
	// Dictionary 是命中的词表名；仅 dictionary 类型有值。
	Dictionary string `json:"dictionary,omitempty"`
	// Rank 是词表中的排名；仅 dictionary 类型有值。
	Rank int `json:"rank,omitempty"`
	// SequenceName 是序列名（如 qwerty）；仅 spatial 类型有值。
	SequenceName string `json:"sequenceName,omitempty"`
	// Turns 是键盘路径的转折次数；仅 spatial 类型有值。
	Turns int `json:"turns,omitempty"`
	// L33t 表示该段使用了字符替换。
	L33t bool `json:"l33t,omitempty"`
	// Reversed 表示该段是反写的。
	Reversed bool `json:"reversed,omitempty"`
	// Year 是识别出的年份；仅 date 类型有值。
	Year int `json:"year,omitempty"`
}

// StrengthScenario 是一种攻击假设下的破解时间。
type StrengthScenario struct {
	// ID 是场景标识。
	ID string `json:"id"`
	// Log10Seconds 是破解耗时的以 10 为底的对数（秒）。
	Log10Seconds float64 `json:"log10Seconds"`
	// GuessesPerSecond 是该场景假设的尝试速率。
	GuessesPerSecond float64 `json:"guessesPerSecond"`
}

// StrengthModelInfo 是所用模型的信息。
type StrengthModelInfo struct {
	// Name 是模型名。
	Name string `json:"name"`
	// Version 是模型版本。
	Version string `json:"version"`
	// Dictionaries 是参与匹配的词表。
	Dictionaries []string `json:"dictionaries"`
	// Languages 是词表覆盖的语言。
	Languages []string `json:"languages"`
	// Limitations 是模型的已知局限（稳定码）。
	Limitations []string `json:"limitations"`
}

// PasswordStrengthResult 是口令强度评估工具的响应。
type PasswordStrengthResult struct {
	// Score 是模型给出的分数（0–4）。
	Score int `json:"score"`
	// Level 是强度等级（稳定码）。
	Level string `json:"level"`
	// GuessesLog10 是整体猜测量级（以 10 为底的对数）。
	GuessesLog10 float64 `json:"guessesLog10"`
	// Patterns 是口令中可猜测的模式列表。
	Patterns []StrengthPattern `json:"patterns"`
	// Warnings 是风险提示（稳定码）。
	Warnings []string `json:"warnings"`
	// Suggestions 是改进建议（稳定码）。
	Suggestions []string `json:"suggestions"`
	// Scenarios 是不同攻击假设下的破解时间。
	Scenarios []StrengthScenario `json:"scenarios"`
	// Model 是模型信息。
	Model StrengthModelInfo `json:"model"`
}

// Validate 做字段级校验。
func (r *PasswordStrengthRequest) Validate() error {
	if r.Password == "" {
		return tools.MissingField("password")
	}
	if n := utf8.RuneCountInString(r.Password); n > MaxStrengthPasswordLength {
		return tools.InvalidField("password",
			[]int{1, MaxStrengthPasswordLength}, n)
	}
	if len(r.UserInputs) > MaxStrengthUserInputs {
		return tools.InvalidField("userInputs",
			[]int{0, MaxStrengthUserInputs}, len(r.UserInputs))
	}
	for i, item := range r.UserInputs {
		if n := utf8.RuneCountInString(item); n > MaxStrengthUserInputLength {
			return tools.InvalidField("userInputs",
				[]int{0, MaxStrengthUserInputLength}, n)
		}
		if item == "" {
			return tools.InvalidField("userInputs", "non-empty", i)
		}
	}
	return nil
}

// PasswordStrength 评估口令的抗猜测强度。
//
// 它与 `password-policy` **相互独立**：策略检查回答「是否满足站点规则」，
// 强度评估回答「有多难被猜到」。两者不可互相替代。
//
// 结果是**估计**，不是保证：模型只覆盖英文词表与常见模式。
func PasswordStrength(_ context.Context, req *PasswordStrengthRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	res := strengthEstimator.PasswordStrength(req.Password, req.UserInputs)

	result := PasswordStrengthResult{
		Score:        res.Score,
		Level:        strengthLevel(res.Score),
		GuessesLog10: res.GuessesLog10,
		Patterns:     buildPatterns(req.Password, res.Sequence),
		Warnings:     mapFeedbackList([]string{res.Feedback.Warning}),
		Suggestions:  mapFeedbackList(res.Feedback.Suggestions),
		Scenarios:    buildScenarios(res.CrackTimesSeconds),
		Model:        strengthModelInfo(),
	}
	return tools.Result{Data: result}, nil
}

// strengthLevel 把分数映射成稳定等级码。
func strengthLevel(score int) string {
	switch score {
	case 0:
		return StrengthLevelVeryWeak
	case 1:
		return StrengthLevelWeak
	case 2:
		return StrengthLevelFair
	case 3:
		return StrengthLevelStrong
	default:
		return StrengthLevelVeryStrong
	}
}

// buildPatterns 把模型给出的匹配序列转成响应条目。
//
// **只输出位置与类型**：匹配到的原文一律不回显。
func buildPatterns(password string, sequence []*match.Match) []StrengthPattern {
	patterns := make([]StrengthPattern, 0, len(sequence))
	for _, m := range sequence {
		if m == nil {
			continue
		}
		start, end := runeRange(password, m.I, m.J)
		guesses := scoring.EstimateGuesses(m, password)
		log10 := 0.0
		if guesses > 0 {
			log10 = math.Log10(guesses)
		}
		patterns = append(patterns, StrengthPattern{
			Type:         m.Pattern,
			Start:        start,
			End:          end,
			Length:       end - start,
			GuessesLog10: log10,
			Dictionary:   m.DictionaryName,
			Rank:         m.Rank,
			SequenceName: m.SequenceName,
			Turns:        m.Turns,
			L33t:         m.L33t,
			Reversed:     m.Reversed,
			Year:         m.Year,
		})
	}
	return patterns
}

// runeRange 把模型的字节偏移换算成字符区间（0-based，end 不含）。
func runeRange(password string, i, j int) (start int, end int) {
	b := []byte(password)
	if i < 0 {
		i = 0
	}
	if i > len(b) {
		i = len(b)
	}
	// 模型的 J 是**闭区间**的字节偏移。
	if j < i {
		j = i
	}
	if j >= len(b) {
		j = len(b) - 1
	}
	start = utf8.RuneCountInString(password[:i])
	end = utf8.RuneCountInString(password[:j+1])
	return start, end
}

// buildScenarios 把模型的破解时间映射成响应条目。
func buildScenarios(crackTimes map[string]float64) []StrengthScenario {
	specs := []struct {
		id   string
		key  string
		rate float64
	}{
		{StrengthScenarioOnlineThrottled, "online_throttling_100_per_hour", 100.0 / 3600.0},
		{StrengthScenarioOnlineUnthrottled, "online_no_throttling_10_per_second", 10},
		{StrengthScenarioOfflineSlow, "offline_slow_hashing_1e4_per_second", 1e4},
		{StrengthScenarioOfflineFast, "offline_fast_hashing_1e10_per_second", 1e10},
	}
	out := make([]StrengthScenario, 0, len(specs))
	for _, spec := range specs {
		seconds, ok := crackTimes[spec.key]
		if !ok || seconds <= 0 {
			continue
		}
		out = append(out, StrengthScenario{
			ID:               spec.id,
			Log10Seconds:     math.Log10(seconds),
			GuessesPerSecond: spec.rate,
		})
	}
	return out
}

// strengthModelInfo 返回模型信息。
func strengthModelInfo() StrengthModelInfo {
	return StrengthModelInfo{
		Name:    "zxcvbn",
		Version: strengthModelVersion,
		Dictionaries: []string{
			"passwords",
			"english_wikipedia",
			"surnames",
			"male_names",
			"female_names",
			"user_inputs",
		},
		Languages: []string{"en"},
		Limitations: []string{
			LimitationEnglishOnly,
			LimitationNoChinesePatterns,
			LimitationEstimateOnly,
		},
	}
}

// strengthEstimator 是口令强度评估器。
//
// 它在包初始化时创建一次：模型内部的词表是包级常量，
// 每次请求重建没有收益。
var strengthEstimator = zxcvbn.NewEstimator(zxcvbn.Config{})
