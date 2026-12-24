// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// phpInt is PHP 8's `(int)` of a string: leading white space, then the
// longest number at the start (a sign, digits, a fraction and an exponent),
// truncated toward zero; 0 when there is none.
func phpInt(s string) int64 {
	i := 0
	for i < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i]) >= 0 {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	whole := i > digits
	float := false
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > i+1 || whole {
			i, float = j, true
		}
	}
	if i == digits || (!whole && !float) {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i, float = k, true
		}
	}
	if !float {
		n, err := strconv.ParseInt(s[start:i], 10, 64)
		if err != nil {
			if s[start] == '-' {
				return math.MinInt64
			}
			return math.MaxInt64
		}
		return n
	}
	f, _ := strconv.ParseFloat(s[start:i], 64)
	if math.IsNaN(f) || math.IsInf(f, 0) || f >= 9.2e18 || f <= -9.2e18 {
		return 0
	}
	return int64(f)
}

// SanitizeTextField is WordPress's `sanitize_text_field()`: invalid UTF-8
// is emptied; a `<` that starts no tag is escaped, script and style elements
// are removed with their content and the other tags stripped, as
// `wp_strip_all_tags()` does; runs of spaces, tabs and line breaks become
// one space, and percent-encoded octets are removed.
func SanitizeTextField(raw string) string { return sanitizeTextFields(raw, false) }

// SanitizeTextareaField is `sanitize_textarea_field()`: SanitizeTextField
// with line breaks, tabs and runs of spaces kept.
func SanitizeTextareaField(raw string) string { return sanitizeTextFields(raw, true) }

// sanitizeTextFields is `_sanitize_text_fields()`.
func sanitizeTextFields(raw string, keepNewlines bool) string {
	if !utf8.ValidString(raw) {
		return ""
	}
	s := raw
	if strings.Contains(s, "<") {
		s = phpTrim(stripTags(stripScripts(preKsesLessThan(s))))
		s = strings.ReplaceAll(s, "<\n", "&lt;\n")
	}
	if !keepNewlines {
		s = collapse(s, "\r\n\t ")
	}
	s = phpTrim(s)
	found := false
	for {
		at := percentOctet(s)
		if at < 0 {
			break
		}
		s = strings.ReplaceAll(s, s[at:at+3], "")
		found = true
	}
	if found {
		s = phpTrim(collapse(s, " "))
	}
	return s
}

// preKsesLessThan is `wp_pre_kses_less_than()`: each `<` and what follows
// it up to the next `<` or the end, when no `>` comes first, escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] != '<' && s[j] != '>' {
			j++
		}
		if j < len(s) && s[j] == '>' {
			b.WriteString(s[i : j+1])
			i = j + 1
			continue
		}
		b.WriteString(EscHTML(s[i:j]))
		i = j
	}
	return b.String()
}

// stripScripts removes `<script ...>...</script>` and `<style ...>...</style>`,
// case aside, as `wp_strip_all_tags()`'s first step does.
func stripScripts(s string) string {
	var b strings.Builder
	lower := strings.ToLower(s)
	i := 0
	for i < len(s) {
		if s[i] == '<' {
			for _, name := range []string{"script", "style"} {
				if !strings.HasPrefix(lower[i+1:], name) {
					continue
				}
				open := strings.IndexByte(s[i+1+len(name):], '>')
				if open < 0 {
					continue
				}
				from := i + 1 + len(name) + open + 1
				end := strings.Index(lower[from:], "</"+name+">")
				if end < 0 {
					continue
				}
				i = from + end + len(name) + 3
				goto next
			}
		}
		b.WriteByte(s[i])
		i++
	next:
	}
	return b.String()
}

// stripTags is PHP's `strip_tags()` without allowed tags: a tag, quoted
// attribute values in it and nested `<` included, and a comment, removed;
// a `<` before white space kept. NUL bytes are removed everywhere.
func stripTags(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == 0 {
			continue
		}
		if c != '<' {
			b.WriteByte(c)
			continue
		}
		if i+1 < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i+1]) >= 0 {
			b.WriteByte(c)
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return b.String()
			}
			i += 4 + end + 2
			continue
		}
		if i+1 < len(s) && s[i+1] == '?' {
			end, tag := phpCode(s, i+2)
			if !tag {
				i = end
				continue
			}
			// `<?xml`: an ordinary tag from there.
			i = end
		}
		depth, quote := 1, byte(0)
		for i++; i < len(s); i++ {
			switch c := s[i]; {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '<':
				depth++
			case c == '>':
				depth--
			}
			if depth == 0 {
				break
			}
		}
	}
	return b.String()
}

// collapse makes each run of the bytes in set one space.
func collapse(s, set string) string {
	var b strings.Builder
	run := false
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(set, s[i]) >= 0 {
			if !run {
				b.WriteByte(' ')
			}
			run = true
			continue
		}
		run = false
		b.WriteByte(s[i])
	}
	return b.String()
}

// phpTrim is PHP's `trim()`: spaces, tabs, line breaks, NUL and vertical tabs.
func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// percentOctet is where the first `%` and two hex digits are, or -1.
func percentOctet(s string) int {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '%' {
			if _, ok := unhex(s[i+1]); ok {
				if _, ok := unhex(s[i+2]); ok {
					return i
				}
			}
		}
	}
	return -1
}

func isASCIIAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func unhex(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}

// phpCode is where the PHP code `strip_tags()` removes, which starts
// before from, ends: the `>` after a `?`, outside quotes and parentheses,
// or the end. tag is true where an `xml` in it makes it an ordinary tag
// instead, from the `l` at the index answered.
func phpCode(s string, from int) (int, bool) {
	depth := 0
	last := byte(0) // the quote or parenthesis seen last, as PHP's `lc`
	for i := from; i < len(s); i++ {
		switch c := s[i]; c {
		case '(':
			if last != '"' && last != '\'' {
				last = '('
				depth++
			}
		case ')':
			if last != '"' && last != '\'' {
				last = ')'
				depth--
			}
		case '"', '\'':
			if s[i-1] != '\\' {
				if last == c {
					last = 0
				} else if last != '\\' {
					last = c
				}
			}
		case '>':
			if depth == 0 && last != '"' && s[i-1] == '?' {
				return i, false
			}
		case 'l', 'L':
			if i > 4 && (s[i-1] == 'm' || s[i-1] == 'M') && (s[i-2] == 'x' || s[i-2] == 'X') {
				return i, true
			}
		}
	}
	return len(s), false
}
