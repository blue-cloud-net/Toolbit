package stats

import "strings"

// crawlerMarkers 是爬虫 UA 的特征片段。
//
// 命中任一特征即视为爬虫，**不**计入任何统计指标。
// 匹配在内存中完成：UA 原文既不入库，也不入日志。
var crawlerMarkers = []string{
	"bot",
	"spider",
	"crawler",
	"crawl",
	"slurp",
	"search",
	"archiver",
	"scraper",
	"curl/",
	"wget/",
	"python-requests",
	"python-urllib",
	"httpclient",
	"headlesschrome",
	"phantomjs",
	"facebookexternalhit",
	"bingpreview",
	"monitoring",
	"uptime",
	"pingdom",
}

// IsCrawler 判断 User-Agent 是否属于爬虫或自动化客户端。
//
// ua 为空时**不**判定为爬虫：空 UA 是正常的隐私配置，
// 不应因此把真实用户的调用排除在统计之外。
//
// 该判断是**近似**的：特征列表可能误伤少量真实客户端，
// 也不会漏掉刻意伪装 UA 的爬虫。统计口径里据此说明。
func IsCrawler(ua string) bool {
	if ua == "" {
		return false
	}
	lower := strings.ToLower(ua)
	for _, marker := range crawlerMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
