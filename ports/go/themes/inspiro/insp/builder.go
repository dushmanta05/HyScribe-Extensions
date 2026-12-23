// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

var (
	devices   = []string{"desktop", "tablet", "mobile"}
	zones     = []string{"left", "center", "right"}
	rows      = []string{"top", "main", "bottom"}
	headerIDs = map[string]bool{"logo": true, "menu": true, "search": true, "social": true, "hamburger": true}
	footerIDs = map[string]bool{"logo": true, "menu": true, "copyright": true, "custom_html": true, "widget-1": true, "widget-2": true, "widget-3": true}
)

func ids(items ...string) V { return List(items...) }

func headerDefault() V {
	return Map(
		"desktop", Map("left", ids("logo"), "center", ids("menu"), "right", ids("search", "button", "hamburger")),
		"mobile", Map("left", ids("logo"), "center", ids(), "right", ids("button", "hamburger")),
		"tablet", Map("left", ids("logo"), "center", ids(), "right", ids("search", "button", "hamburger")),
	)
}

func footerDefault() V {
	out := NewArray()
	for _, d := range devices {
		out.Set(d, Map(
			"top", Map("left", ids(), "center", ids(), "right", ids()),
			"main", Map("left", ids("widget-1"), "center", ids("widget-2"), "right", ids("widget-3")),
			"bottom", Map("left", ids("copyright"), "center", ids(), "right", ids("custom_html")),
		))
	}
	return out
}

// allowed keeps the components a zone may hold, renumbered, as array_filter() and array_values().
func allowed(zone V, ok map[string]bool) V {
	out := NewArray()
	for _, id := range zone.Values() {
		if id.K == Str && ok[id.S] {
			out.Push(id)
		}
	}
	return out
}

// layout reads a builder's setting as get_layout_data() does: a JSON string, else the default.
func layout(mod string, def V) (V, bool) {
	raw := themeMod(mod, S(EncodeJSON(def)))
	if raw.K != Str {
		return def, false
	}
	data, ok := DecodeJSON(raw.S)
	if !ok || data.K != Arr {
		return def, false
	}
	return data, true
}

// headerLayout is Inspiro_Lite_Header_Builder::get_layout_data().
func headerLayout() V {
	data, ok := layout("inspiro_header_builder_header_main_header_row", headerDefault())
	if !ok {
		return data
	}
	for _, d := range devices {
		device := data.Get(d)
		if device.K != Arr {
			continue
		}
		for _, z := range zones {
			if zone := device.Get(z); zone.K == Arr {
				device.Set(z, allowed(zone, headerIDs))
			}
		}
	}
	return data
}

// footerLayout is Inspiro_Lite_Footer_Builder::get_layout_data().
func footerLayout() V {
	data, ok := layout("inspiro_footer_builder_settings", footerDefault())
	if !ok {
		return data
	}
	for _, d := range devices {
		device := data.Get(d)
		if device.K != Arr {
			continue
		}
		for _, r := range rows {
			row := device.Get(r)
			if row.K != Arr {
				continue
			}
			for _, z := range zones {
				if zone := row.Get(z); zone.K == Arr {
					row.Set(z, allowed(zone, footerIDs))
				}
			}
		}
	}
	// normalize_lite_bottom_row_layout(): the bottom row's center joins its left.
	for _, d := range devices {
		bottom := data.Get(d).Get("bottom")
		if bottom.K != Arr || bottom.Len() == 0 {
			continue
		}
		left, center := bottom.Get("left"), bottom.Get("center")
		if center.K != Arr || center.Len() == 0 {
			bottom.Set("center", NewArray())
			continue
		}
		merged := NewArray()
		seen := map[string]bool{}
		for _, list := range []V{left, center} {
			if list.K != Arr {
				continue
			}
			for _, id := range list.Values() {
				if id.K == Str && id.S != "" && !seen[id.S] {
					seen[id.S] = true
					merged.Push(id)
				}
			}
		}
		bottom.Set("left", merged)
		bottom.Set("center", NewArray())
	}
	// ensure_pinned_footer_components(): the theme credit once on each device.
	for _, d := range devices {
		device := data.Get(d)
		if device.K != Arr {
			data.Set(d, footerDefault().Get(d))
			continue
		}
		found := false
		for _, r := range rows {
			row := device.Get(r)
			if row.K != Arr {
				continue
			}
			for _, z := range zones {
				zone := row.Get(z)
				if zone.K != Arr {
					continue
				}
				kept := NewArray()
				for _, id := range zone.Values() {
					if !id.Is("custom_html") {
						kept.Push(id)
					} else if !found {
						kept.Push(id)
						found = true
					}
				}
				row.Set(z, kept)
			}
		}
		if !found {
			if device.Get("bottom").K != Arr {
				device.Set("bottom", Map("left", NewArray(), "center", NewArray(), "right", NewArray()))
			}
			bottom := device.Get("bottom")
			if bottom.Get("right").K != Arr {
				bottom.Set("right", NewArray())
			}
			bottom.Get("right").Push(S("custom_html"))
		}
	}
	return data
}

// primaryMenu is the primary menu, with its fallback_cb: the pages in the menu's list.
func primaryMenu() {
	menu := get("wp_nav_menu", Map("theme_location", S("primary"), "container", B(false),
		"menu_class", S("nav navbar-nav dropdown sf-menu"), "fallback_cb", B(false), "echo", B(false)))
	if Truthy(menu) {
		w(menu.String())
		return
	}
	w(`<ul class="nav navbar-nav dropdown sf-menu">`)
	echo("wp_list_pages", Map("title_li", S("")))
	w(`</ul>`)
}

// renderHeader is Inspiro_Lite_Header_Builder::render_header().
func renderHeader(search string) {
	data := headerLayout()
	for _, d := range devices {
		w(`<div class="ihb-lite ihb-lite-`, d, `">`, `<div class="ihb-lite-row">`)
		for _, z := range zones {
			w(`<div class="ihb-lite-zone ihb-lite-zone-`, z, `">`)
			for _, id := range data.At(d, z).Values() {
				headerComponent(id.String(), search)
			}
			w(`</div>`)
		}
		w(`</div>`, `</div>`)
	}
}

func headerComponent(id, search string) {
	switch id {
	case "logo":
		w(`<div class="ihb-component ihb-component-logo">`)
		customLogo()
		w(`</div>`)
	case "menu":
		w(`<div class="ihb-component ihb-component-menu">`, `<nav class="primary-menu-wrapper navbar-collapse collapse" aria-label="`,
			EscHTML(x("Top Horizontal Menu", "menu")), `" role="navigation">`)
		primaryMenu()
		w(`</nav>`, `</div>`)
	case "search":
		w(`<div class="ihb-component ihb-component-search">`, `<div id="sb-search" class="sb-search" style="display: `, EscHTML(search), `;">`)
		templatePart("template-parts/header/search", "form")
		w(`</div></div>`)
	case "social":
		if is("is_active_sidebar", S("header_social")) {
			w(`<div class="ihb-component ihb-component-social header_social">`)
			echo("dynamic_sidebar", S("header_social"))
			w(`</div>`)
		}
	case "hamburger":
		if is("has_nav_menu", S("primary")) || is("is_active_sidebar", S("sidebar")) {
			w(`<div class="ihb-component ihb-component-hamburger">`, `<button type="button" class="navbar-toggle">`,
				`<span class="screen-reader-text">`, EscHTML(__("Toggle sidebar & navigation")), `</span>`,
				`<span class="icon-bar"></span><span class="icon-bar"></span><span class="icon-bar"></span>`, `</button></div>`)
		}
	}
}

// footerRowUsed is row_has_supported_components().
func footerRowUsed(data V, device, row string) bool {
	r := data.At(device, row)
	if r.K != Arr || r.Len() == 0 {
		return false
	}
	for _, z := range rowZones(row) {
		for _, id := range r.Get(z).Values() {
			if id.K == Str && footerIDs[id.S] {
				return true
			}
		}
	}
	return false
}

func rowZones(row string) []string {
	if row == "bottom" {
		return []string{"left", "right"}
	}
	return zones
}

// renderFooter is Inspiro_Lite_Footer_Builder::render_footer().
func renderFooter() {
	data := footerLayout()
	class := "is-narrow-width"
	if themeMod("footer-layout-type", S("wpz_layout_narrow")).Is("wpz_layout_full") {
		class = "is-full-width"
	}
	w(`<footer id="colophon" class="site-footer footer-builder-output" role="contentinfo">`, `<div class="inner-wrap">`)
	for _, d := range devices {
		w(`<div class="ifb-lite ifb-lite-`, d, `">`)
		for _, r := range []string{"main", "bottom"} {
			if !footerRowUsed(data, d, r) {
				continue
			}
			if r == "bottom" && footerRowUsed(data, d, "main") {
				w(`<div class="footer-row-separator separator-bottom `, class, `"></div>`)
			}
			w(`<div class="ifb-lite-row ifb-lite-row-`, r, `">`)
			for _, z := range rowZones(r) {
				w(`<div class="ifb-lite-zone ifb-lite-zone-`, z, `">`)
				for _, id := range data.At(d, r, z).Values() {
					footerComponent(id.String())
				}
				w(`</div>`)
			}
			w(`</div>`)
		}
		w(`</div>`)
	}
	w(`</div>`, `</footer>`)
}

func footerComponent(id string) {
	switch id {
	case "logo":
		logo := themeMod("inspiro-footer-logo", B(false))
		size := absint(themeMod("footer_logo_size", I(100)))
		w(`<div class="ifb-component ifb-component-logo">`)
		if Truthy(logo) {
			w(`<a href="`, escURLValue(get("home_url", S("/")).String()), `" rel="home">`, `<img src="`, escURLValue(logo.String()),
				`" style="max-width:`, itoa(size), `%;height:auto;" alt="`, EscHTML(get("get_bloginfo", S("name")).String()), `">`, `</a>`)
		} else {
			customLogo()
		}
		w(`</div>`)
	case "menu":
		w(`<nav class="ifb-component ifb-component-menu footer-builder-navigation">`)
		args := Map("theme_location", S("footer"), "container", B(false), "menu_class", S("footer-menu-container"), "fallback_cb", B(false), "depth", I(1))
		if !is("has_nav_menu", S("footer")) {
			if primary := themeMod("nav_menu_locations", NewArray()).Get("primary"); Truthy(primary) {
				args.Set("menu", I(primary.Int()))
			}
		}
		args.Set("echo", B(false))
		w(get("wp_nav_menu", args).String())
		w(`</nav>`)
	case "copyright":
		w(`<div class="ifb-component ifb-component-copyright site-info">`, `<span class="copyright"><span>`,
			ctx("wp_kses_post", S(copyrightText(copyrightSetting()))).String(), `</span></span>`, `</div>`)
	case "custom_html":
		w(`<div class="ifb-component ifb-component-custom-html site-info">`, `<span class="copyright">`)
		templatePart("template-parts/footer/site-info", "theme-credit")
		w(`</span>`, `</div>`)
	case "widget-1", "widget-2", "widget-3":
		n := id[len("widget-"):]
		w(`<div class="ifb-component ifb-component-widget ifb-component-widget-`, n, `">`)
		echo("dynamic_sidebar", S("footer_"+n))
		w(`</div>`)
	}
}
