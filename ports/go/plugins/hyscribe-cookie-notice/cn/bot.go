// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"regexp"
	"strings"
)

// lookahead is the one crawler pattern RE2 cannot take; IsCrawler checks
// it by hand.
const lookahead = "|Yandex(?!Search)"

var crawlers, exclusions *regexp.Regexp

// pcre makes a PCRE pattern without /u one RE2 reads over latin1(): `\H`
// (not horizontal space) and `\C` (any byte) spelt out.
func pcre(p string) *regexp.Regexp {
	p = strings.NewReplacer(`\H`, `[^\t \x{a0}]`, `\C`, `[\x{00}-\x{ff}]`).Replace(p)
	return regexp.MustCompile("(?i)" + p)
}

// latin1 turns each byte into the rune of the same number, so that `.`
// and the classes match one byte, as PCRE does without /u.
func latin1(s string) string {
	r := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		r[i] = rune(s[i])
	}
	return string(r)
}

// IsCrawler is Cookie_Notice_Bot_Detect::is_crawler() of a user agent:
// the exclusions taken out, then the crawler patterns.
func IsCrawler(agent string) bool {
	if crawlers == nil {
		crawlers = pcre(strings.Replace(crawlerPattern, lookahead, "", 1))
		exclusions = pcre(exclusionPattern)
	}
	rest := Trim(exclusions.ReplaceAllLiteralString(latin1(agent), ""))
	if rest == "" {
		return false
	}
	return crawlers.MatchString(rest) || yandex(strings.ToLower(rest))
}

// yandex is /Yandex(?!Search)/i.
func yandex(s string) bool {
	for i := strings.Index(s, "yandex"); i >= 0; {
		if !strings.HasPrefix(s[i+6:], "search") {
			return true
		}
		next := strings.Index(s[i+1:], "yandex")
		if next < 0 {
			return false
		}
		i += 1 + next
	}
	return false
}
