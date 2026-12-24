// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// allowedProtocols are `wp_allowed_protocols()`.
var allowedProtocols = []string{
	"http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp",
	"feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn",
}

// EscURLRaw is `esc_url_raw()`: `esc_url()` for the database.
func EscURLRaw(url string) string { return escURL(url, false) }

// EscURL is `esc_url()` for markup.
func EscURL(url string) string { return escURL(url, true) }

func urlByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80 ||
		strings.IndexByte("-~+_.?#=!&;,/:%@$|*'()[]", c) >= 0
}

func escURL(url string, display bool) string {
	if url == "" {
		return ""
	}
	url = strings.ReplaceAll(strings.TrimLeft(url, " \t\n\r\x00\x0b"), " ", "%20")
	var b strings.Builder
	for i := 0; i < len(url); i++ {
		if urlByte(url[i]) {
			b.WriteByte(url[i])
		}
	}
	url = b.String()
	if url == "" {
		return ""
	}
	if !hasPrefixFold(url, "mailto:") {
		for {
			before := url
			for _, s := range []string{"%0d", "%0a", "%0D", "%0A"} {
				url = strings.ReplaceAll(url, s, "")
			}
			if url == before {
				break
			}
		}
	}
	url = strings.ReplaceAll(url, ";//", "://")
	// An emptied URL has no first character: PHP's `$url[0]` is "", which
	// is none of these, so it gets the scheme too.
	if !strings.Contains(url, ":") && (url == "" || strings.IndexByte("/#?", url[0]) < 0) && !phpFirst(url) {
		url = "http://" + url
	}
	if display {
		url = normalizeEntities(url)
		url = strings.ReplaceAll(url, "&amp;", "&#038;")
		url = strings.ReplaceAll(url, "'", "&#039;")
	}
	if strings.ContainsAny(url, "[]") {
		endDirty := url
		if front := urlFront(url); front != "" {
			endDirty = strings.ReplaceAll(url, front, "")
		}
		endClean := strings.NewReplacer("[", "%5B", "]", "%5D").Replace(endDirty)
		if endDirty != "" {
			url = strings.ReplaceAll(url, endDirty, endClean)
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

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// phpFirst is `preg_match( '/^[a-z0-9-]+?\.php/i', $url )`.
func phpFirst(url string) bool {
	i := 0
	for i < len(url) && (isASCIIAlnum(url[i]) || url[i] == '-') {
		i++
	}
	if i == 0 {
		return false
	}
	// The lazy match may stop at any `.php` after one or more such bytes.
	for j := 1; j <= i; j++ {
		if hasPrefixFold(url[j:], ".php") {
			return true
		}
	}
	return false
}

// urlFront is the part of url before its path that `esc_url()` keeps when
// it encodes brackets: the scheme, user, password, host and port that
// `wp_parse_url()` finds, or "//" for a URL that starts with "/" when it
// finds none of them, or when it cannot parse the URL.
func urlFront(url string) string {
	slash := url[0] == '/'
	fallback := ""
	if slash {
		fallback = "//"
	}
	var front, rest string
	switch i := strings.Index(url, "://"); {
	case strings.HasPrefix(url, "//"):
		front, rest = "//", url[2:]
	case slash:
		return "//"
	case i > 0 && validScheme(url[:i]):
		front, rest = url[:i]+"://", url[i+3:]
	default:
		return ""
	}
	authority := rest
	if end := strings.IndexAny(authority, "/?#"); end >= 0 {
		authority = authority[:end]
	}
	kept, ok := parseAuthority(authority)
	if !ok {
		return fallback
	}
	return front + kept
}

// parseAuthority is the user, password, host and port `parse_url()` finds
// in an authority, written back as `esc_url()` writes them: the port as a
// number. ok is false where `parse_url()` fails: a port that is not one,
// or no host.
func parseAuthority(a string) (string, bool) {
	user := ""
	if at := strings.LastIndexByte(a, '@'); at >= 0 {
		user, a = a[:at+1], a[at+1:]
	}
	host, port := a, ""
	colon := strings.LastIndexByte(a, ':')
	if strings.HasPrefix(a, "[") {
		if end := strings.IndexByte(a, ']'); end >= 0 {
			colon = -1
			if end+1 < len(a) && a[end+1] == ':' {
				colon = end + 1
			}
		}
	}
	if colon >= 0 {
		host, port = a[:colon], a[colon+1:]
		if port != "" {
			if len(port) > 5 || !digits(port) {
				return "", false
			}
			n, _ := strconv.Atoi(port)
			if n > 65535 {
				return "", false
			}
			port = ":" + strconv.Itoa(n)
		}
	}
	if host == "" {
		return "", false
	}
	return user + host + port, true
}

func validScheme(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(isASCIIAlnum(c) || c == '+' || c == '-' || c == '.') {
			return false
		}
	}
	return s != ""
}

// badProtocol is `wp_kses_bad_protocol()` with the allowed protocols.
func badProtocol(content string) string {
	content = noNull(content)
	if strings.HasPrefix(content, "https://") || strings.HasPrefix(content, "http://") {
		return content
	}
	for n := 0; ; {
		original := content
		content = badProtocolOnce(content, 1)
		n++
		if original == content {
			return content
		}
		if n >= 6 {
			return ""
		}
	}
}

// noNull is `wp_kses_no_null()`.
func noNull(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x08 || c == 0x0b || c == 0x0c || c >= 0x0e && c <= 0x1f {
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

// colon is where the first `:`, `&#58;` (zero padded), `&#x3a;` or `&colon;`
// is, case aside, and its length; -1 when there is none.
func colon(s string) (int, int) {
	lower := strings.ToLower(s)
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return i, 1
		}
		if s[i] != '&' {
			continue
		}
		if strings.HasPrefix(lower[i:], "&colon;") {
			return i, 7
		}
		j := i + 1
		if j < len(s) && s[j] == '#' {
			j++
			hex := j < len(s) && (lower[j] == 'x')
			if hex {
				j++
			}
			k := j
			for k < len(s) && s[k] == '0' {
				k++
			}
			want := "58;"
			if hex {
				want = "3a;"
			}
			if strings.HasPrefix(lower[k:], want) {
				return i, k + 3 - i
			}
		}
	}
	return -1, 0
}

// badProtocolOnce is `wp_kses_bad_protocol_once()`.
func badProtocolOnce(content string, count int) string {
	content = semicolonEntities(content)
	at, size := colon(content)
	if at < 0 || strings.Contains(content[:at], "/?") {
		return content
	}
	scheme, rest := content[:at], phpTrim(content[at+size:])
	protocol := badProtocolOnce2(scheme)
	if protocol == "feed:" {
		if count > 2 {
			return ""
		}
		rest = badProtocolOnce(rest, count+1)
		if rest == "" {
			return rest
		}
	}
	return protocol + rest
}

// semicolonEntities ends `&#58` and `&#x3a` with a `;` when no `;` or digit
// follows: `preg_replace( '/(&#0*58(?![;0-9])|&#x0*3a(?![;a-f0-9]))/i', '$1;' )`.
func semicolonEntities(s string) string {
	lower := strings.ToLower(s)
	var b strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "&#") {
			j := i + 2
			hex := j < len(s) && lower[j] == 'x'
			if hex {
				j++
			}
			k := j
			for k < len(s) && s[k] == '0' {
				k++
			}
			want := "58"
			if hex {
				want = "3a"
			}
			if strings.HasPrefix(lower[k:], want) {
				end := k + 2
				next := byte(0)
				if end < len(s) {
					next = lower[end]
				}
				stop := next == ';' || next >= '0' && next <= '9' || hex && next >= 'a' && next <= 'f'
				b.WriteString(s[i:end])
				if !stop {
					b.WriteByte(';')
				}
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// badProtocolOnce2 is `wp_kses_bad_protocol_once2()`.
func badProtocolOnce2(scheme string) string {
	scheme = decodeEntities(scheme)
	var b strings.Builder
	for i := 0; i < len(scheme); i++ {
		if strings.IndexByte(" \t\n\r\v\f", scheme[i]) < 0 {
			b.WriteByte(scheme[i])
		}
	}
	scheme = strings.ToLower(noNull(b.String()))
	for _, p := range allowedProtocols {
		if p == scheme {
			return scheme + ":"
		}
	}
	return ""
}

// decodeEntities is `wp_kses_decode_entities()`: decimal and hex numeric
// entities as the characters they name.
func decodeEntities(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "&#") {
			j := i + 2
			hex := j < len(s) && (s[j] == 'x' || s[j] == 'X')
			if hex {
				j++
			}
			k := j
			for k < len(s) && (s[k] >= '0' && s[k] <= '9' || hex && isHex(s[k])) {
				k++
			}
			if k > j && k < len(s) && s[k] == ';' {
				base := 10
				if hex {
					base = 16
				}
				n, err := strconv.ParseUint(s[j:k], base, 32)
				if err == nil {
					b.WriteString(chr(n))
				}
				i = k + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isHex(c byte) bool { _, ok := unhex(c); return ok }

// chr is `_wp_kses_decode_entities_chr()`: `chr()` below 128, the UTF-8 of
// the code point above.
func chr(n uint64) string {
	if n < 128 {
		return string([]byte{byte(n)})
	}
	if n > 0x10FFFF {
		return ""
	}
	return string(utf8.AppendRune(nil, rune(n)))
}

// normalizeEntities is `wp_kses_normalize_entities()`: each `&` that starts
// no valid entity becomes `&amp;`.
func normalizeEntities(s string) string {
	var b strings.Builder
	rest := s
	for {
		at := strings.IndexByte(rest, '&')
		if at < 0 {
			break
		}
		b.WriteString(rest[:at])
		var entity string
		entity, rest = entityAt(rest[at+1:])
		b.WriteString(entity)
	}
	b.WriteString(rest)
	return b.String()
}

// SanitizeHexColor is `sanitize_hex_color()`: the colour, "" for "", and
// ok false (PHP's null) for anything but `#` and three or six hex digits.
func SanitizeHexColor(color string) (string, bool) {
	if color == "" {
		return "", true
	}
	if hexColor(color, 3) || hexColor(color, 6) {
		return color, true
	}
	return "", false
}

func hexColor(s string, n int) bool {
	if len(s) != n+1 || s[0] != '#' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isHex(s[i]) {
			return false
		}
	}
	return true
}
