// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// node is a parsed JSON value: an object's members in order, or a scalar
// as the Value PHP's json_decode() gives, with its source text in raw.
type node struct {
	value   Value
	object  bool
	list    bool
	keys    []string
	members []node
	raw     string
}

const maxDepth = 512

type parser struct {
	s     string
	at    int
	depth int
}

// parseJSON reads one JSON document; ok is false for anything else.
func parseJSON(s string) (node, bool) {
	p := parser{s: s}
	n, ok := p.value()
	p.space()
	return n, ok && p.at == len(p.s)
}

func (p *parser) space() {
	for p.at < len(p.s) && strings.IndexByte(" \t\n\r", p.s[p.at]) >= 0 {
		p.at++
	}
}

func (p *parser) value() (node, bool) {
	p.space()
	if p.at >= len(p.s) {
		return node{}, false
	}
	start := p.at
	var n node
	ok := true
	switch c := p.s[p.at]; {
	case c == '{' || c == '[':
		n, ok = p.composite(c)
	case c == '"':
		var s string
		s, ok = p.str()
		n.value = T(s)
	case p.word("true"):
		n.value = B(true)
	case p.word("false"):
		n.value = B(false)
	case p.word("null"):
	default:
		n.value, ok = p.number()
	}
	n.raw = p.s[start:p.at]
	if n.object || n.list {
		n.value = J(n.raw)
	}
	return n, ok
}

func (p *parser) word(w string) bool {
	if strings.HasPrefix(p.s[p.at:], w) {
		p.at += len(w)
		return true
	}
	return false
}

func (p *parser) composite(open byte) (node, bool) {
	n := node{object: open == '{', list: open == '['}
	if p.depth++; p.depth > maxDepth {
		return n, false
	}
	defer func() { p.depth-- }()
	closing := byte(']')
	if n.object {
		closing = '}'
	}
	p.at++
	p.space()
	if p.at < len(p.s) && p.s[p.at] == closing {
		p.at++
		return n, true
	}
	for {
		key := strconv.Itoa(len(n.members))
		if n.object {
			p.space()
			if p.at >= len(p.s) || p.s[p.at] != '"' {
				return n, false
			}
			var ok bool
			if key, ok = p.str(); !ok {
				return n, false
			}
			p.space()
			if p.at >= len(p.s) || p.s[p.at] != ':' {
				return n, false
			}
			p.at++
		}
		member, ok := p.value()
		if !ok {
			return n, false
		}
		n.keys = append(n.keys, key)
		n.members = append(n.members, member)
		p.space()
		if p.at >= len(p.s) {
			return n, false
		}
		switch p.s[p.at] {
		case ',':
			p.at++
		case closing:
			p.at++
			return n, true
		default:
			return n, false
		}
	}
}

func (p *parser) str() (string, bool) {
	p.at++
	var b strings.Builder
	for p.at < len(p.s) {
		c := p.s[p.at]
		switch {
		case c == '"':
			p.at++
			return b.String(), true
		case c < 0x20:
			return "", false
		case c != '\\':
			b.WriteByte(c)
			p.at++
			continue
		}
		if p.at+1 >= len(p.s) {
			return "", false
		}
		e := p.s[p.at+1]
		p.at += 2
		if i := strings.IndexByte(`"\/bfnrt`, e); i >= 0 {
			b.WriteByte("\"\\/\b\f\n\r\t"[i])
			continue
		}
		if e != 'u' {
			return "", false
		}
		r, ok := p.hex4()
		if !ok {
			return "", false
		}
		if r >= 0xd800 && r < 0xdc00 && strings.HasPrefix(p.s[p.at:], `\u`) {
			p.at += 2
			low, ok := p.hex4()
			if !ok {
				return "", false
			}
			if low >= 0xdc00 && low < 0xe000 {
				r = 0x10000 + (r-0xd800)<<10 + (low - 0xdc00)
			} else {
				b.WriteRune(utf8.RuneError)
				r = low
			}
		}
		b.WriteRune(r)
	}
	return "", false
}

func (p *parser) hex4() (rune, bool) {
	if p.at+4 > len(p.s) {
		return 0, false
	}
	n, err := strconv.ParseUint(p.s[p.at:p.at+4], 16, 32)
	if err != nil {
		return 0, false
	}
	p.at += 4
	return rune(n), true
}

func (p *parser) number() (Value, bool) {
	start := p.at
	if p.at < len(p.s) && p.s[p.at] == '-' {
		p.at++
	}
	digits := func() int {
		from := p.at
		for p.at < len(p.s) && p.s[p.at] >= '0' && p.s[p.at] <= '9' {
			p.at++
		}
		return p.at - from
	}
	whole := p.at
	if digits() == 0 || (p.s[whole] == '0' && p.at-whole > 1) {
		return Value{}, false
	}
	integer := true
	if p.at < len(p.s) && p.s[p.at] == '.' {
		p.at++
		integer = false
		if digits() == 0 {
			return Value{}, false
		}
	}
	if p.at < len(p.s) && (p.s[p.at] == 'e' || p.s[p.at] == 'E') {
		p.at++
		integer = false
		if p.at < len(p.s) && (p.s[p.at] == '+' || p.s[p.at] == '-') {
			p.at++
		}
		if digits() == 0 {
			return Value{}, false
		}
	}
	text := p.s[start:p.at]
	if integer {
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return I(n), true
		}
	}
	f, _ := strconv.ParseFloat(text, 64)
	return Value{Kind: Float, F: f}, true
}

// member is $array[ $key ] ?? none: the last member of that key of a JSON
// object or list, as json_decode( $raw, true ) gives it.
func member(raw, key string) (Value, bool) {
	n, ok := parseJSON(raw)
	if !ok || !(n.object || n.list) {
		return Value{}, false
	}
	for i := len(n.keys) - 1; i >= 0; i-- {
		if n.keys[i] == key {
			return n.members[i].value, true
		}
	}
	return Value{}, false
}

// appendText is `$array[] = $text` over a JSON array; a value that is not one is kept.
func appendText(raw, text string) string {
	n, ok := parseJSON(raw)
	raw = strings.TrimRight(raw, " \t\n\r")
	switch {
	case !ok || !(n.object || n.list):
		return raw
	case len(n.members) == 0:
		return "[" + Quote(text) + "]"
	case n.list:
		return raw[:len(raw)-1] + "," + Quote(text) + "]"
	}
	next := int64(0)
	for _, k := range n.keys {
		if i, err := strconv.ParseInt(k, 10, 64); err == nil && strconv.FormatInt(i, 10) == k && i >= next {
			next = i + 1
		}
	}
	return raw[:len(raw)-1] + "," + Quote(strconv.FormatInt(next, 10)) + ":" + Quote(text) + "}"
}
