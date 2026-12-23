// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Trim is PHP's trim() with its default characters.
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }

// SanitizeKey is sanitize_key() of a string.
func SanitizeKey(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// SanitizeHTMLClass is sanitize_html_class() with no fallback.
func SanitizeHTMLClass(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			i += 2
			continue
		}
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// HTMLEntityDecode is html_entity_decode() with PHP 8's default flags
// (ENT_QUOTES, ENT_SUBSTITUTE, ENT_HTML401) in UTF-8.
func HTMLEntityDecode(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		if text, used := decodeEntity(s[i+1:]); used > 0 {
			b.WriteString(text)
			i += used
			continue
		}
		b.WriteByte('&')
	}
	return b.String()
}

// decodeEntity is what the entity after an `&` decodes to and how many
// bytes it takes, 0 when it is not one PHP decodes.
func decodeEntity(after string) (string, int) {
	if strings.HasPrefix(after, "#") {
		j, hex := 1, false
		if j < len(after) && (after[j] == 'x' || after[j] == 'X') {
			j, hex = 2, true
		}
		start := j
		for j < len(after) && (hex && isHex(after[j]) || !hex && after[j] >= '0' && after[j] <= '9') {
			j++
		}
		if j == start || j >= len(after) || after[j] != ';' {
			return "", 0
		}
		digits := strings.TrimLeft(after[start:j], "0")
		base, longest := 10, 7
		if hex {
			base, longest = 16, 6
		}
		if len(digits) > longest {
			return "", 0
		}
		code, _ := strconv.ParseUint("0"+digits, base, 32)
		if !(code >= 0x20 && code <= 0x7E || code == 0x0A || code == 0x09 || code == 0x0D ||
			code >= 0xA0 && code <= 0xD7FF || code >= 0xE000 && code <= 0x10FFFF) {
			return "", 0
		}
		return string(utf8.AppendRune(nil, rune(code))), j + 1
	}
	j := 0
	for j < len(after) && (after[j] >= 'a' && after[j] <= 'z' || after[j] >= 'A' && after[j] <= 'Z' || after[j] >= '0' && after[j] <= '9') {
		j++
	}
	if j == 0 || j >= len(after) || after[j] != ';' {
		return "", 0
	}
	if text, ok := entities[after[:j]]; ok {
		return text, j + 1
	}
	return "", 0
}

// allowedProtocols is wp_allowed_protocols().
var allowedProtocols = []string{"http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp", "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn"}

// EscURLRaw is esc_url_raw(): esc_url() without its escaping for display.
func EscURLRaw(url string) string {
	if url == "" {
		return url
	}
	url = strings.ReplaceAll(strings.TrimLeft(url, " \t\n\r\x00\x0B"), " ", "%20")
	var b strings.Builder
	for i := 0; i < len(url); i++ {
		c := url[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80 || strings.IndexByte("-~+_.?#=!&;,/:%@$|*'()[]\\", c) >= 0 {
			b.WriteByte(c)
		}
	}
	url = b.String()
	if url == "" {
		return url
	}
	if !strings.HasPrefix(strings.ToLower(url), "mailto:") {
		url = deepReplace(url, "%0d", "%0a", "%0D", "%0A")
	}
	url = strings.ReplaceAll(url, ";//", "://")
	// "%0a" alone leaves nothing here: PHP's $url[0] is then '' and the
	// URL becomes "http://".
	if !strings.Contains(url, ":") && (url == "" || strings.IndexByte("/#?", url[0]) < 0) && !phpFile(url) {
		url = "http://" + url
	}
	if strings.ContainsAny(url, "[]") {
		front := urlFront(url)
		dirty := url
		if front != "" {
			dirty = strings.ReplaceAll(url, front, "")
		}
		clean := strings.NewReplacer("[", "%5B", "]", "%5D").Replace(dirty)
		if dirty != "" {
			url = strings.ReplaceAll(url, dirty, clean)
		}
	}
	if url[0] == '/' {
		return url
	}
	good := badProtocol(url)
	if strings.ToLower(good) != strings.ToLower(url) {
		return ""
	}
	return good
}

// phpFile is preg_match( '/^[a-z0-9-]+?\.php/i', $url ).
func phpFile(url string) bool {
	i := 0
	for i < len(url) && (url[i] >= 'a' && url[i] <= 'z' || url[i] >= 'A' && url[i] <= 'Z' || url[i] >= '0' && url[i] <= '9' || url[i] == '-') {
		i++
	}
	return i > 0 && strings.HasPrefix(strings.ToLower(url[i:]), ".php")
}

func deepReplace(s string, search ...string) string {
	for {
		found := false
		for _, x := range search {
			if strings.Contains(s, x) {
				s = strings.ReplaceAll(s, x, "")
				found = true
			}
		}
		if !found {
			return s
		}
	}
}

// urlFront is the scheme and authority esc_url() rebuilds from
// wp_parse_url() before it encodes the brackets of the rest.
func urlFront(url string) string {
	rest, front := url, ""
	if i := strings.Index(url, "://"); i > 0 && schemeName(url[:i]) {
		front, rest = url[:i]+"://", url[i+3:]
	} else if strings.HasPrefix(url, "//") {
		front, rest = "//", url[2:]
	} else {
		if url[0] == '/' {
			return "//"
		}
		return ""
	}
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	return front + rest
}

func schemeName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.')) {
			return false
		}
	}
	return true
}

// badProtocol is wp_kses_bad_protocol() over wp_allowed_protocols().
func badProtocol(s string) string {
	s = noNull(s)
	if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
		return s
	}
	var before string
	for n := 0; n < 6; n++ {
		before = s
		s = badProtocolOnce(s, 1)
		if before == s {
			return s
		}
	}
	return ""
}

func badProtocolOnce(s string, count int) string {
	s = closeColonEntities(s)
	scheme, rest, ok := splitColon(s)
	if !ok || strings.Contains(scheme, "/?") {
		return s
	}
	rest = Trim(rest)
	protocol := protocolOf(scheme)
	if protocol == "feed:" {
		if count > 2 {
			return ""
		}
		rest = badProtocolOnce(rest, count+1)
		if rest == "" || rest == "0" {
			return rest
		}
	}
	return protocol + rest
}

// closeColonEntities is preg_replace( '/(&#0*58(?![;0-9])|&#x0*3a(?![;a-f0-9]))/i', '$1;' ).
func closeColonEntities(s string) string {
	if !strings.Contains(s, "&#") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] != '&' || i+1 >= len(s) || s[i+1] != '#' {
			continue
		}
		j := i + 2
		hex := j < len(s) && (s[j] == 'x' || s[j] == 'X')
		if hex {
			j++
		}
		for j < len(s) && s[j] == '0' {
			j++
		}
		want, more := "58", "0123456789;"
		if hex {
			want, more = "3a", "0123456789abcdefABCDEF;"
		}
		if j+2 > len(s) || strings.ToLower(s[j:j+2]) != want {
			continue
		}
		j += 2
		if j < len(s) && strings.IndexByte(more, s[j]) >= 0 {
			continue
		}
		b.WriteString(s[i+1 : j])
		b.WriteByte(';')
		i = j - 1
	}
	return b.String()
}

// splitColon is preg_split( '/:|&#0*58;|&#x0*3a;|&colon;/i', $s, 2 ).
func splitColon(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return s[:i], s[i+1:], true
		}
		if s[i] != '&' {
			continue
		}
		low := strings.ToLower(s[i:])
		if strings.HasPrefix(low, "&colon;") {
			return s[:i], s[i+7:], true
		}
		if !strings.HasPrefix(low, "&#") {
			continue
		}
		j := 2
		hex := j < len(low) && low[j] == 'x'
		if hex {
			j++
		}
		for j < len(low) && low[j] == '0' {
			j++
		}
		want := "58;"
		if hex {
			want = "3a;"
		}
		if strings.HasPrefix(low[j:], want) {
			return s[:i], s[i+j+3:], true
		}
	}
	return "", "", false
}

func protocolOf(scheme string) string {
	scheme = decodeKsesEntities(scheme)
	scheme = strings.Map(func(r rune) rune {
		if strings.ContainsRune(" \t\n\v\f\r", r) {
			return -1
		}
		return r
	}, scheme)
	scheme = strings.ToLower(noNull(scheme))
	for _, p := range allowedProtocols {
		if p == scheme {
			return scheme + ":"
		}
	}
	return ""
}

// noNull is wp_kses_no_null(): control characters out, and any run of
// backslashes followed by zeros.
func noNull(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x08 || c == 0x0B || c == 0x0C || c >= 0x0E && c <= 0x1F {
			continue
		}
		if c == '\\' {
			j := i
			for j < len(s) && s[j] == '\\' {
				j++
			}
			k := j
			for k < len(s) && s[k] == '0' {
				k++
			}
			if k > j {
				i = k - 1
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// decodeKsesEntities is wp_kses_decode_entities(): numeric entities as
// the byte chr() makes of them.
func decodeKsesEntities(s string) string {
	if !strings.Contains(s, "&#") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '&' && i+2 < len(s) && s[i+1] == '#' {
			j, hex := i+2, false
			if s[j] == 'x' || s[j] == 'X' {
				j, hex = j+1, true
			}
			start := j
			for j < len(s) && (hex && isHex(s[j]) || !hex && s[j] >= '0' && s[j] <= '9') {
				j++
			}
			if j > start && j < len(s) && s[j] == ';' {
				base := 10
				if hex {
					base = 16
				}
				n, err := strconv.ParseUint(s[start:j], base, 64)
				if err != nil {
					n = ^uint64(0)
				}
				b.WriteByte(byte(n))
				i = j
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// AllowedHTML is get_allowed_html( $place ) as JSON, for wp_kses(): the
// post tags, the plugin's script tags, and link for "head" or iframe for "body".
func AllowedHTML(place string) string {
	last := allowedIframe
	if place == "head" {
		last = allowedLink
	}
	return "{" + strings.ReplaceAll(allowedPost+","+allowedScripts+","+last, "@", globalAttrs) + "}"
}
