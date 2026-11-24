package data

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestBuildQRPayload 断言各场景的载荷拼装与转义。
func TestBuildQRPayload(t *testing.T) {
	cases := []struct {
		name     string
		scenario QRScenario
		want     string
	}{
		{
			name:     "url 原样",
			scenario: QRScenario{Kind: QRScenarioURL, Fields: map[string]string{"url": "https://example.com/a?b=c"}},
			want:     "https://example.com/a?b=c",
		},
		{
			name:     "text 原样",
			scenario: QRScenario{Kind: QRScenarioText, Fields: map[string]string{"text": "Toolbit 二维码"}},
			want:     "Toolbit 二维码",
		},
		{
			name: "wifi 转义分隔符",
			scenario: QRScenario{Kind: QRScenarioWiFi, Fields: map[string]string{
				"ssid":       "My;Net,Home:Wifi",
				"password":   `p@ss"word`,
				"encryption": QRWiFiWPA,
			}},
			want: `WIFI:T:WPA;S:My\;Net\,Home\:Wifi;P:p@ss\"word;;`,
		},
		{
			name: "wifi 隐藏网络",
			scenario: QRScenario{Kind: QRScenarioWiFi, Fields: map[string]string{
				"ssid":       "Guest",
				"encryption": QRWiFiWPA,
				"hidden":     "true",
			}},
			want: "WIFI:T:WPA;S:Guest;H:true;;",
		},
		{
			name: "wifi 开放网络不带口令",
			scenario: QRScenario{Kind: QRScenarioWiFi, Fields: map[string]string{
				"ssid":       "Guest",
				"encryption": QRWiFiNoPass,
			}},
			want: "WIFI:T:nopass;S:Guest;;",
		},
		{
			name: "vcard 折行与转义",
			scenario: QRScenario{Kind: QRScenarioVCard, Fields: map[string]string{
				"name":  "John Smith",
				"phone": "+8613800000000",
				"email": "john@example.com",
				"org":   "Acme, Inc.",
				"title": "Dev",
			}},
			want: "BEGIN:VCARD\r\n" +
				"VERSION:3.0\r\n" +
				"N:Smith;John;;;\r\n" +
				"FN:John Smith\r\n" +
				"ORG:Acme\\, Inc.\r\n" +
				"TITLE:Dev\r\n" +
				"TEL;TYPE=CELL:+8613800000000\r\n" +
				"EMAIL:john@example.com\r\n" +
				"END:VCARD\r\n",
		},
		{
			name: "sms",
			scenario: QRScenario{Kind: QRScenarioSMS, Fields: map[string]string{
				"phone":   "+8613800000000",
				"message": "你好，扫码看看",
			}},
			want: "smsto:+8613800000000:你好，扫码看看",
		},
		{
			name: "email 百分号编码",
			scenario: QRScenario{Kind: QRScenarioEmail, Fields: map[string]string{
				"email":   "john@example.com",
				"subject": "hello world",
				"body":    "a&b=c",
			}},
			want: "mailto:john@example.com?subject=hello%20world&body=a%26b%3Dc",
		},
		{
			name: "email 无可选项",
			scenario: QRScenario{Kind: QRScenarioEmail, Fields: map[string]string{
				"email": "john@example.com",
			}},
			want: "mailto:john@example.com",
		},
		{
			name: "geo",
			scenario: QRScenario{Kind: QRScenarioGeo, Fields: map[string]string{
				"lat": "39.9042",
				"lon": "116.4074",
			}},
			want: "geo:39.9042,116.4074",
		},
		{
			name: "geo 带海拔",
			scenario: QRScenario{Kind: QRScenarioGeo, Fields: map[string]string{
				"lat":      "39.9042",
				"lon":      "116.4074",
				"altitude": "50",
			}},
			want: "geo:39.9042,116.4074,50",
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			got, err := buildQRPayload(&item.scenario)
			if err != nil {
				t.Fatalf("拼装失败：%v", err)
			}
			if got != item.want {
				t.Errorf("载荷 = %q，期望 %q", got, item.want)
			}
		})
	}
}

// TestBuildQRPayloadVCardFolding 断言超长行按 75 字节折行且续行以空格开头。
func TestBuildQRPayloadVCardFolding(t *testing.T) {
	name := strings.Repeat("超长姓名", 30)
	payload, err := buildQRPayload(&QRScenario{
		Kind:   QRScenarioVCard,
		Fields: map[string]string{"name": name},
	})
	if err != nil {
		t.Fatalf("拼装失败：%v", err)
	}
	for _, line := range strings.Split(strings.TrimSuffix(payload, "\r\n"), "\r\n") {
		if len(line) > vCardMaxLineBytes {
			t.Errorf("折行后仍有超长行（%d 字节）：%q", len(line), line)
		}
		if strings.HasPrefix(line, " ") && len(line) > vCardMaxLineBytes {
			t.Errorf("续行超过 %d 字节：%q", vCardMaxLineBytes, line)
		}
	}
	if !strings.Contains(payload, "\r\n ") {
		t.Errorf("缺少以空格开头的续行：%q", payload)
	}
	if !strings.HasPrefix(payload, "BEGIN:VCARD\r\n") {
		t.Errorf("缺少 BEGIN:VCARD：%q", payload)
	}
}

// TestBuildQRPayloadErrors 断言非法场景报错且只回显字段名与枚举值。
func TestBuildQRPayloadErrors(t *testing.T) {
	cases := []struct {
		name     string
		scenario QRScenario
		want     toolerr.Code
	}{
		{
			name:     "未知场景",
			scenario: QRScenario{Kind: "bluetooth", Fields: map[string]string{}},
			want:     toolerr.CodeInvalidField,
		},
		{
			name:     "缺少必填字段",
			scenario: QRScenario{Kind: QRScenarioSMS, Fields: map[string]string{"phone": "123"}},
			want:     toolerr.CodeMissingField,
		},
		{
			name: "未知字段名",
			scenario: QRScenario{Kind: QRScenarioURL, Fields: map[string]string{
				"url":   "https://example.com",
				"extra": "x",
			}},
			want: toolerr.CodeInvalidField,
		},
		{
			name: "非法加密方式",
			scenario: QRScenario{Kind: QRScenarioWiFi, Fields: map[string]string{
				"ssid":       "Home",
				"encryption": "WPA3",
			}},
			want: toolerr.CodeInvalidField,
		},
		{
			name: "开放网络带口令",
			scenario: QRScenario{Kind: QRScenarioWiFi, Fields: map[string]string{
				"ssid":       "Home",
				"encryption": QRWiFiNoPass,
				"password":   "secret",
			}},
			want: toolerr.CodeInvalidField,
		},
		{
			name: "非法经度",
			scenario: QRScenario{Kind: QRScenarioGeo, Fields: map[string]string{
				"lat": "39.9",
				"lon": "216.4",
			}},
			want: toolerr.CodeInvalidField,
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			_, err := buildQRPayload(&item.scenario)
			if err == nil {
				t.Fatal("非法场景应报错")
			}
			assertCode(t, err, item.want)
		})
	}
}

// TestQRScenarioErrorDoesNotLeakPassword 断言错误里不出现口令原文。
func TestQRScenarioErrorDoesNotLeakPassword(t *testing.T) {
	const secret = "sup3r-s3cret"

	_, err := buildQRPayload(&QRScenario{
		Kind: QRScenarioWiFi,
		Fields: map[string]string{
			"ssid":       "Home",
			"encryption": QRWiFiNoPass,
			"password":   secret,
		},
	})
	if err == nil {
		t.Fatal("开放网络带口令应报错")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("错误文案回显了口令：%s", err.Error())
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("错误类型不对：%T", err)
	}
	for key, value := range toolErr.Params {
		if strings.Contains(fmt.Sprint(value), secret) {
			t.Errorf("错误参数 %s 回显了口令", key)
		}
	}
}

// TestParseQRContent 断言解码内容的归类与字段抽取。
func TestParseQRContent(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
		fields  map[string]string
	}{
		{
			name:    "wifi",
			content: `WIFI:T:WPA;S:My\;Net;P:p@ss\,word;;`,
			want:    QRScenarioWiFi,
			fields: map[string]string{
				"ssid":       "My;Net",
				"password":   "p@ss,word",
				"encryption": QRWiFiWPA,
			},
		},
		{
			name:    "vcard",
			content: "BEGIN:VCARD\r\nVERSION:3.0\r\nN:Smith;John;;;\r\nFN:John Smith\r\nORG:Acme\\, Inc.\r\nEND:VCARD\r\n",
			want:    QRScenarioVCard,
			fields: map[string]string{
				"name": "John Smith",
				"org":  "Acme, Inc.",
			},
		},
		{
			name:    "sms",
			content: "smsto:+8613800000000:你好",
			want:    QRScenarioSMS,
			fields:  map[string]string{"phone": "+8613800000000", "message": "你好"},
		},
		{
			name:    "email",
			content: "mailto:john@example.com?subject=hi%20there&body=body%20text",
			want:    QRScenarioEmail,
			fields: map[string]string{
				"email":   "john@example.com",
				"subject": "hi there",
				"body":    "body text",
			},
		},
		{
			name:    "geo",
			content: "geo:39.9042,116.4074",
			want:    QRScenarioGeo,
			fields:  map[string]string{"lat": "39.9042", "lon": "116.4074"},
		},
		{
			name:    "url",
			content: "https://example.com",
			want:    QRScenarioURL,
			fields:  map[string]string{"url": "https://example.com"},
		},
		{
			name:    "text",
			content: "just text",
			want:    QRScenarioText,
			fields:  map[string]string{"text": "just text"},
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			kind, scenario := parseQRContent(item.content)
			if kind != item.want {
				t.Fatalf("类别 = %q，期望 %q", kind, item.want)
			}
			if scenario == nil {
				t.Fatal("缺少场景")
			}
			if scenario.Kind != item.want {
				t.Errorf("场景类型 = %q，期望 %q", scenario.Kind, item.want)
			}
			for key, want := range item.fields {
				if got := scenario.Fields[key]; got != want {
					t.Errorf("字段 %s = %q，期望 %q", key, got, want)
				}
			}
		})
	}
}

// TestParseQRContentUnknown 断言空内容与非法内容归为 unknown。
func TestParseQRContentUnknown(t *testing.T) {
	kind, scenario := parseQRContent("")
	if kind != QRContentKindUnknown || scenario != nil {
		t.Errorf("空内容 = (%q, %v)，期望 (unknown, nil)", kind, scenario)
	}
	kind, scenario = parseQRContent("\xff\xfe")
	if kind != QRContentKindUnknown || scenario != nil {
		t.Errorf("非法 UTF-8 = (%q, %v)，期望 (unknown, nil)", kind, scenario)
	}
}

// TestParseQRContentVCardFolding 断言折行的 vCard 能还原字段。
func TestParseQRContentVCardFolding(t *testing.T) {
	name := strings.Repeat("长姓名", 30)
	payload, err := buildQRPayload(&QRScenario{
		Kind:   QRScenarioVCard,
		Fields: map[string]string{"name": name},
	})
	if err != nil {
		t.Fatalf("拼装失败：%v", err)
	}
	kind, scenario := parseQRContent(payload)
	if kind != QRScenarioVCard {
		t.Fatalf("类别 = %q，期望 %q", kind, QRScenarioVCard)
	}
	if got := scenario.Fields["name"]; got != name {
		t.Errorf("还原姓名 = %q，期望 %q", got, name)
	}
}

// TestQRCodeScenarioRoundTrip 断言按场景生成后能识别回来并解析出场景。
func TestQRCodeScenarioRoundTrip(t *testing.T) {
	generated, err := QRCode(context.Background(), &QRCodeRequest{
		Operation: QROpGenerate,
		Scenario: &QRScenario{
			Kind: QRScenarioWiFi,
			Fields: map[string]string{
				"ssid":       "Toolbit;WiFi",
				"password":   "p@ss,word",
				"encryption": QRWiFiWPA,
			},
		},
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if generated.Payload != `WIFI:T:WPA;S:Toolbit\;WiFi;P:p@ss\,word;;` {
		t.Errorf("载荷 = %q", generated.Payload)
	}
	if generated.Scenario == nil || generated.Scenario.Kind != QRScenarioWiFi {
		t.Fatalf("响应缺少场景回显：%v", generated.Scenario)
	}
	if generated.Scenario.Fields["ssid"] != "Toolbit;WiFi" {
		t.Errorf("场景回显的 ssid = %q", generated.Scenario.Fields["ssid"])
	}

	decoded, err := QRCode(context.Background(), &QRCodeRequest{
		Operation:   QROpDecode,
		ImageBase64: generated.PNGBase64,
	})
	if err != nil {
		t.Fatalf("识别失败：%v", err)
	}
	if decoded.ContentKind != QRScenarioWiFi {
		t.Fatalf("类别 = %q，期望 %q", decoded.ContentKind, QRScenarioWiFi)
	}
	if decoded.Scenario == nil {
		t.Fatal("响应缺少场景")
	}
	if decoded.Scenario.Fields["ssid"] != "Toolbit;WiFi" {
		t.Errorf("解析出的 ssid = %q", decoded.Scenario.Fields["ssid"])
	}
	if decoded.Scenario.Fields["password"] != "p@ss,word" {
		t.Errorf("解析出的口令 = %q", decoded.Scenario.Fields["password"])
	}
}

// TestQRCodeScenarioBeatsText 断言场景优先于文本。
func TestQRCodeScenarioBeatsText(t *testing.T) {
	result, err := QRCode(context.Background(), &QRCodeRequest{
		Operation: QROpGenerate,
		Text:      "https://ignored.example.com",
		Scenario: &QRScenario{
			Kind:   QRScenarioURL,
			Fields: map[string]string{"url": "https://example.com"},
		},
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	if result.Payload != "https://example.com" {
		t.Errorf("载荷 = %q，期望 %q", result.Payload, "https://example.com")
	}
}

// TestQRCodeScenarioMissingField 断言场景缺少必填字段时报 MISSING_FIELD。
func TestQRCodeScenarioMissingField(t *testing.T) {
	_, err := QRCode(context.Background(), &QRCodeRequest{
		Operation: QROpGenerate,
		Scenario: &QRScenario{
			Kind:   QRScenarioGeo,
			Fields: map[string]string{"lat": "39.9"},
		},
	})
	assertCode(t, err, toolerr.CodeMissingField)
}

// TestQRCodeScenarioTooLarge 断言场景载荷超长时报 TOO_LARGE。
func TestQRCodeScenarioTooLarge(t *testing.T) {
	_, err := QRCode(context.Background(), &QRCodeRequest{
		Operation: QROpGenerate,
		Scenario: &QRScenario{
			Kind:   QRScenarioText,
			Fields: map[string]string{"text": strings.Repeat("a", maxQRTextBytes+1)},
		},
	})
	assertCode(t, err, toolerr.CodeTooLarge)
}

// TestQRScenarioFields 断言各场景的字段清单。
func TestQRScenarioFields(t *testing.T) {
	want := map[string][]string{
		QRScenarioURL:   {"url"},
		QRScenarioWiFi:  {"ssid", "encryption", "password", "hidden"},
		QRScenarioVCard: {"name", "phone", "email", "org", "title", "url"},
		QRScenarioSMS:   {"phone", "message"},
		QRScenarioEmail: {"email", "subject", "body"},
		QRScenarioGeo:   {"lat", "lon", "altitude"},
		QRScenarioText:  {"text"},
	}
	for kind, fields := range want {
		got := QRScenarioFields(kind)
		if len(got) != len(fields) {
			t.Fatalf("场景 %s 的字段 = %v，期望 %v", kind, got, fields)
		}
		for i, field := range fields {
			if got[i] != field {
				t.Errorf("场景 %s 的字段[%d] = %q，期望 %q", kind, i, got[i], field)
			}
		}
	}
	if QRScenarioFields("bluetooth") != nil {
		t.Error("未知场景应返回 nil")
	}
}
