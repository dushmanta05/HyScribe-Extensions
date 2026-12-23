// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

import "strings"

// The special forms PHP ranks words by, in the order it tries them; a word
// starting with one takes its rank, any other ranks lowest.
var forms = []struct {
	form string
	rank int
}{
	{"dev", 0}, {"alpha", 1}, {"a", 1}, {"beta", 2}, {"b", 2},
	{"RC", 3}, {"rc", 3}, {"#", 4}, {"pl", 5}, {"p", 5},
}

// VersionCompare is version_compare( $a, $b ): -1, 0 or 1.
func VersionCompare(a, b string) int {
	for {
		order, nextA, nextB, done := compareOnce(a, b)
		if done {
			return order
		}
		// PHP compares the rest against "#N#" again; the rest is shorter each time.
		a, b = nextA, nextB
	}
}

func compareOnce(a, b string) (int, string, string, bool) {
	switch {
	case a == "" && b == "":
		return 0, "", "", true
	case a == "":
		return -1, "", "", true
	case b == "":
		return 1, "", "", true
	}
	p1, p2 := prepared(a), prepared(b)
	more1, more2 := true, true
	for p1 != "" && p2 != "" && more1 && more2 {
		x, rest1, ok1 := strings.Cut(p1, ".")
		y, rest2, ok2 := strings.Cut(p2, ".")
		more1, more2 = ok1, ok2
		if order := part(x, y); order != 0 {
			return order, "", "", true
		}
		if ok1 {
			p1 = rest1
		}
		if ok2 {
			p2 = rest2
		}
	}
	// PHP 8.4 takes an empty part after a trailing dot as no part.
	more1, more2 = more1 && p1 != "", more2 && p2 != ""
	switch {
	case more1 && digit(p1):
		return 1, "", "", true
	case more1:
		return 0, p1, "#N#", false
	case more2 && digit(p2):
		return -1, "", "", true
	case more2:
		return 0, "#N#", p2, false
	}
	return 0, "", "", true
}

func prepared(v string) string {
	if strings.HasPrefix(v, "#") {
		return v
	}
	return canonical(v)
}

func digit(p string) bool { return p != "" && isDigit(p[0]) }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isAlnum(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func part(x, y string) int {
	switch dx, dy := digit(x), digit(y); {
	case dx && dy:
		return cmp(number(x), number(y))
	case !dx && !dy:
		return cmp(int64(rank(x)), int64(rank(y)))
	case dx:
		return cmp(int64(rank("#N#")), int64(rank(y)))
	}
	return cmp(int64(rank(x)), int64(rank("#N#")))
}

func cmp(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// number is a part's leading digits as strtol() reads them, saturating.
func number(p string) int64 {
	var n int64
	for i := 0; i < len(p) && isDigit(p[i]); i++ {
		d := int64(p[i] - '0')
		if n > (1<<63-1-d)/10 {
			return 1<<63 - 1
		}
		n = n*10 + d
	}
	return n
}

func rank(word string) int {
	for _, f := range forms {
		if strings.HasPrefix(word, f.form) {
			return f.rank
		}
	}
	return -1
}

// canonical is the version with "-", "_", "+" and other signs as dots and
// a dot between digits and other characters, never two dots in a row.
func canonical(v string) string {
	out := make([]byte, 0, len(v)*2)
	notDigit := func(c byte) bool { return !isDigit(c) && c != '.' }
	for i := 0; i < len(v); i++ {
		c := v[i]
		if i == 0 {
			out = append(out, c)
			continue
		}
		previous := v[i-1]
		special := c == '-' || c == '_' || c == '+'
		changes := !special && ((notDigit(previous) && isDigit(c)) || (isDigit(previous) && notDigit(c)))
		if (special || changes || !isAlnum(c)) && (len(out) == 0 || out[len(out)-1] != '.') {
			out = append(out, '.')
		}
		if changes || (!special && isAlnum(c)) {
			out = append(out, c)
		}
	}
	return string(out)
}
