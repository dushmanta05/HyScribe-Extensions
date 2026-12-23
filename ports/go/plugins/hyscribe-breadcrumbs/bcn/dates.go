// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"strconv"
	"strings"
)

var months = [...]string{"January", "February", "March", "April", "May", "June", "July",
	"August", "September", "October", "November", "December"}

// Date is a post date's parts, as get_the_time() formats them.
type Date struct{ Year, Month, Day int }

// ParseDate reads Y-m-d from a MySQL date; false for none.
func ParseDate(mysql string) (Date, bool) {
	if len(mysql) < 10 || mysql[4] != '-' || mysql[7] != '-' {
		return Date{}, false
	}
	y, e1 := strconv.Atoi(mysql[0:4])
	m, e2 := strconv.Atoi(mysql[5:7])
	d, e3 := strconv.Atoi(mysql[8:10])
	if e1 != nil || e2 != nil || e3 != nil || m < 1 || m > 12 {
		return Date{}, false
	}
	return Date{y, m, d}, true
}

func zeroise(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// dateStructure is WP_Rewrite::get_date_permastruct(), "" for plain links.
func dateStructure(permalinks string) string {
	if permalinks == "" {
		return ""
	}
	endian := "%year%/%monthnum%/%day%"
	for _, e := range []string{"%year%/%monthnum%/%day%", "%day%/%monthnum%/%year%", "%monthnum%/%day%/%year%"} {
		if strings.Contains(permalinks, e) {
			endian = e
			break
		}
	}
	front := permalinks
	if i := strings.Index(permalinks, "%"); i >= 0 {
		front = permalinks[:i]
	}
	for i, tok := range tokens(permalinks) {
		if tok == "%post_id%" && i < 3 {
			front += "date/"
			break
		}
	}
	return front + endian
}

// tokens are the `%tag%` tokens of a structure, as preg_match_all(
// '/%.+?%/' ) finds them.
func tokens(s string) []string {
	var out []string
	for {
		i := strings.Index(s, "%")
		if i < 0 || i+1 >= len(s) {
			return out
		}
		j := strings.Index(s[i+2:], "%")
		if j < 0 {
			return out
		}
		out = append(out, s[i:i+2+j+1])
		s = s[i+2+j+1:]
	}
}

func dropTag(structure, tag string) string {
	s := strings.ReplaceAll(structure, tag, "")
	s = strings.ReplaceAll(s, "//", "/")
	return strings.TrimRight(s, "/\\")
}

// userTrailingSlash is user_trailingslashit(): links end in a slash when
// the permalink structure does.
func userTrailingSlash(link, permalinks string) string {
	link = strings.TrimRight(link, "/\\")
	if strings.HasSuffix(permalinks, "/") {
		return link + "/"
	}
	return link
}

// DateLink is get_year_link(), get_month_link() or get_day_link(): the
// parts of d to the level given (1 year, 2 month, 3 day).
func DateLink(home, permalinks string, d Date, level int) string {
	structure := dateStructure(permalinks)
	if structure == "" {
		q := strconv.Itoa(d.Year)
		if level >= 2 {
			q += zeroise(d.Month, 2)
		}
		if level >= 3 {
			q += zeroise(d.Day, 2)
		}
		return homeURL(home, "?m="+q)
	}
	switch level {
	case 1:
		structure = dropTag(dropTag(structure, "%monthnum%"), "%day%")
	case 2:
		structure = dropTag(structure, "%day%")
	}
	link := strings.NewReplacer("%year%", strconv.Itoa(d.Year), "%monthnum%", zeroise(d.Month, 2),
		"%day%", zeroise(d.Day, 2)).Replace(structure)
	return homeURL(home, userTrailingSlash(link, permalinks))
}

// homeURL is home_url( $path ) over the home option.
func homeURL(home, path string) string {
	if path == "" {
		return home
	}
	return home + "/" + strings.TrimLeft(path, "/")
}
