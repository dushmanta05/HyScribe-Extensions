// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"strings"
)

// Version is KADENCE_VERSION.
const Version = "1.6.0.2"

// ModsOption is where WordPress keeps the theme's mods, as get_theme_mod() reads them.
const ModsOption = "theme_mods_kadence"

// Hook is one of the theme's own callbacks: add_action() or add_filter().
// An action's callback answers what it prints.
type Hook struct {
	Name     string
	Filter   bool
	Priority int32
	Accepted uint32
	Fn       func(args []V) V
}

// Hooks are the theme's callbacks, in the order each file's init adds them;
// a callback's number is its index.
var Hooks []Hook

// action is add_action() of a callback that writes through w().
func action(name string, priority int32, accepted uint32, fn func(args []V)) {
	Hooks = append(Hooks, Hook{Name: name, Priority: priority, Accepted: accepted, Fn: func(args []V) V {
		return S(capture(func() { fn(args) }))
	}})
}

// filter is add_filter().
func filter(name string, priority int32, accepted uint32, fn func(args []V) V) {
	Hooks = append(Hooks, Hook{Name: name, Filter: true, Priority: priority, Accepted: accepted, Fn: fn})
}

// Site is the state of one request: a fresh instance serves each.
type Site struct {
	h      Host
	err    error
	bufs   []*strings.Builder
	mods   V
	read   bool
	values map[string]V
}

var site = &Site{}

// Bind makes h the host of the request.
func Bind(h Host) { site = &Site{h: h, values: map[string]V{}} }

// Err is the first error a host call answered in this request.
func Err() error { return site.err }

func (s *Site) fail(err error) {
	if err != nil && s.err == nil {
		s.err = err
	}
}

// w prints text, as PHP's echo, into what the current callback or template prints.
func w(parts ...string) {
	if len(site.bufs) == 0 {
		site.bufs = append(site.bufs, &strings.Builder{})
	}
	b := site.bufs[len(site.bufs)-1]
	for _, p := range parts {
		b.WriteString(p)
	}
}

// capture is ob_start() around fn: what it prints.
func capture(fn func()) string {
	b := &strings.Builder{}
	site.bufs = append(site.bufs, b)
	fn()
	site.bufs = site.bufs[:len(site.bufs)-1]
	return b.String()
}

// once is a value computed once per request, as the theme's static caches are.
func once(key string, fn func() V) V {
	if v, ok := site.values[key]; ok {
		return v
	}
	v := fn()
	site.values[key] = v
	return v
}

// The host calls a template makes; a failure is kept for Err and answers zero.

// callError names the tag a host call failed on.
type callError struct {
	name string
	err  error
}

func (e callError) Error() string { return e.name + ": " + e.err.Error() }

// failed records a failed host call under its tag's name.
func failed(name string, err error) {
	if err != nil {
		site.fail(callError{name, err})
	}
}

func is(name string, args ...V) bool {
	yes, err := site.h.Is(name, args...)
	failed(name, err)
	return yes
}

func tag(name string, args ...V) string {
	out, err := site.h.Print(name, args...)
	failed(name, err)
	return out
}

func get(name string, args ...V) V {
	v, err := site.h.Get(name, args...)
	failed(name, err)
	return v
}

func ctx(name string, args ...V) V {
	v, err := site.h.Context(name, args...)
	failed(name, err)
	return v
}

// do is do_action(): it prints what the hook's callbacks print.
func do(hook string, args ...V) { w(site.h.Do(hook, args...)) }

// applyFilters is apply_filters().
func applyFilters(hook string, value V, args ...V) V { return site.h.Filter(hook, value, args...) }

// __ is __( $text, 'kadence' ).
func __(text string) string { return site.h.Translate(text, "") }

// x is _x( $text, $context, 'kadence' ).
func x(text, context string) string { return site.h.Translate(text, context) }

func option(name string) (V, bool) {
	v, ok, err := site.h.Option(name)
	failed("get_option", err)
	return v, ok
}

// themeMod is get_theme_mod( $name, null ) over theme_mods_kadence.
func themeMod(name string) V {
	if !site.read {
		site.read = true
		site.mods, _ = option(ModsOption)
	}
	return site.mods.Get(name)
}

// defaults are Kadence\Options\Component::defaults(), as PHP holds them after wp_loaded.
func defaults() V {
	return once("defaults", func() V {
		d, _ := DecodeJSON(defaultsJSON)
		return d
	})
}

// Option is kadence()->option( $key, $default ).
func Option(key string, def ...V) V {
	value := themeMod(key)
	if value.K == Null || value.Is("") {
		value = defaults().Get(key)
		if key == "social_links_open_new_tab" {
			value = B(before130())
		}
	}
	if value.K == Null || value.Is("") {
		if len(def) > 0 {
			return def[0]
		}
		return S("")
	}
	return value
}

// before130 is an initial version before 1.3.0, which keeps the old defaults.
func before130() bool {
	v := themeMod("initial_version")
	return Truthy(v) && VersionCompare(v.String(), "1.3.0") < 0
}

// SubOption is kadence()->sub_option( $key, $first, $second, $third ).
func SubOption(key string, keys ...string) V {
	value := Option(key)
	for _, k := range keys {
		if k == "" || k == "0" {
			break
		}
		next := value.Get(k)
		if next.K != Null && (Truthy(next) || (next.K == Int && next.I == 0)) {
			value = next
		} else {
			value = none
		}
	}
	return value
}

// OptionIs is kadence()->option( $key ) === $want, for a string.
func OptionIs(key, want string) bool { return Option(key).Is(want) }

// On is a truthy kadence()->option( $key ).
func On(key string) bool { return Truthy(Option(key)) }
