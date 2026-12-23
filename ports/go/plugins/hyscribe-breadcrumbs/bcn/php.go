// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Truthy is PHP's boolean cast of a value decoded from JSON.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0"
	case float64:
		return x != 0
	case int64:
		return x != 0
	case int:
		return x != 0
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

// Str is PHP's string cast of a scalar decoded from JSON.
func Str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "1"
		}
		return ""
	case string:
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'G', 14, 64)
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case json.Number:
		return x.String()
	}
	return "Array"
}

// Int is PHP's integer cast of a scalar: a string's leading digits.
func Int(v any) int64 {
	switch x := v.(type) {
	case bool:
		if x {
			return 1
		}
		return 0
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case json.Number:
		return Int(x.String())
	case string:
		s := strings.TrimLeft(x, " \t\n\r\v\f")
		end := 0
		if end < len(s) && (s[end] == '-' || s[end] == '+') {
			end++
		}
		for end < len(s) && s[end] >= '0' && s[end] <= '9' {
			end++
		}
		n, err := strconv.ParseInt(s[:end], 10, 64)
		if err != nil {
			if f, ferr := strconv.ParseFloat(s[:end], 64); ferr == nil {
				return int64(f)
			}
			return 0
		}
		return n
	}
	return 0
}

// LooseEqual is PHP 8's `==` between two scalars as this plugin compares
// IDs: numbers and numeric strings by value, else as strings.
func LooseEqual(a, b any) bool {
	if a == nil || b == nil {
		return !Truthy(a) && !Truthy(b) || Str(a) == Str(b)
	}
	sa, sb := Str(a), Str(b)
	fa, ea := strconv.ParseFloat(strings.TrimSpace(sa), 64)
	fb, eb := strconv.ParseFloat(strings.TrimSpace(sb), 64)
	if ea == nil && eb == nil {
		return fa == fb
	}
	if _, ok := a.(bool); ok {
		return Truthy(a) == Truthy(b)
	}
	if _, ok := b.(bool); ok {
		return Truthy(a) == Truthy(b)
	}
	return sa == sb
}

// validUnicode is valid_unicode(): the characters XML allows.
func validUnicode(i int64) bool {
	return i == 0x9 || i == 0xA || i == 0xD ||
		(i >= 0x20 && i <= 0xD7FF) ||
		(i >= 0xE000 && i <= 0xFFFD) ||
		(i >= 0x10000 && i <= 0x10FFFF)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// NormalizeEntities is wp_kses_normalize_entities() in its `html` context:
// every `&` that does not start an allowed entity becomes `&amp;`, decimal
// references are padded to three digits and hexadecimal ones lose their
// leading zeros.
func NormalizeEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		if out, n := entity(s[i+1:]); n > 0 {
			b.WriteString(out)
			i += n
			continue
		}
		b.WriteString("&amp;")
	}
	return b.String()
}

// entity reads an entity after an `&` as the three passes of
// wp_kses_normalize_entities() leave it: what to write in place of the `&`
// and the bytes taken after it, none when the `&` is to be escaped.
func entity(rest string) (string, int) {
	if strings.HasPrefix(rest, "#x") || strings.HasPrefix(rest, "#X") {
		j := 2
		for j < len(rest) && isHex(rest[j]) && j < 2+64 {
			j++
		}
		digits := rest[2:j]
		trimmed := strings.TrimLeft(digits, "0")
		if j < len(rest) && rest[j] == ';' && trimmed != "" && len(trimmed) <= 6 {
			n, _ := strconv.ParseInt(trimmed, 16, 64)
			if validUnicode(n) {
				return "&#x" + trimmed + ";", j + 1
			}
		}
		return "", 0
	}
	if strings.HasPrefix(rest, "#") {
		j := 1
		for j < len(rest) && isDigit(rest[j]) && j < 1+64 {
			j++
		}
		digits := rest[1:j]
		trimmed := strings.TrimLeft(digits, "0")
		if j < len(rest) && rest[j] == ';' && trimmed != "" && len(trimmed) <= 7 {
			n, _ := strconv.ParseInt(trimmed, 10, 64)
			if validUnicode(n) {
				for len(trimmed) < 3 {
					trimmed = "0" + trimmed
				}
				return "&#" + trimmed + ";", j + 1
			}
		}
		return "", 0
	}
	j := 0
	for j < len(rest) && isAlpha(rest[j]) && j < 9 {
		j++
	}
	if j < 2 || j > 8 {
		return "", 0
	}
	k := j
	for k < len(rest) && isDigit(rest[k]) && k-j < 3 {
		k++
	}
	if k-j > 2 || k >= len(rest) || rest[k] != ';' {
		return "", 0
	}
	name := rest[:k]
	if entityNames[name] {
		return "&" + name + ";", k + 1
	}
	return "", 0
}

// EscAttr is esc_attr(): text that is not valid UTF-8 is dropped, entities
// are normalized and not encoded twice, and `<`, `>`, `"` and `'` escaped.
func EscAttr(s string) string {
	if s == "" {
		return ""
	}
	if !utf8.ValidString(s) {
		return ""
	}
	if !strings.ContainsAny(s, "&<>\"'") {
		return s
	}
	s = NormalizeEntities(s)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '&':
			// After normalizing, an `&` starts an allowed entity or `&amp;`;
			// PHP's own table lacks `&apos;` in HTML 4.01, so that one is
			// escaped again.
			if strings.HasPrefix(s[i:], "&apos;") {
				b.WriteString("&amp;")
			} else {
				b.WriteByte('&')
			}
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// KebabCase is _wp_to_kebab_case() for the slugs a block's attributes
// hold: words split at separators, at a change from lower to upper case,
// before an upper case letter that starts a lower case word, and around
// digits.
func KebabCase(s string) string {
	s = strings.ReplaceAll(s, "'", "")
	var words []string
	var cur []rune
	kind := func(r rune) int {
		switch {
		case r >= '0' && r <= '9':
			return 1
		case r >= 'a' && r <= 'z', r >= 0xdf && r <= 0xff && r != 0xf7:
			return 2
		case r >= 'A' && r <= 'Z', r >= 0xc0 && r <= 0xde && r != 0xd7:
			return 3
		case r < 0x80, r >= 0x80 && r <= 0xbf, r == 0xd7, r == 0xf7, r >= 0x2000 && r <= 0x206f, r == 0xfeff:
			return 0
		}
		return 2
	}
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	rs := []rune(s)
	for i, r := range rs {
		k := kind(r)
		if k == 0 {
			flush()
			continue
		}
		if len(cur) > 0 {
			prev := kind(cur[len(cur)-1])
			switch {
			case k == 1 && prev != 1, k != 1 && prev == 1:
				flush()
			case k == 3 && prev == 2:
				flush()
			case k == 3 && prev == 3 && i+1 < len(rs) && kind(rs[i+1]) == 2:
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return strings.ToLower(strings.Join(words, "-"))
}

// urlencode is PHP's urlencode().
func urlencode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case isAlpha(c) || isDigit(c) || c == '-' || c == '_' || c == '.':
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			b.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(c)>>4, 16)) + strings.ToUpper(strconv.FormatInt(int64(c)&15, 16)))
		}
	}
	return b.String()
}

// urldecode is PHP's urldecode().
func urldecode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '+':
			b.WriteByte(' ')
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			n, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b.WriteByte(byte(n))
			i += 2
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// AddQueryArg is add_query_arg( array( $key => $value ), $url ) for one
// plain key: the query's pairs as they were, their values encoded again as
// PHP's urlencode_deep() does, the key replaced in place or added last.
func AddQueryArg(key, value, url string) string {
	frag := ""
	if i := strings.Index(url, "#"); i >= 0 {
		url, frag = url[:i], url[i:]
	}
	protocol := ""
	if i := strings.Index(url, "://"); i >= 0 && !strings.Contains(url[:i], "?") {
		protocol, url = url[:i+3], url[i+3:]
	}
	base, query := url, ""
	if i := strings.Index(url, "?"); i >= 0 {
		base, query = url[:i+1], url[i+1:]
	} else if protocol != "" || !strings.Contains(url, "=") {
		base = url + "?"
	} else {
		base = ""
		query = url
	}
	type pair struct{ k, v string }
	var pairs []pair
	if query != "" {
		for _, part := range strings.Split(query, "&") {
			if part == "" {
				continue
			}
			k, v, _ := strings.Cut(part, "=")
			k = urldecode(k)
			if k == "" {
				continue
			}
			v = urlencode(urldecode(v))
			found := false
			for i := range pairs {
				if pairs[i].k == k {
					pairs[i].v, found = v, true
				}
			}
			if !found {
				pairs = append(pairs, pair{k, v})
			}
		}
	}
	found := false
	for i := range pairs {
		if pairs[i].k == key {
			pairs[i].v, found = value, true
		}
	}
	if !found {
		pairs = append(pairs, pair{key, value})
	}
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		if p.v == "" {
			parts = append(parts, p.k)
		} else {
			parts = append(parts, p.k+"="+p.v)
		}
	}
	ret := strings.Trim(strings.Join(parts, "&"), "?")
	return strings.TrimRight(protocol+base+ret+frag, "?")
}

// jsonString is a JSON string as wp_json_encode() writes it with
// JSON_UNESCAPED_SLASHES and JSON_UNESCAPED_UNICODE.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case 0x2028:
			b.WriteString(`\u2028`)
		case 0x2029:
			b.WriteString(`\u2029`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte("0123456789abcdef"[r>>4])
				b.WriteByte("0123456789abcdef"[r&15])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// JSONString is a JSON string as wp_json_encode() writes it by default:
// slashes and non-ASCII escaped.
func JSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '/':
			b.WriteString(`\/`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r > 0x7e:
			if r > 0xffff {
				r -= 0x10000
				b.WriteString(hex4(0xd800 + (r >> 10)))
				b.WriteString(hex4(0xdc00 + (r & 0x3ff)))
			} else {
				b.WriteString(hex4(r))
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func hex4(r rune) string {
	const digits = "0123456789abcdef"
	return `\u` + string([]byte{digits[r>>12&15], digits[r>>8&15], digits[r>>4&15], digits[r&15]})
}
