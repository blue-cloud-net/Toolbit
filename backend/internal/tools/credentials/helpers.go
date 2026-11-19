package credentials

import "strings"

// containsString 报告列表中是否含有该字符串。
func containsString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// trimAll 去除字符串首尾的空白字符。
func trimAll(s string) string {
	return strings.TrimSpace(s)
}
