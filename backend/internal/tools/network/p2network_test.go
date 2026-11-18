package network

import (
	"testing"
)

// TestNormalizeHostAcceptsIPv6 覆盖「共享主机校验拒绝所有 IPv6 字面量」。
func TestNormalizeHostAcceptsIPv6(t *testing.T) {
	for _, host := range []string{
		"2001:4860:4860::8888",
		"::1",
		"fe80::1",
	} {
		if _, err := normalizeHost(host); err != nil {
			t.Errorf("IPv6 字面量 %q 应被接受：%v", host, err)
		}
	}
}

// TestNormalizeHostAcceptsIPv4AndDomain 覆盖「IPv4/IPv6/域名均可通过」。
func TestNormalizeHostAcceptsIPv4AndDomain(t *testing.T) {
	for _, host := range []string{"192.0.2.1", "example.com", "sub.example.com"} {
		if _, err := normalizeHost(host); err != nil {
			t.Errorf("主机 %q 应被接受：%v", host, err)
		}
	}
}

// TestNormalizeHostRejectsHostPort 覆盖「非法 host:port 仍拒绝」。
func TestNormalizeHostRejectsHostPort(t *testing.T) {
	for _, host := range []string{
		"example.com:443",
		"192.0.2.1:443",
		"http://example.com",
		"example.com/path",
	} {
		if _, err := normalizeHost(host); err == nil {
			t.Errorf("主机 %q 应被拒绝", host)
		}
	}
}

// TestMatchDNSValueTXTIsExact 覆盖「TXT 令牌错误地忽略令牌大小写」：
// TXT 必须按**精确文本**比对。
func TestMatchDNSValueTXTIsExact(t *testing.T) {
	if matchDNSValue(DomainVerifyDNS, "AbC", "abc") {
		t.Error("TXT 令牌大小写不同不应匹配")
	}
	if matchDNSValue(DomainVerifyDNS, "abc.", "abc") {
		t.Error("TXT 令牌多末尾点不应匹配")
	}
	if !matchDNSValue(DomainVerifyDNS, "abc", "abc") {
		t.Error("TXT 令牌完全相同应匹配")
	}
}

// TestMatchDNSValueCNAMEIsDomainLike 覆盖「CNAME 大小写和尾点等价仍匹配」。
func TestMatchDNSValueCNAMEIsDomainLike(t *testing.T) {
	if !matchDNSValue(DomainVerifyCNAME, "Target.Example.com.", "target.example.com") {
		t.Error("CNAME 大小写与末尾点应等价")
	}
	if matchDNSValue(DomainVerifyCNAME, "other.example.com", "target.example.com") {
		t.Error("CNAME 不同域名不应匹配")
	}
}
