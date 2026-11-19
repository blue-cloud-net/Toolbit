package catalog

import (
	"strings"
	"testing"
)

func TestLoadEmbeddedCatalog(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}
	if c.Version != Version {
		t.Errorf("目录版本 = %d，期望 %d", c.Version, Version)
	}
	if got, want := len(c.Tools), 110; got != want {
		t.Errorf("工具数量 = %d，期望 %d", got, want)
	}
	if got, want := len(c.Categories), 11; got != want {
		t.Errorf("分类数量 = %d，期望 %d", got, want)
	}
}

func TestCatalogInvariants(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}

	categorySlugs := make(map[string]bool, len(c.Categories))
	for _, cat := range c.Categories {
		categorySlugs[cat.Slug] = true
	}

	seen := make(map[string]bool, len(c.Tools))
	// 分类 slug → 该分类内已出现的工具数（用于校验 order 连续）。
	seq := make(map[string]int, len(c.Tools))
	for _, tool := range c.Tools {
		if seen[tool.Slug] {
			t.Errorf("工具 slug 重复：%s", tool.Slug)
		}
		seen[tool.Slug] = true

		if !slugPattern.MatchString(tool.Slug) {
			t.Errorf("工具 slug 不符合 kebab-case：%s", tool.Slug)
		}
		if !categorySlugs[tool.Category] {
			t.Errorf("工具 %s 引用了不存在的分类：%s", tool.Slug, tool.Category)
		}
		if !validRateClasses[tool.RateClass] {
			t.Errorf("工具 %s 的 rateClass 非法：%s", tool.Slug, tool.RateClass)
		}
		if tool.MaxBodyBytes <= 0 {
			t.Errorf("工具 %s 的 maxBodyBytes 非法：%d", tool.Slug, tool.MaxBodyBytes)
		}
		if tool.TimeoutMs <= 0 {
			t.Errorf("工具 %s 的 timeoutMs 非法：%d", tool.Slug, tool.TimeoutMs)
		}

		// order 由文件内的位置推导，必须在分类内连续且从 1 开始。
		seq[tool.Category]++
		if tool.Order != seq[tool.Category] {
			t.Errorf("工具 %s 的 order = %d，期望 %d", tool.Slug, tool.Order, seq[tool.Category])
		}
	}
}

// TestCategoryOrderIsPositional 断言分类 order 由位置推导且连续。
func TestCategoryOrderIsPositional(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}
	for i, cat := range c.Categories {
		if cat.Order != i+1 {
			t.Errorf("分类 %s 的 order = %d，期望 %d", cat.Slug, cat.Order, i+1)
		}
	}
}

func TestToolLookupIsCaseSensitive(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}
	if _, ok := c.Tool("base64"); !ok {
		t.Error("应能按 slug 找到 base64")
	}
	if _, ok := c.Tool("Base64"); ok {
		t.Error("slug 查询必须大小写敏感")
	}
	if _, ok := c.Tool("BASE64"); ok {
		t.Error("slug 查询必须大小写敏感")
	}
}

func TestParseRejectsInvalidCatalog(t *testing.T) {
	cases := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{
			name:    "非 kebab-case 的 slug",
			yaml:    catalogYAML("Bad_Slug", "encoding", "light"),
			wantErr: "kebab-case",
		},
		{
			name:    "不存在的分类",
			yaml:    catalogYAML("demo", "nope", "light"),
			wantErr: "不存在的分类",
		},
		{
			name:    "非法 rateClass",
			yaml:    catalogYAML("demo", "encoding", "extreme"),
			wantErr: "rateClass",
		},
		{
			name:    "maxBodyBytes 非正",
			yaml:    catalogYAML("demo", "encoding", "light", "0"),
			wantErr: "maxBodyBytes",
		},
		{
			name:    "timeoutMs 非正",
			yaml:    catalogYAML("demo", "encoding", "light", "1024", "0"),
			wantErr: "timeoutMs",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.yaml))
			if err == nil {
				t.Fatal("期望校验失败，但通过了")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("错误信息 = %q，期望包含 %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestParseRejectsDuplicateSlug(t *testing.T) {
	yaml := `
version: 1
categories:
  - slug: encoding
    icon: code
tools:
  - slug: demo
    category: encoding
    enabled: true
    rateClass: light
    maxBodyBytes: 1024
    timeoutMs: 1000
    sensitive: false
    autoRun: false
    wide: false
  - slug: demo
    category: encoding
    enabled: true
    rateClass: light
    maxBodyBytes: 1024
    timeoutMs: 1000
    sensitive: false
    autoRun: false
    wide: false
`
	_, err := Parse([]byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "重复") {
		t.Errorf("重复 slug 应当报错，实际：%v", err)
	}
}

func TestEnabledToolsAndGroups(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}
	enabled := c.EnabledTools()
	if len(enabled) == 0 {
		t.Fatal("应至少有一个已启用的工具")
	}
	groups := c.ToolsByCategory()
	if len(groups) == 0 {
		t.Fatal("分类分组不应为空")
	}
	for slug, list := range groups {
		for i := 1; i < len(list); i++ {
			if list[i-1].Order > list[i].Order {
				t.Errorf("分类 %s 内工具未按 order 升序", slug)
				break
			}
		}
	}
}

func TestCategorySlugsSortedByOrder(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("加载内嵌目录失败: %v", err)
	}
	slugs := c.CategorySlugs()
	if len(slugs) != len(c.Categories) {
		t.Fatalf("分类 slug 数量 = %d，期望 %d", len(slugs), len(c.Categories))
	}
	for i := 1; i < len(slugs); i++ {
		if c.categoryOrder(slugs[i-1]) > c.categoryOrder(slugs[i]) {
			t.Errorf("分类未按 order 升序：%s 在 %s 之前", slugs[i-1], slugs[i])
		}
	}
}

// catalogYAML 构造一个最小可用的目录 YAML，参数可按需覆盖。
//
// 参数：slug、分类、限流档位，以及可选的 maxBodyBytes、timeoutMs 覆盖值。
func catalogYAML(slug, category, rateClass string, extra ...string) string {
	fields := []string{
		"  - slug: " + slug,
		"    category: " + category,
		"    enabled: true",
		"    rateClass: " + rateClass,
	}
	// 依次填充可选覆盖项：maxBodyBytes、timeoutMs。
	defaults := []string{"1024", "1000"}
	for i := 0; i < len(defaults); i++ {
		val := defaults[i]
		if i < len(extra) {
			val = extra[i]
		}
		fields = append(fields, "    "+[]string{"maxBodyBytes", "timeoutMs"}[i]+": "+val)
	}
	fields = append(fields,
		"    sensitive: false",
		"    autoRun: false",
		"    wide: false",
	)
	return "version: 1\ncategories:\n  - slug: encoding\n    icon: code\ntools:\n" +
		strings.Join(fields, "\n") + "\n"
}
