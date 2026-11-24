package network

import (
	"testing"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// dnssecTestKey 是测试用的 DNSKEY 公钥（base64）。
const dnssecTestKey = "AwEAAaz/tAm8yTn4Mfeh5eyI96WSVexTBAvkMgJzkKTOiW1vkIbzxeF3+/4RgWOq7HrxRixHlFlExOLAJr5emLvN7SWXgnLh4+B5xQlNVz8Og8kvArMtNROxVQuCaSnIDdD5LKyWbRd2n9WGe2R8PzgCmr3EgVLrjyBxWezF0jLHwVN8efS3rCj/EWgvIWgb9tarpVUDK/b58Da+sqqls3eNbuv7pr+eoZG+SrDK6nWeL3c6H5Apxz7LjVc1uTIdsIXxuOLYA4/ilBmSVIzuDWfdRUfhHdY6+cn8HFRm+2hM8AnXGXws9555KrUB5qihylGa8subX2Nn6UwNR1AkUTV74bU="

// testDSRecord 构造一条 DS 记录。
func testDSRecord(digest string) *dns.DS {
	return &dns.DS{
		Hdr:        dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeDS, Class: dns.ClassINET, Ttl: 3600},
		KeyTag:     12345,
		Algorithm:  13,
		DigestType: 2,
		Digest:     digest,
	}
}

// testDNSKEYRecord 构造一条 DNSKEY 记录。
func testDNSKEYRecord(key string) *dns.DNSKEY {
	return &dns.DNSKEY{
		Hdr:       dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeDNSKEY, Class: dns.ClassINET, Ttl: 3600},
		Flags:     257,
		Protocol:  3,
		Algorithm: 13,
		PublicKey: key,
	}
}

// testRRSIGRecord 构造一条 RRSIG 记录。
func testRRSIGRecord(signer string) *dns.RRSIG {
	return &dns.RRSIG{
		Hdr:         dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeRRSIG, Class: dns.ClassINET, Ttl: 3600},
		TypeCovered: dns.TypeA,
		Algorithm:   13,
		Labels:      2,
		OrigTtl:     3600,
		Expiration:  1735689600,
		Inception:   1733011200,
		KeyTag:      12345,
		SignerName:  signer,
		Signature:   "oJB1W6WNGv+ldvQ3WDG0MQkg5IEhjRip8WTrPYGv07h108dUKGMeDPKijVCHX3DDKdfb+v6oB9wfuh3DTJXUAfI/M0zmO/zz8bW0Rznl8O3tGNazPwQKkRN20XPXV6nwwfoXmJQbsLNrLfkGJ5D6fwFm8nN+6pBzeDQfsS3Ap3o=",
	}
}

func TestDNSRecordTypesIncludeDNSSEC(t *testing.T) {
	t.Parallel()

	types := DNSRecordTypes()
	seen := make(map[string]bool, len(types))
	for _, typ := range types {
		seen[typ] = true
	}
	for _, want := range []string{"DS", "DNSKEY", "RRSIG"} {
		if !seen[want] {
			t.Errorf("记录类型列表缺少 %s：%v", want, types)
		}
	}
}

func TestDNSLookupAcceptsDNSSECTypes(t *testing.T) {
	t.Parallel()

	for _, typ := range []string{"DS", "DNSKEY", "RRSIG", "ds", "dnskey", "rrsig"} {
		req := &DNSLookupRequest{Host: "example.com", Type: typ}
		if err := req.Validate(); err != nil {
			t.Errorf("type=%s 应当被接受：%v", typ, err)
		}
	}
}

func TestDNSLookupRejectsUnknownType(t *testing.T) {
	t.Parallel()

	err := (&DNSLookupRequest{Host: "example.com", Type: "DSS"}).Validate()
	if err == nil {
		t.Fatal("未知类型应当报错")
	}
	assertCode(t, err, toolerr.CodeInvalidField)
}

func TestRenderAnswersDNSSECDetails(t *testing.T) {
	t.Parallel()

	rrs := []dns.RR{
		testDSRecord("2BB183AF5F22588179A53B0A98631FAD1A292118"),
		testDNSKEYRecord(dnssecTestKey),
		testRRSIGRecord("example.com."),
	}
	answers, err := renderAnswers(rrs, "ANY")
	if err != nil {
		t.Fatalf("渲染失败：%v", err)
	}
	if len(answers) != 3 {
		t.Fatalf("记录数 = %d，期望 3", len(answers))
	}

	ds := answers[0]
	if ds.Type != "DS" {
		t.Fatalf("类型 = %s，期望 DS", ds.Type)
	}
	if ds.Details["keyTag"] != "12345" || ds.Details["algorithm"] != "13" || ds.Details["digestType"] != "2" {
		t.Errorf("DS 关键字段不符：%v", ds.Details)
	}
	if ds.Details["digest"] != "2BB183AF5F22588179A53B0A98631FAD1A292118" {
		t.Errorf("DS digest = %s", ds.Details["digest"])
	}

	key := answers[1]
	if key.Type != "DNSKEY" {
		t.Fatalf("类型 = %s，期望 DNSKEY", key.Type)
	}
	if key.Details["flags"] != "257" || key.Details["protocol"] != "3" || key.Details["algorithm"] != "13" {
		t.Errorf("DNSKEY 关键字段不符：%v", key.Details)
	}
	if key.Details["publicKey"] == "" {
		t.Error("DNSKEY 应当给出公钥")
	}

	sig := answers[2]
	if sig.Type != "RRSIG" {
		t.Fatalf("类型 = %s，期望 RRSIG", sig.Type)
	}
	if sig.Details["typeCovered"] != "A" || sig.Details["keyTag"] != "12345" {
		t.Errorf("RRSIG 关键字段不符：%v", sig.Details)
	}
	if sig.Details["signer"] != "example.com" {
		t.Errorf("RRSIG 签名者 = %s，期望 example.com", sig.Details["signer"])
	}
	if sig.Details["origTtl"] != "3600" || sig.Details["labels"] != "2" {
		t.Errorf("RRSIG 关键字段不符：%v", sig.Details)
	}
	if sig.Details["expiration"] == "" || sig.Details["inception"] == "" {
		t.Errorf("RRSIG 应当给出签名时间：%v", sig.Details)
	}
}

func TestRenderAnswersFiltersByType(t *testing.T) {
	t.Parallel()

	rrs := []dns.RR{testDSRecord("2BB183AF5F22588179A53B0A98631FAD1A292118"), testRRSIGRecord("example.com.")}
	answers, err := renderAnswers(rrs, "DS")
	if err != nil {
		t.Fatalf("渲染失败：%v", err)
	}
	if len(answers) != 1 || answers[0].Type != "DS" {
		t.Fatalf("按类型过滤后的记录不符：%v", answers)
	}
}

func TestRenderAnswersRejectsBrokenDNSSECRecord(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		rr   dns.RR
	}{
		{"DS 摘要不是十六进制", testDSRecord("ZZZZ")},
		{"DNSKEY 公钥不是 base64", testDNSKEYRecord("!!!not-base64!!!")},
		{"RRSIG 签名不是 base64", &dns.RRSIG{
			Hdr:         dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeRRSIG, Class: dns.ClassINET},
			TypeCovered: dns.TypeA,
			Algorithm:   13,
			SignerName:  "example.com.",
			Signature:   "!!!not-base64!!!",
		}},
		{"RRSIG 签名人为空", &dns.RRSIG{
			Hdr:         dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeRRSIG, Class: dns.ClassINET},
			TypeCovered: dns.TypeA,
			Algorithm:   13,
			SignerName:  " ",
			Signature:   "oJB1W6WNGv+ldvQ3WDG0MQkg5IEhjRip8WTrPYGv07h108dUKGMeDPKijVCHX3DDKdfb+v6oB9wfuh3DTJXUAfI/M0zmO/zz8bW0Rznl8O3tGNazPwQKkRN20XPXV6nwwfoXmJQbsLNrLfkGJ5D6fwFm8nN+6pBzeDQfsS3Ap3o=",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := renderAnswers([]dns.RR{tc.rr}, "ANY")
			if err == nil {
				t.Fatal("坏记录应当报错")
			}
			assertCode(t, err, toolerr.CodeDNSError)
		})
	}
}

func TestParseDNSSECRecords(t *testing.T) {
	t.Parallel()

	rrs := []dns.RR{
		testDSRecord("2BB183AF5F22588179A53B0A98631FAD1A292118"),
		testDNSKEYRecord(dnssecTestKey),
		testRRSIGRecord("example.com."),
	}
	records, err := parseDNSSECRecords(rrs)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(records.DS) != 1 {
		t.Errorf("DS 数 = %d，期望 1", len(records.DS))
	}
	if len(records.DNSKEY) != 1 {
		t.Errorf("DNSKEY 数 = %d，期望 1", len(records.DNSKEY))
	}
	if len(records.RRSIG) != 1 {
		t.Errorf("RRSIG 数 = %d，期望 1", len(records.RRSIG))
	}
}

func TestParseDNSSECRecordsRejectsBrokenRecord(t *testing.T) {
	t.Parallel()

	_, err := parseDNSSECRecords([]dns.RR{testDSRecord("ZZZZ")})
	if err == nil {
		t.Fatal("坏记录应当报错")
	}
	assertCode(t, err, toolerr.CodeDNSError)
}

func TestDNSsecRecordDetailsIgnoresOtherTypes(t *testing.T) {
	t.Parallel()

	details, err := dnssecRecordDetails(&dns.A{
		Hdr: dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeA, Class: dns.ClassINET},
		A:   []byte{192, 0, 2, 1},
	})
	if err != nil {
		t.Fatalf("常规记录不应报错：%v", err)
	}
	if details != nil {
		t.Errorf("常规记录不应有额外字段：%v", details)
	}
}
