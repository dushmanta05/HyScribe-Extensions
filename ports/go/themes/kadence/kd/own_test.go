// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"sort"
	"strings"
)

// own runs the theme's own callbacks of a hook in priority order, as the
// host's chain does when the theme is alone on it.
func own(name string, args []V) (V, string) {
	var mine []Hook
	for _, h := range Hooks {
		if h.Name == name {
			mine = append(mine, h)
		}
	}
	sort.SliceStable(mine, func(i, j int) bool { return mine[i].Priority < mine[j].Priority })
	var out strings.Builder
	for _, h := range mine {
		given := args
		if int(h.Accepted) < len(given) {
			given = given[:h.Accepted]
		}
		v := h.Fn(append([]V(nil), given...))
		if h.Filter && len(args) > 0 {
			args[0] = v
		} else if !h.Filter {
			out.WriteString(v.String())
		}
	}
	if len(args) > 0 {
		return args[0], out.String()
	}
	return none, out.String()
}

// OwnFilter is apply_filters() over the theme's own callbacks alone.
func OwnFilter(name string, value V, args ...V) V {
	v, _ := own(name, append([]V{value}, args...))
	return v
}

// OwnAction is do_action() over the theme's own callbacks alone: what they print.
func OwnAction(name string, args ...V) string {
	_, out := own(name, args)
	return out
}
