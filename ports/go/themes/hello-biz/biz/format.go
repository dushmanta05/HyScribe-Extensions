// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

import (
	"strconv"
	"strings"
)

// sprintf is PHP's sprintf() for the directives the theme's strings and
// their translations use: %s, %d, their numbered forms and %%. Arguments
// are strings, as the theme passes them; %d reads one as intval() does.
func sprintf(format string, args ...string) string {
	var b strings.Builder
	next := 0
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c != '%' || i+1 >= len(format) {
			b.WriteByte(c)
			continue
		}
		j := i + 1
		if format[j] == '%' {
			b.WriteByte('%')
			i = j
			continue
		}
		arg := -1
		k := j
		for k < len(format) && format[k] >= '0' && format[k] <= '9' {
			k++
		}
		if k > j && k < len(format) && format[k] == '$' {
			n, _ := strconv.Atoi(format[j:k])
			arg = n - 1
			j = k + 1
		}
		if j >= len(format) || (format[j] != 's' && format[j] != 'd') {
			b.WriteByte(c)
			continue
		}
		if arg < 0 {
			arg = next
			next++
		}
		value := ""
		if arg < len(args) {
			value = args[arg]
		}
		if format[j] == 'd' {
			value = strconv.FormatInt(leadingInt(value), 10)
		}
		b.WriteString(value)
		i = j
	}
	return b.String()
}

// numberFormat is number_format_i18n() of a whole number in English.
func numberFormat(n int64) string {
	digits := strconv.FormatInt(n, 10)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	var b strings.Builder
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	return sign + b.String()
}
