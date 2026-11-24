package data

import (
	"encoding/hex"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 二维码场景类型。
//
// 场景（scenario）描述「二维码里装什么」：链接、Wi-Fi 接入点、名片、
// 短信、邮件、地理位置与纯文本。载荷一律由本模块按场景拼装，
// 转义规则与主流扫码器保持一致。
const (
	// QRScenarioURL 是链接场景。
	QRScenarioURL = "url"
	// QRScenarioWiFi 是 Wi-Fi 接入点场景。
	QRScenarioWiFi = "wifi"
	// QRScenarioVCard 是名片（vCard）场景。
	QRScenarioVCard = "vcard"
	// QRScenarioSMS 是短信场景。
	QRScenarioSMS = "sms"
	// QRScenarioEmail 是邮件场景。
	QRScenarioEmail = "email"
	// QRScenarioGeo 是地理位置场景。
	QRScenarioGeo = "geo"
	// QRScenarioText 是纯文本场景。
	QRScenarioText = "text"
)

// QRContentKindUnknown 表示解码内容为空或不是合法 UTF-8，无法归类。
const QRContentKindUnknown = "unknown"

// Wi-Fi 加密方式。
const (
	// QRWiFiWPA 是 WPA / WPA2 / WPA3。
	QRWiFiWPA = "WPA"
	// QRWiFiWEP 是 WEP。
	QRWiFiWEP = "WEP"
	// QRWiFiNoPass 是开放网络（无口令）。
	QRWiFiNoPass = "nopass"
)

// QRWiFiEncryptions 返回受支持的 Wi-Fi 加密方式（顺序稳定）。
func QRWiFiEncryptions() []string {
	return []string{QRWiFiWPA, QRWiFiWEP, QRWiFiNoPass}
}

// vCard 折行的字节上限（RFC 6350 §3.2）。
const vCardMaxLineBytes = 75

// QRScenario 是二维码场景。
//
// 请求里由用户给出（载荷由服务端拼装），响应里回显（generate）
// 或解析给出（decode）。Fields 的键随 Kind 变化，见
// QRScenarioFields。
type QRScenario struct {
	// Kind 是场景类型，取值见 QRScenarioKinds。
	Kind string `json:"kind"`
	// Fields 是场景字段；键随 Kind 变化。
	Fields map[string]string `json:"fields"`
}

// QRScenarioKinds 返回受支持的场景类型（顺序稳定）。
func QRScenarioKinds() []string {
	return []string{
		QRScenarioURL,
		QRScenarioWiFi,
		QRScenarioVCard,
		QRScenarioSMS,
		QRScenarioEmail,
		QRScenarioGeo,
		QRScenarioText,
	}
}

// qrScenarioSpec 描述一个场景类型的字段集合。
type qrScenarioSpec struct {
	// required 是必填字段（有序）。
	required []string
	// optional 是可选字段（有序）。
	optional []string
}

// qrScenarioSpecs 是各场景的字段规格（单一事实来源）。
//
// 必填：url.url；wifi.ssid / wifi.encryption；vcard.name；
// sms.phone / sms.message；email.email；geo.lat / geo.lon；text.text。
var qrScenarioSpecs = map[string]qrScenarioSpec{
	QRScenarioURL:   {required: []string{"url"}},
	QRScenarioWiFi:  {required: []string{"ssid", "encryption"}, optional: []string{"password", "hidden"}},
	QRScenarioVCard: {required: []string{"name"}, optional: []string{"phone", "email", "org", "title", "url"}},
	QRScenarioSMS:   {required: []string{"phone", "message"}},
	QRScenarioEmail: {required: []string{"email"}, optional: []string{"subject", "body"}},
	QRScenarioGeo:   {required: []string{"lat", "lon"}, optional: []string{"altitude"}},
	QRScenarioText:  {required: []string{"text"}},
}

// QRScenarioFields 返回指定场景允许的字段名（有序）。
//
// 未知场景返回 nil。
func QRScenarioFields(kind string) []string {
	spec, ok := qrScenarioSpecs[kind]
	if !ok {
		return nil
	}
	fields := make([]string, 0, len(spec.required)+len(spec.optional))
	fields = append(fields, spec.required...)
	fields = append(fields, spec.optional...)
	return fields
}

// cloneQRScenario 复制一份场景，避免响应与请求共享底层 map。
func cloneQRScenario(s *QRScenario) *QRScenario {
	if s == nil {
		return nil
	}
	fields := make(map[string]string, len(s.Fields))
	for k, v := range s.Fields {
		fields[k] = v
	}
	return &QRScenario{Kind: s.Kind, Fields: fields}
}

// buildQRPayload 按场景拼装二维码载荷。
//
// 载荷的转义规则：
//
//   - Wi-Fi：转义 \ ; , : " 五个分隔符，口令一并转义；
//   - vCard：转义 \ , ; 与换行，并按 75 字节折行（续行以空格开头）；
//   - 短信 / 邮件 / 地理位置：使用 smsto: / mailto: / geo: 前缀，
//     邮件的 subject 与 body 按 RFC 3986 百分号编码；
//   - 链接 / 纯文本：原样。
func buildQRPayload(s *QRScenario) (string, error) {
	if s == nil {
		return "", tools.MissingField("scenario")
	}
	spec, ok := qrScenarioSpecs[s.Kind]
	if !ok {
		return "", tools.InvalidField("scenario.kind", QRScenarioKinds(), s.Kind)
	}
	if err := validateQRScenario(s, spec); err != nil {
		return "", err
	}

	switch s.Kind {
	case QRScenarioURL:
		return s.Fields["url"], nil
	case QRScenarioText:
		return s.Fields["text"], nil
	case QRScenarioWiFi:
		return buildWiFiPayload(s.Fields), nil
	case QRScenarioVCard:
		return buildVCardPayload(s.Fields), nil
	case QRScenarioSMS:
		return buildSMSPayload(s.Fields), nil
	case QRScenarioEmail:
		return buildEmailPayload(s.Fields), nil
	case QRScenarioGeo:
		return buildGeoPayload(s.Fields), nil
	default:
		return "", tools.InvalidField("scenario.kind", QRScenarioKinds(), s.Kind)
	}
}

// validateQRScenario 校验场景字段。
//
// 错误只回显字段名与枚举值，**不回显字段内容**（口令等敏感值）。
func validateQRScenario(s *QRScenario, spec qrScenarioSpec) error {
	allowed := QRScenarioFields(s.Kind)
	for name := range s.Fields {
		if !containsString(allowed, name) {
			return tools.InvalidField("scenario.fields", allowed, name)
		}
	}
	for _, name := range spec.required {
		if strings.TrimSpace(s.Fields[name]) == "" {
			return tools.MissingField("scenario.fields." + name)
		}
	}

	switch s.Kind {
	case QRScenarioWiFi:
		encryption := strings.TrimSpace(s.Fields["encryption"])
		if !containsString(QRWiFiEncryptions(), encryption) {
			return tools.InvalidField("scenario.fields.encryption", QRWiFiEncryptions(), encryption)
		}
		if encryption == QRWiFiNoPass && s.Fields["password"] != "" {
			return tools.InvalidField("scenario.fields.password", "empty", "non-empty")
		}
		if hidden := strings.TrimSpace(s.Fields["hidden"]); hidden != "" {
			if !strings.EqualFold(hidden, "true") && !strings.EqualFold(hidden, "false") {
				return tools.InvalidField("scenario.fields.hidden", []string{"true", "false"}, hidden)
			}
		}
	case QRScenarioGeo:
		lat, err := strconv.ParseFloat(strings.TrimSpace(s.Fields["lat"]), 64)
		if err != nil || lat < -90 || lat > 90 {
			return tools.InvalidField("scenario.fields.lat", "-90..90", strings.TrimSpace(s.Fields["lat"]))
		}
		lon, err := strconv.ParseFloat(strings.TrimSpace(s.Fields["lon"]), 64)
		if err != nil || lon < -180 || lon > 180 {
			return tools.InvalidField("scenario.fields.lon", "-180..180", strings.TrimSpace(s.Fields["lon"]))
		}
		if altitude := strings.TrimSpace(s.Fields["altitude"]); altitude != "" {
			if _, err := strconv.ParseFloat(altitude, 64); err != nil {
				return tools.InvalidField("scenario.fields.altitude", "number", altitude)
			}
		}
	}
	return nil
}

// buildWiFiPayload 拼装 WIFI: 载荷。
//
// 形如 WIFI:T:WPA;S:<ssid>;P:<口令>;H:true;；
func buildWiFiPayload(fields map[string]string) string {
	var b strings.Builder
	b.WriteString("WIFI:T:")
	b.WriteString(strings.TrimSpace(fields["encryption"]))
	b.WriteString(";S:")
	b.WriteString(escapeWiFiValue(fields["ssid"]))
	if password := fields["password"]; password != "" {
		b.WriteString(";P:")
		b.WriteString(escapeWiFiValue(password))
	}
	if strings.EqualFold(strings.TrimSpace(fields["hidden"]), "true") {
		b.WriteString(";H:true")
	}
	b.WriteString(";;")
	return b.String()
}

// escapeWiFiValue 转义 Wi-Fi 载荷里的分隔符：\ ; , : "
func escapeWiFiValue(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch c {
		case '\\', ';', ',', ':', '"':
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// unescapeWiFiValue 还原 Wi-Fi 载荷里的转义。
func unescapeWiFiValue(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

// buildVCardPayload 拼装 vCard 3.0 载荷（CRLF 换行 + 75 字节折行）。
func buildVCardPayload(fields map[string]string) string {
	family, given := splitVCardName(fields["name"])

	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"N:" + escapeVCardValue(family) + ";" + escapeVCardValue(given) + ";;;",
		"FN:" + escapeVCardValue(fields["name"]),
	}
	if value := fields["org"]; value != "" {
		lines = append(lines, "ORG:"+escapeVCardValue(value))
	}
	if value := fields["title"]; value != "" {
		lines = append(lines, "TITLE:"+escapeVCardValue(value))
	}
	if value := fields["phone"]; value != "" {
		lines = append(lines, "TEL;TYPE=CELL:"+escapeVCardValue(value))
	}
	if value := fields["email"]; value != "" {
		lines = append(lines, "EMAIL:"+escapeVCardValue(value))
	}
	if value := fields["url"]; value != "" {
		lines = append(lines, "URL:"+escapeVCardValue(value))
	}
	lines = append(lines, "END:VCARD")

	return foldVCardLines(lines)
}

// splitVCardName 把姓名拆成姓与名。
//
// 空格分隔时最后一个词作姓，其余作名；只有一个词时整词作姓。
func splitVCardName(name string) (family string, given string) {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "", ""
	}
	family = parts[len(parts)-1]
	if len(parts) > 1 {
		given = strings.Join(parts[:len(parts)-1], " ")
	}
	return family, given
}

// escapeVCardValue 转义 vCard 文本值：\ , ; 与换行。
func escapeVCardValue(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case ',':
			b.WriteString(`\,`)
		case ';':
			b.WriteString(`\;`)
		case '\n', '\r':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// unescapeVCardValue 还原 vCard 文本值里的转义。
func unescapeVCardValue(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
			switch value[i] {
			case 'n', 'N':
				b.WriteByte('\n')
				continue
			}
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

// foldVCardLines 按 vCard 规范折行并以 CRLF 连接。
func foldVCardLines(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(foldVCardLine(line))
	}
	b.WriteString("\r\n")
	return b.String()
}

// foldVCardLine 折一行：首行不超过 75 字节，续行以空格开头且总长不超过 75 字节。
func foldVCardLine(line string) string {
	if len(line) <= vCardMaxLineBytes {
		return line
	}
	var b strings.Builder
	cut := cutUTF8(line, vCardMaxLineBytes)
	b.WriteString(line[:cut])
	rest := line[cut:]
	for len(rest) > 0 {
		n := cutUTF8(rest, vCardMaxLineBytes-1)
		b.WriteString("\r\n ")
		b.WriteString(rest[:n])
		rest = rest[n:]
	}
	return b.String()
}

// cutUTF8 在不超过 max 字节处切断字符串，且不切开多字节字符。
func cutUTF8(s string, max int) int {
	if len(s) <= max {
		return len(s)
	}
	if max <= 0 {
		return 0
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	if cut == 0 {
		return max
	}
	return cut
}

// buildSMSPayload 拼装 smsto: 载荷。
func buildSMSPayload(fields map[string]string) string {
	return "smsto:" + fields["phone"] + ":" + fields["message"]
}

// buildEmailPayload 拼装 mailto: 载荷。
//
// subject 与 body 按 RFC 3986 百分号编码；没有可选项时不带查询串。
func buildEmailPayload(fields map[string]string) string {
	payload := "mailto:" + fields["email"]
	var query []string
	if subject := fields["subject"]; subject != "" {
		query = append(query, "subject="+percentEncode(subject))
	}
	if body := fields["body"]; body != "" {
		query = append(query, "body="+percentEncode(body))
	}
	if len(query) == 0 {
		return payload
	}
	return payload + "?" + strings.Join(query, "&")
}

// percentEncode 按 RFC 3986 的 unreserved 集合做百分号编码。
func percentEncode(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		c := value[i]
		if isUnreserved(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteString(strings.ToUpper(hex.EncodeToString([]byte{c})))
	}
	return b.String()
}

// isUnreserved 判断字节是否属于 RFC 3986 的 unreserved 集合。
func isUnreserved(c byte) bool {
	switch {
	case c >= 'A' && c <= 'Z',
		c >= 'a' && c <= 'z',
		c >= '0' && c <= '9',
		c == '-', c == '_', c == '.', c == '~':
		return true
	default:
		return false
	}
}

// buildGeoPayload 拼装 geo: 载荷。
func buildGeoPayload(fields map[string]string) string {
	payload := "geo:" + strings.TrimSpace(fields["lat"]) + "," + strings.TrimSpace(fields["lon"])
	if altitude := strings.TrimSpace(fields["altitude"]); altitude != "" {
		payload += "," + altitude
	}
	return payload
}

// qrURLPattern 识别链接载荷（带协议，或 www. 前缀）。
var qrURLPattern = regexp.MustCompile(`^(?i)([a-z][a-z0-9+.\-]*://|www\.)`)

// parseQRContent 归类解码内容并抽出场景字段。
//
// 返回内容类别与解析出的场景；内容为空或不是合法 UTF-8 时返回
// QRContentKindUnknown 与 nil。
func parseQRContent(content string) (string, *QRScenario) {
	if content == "" || !utf8.ValidString(content) {
		return QRContentKindUnknown, nil
	}

	trimmed := strings.TrimSpace(content)
	lower := strings.ToLower(trimmed)

	switch {
	case strings.HasPrefix(lower, "wifi:"):
		if fields, ok := parseWiFiContent(trimmed); ok {
			return QRScenarioWiFi, &QRScenario{Kind: QRScenarioWiFi, Fields: fields}
		}
	case strings.HasPrefix(lower, "begin:vcard"):
		if fields, ok := parseVCardContent(trimmed); ok {
			return QRScenarioVCard, &QRScenario{Kind: QRScenarioVCard, Fields: fields}
		}
	case strings.HasPrefix(lower, "smsto:"):
		if fields, ok := parseSMSContent(trimmed); ok {
			return QRScenarioSMS, &QRScenario{Kind: QRScenarioSMS, Fields: fields}
		}
	case strings.HasPrefix(lower, "mailto:"):
		if fields, ok := parseEmailContent(trimmed); ok {
			return QRScenarioEmail, &QRScenario{Kind: QRScenarioEmail, Fields: fields}
		}
	case strings.HasPrefix(lower, "geo:"):
		if fields, ok := parseGeoContent(trimmed); ok {
			return QRScenarioGeo, &QRScenario{Kind: QRScenarioGeo, Fields: fields}
		}
	case qrURLPattern.MatchString(trimmed):
		return QRScenarioURL, &QRScenario{
			Kind:   QRScenarioURL,
			Fields: map[string]string{"url": trimmed},
		}
	}

	return QRScenarioText, &QRScenario{
		Kind:   QRScenarioText,
		Fields: map[string]string{"text": content},
	}
}

// parseWiFiContent 解析 WIFI: 载荷。
func parseWiFiContent(content string) (map[string]string, bool) {
	body := content[len("wifi:"):]
	fields := map[string]string{}
	found := false
	for _, part := range splitUnescaped(body, ';') {
		if part == "" {
			continue
		}
		key, value, ok := splitUnescapedPair(part, ':')
		if !ok {
			continue
		}
		switch strings.ToUpper(key) {
		case "T":
			fields["encryption"] = normalizeWiFiEncryption(value)
			found = true
		case "S":
			fields["ssid"] = value
			found = true
		case "P":
			fields["password"] = value
			found = true
		case "H":
			fields["hidden"] = strings.ToLower(value)
			found = true
		}
	}
	return fields, found
}

// normalizeWiFiEncryption 把载荷里的加密标识归一到受支持的取值。
func normalizeWiFiEncryption(value string) string {
	upper := strings.ToUpper(value)
	switch {
	case strings.Contains(upper, "WPA"):
		return QRWiFiWPA
	case strings.Contains(upper, "WEP"):
		return QRWiFiWEP
	default:
		return QRWiFiNoPass
	}
}

// splitUnescaped 按未转义的分隔符切分字符串。
func splitUnescaped(value string, sep byte) []string {
	var parts []string
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == '\\' && i+1 < len(value) {
			b.WriteByte(c)
			i++
			b.WriteByte(value[i])
			continue
		}
		if c == sep {
			parts = append(parts, b.String())
			b.Reset()
			continue
		}
		b.WriteByte(c)
	}
	parts = append(parts, b.String())
	return parts
}

// splitUnescapedPair 按未转义的分隔符拆成键与值，值同时完成反转义。
func splitUnescapedPair(value string, sep byte) (string, string, bool) {
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' {
			i++
			continue
		}
		if value[i] == sep {
			return value[:i], unescapeWiFiValue(value[i+1:]), true
		}
	}
	return "", "", false
}

// parseVCardContent 解析 vCard 载荷。
func parseVCardContent(content string) (map[string]string, bool) {
	fields := map[string]string{}
	found := false
	for _, line := range unfoldVCardLines(content) {
		key, value, ok := splitVCardProperty(line)
		if !ok {
			continue
		}
		switch key {
		case "FN":
			fields["name"] = unescapeVCardValue(value)
			found = true
		case "N":
			if _, exists := fields["name"]; exists {
				continue
			}
			parts := strings.Split(value, ";")
			family := unescapeVCardValue(parts[0])
			given := ""
			if len(parts) > 1 {
				given = unescapeVCardValue(parts[1])
			}
			fields["name"] = strings.TrimSpace(given + " " + family)
			found = true
		case "ORG":
			fields["org"] = unescapeVCardValue(value)
			found = true
		case "TITLE":
			fields["title"] = unescapeVCardValue(value)
			found = true
		case "TEL":
			fields["phone"] = unescapeVCardValue(value)
			found = true
		case "EMAIL":
			fields["email"] = unescapeVCardValue(value)
			found = true
		case "URL":
			fields["url"] = unescapeVCardValue(value)
			found = true
		}
	}
	return fields, found
}

// unfoldVCardLines 还原 vCard 的折行：续行以空格或制表符开头。
func unfoldVCardLines(content string) []string {
	raw := strings.FieldsFunc(content, func(r rune) bool {
		return r == '\n' || r == '\r'
	})
	lines := make([]string, 0, len(raw))
	for _, line := range raw {
		if line == "" {
			continue
		}
		if (line[0] == ' ' || line[0] == '\t') && len(lines) > 0 {
			lines[len(lines)-1] += strings.TrimLeft(line, " \t")
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// splitVCardProperty 拆出 vCard 属性的键与值。
func splitVCardProperty(line string) (string, string, bool) {
	index := -1
	inQuote := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			inQuote = !inQuote
		case ':':
			if !inQuote {
				index = i
			}
		}
		if index >= 0 {
			break
		}
	}
	if index < 0 {
		return "", "", false
	}
	keyPart := line[:index]
	value := line[index+1:]
	key := keyPart
	if semi := strings.Index(keyPart, ";"); semi >= 0 {
		key = keyPart[:semi]
	}
	key = strings.ToUpper(strings.TrimSpace(key))
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

// parseSMSContent 解析 smsto: 载荷。
func parseSMSContent(content string) (map[string]string, bool) {
	body := content[len("smsto:"):]
	phone := body
	message := ""
	if index := strings.Index(body, ":"); index >= 0 {
		phone = body[:index]
		message = body[index+1:]
	}
	if strings.TrimSpace(phone) == "" {
		return nil, false
	}
	return map[string]string{"phone": phone, "message": message}, true
}

// parseEmailContent 解析 mailto: 载荷。
func parseEmailContent(content string) (map[string]string, bool) {
	rest := content[len("mailto:"):]
	address := rest
	query := ""
	if index := strings.Index(rest, "?"); index >= 0 {
		address = rest[:index]
		query = rest[index+1:]
	}
	if strings.TrimSpace(address) == "" {
		return nil, false
	}
	fields := map[string]string{"email": address}
	for _, pair := range strings.Split(query, "&") {
		if pair == "" {
			continue
		}
		key := pair
		value := ""
		if index := strings.Index(pair, "="); index >= 0 {
			key = pair[:index]
			value = pair[index+1:]
		}
		switch strings.ToLower(key) {
		case "subject":
			fields["subject"] = percentDecode(value)
		case "body":
			fields["body"] = percentDecode(value)
		}
	}
	return fields, true
}

// percentDecode 还原百分号编码；解码失败时原样返回。
func percentDecode(value string) string {
	decoded, err := url.PathUnescape(value)
	if err != nil {
		return value
	}
	return decoded
}

// parseGeoContent 解析 geo: 载荷。
func parseGeoContent(content string) (map[string]string, bool) {
	rest := content[len("geo:"):]
	if index := strings.Index(rest, ";"); index >= 0 {
		rest = rest[:index]
	}
	parts := strings.Split(rest, ",")
	if len(parts) < 2 {
		return nil, false
	}
	latText := strings.TrimSpace(parts[0])
	lonText := strings.TrimSpace(parts[1])
	lat, err := strconv.ParseFloat(latText, 64)
	if err != nil || lat < -90 || lat > 90 {
		return nil, false
	}
	lon, err := strconv.ParseFloat(lonText, 64)
	if err != nil || lon < -180 || lon > 180 {
		return nil, false
	}
	fields := map[string]string{"lat": latText, "lon": lonText}
	if len(parts) > 2 {
		altitude := strings.TrimSpace(parts[2])
		if altitude != "" {
			if _, err := strconv.ParseFloat(altitude, 64); err == nil {
				fields["altitude"] = altitude
			}
		}
	}
	return fields, true
}
