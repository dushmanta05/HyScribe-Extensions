// SPDX-License-Identifier: AGPL-3.0-or-later

// Package rek is Royal Elementor Kit 1.0.152's front end: its callbacks and templates,
// written over Host so that they run natively in tests.
package rek

import (
	"strconv"
	"strings"
)

// Kind is the kind of a PHP value as it crosses the boundary.
type Kind uint8

const (
	Null Kind = iota
	Bool
	Int
	Float
	Text
	JSON
)

// Value is a PHP value: arrays and objects are JSON, as wp_json_encode() writes them.
type Value struct {
	Kind Kind
	N    int64
	F    float64
	S    string
}

func T(s string) Value { return Value{Kind: Text, S: s} }
func J(s string) Value { return Value{Kind: JSON, S: s} }
func I(n int64) Value  { return Value{Kind: Int, N: n} }

func B(b bool) Value {
	if b {
		return Value{Kind: Bool, N: 1}
	}
	return Value{Kind: Bool}
}

// Truthy is PHP's conversion to bool.
func Truthy(v Value) bool {
	switch v.Kind {
	case Bool, Int:
		return v.N != 0
	case Float:
		return v.F != 0
	case Text:
		return v.S != "" && v.S != "0"
	case JSON:
		return v.S != "[]"
	}
	return false
}

// PHPString is PHP's conversion to string, as echo prints a value.
func PHPString(v Value) string {
	switch v.Kind {
	case Bool:
		if v.N != 0 {
			return "1"
		}
		return ""
	case Int:
		return strconv.FormatInt(v.N, 10)
	case Float:
		s := strconv.FormatFloat(v.F, 'G', -1, 64)
		if i := strings.IndexByte(s, 'E'); i >= 0 && !strings.Contains(s[:i], ".") {
			s = s[:i] + ".0" + s[i:]
		}
		return s
	case Text:
		return v.S
	case JSON:
		return "Array"
	}
	return ""
}

// PHPInt is intval() of a value, strings read up to their first non-digit.
func PHPInt(v Value) int64 {
	switch v.Kind {
	case Bool, Int:
		return v.N
	case Float:
		return int64(v.F)
	case Text:
		return leadingInt(v.S)
	}
	return 0
}

func leadingInt(s string) int64 {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	var n int64
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		if n > (1<<63-1)/10 {
			break
		}
		n = n*10 + int64(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

// Quote is a JSON string, as wp_json_encode() writes it with unescaped slashes and unicode.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte("0123456789abcdef"[c>>4])
			b.WriteByte("0123456789abcdef"[c&15])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
