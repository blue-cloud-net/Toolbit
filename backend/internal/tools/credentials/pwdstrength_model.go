package credentials

// strengthModelVersion 是当前接入的模型版本。
//
// 它写进响应与文档：模型升级时结果口径可能变化，
// 用户与运维都需要能看出用的是哪一版。
const strengthModelVersion = "v1.1.0"

// strengthFeedbackCodes 把模型输出的**英文反馈**映射成稳定码。
//
// 为什么要有这层映射：
//
//   - 模型只输出英文文案，直接透传会让接口出现与界面语言不一致的英文；
//   - 前端要按界面语言渲染文案，服务端只应给出**语义**。
//
// 未登记的文案一律降级为 `generic_advice`：
// **任何模型原文都不会进入响应**。
var strengthFeedbackCodes = map[string]string{
	// 常见口令词典。
	"This is a top-10 common password":            "top10_common_password",
	"This is a top-100 common password":           "top100_common_password",
	"This is a very common password":              "very_common_password",
	"This is similar to a commonly used password": "similar_to_common_password",

	// 词表命中。
	"A word by itself is easy to guess":                  "single_word",
	"Names and surnames by themselves are easy to guess": "name_surname",
	"Common names and surnames are easy to guess":        "common_name_surname",

	// 键盘路径。
	"Short keyboard patterns are easy to guess":     "short_keyboard_pattern",
	"Straight rows of keys are easy to guess":       "straight_keyboard_row",
	"Use a longer keyboard pattern with more turns": "longer_keyboard_pattern",

	// 重复与序列。
	`Repeats like "abcabcabc" are only slightly harder to guess than "abc"`: "repeated_pattern",
	`Repeats like "aaa" are easy to guess`:                                  "repeated_pattern",
	"Avoid repeated words and characters.":                                  "avoid_repeats",
	`Sequences like "abc" or "6543" are easy to guess.`:                     "sequence_pattern",
	"Avoid sequences": "avoid_sequences",

	// 年份与日期。
	"Recent years are easy to guess.":                     "recent_year",
	"Avoid recent years":                                  "avoid_recent_years",
	"Avoid years that are associated with you":            "avoid_personal_years",
	"Avoid years that are associated with you.":           "avoid_personal_years",
	"Dates are often easy to guess.":                      "date_pattern",
	"Avoid dates and years that are associated with you.": "avoid_personal_dates",

	// 变形。
	"Capitalization doesn't help very much":                                  "capitalization_ineffective",
	"All-uppercase is almost as easy to guess as all-lowercase":              "all_uppercase_ineffective",
	"Reversed words aren't much harder to guess":                             "reversed_word",
	"Predictable substitutions like '@' instead of 'a' don't help very much": "predictable_substitution",

	// 通用建议。
	"Use a few words, avoid common phrases":              "use_multiple_words",
	"No need for symbols, digits, or uppercase letters":  "no_need_for_symbols",
	"Add another word or two. Uncommon words are better": "add_another_word",
}

// strengthGenericAdviceCode 是未登记反馈的兜底码。
const strengthGenericAdviceCode = "generic_advice"

// mapFeedback 把单条模型反馈映射成稳定码。
//
// 空反馈返回空串（表示没有这一项）。
func mapFeedback(text string) string {
	if text == "" {
		return ""
	}
	if code, ok := strengthFeedbackCodes[text]; ok {
		return code
	}
	return strengthGenericAdviceCode
}

// mapFeedbackList 把一组模型反馈映射成稳定码列表。
//
// 空列表返回**空切片**而不是 nil：前端与契约测试依赖结构化数组恒为 `[]`。
func mapFeedbackList(texts []string) []string {
	out := make([]string, 0, len(texts))
	for _, text := range texts {
		if text == "" {
			continue
		}
		out = append(out, mapFeedback(text))
	}
	return out
}
