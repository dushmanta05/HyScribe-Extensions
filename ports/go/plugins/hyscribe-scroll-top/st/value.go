// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Kind is the PHP type of a value.
type Kind int

const (
	Null Kind = iota
	Bool
	Int
	Float
	String
	// Array is a PHP array (a JSON array or object); only whether it is
	// empty matters here.
	Array
)

// Value is one PHP value of the settings.
type Value struct {
	K     Kind
	B     bool
	I     int64
	F     float64
	S     string
	Empty bool   // for an Array
	Raw   string // for an Array: its JSON text
}

func BoolV(b bool) Value     { return Value{K: Bool, B: b} }
func IntV(n int64) Value     { return Value{K: Int, I: n} }
func FloatV(f float64) Value { return Value{K: Float, F: f} }
func StrV(s string) Value    { return Value{K: String, S: s} }

// Object is a PHP array with string keys, as read from JSON.
type Object map[string]Value

// scalar is PHP's `is_scalar( $v ) || null === $v ? $v : null`.
func (v Value) scalar() Value {
	if v.K == Array {
		return Value{}
	}
	return v
}

// Str is PHP's `(string)` of a scalar or null.
func (v Value) Str() string {
	switch v.K {
	case Bool:
		if v.B {
			return "1"
		}
		return ""
	case Int:
		return strconv.FormatInt(v.I, 10)
	case Float:
		return phpFloat(v.F)
	case String:
		return v.S
	case Array:
		return "Array"
	}
	return ""
}

// IntOf is PHP's `(int)`.
func (v Value) IntOf() int64 {
	switch v.K {
	case Bool:
		if v.B {
			return 1
		}
		return 0
	case Int:
		return v.I
	case Float:
		return floatToInt(v.F)
	case String:
		return phpInt(v.S)
	case Array:
		if v.Empty {
			return 0
		}
		return 1
	}
	return 0
}

// FloatOf is PHP's `(float)`.
func (v Value) FloatOf() float64 {
	switch v.K {
	case Bool, Array:
		return float64(v.IntOf())
	case Int:
		return float64(v.I)
	case Float:
		return v.F
	case String:
		return phpFloatOfString(v.S)
	}
	return 0
}

// IsEmpty is PHP's `empty()`.
func (v Value) IsEmpty() bool {
	switch v.K {
	case Null:
		return true
	case Bool:
		return !v.B
	case Int:
		return v.I == 0
	case Float:
		return v.F == 0
	case String:
		return v.S == "" || v.S == "0"
	}
	return v.Empty
}

// floatToInt is PHP 8's `(int)` of a float on a 64-bit build: truncated,
// 0 for NaN and infinity, and modular outside the range of an int.
func floatToInt(f float64) int64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if f >= -9.223372036854775808e18 && f < 9.223372036854775808e18 {
		return int64(f)
	}
	m := math.Mod(math.Trunc(f), 18446744073709551616.0)
	if m < 0 {
		m += 18446744073709551616.0
	}
	return int64(uint64(m))
}

// phpFloatOfString is PHP's `(float)` of a string: the number at its start.
func phpFloatOfString(s string) float64 {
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
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > i+1 || whole {
			i = j
			whole = true
		}
	}
	if !whole {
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
			i = k
		}
	}
	f, _ := strconv.ParseFloat(s[start:i], 64)
	return f
}

// phpFloat is PHP 8's `(string)` of a float: the shortest text that reads
// back as the same float, an exponent from 1e15 up and below 1e-4.
func phpFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	exp := math.Floor(math.Log10(math.Abs(f)))
	if exp < -4 || exp >= 15 {
		s := strconv.FormatFloat(f, 'E', -1, 64)
		mant, e, _ := strings.Cut(s, "E")
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := e[0]
		e = strings.TrimLeft(e[1:], "0")
		if sign == '+' {
			return mant + "E+" + e
		}
		return mant + "E-" + e
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// ParseObject reads a JSON object, as PHP's `json_decode( $s, true )` reads
// it: numbers with a fraction or an exponent, or past an int's range, as
// floats; arrays and objects as arrays. ok is false for anything but one
// well formed object.
func ParseObject(s string) (Object, bool) {
	p := parser{s: s}
	p.space()
	v, ok := p.value(0, true)
	if !ok || v.K != Array || p.obj == nil {
		return nil, false
	}
	p.space()
	if p.i != len(s) {
		return nil, false
	}
	return p.obj, true
}

// maxDepth bounds the nesting of a value.
const maxDepth = 64

type parser struct {
	s   string
	i   int
	obj Object // the outermost object's members
}

func (p *parser) peek() byte {
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *parser) eat(c byte) bool {
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *parser) space() {
	for p.i < len(p.s) && strings.IndexByte(" \t\r\n", p.s[p.i]) >= 0 {
		p.i++
	}
}

// value reads one value; top keeps the members of the object it is.
func (p *parser) value(depth int, top bool) (Value, bool) {
	if depth > maxDepth {
		return Value{}, false
	}
	p.space()
	switch c := p.peek(); {
	case c == '"':
		s, ok := p.str()
		return StrV(s), ok
	case c == '-' || c >= '0' && c <= '9':
		return p.number()
	case c == '{' || c == '[':
		start := p.i
		closer := byte('}')
		if c == '[' {
			closer = ']'
		}
		p.i++
		var members Object
		if top && c == '{' {
			members = Object{}
		}
		p.space()
		if p.eat(closer) {
			if members != nil {
				p.obj = members
			}
			return Value{K: Array, Empty: true, Raw: p.s[start:p.i]}, true
		}
		for {
			key := ""
			if c == '{' {
				p.space()
				k, ok := p.str()
				if !ok {
					return Value{}, false
				}
				key = k
				p.space()
				if !p.eat(':') {
					return Value{}, false
				}
			}
			v, ok := p.value(depth+1, false)
			if !ok {
				return Value{}, false
			}
			if members != nil {
				members[key] = v
			}
			p.space()
			if p.eat(closer) {
				if members != nil {
					p.obj = members
				}
				return Value{K: Array, Raw: p.s[start:p.i]}, true
			}
			if !p.eat(',') {
				return Value{}, false
			}
		}
	}
	for word, v := range map[string]Value{"true": BoolV(true), "false": BoolV(false), "null": {}} {
		if strings.HasPrefix(p.s[p.i:], word) {
			p.i += len(word)
			return v, true
		}
	}
	return Value{}, false
}

func hex4(s string) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var r rune
	for i := 0; i < 4; i++ {
		d, ok := unhex(s[i])
		if !ok {
			return 0, false
		}
		r = r<<4 | rune(d)
	}
	return r, true
}

// str reads a JSON string, its escapes decoded; a lone surrogate becomes
// U+FFFD.
func (p *parser) str() (string, bool) {
	if !p.eat('"') {
		return "", false
	}
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return b.String(), true
		case c < 0x20:
			return "", false
		case c == '\\':
			if p.i+1 >= len(p.s) {
				return "", false
			}
			e := p.s[p.i+1]
			p.i += 2
			switch e {
			case '"', '\\', '/':
				b.WriteByte(e)
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'u':
				r, ok := hex4(p.s[p.i:])
				if !ok {
					return "", false
				}
				p.i += 4
				if utf16.IsSurrogate(r) {
					if strings.HasPrefix(p.s[p.i:], `\u`) {
						if lo, ok := hex4(p.s[p.i+2:]); ok {
							if pair := utf16.DecodeRune(r, lo); pair != utf8.RuneError {
								p.i += 6
								b.WriteRune(pair)
								continue
							}
						}
					}
					r = utf8.RuneError
				}
				b.WriteRune(r)
			default:
				return "", false
			}
		default:
			r, size := utf8.DecodeRuneInString(p.s[p.i:])
			p.i += size
			b.WriteRune(r)
		}
	}
	return "", false
}

func (p *parser) digits() bool {
	start := p.i
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	return p.i > start
}

// number reads a JSON number: an int when it is one and fits, else a float.
func (p *parser) number() (Value, bool) {
	start := p.i
	p.eat('-')
	switch {
	case p.eat('0'):
	case p.peek() >= '1' && p.peek() <= '9':
		p.digits()
	default:
		return Value{}, false
	}
	isFloat := false
	if p.eat('.') {
		if !p.digits() {
			return Value{}, false
		}
		isFloat = true
	}
	if p.peek() == 'e' || p.peek() == 'E' {
		p.i++
		if !p.eat('+') {
			p.eat('-')
		}
		if !p.digits() {
			return Value{}, false
		}
		isFloat = true
	}
	text := p.s[start:p.i]
	if !isFloat {
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return IntV(n), true
		}
	}
	f, _ := strconv.ParseFloat(text, 64)
	return FloatV(f), true
}

// JSONString is s as a JSON string, written as PHP's `wp_json_encode()`
// writes it with unescaped slashes and Unicode.
func JSONString(s string) string {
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
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte("0123456789abcdef"[r>>4])
				b.WriteByte("0123456789abcdef"[r&15])
				continue
			}
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// JSON is v written as JSON; a float as PHP's `json_encode()` writes one.
func (v Value) JSON() string {
	switch v.K {
	case Bool:
		if v.B {
			return "true"
		}
		return "false"
	case Int:
		return strconv.FormatInt(v.I, 10)
	case Float:
		if v.F == math.Trunc(v.F) && math.Abs(v.F) < 1e15 {
			return strconv.FormatFloat(v.F, 'f', 1, 64)
		}
		return strconv.FormatFloat(v.F, 'g', -1, 64)
	case String:
		return JSONString(v.S)
	case Array:
		return "[]"
	}
	return "null"
}

// Params are the parameters of a REST request as HyScribe gives it to a
// route's callback: its `params` member, as `get_params()` gives them.
func Params(request Object) Object {
	v, ok := request["params"]
	if !ok || v.K != Array {
		return nil
	}
	o, _ := ParseObject(v.Raw)
	return o
}
