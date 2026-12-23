// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The scripts component: Kadence\Scripts\Component.

func init() {
	action("wp_enqueue_scripts", 10, 0, func([]V) { enqueueScripts() })
	action("wp_enqueue_scripts", 60, 0, func([]V) { ie11Scripts() })
	filter("script_loader_tag", 10, 2, func(a []V) V { return asyncTag(a[0], a[1]) })
}

// asyncScripts are the handles the theme gives `async` data.
var asyncScripts = []string{"kad-splide", "kadence-slide-init", "kadence-simplelightbox", "kadence-lightbox-init",
	"kadence-navigation", "kadence-css-vars-poly", "kadence-ie11"}

// asyncTag is the base support component's filter_script_loader_tag(): an
// `async` attribute on the theme's async scripts, as the theme's data asks.
func asyncTag(tag, handle V) V {
	t := tag.String()
	if !inStrings(handle.String(), asyncScripts) {
		return tag
	}
	for _, next := range []string{"=", ">", " ", "\t", "\n", "\r", "\f", "\v"} {
		for _, space := range []string{" ", "\t", "\n", "\r", "\f", "\v"} {
			if strings.Contains(t, space+"async"+next) {
				return tag
			}
		}
	}
	if i := strings.Index(t, "></script>"); i >= 0 {
		t = t[:i] + " async" + t[i:]
	}
	return S(t)
}

// script registers a footer script of the package's public/assets/js; enqueue enqueues it too.
func script(handle, file string, enqueue bool, deps ...string) {
	failed("register", site.h.Register(Asset{Script: true, Handle: handle, Src: "assets/js/" + file, Deps: deps, Version: Version, Placement: "1"}))
	if enqueue {
		failed("enqueue", site.h.Enqueue(true, handle))
	}
}

// localize is wp_localize_script(): the top level's scalars become strings, as PHP makes them.
func localize(handle, name string, l10n V) {
	for i, v := range l10n.Values() {
		if !v.IsArray() && v.K != Null {
			l10n.A.Vals[i] = S(v.String())
		}
	}
	failed("wp_localize_script", site.h.Localize(handle, name, l10n))
}

// ie11Scripts is ie_11_support_scripts().
func ie11Scripts() {
	if !Truthy(applyFilters("kadence_add_ie11_support", B(false))) && !On("ie11_basic_support") {
		return
	}
	failed("register", site.h.Register(Asset{Handle: "kadence-ie11", Src: "assets/css/ie.min.css", Version: Version, Placement: "all"}))
	failed("enqueue", site.h.Enqueue(false, "kadence-ie11"))
	script("kadence-css-vars-poly", "css-vars-ponyfill.min.js", true)
	script("kadence-ie11", "ie.min.js", true)
}

// enqueueScripts is action_enqueue_scripts(); AMP is left out.
func enqueueScripts() {
	breakpoint := I(1024)
	if size := SubOption("header_mobile_switch", "size"); Truthy(size) {
		breakpoint = size
	}
	script("kad-splide", "splide.min.js", false)
	script("kadence-slide-init", "splide-init.min.js", false, "kad-splide", "kadence-navigation")
	localize("kadence-slide-init", "kadenceSlideConfig", Map("of", __("of"), "to", __("to"), "slide", __("Slide"),
		"next", __("Next"), "prev", __("Previous")))
	if On("lightbox") {
		script("kadence-simplelightbox", "simplelightbox.min.js", true)
		script("kadence-lightbox-init", "lightbox-init.min.js", true, "kadence-simplelightbox")
	}
	file := "navigation.min.js"
	if OptionIs("header_sticky", "no") && OptionIs("mobile_header_sticky", "no") && !On("enable_scroll_to_id") && !On("scroll_up") {
		file = "navigation-lite.min.js"
	}
	script("kadence-navigation", file, true)
	localize("kadence-navigation", "kadenceConfig", Map(
		"screenReader", Map("expand", __("Child menu"), "expandOf", __("Child menu of"), "collapse", __("Child menu"),
			"collapseOf", __("Child menu of")),
		"breakPoints", Map("desktop", EscHTML(breakpoint.String()), "tablet", 768),
		"scrollOffset", applyFilters("kadence_scroll_to_id_additional_offset", I(0))))
}
