package stats

// nullIfEmpty 把空串转为 nil。
//
// 可空列用 NULL 而不是空串，以便聚合查询用
// `coalesce(visitor_key, ip_day_hash)` 正确回退：
// 空串是**有效值**，coalesce 不会跳过它。
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
