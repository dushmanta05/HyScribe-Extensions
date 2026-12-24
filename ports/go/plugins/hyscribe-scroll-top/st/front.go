// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"strconv"
	"strings"
)

// Version is the version the PHP plugin gives its files, kept so the
// assets' URLs are the same.
const Version = "4.0.0-RC.1128917"

// The assets' handles and paths, under the plugin's folder, as in PHP.
const (
	Handle            = "wpfront-scroll-top-frontend"
	FontAwesomeHandle = "wpfront-scroll-top-font-awesome"
	ScriptPath        = "new/assets/bundle/scroll-top.min.js"
	StylePath         = "new/assets/bundle/scroll-top.min.css"
	FontAwesomePath   = "new/assets/vendor/font-awesome/css/font-awesome.min.css"
	DataName          = "wpfrontScrollTopData"
)

// Page is what the front end asks of the request being served.
type Page struct {
	Admin    bool
	Front    bool // is_front_page()
	Home     bool // is_home()
	Category bool
	Author   bool
	Tag      bool
	Search   bool
	Archive  bool
	// Post is the ID of the post the request shows, "" when what it shows
	// is no post (`get_queried_object()` is no WP_Post).
	Post string
}

// str is the plugin's `get_setting_string()`.
func (s Settings) str(name, def string) string {
	v, ok := s[name]
	if !ok || v.K == Null || v.K == Array {
		return def
	}
	return v.Str()
}

// int is the plugin's `to_int_value()`.
func (s Settings) int(name string) int64 { return s[name].scalar().IntOf() }

// Enabled is the plugin's `is_enabled()`.
func Enabled(s Settings, p Page) bool {
	if s["enabled"].IsEmpty() {
		return false
	}
	if p.Admin {
		return s["hide_wpadmin"].IsEmpty()
	}
	return showOn(s, p)
}

// showOn is `should_display_on_current_page()`.
func showOn(s Settings, p Page) bool {
	mode := s.int("display_pages")
	if mode == 1 {
		return true
	}
	list := "exclude_pages"
	if mode == 2 {
		list = "include_pages"
	}
	var tokens []string
	for _, t := range strings.Split(s.str(list, ""), ",") {
		if t = phpTrim(t); t != "" {
			tokens = append(tokens, t)
		}
	}
	if len(tokens) == 0 {
		return mode != 2
	}
	matches := false
	for _, t := range tokens {
		if tokenMatches(t, p) {
			matches = true
			break
		}
	}
	if mode == 2 {
		return matches
	}
	return !matches
}

func tokenMatches(token string, p Page) bool {
	switch strings.ToLower(token) {
	case "home":
		return p.Front || p.Home
	case "category":
		return p.Category
	case "author":
		return p.Author
	case "tag":
		return p.Tag
	case "search":
		return p.Search
	case "archive":
		return p.Archive
	}
	return p.Post != "" && digits(token) && token == p.Post
}

// digits is `ctype_digit()`.
func digits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// action is `get_effective_button_action()`.
func action(s Settings, p Page) string {
	if p.Admin {
		return "top"
	}
	return s.str("button_action", "top")
}

// Datum is one value of the script's data, as `wp_localize_script()`
// writes it: a string.
type Datum struct{ Name, Value string }

// ScriptData is `get_script_data()`, each value as text, as
// `wp_localize_script()` turns it to text.
func ScriptData(s Settings, p Page) []Datum {
	b := func(v bool) string { return BoolV(v).Str() }
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	opacity := clamp(s.int("button_opacity"), 0, 100)
	return []Datum{
		{"enabled", b(Enabled(s, p))},
		{"hideIframe", b(!s["hide_iframe"].IsEmpty())},
		{"scrollOffset", n(s.int("scroll_offset"))},
		{"scrollDuration", n(max(0, s.int("scroll_duration")))},
		{"buttonAction", action(s, p)},
		{"buttonActionElementSelector", s.str("button_action_element_selector", "")},
		{"buttonActionContainerSelector", s.str("button_action_container_selector", "html, body")},
		{"buttonActionElementOffset", n(s.int("button_action_element_offset"))},
		{"autoHide", b(!s["auto_hide"].IsEmpty())},
		{"autoHideAfter", n(max(0, s.int("auto_hide_after")))},
		{"buttonOpacity", opacityText(opacity)},
		{"buttonFadeDuration", n(max(0, s.int("button_fade_duration")))},
	}
}

// opacityText is PHP's `(string) ( $pct / 100 )`: an int when it divides
// evenly, else the float.
func opacityText(pct int64) string {
	if pct%100 == 0 {
		return strconv.FormatInt(pct/100, 10)
	}
	return phpFloat(float64(pct) / 100)
}

// DataScript is the script `wp_localize_script()` prints before the
// plugin's script.
func DataScript(data []Datum) string {
	var b strings.Builder
	b.WriteString("var " + DataName + " = {")
	for i, d := range data {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(d.Name) + ":" + escapeJSON(JSONString(d.Value)))
	}
	b.WriteString("};")
	return b.String()
}

// escapeJSON is what `wp_json_encode()` without flags does more than
// JSONString: `/` escaped and non-ASCII as `\u` escapes.
func escapeJSON(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '/':
			b.WriteString(`\/`)
		case r < 0x80:
			b.WriteRune(r)
		case r > 0xFFFF:
			r -= 0x10000
			b.WriteString(u4(0xD800 + (r >> 10)))
			b.WriteString(u4(0xDC00 + (r & 0x3FF)))
		default:
			b.WriteString(u4(r))
		}
	}
	return b.String()
}

func u4(r rune) string {
	const hex = "0123456789abcdef"
	return `\u` + string([]byte{hex[r>>12&15], hex[r>>8&15], hex[r>>4&15], hex[r&15]})
}

// FontAwesome is the stylesheet the font-awesome style loads, and whether
// it is loaded: its URL is the plugin's own copy unless one is set; path
// is the asset's path in the plugin when it is the plugin's own.
func FontAwesome(s Settings, p Page) (url string, path string, load bool) {
	if s.str("button_style", "image") != "font-awesome" || !(s["fa_button_exclude_url"].IsEmpty() || p.Admin) {
		return "", "", false
	}
	if u := s.str("fa_button_url", ""); u != "" {
		return u, "", true
	}
	return "", FontAwesomePath, true
}

// Images are the button images the plugin ships, in
// includes/assets/icons; any other name is looked for in new/assets/images,
// as PHP does when the file is not there.
var Images = []string{
	"1", "2", "3", "4", "5", "6", "7", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19",
	"21", "22", "23", "24", "25", "26", "28", "30", "33", "34", "35", "36", "37", "38", "39", "40",
	"41", "42", "43", "44", "46", "47", "48", "49", "50", "51", "52", "53", "54", "55", "57", "58",
	"59", "60", "61", "62", "95", "101", "102", "103", "104", "105", "106", "107", "108", "109",
	"110", "111", "112", "113", "114", "115", "116", "117", "118", "119",
}

// ImagePath is `Image_Assets::get_image_url()`'s path under the plugin's
// folder.
func ImagePath(image string) string {
	for _, name := range Images {
		if image == name+".png" {
			return "includes/assets/icons/" + image
		}
	}
	return "new/assets/images/" + image
}

// Button is the markup `render_scroll_top_button()` prints, "" when the
// button is not shown. pluginURL is the plugin folder's URL with no slash
// at its end.
func Button(s Settings, p Page, pluginURL string) string {
	if !Enabled(s, p) {
		return ""
	}
	tag := "button"
	if action(s, p) == "url" {
		tag = "a"
	}
	label := s.str("accessibility_aria_label", "")
	if label == "" {
		label = "Scroll to top"
	}
	attrs := [][2]string{
		{"id", "wpfront-scroll-top-container"},
		{"aria-label", label},
		{"title", s.str("accessibility_title", "")},
	}
	if tag == "a" {
		attrs = append(attrs, [2]string{"href", s.str("button_action_page_url", "")})
	}
	var b strings.Builder
	b.WriteString("<" + tag)
	for _, a := range attrs {
		if a[1] != "" {
			b.WriteString(" " + a[0] + `="` + EscAttr(a[1]) + `"`)
		}
	}
	b.WriteString(">")
	if sr := s.str("accessibility_screen_reader_text", ""); sr != "" {
		b.WriteString(`<span class="sr-only screen-reader-text">` + EscHTML(sr) + "</span>")
	}
	switch s.str("button_style", "image") {
	case "text":
		b.WriteString(`<span class="text-holder">` + EscHTML(s.str("text_button_text", "")) + "</span>")
	case "font-awesome":
		b.WriteString(`<i class="` + EscAttr(s.str("fa_button_class", "")) + `" aria-hidden="true"></i>`)
	case "svg":
		svg := Icon(s.str("svg_icon", "circle-chevron-up-filled"))
		if svg == "" {
			svg = Icon("circle-chevron-up-filled")
		}
		b.WriteString(`<span class="svg-holder">` + svg + "</span>")
	default:
		image := s.str("image", "1.png")
		url := s.str("custom_url", "")
		if image != "custom" {
			url = pluginURL + "/" + ImagePath(image)
		}
		b.WriteString(`<img src="` + EscURL(url) + `" alt="` + EscAttr(s.str("image_alt", "")) +
			`" title="` + EscAttr(s.str("image_title", "")) + `">`)
	}
	b.WriteString("</" + tag + ">")
	return b.String()
}

// The button's corners, as the plugin numbers them.
const (
	bottomRight = 1
	bottomLeft  = 2
	topRight    = 3
	topLeft     = 4
)

// CSS is the plugin's `Css_Builder::build()`: the style the settings give
// the button.
func CSS(s Settings) string {
	width, height := s.int("button_width"), s.int("button_height")
	style := s.str("button_style", "image")
	location := max(bottomRight, min(topLeft, s.int("location")))
	mx, my := s.int("margin_x"), s.int("margin_y")
	if _, ok := s["margin_x"]; !ok {
		mx = 20
	}
	if _, ok := s["margin_y"]; !ok {
		my = 20
	}
	opacity := max(0, min(100, s.int("button_opacity")))

	px := func(n int64) string { return strconv.FormatInt(n, 10) + "px" }
	where := []string{"left:auto", "right:auto", "top:auto", "bottom:auto"}
	switch location {
	case bottomLeft:
		where = append(where, "left:"+px(mx), "bottom:"+px(my))
	case topRight:
		where = append(where, "right:"+px(mx), "top:"+px(my))
	case topLeft:
		where = append(where, "left:"+px(mx), "top:"+px(my))
	default:
		where = append(where, "right:"+px(mx), "bottom:"+px(my))
	}
	css := rule("#wpfront-scroll-top-container", where) +
		rule("#wpfront-scroll-top-container.show", []string{"opacity:" + opacityRule(opacity)}) +
		rule("#wpfront-scroll-top-container.show:hover", []string{"opacity:1"})

	noSize := width <= 0 && height <= 0
	var size []string
	if width > 0 {
		size = append(size, "width:"+px(width))
	}
	if height > 0 {
		size = append(size, "height:"+px(height))
	}
	if style == "text" && height > 0 {
		size = append(size, "line-height:"+px(height))
	}
	switch style {
	case "text":
		text := textRules(s)
		if noSize {
			css += text
		} else {
			css += rule("#wpfront-scroll-top-container .text-holder", size) + text
		}
	case "font-awesome":
		var rules []string
		if c := s.str("fa_button_text_color", ""); c != "" {
			rules = append(rules, "color:"+c)
		}
		css += rule("#wpfront-scroll-top-container i", rules) + phpTrim(s.str("fa_button_css", ""))
	case "svg":
		if !noSize && len(size) > 0 {
			css += rule("#wpfront-scroll-top-container .svg-holder svg", size)
		}
		var rules []string
		if c := s.str("svg_icon_color", ""); c != "" {
			rules = append(rules, "color:"+c)
		}
		css += rule("#wpfront-scroll-top-container .svg-holder svg", rules)
		if c := s.str("svg_icon_hover_color", ""); c != "" {
			css += rule("#wpfront-scroll-top-container .svg-holder:hover svg", []string{"color:" + c})
		}
		css += phpTrim(s.str("svg_icon_css", ""))
	default:
		if !noSize {
			css += rule("#wpfront-scroll-top-container img", size)
		}
	}
	if !s["hide_small_window"].IsEmpty() {
		css += "@media screen and (max-width:" + px(max(0, s.int("small_window_width"))) +
			"){#wpfront-scroll-top-container,#wpfront-scroll-top-container.show{visibility:hidden;}}"
	}
	return css + s.str("css_extra_css", "")
}

func textRules(s Settings) string {
	var base []string
	if c := s.str("text_button_text_color", ""); c != "" {
		base = append(base, "color:"+c)
	}
	if c := s.str("text_button_background_color", ""); c != "" {
		base = append(base, "background-color:"+c)
	}
	css := rule("#wpfront-scroll-top-container .text-holder", base)
	if c := s.str("text_button_hover_color", ""); c != "" {
		css += rule("#wpfront-scroll-top-container .text-holder:hover", []string{"background-color:" + c})
	}
	if custom := phpTrim(s.str("text_button_css", "")); custom != "" {
		if strings.Contains(custom, "{") {
			css += custom
		} else {
			css += rule("#wpfront-scroll-top-container .text-holder", []string{strings.TrimRight(custom, ";")})
		}
	}
	return css
}

// rule is `build_css_rule()`.
func rule(selector string, rules []string) string {
	if len(rules) == 0 {
		return ""
	}
	return selector + "{" + strings.Join(rules, ";") + ";}"
}

// opacityRule is `format_opacity_value()`: two decimals, trailing zeros
// and point removed.
func opacityRule(pct int64) string {
	s := strconv.FormatInt(pct/100, 10) + "." + strconv.FormatInt(100+pct%100, 10)[1:]
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return "0"
	}
	return s
}

// Asset is a script or stylesheet the front end enqueues.
type Asset struct {
	Script bool
	Handle string
	// Path is the file's path under the plugin's folder; URL is set
	// instead for a stylesheet elsewhere.
	Path, URL string
	Async     bool   // strategy async, for the script
	Data      string // what wp_localize_script() prints before it
	After     string // the inline style after it
}

// Assets is what `enqueue_assets()` enqueues, in its order; none when the
// button is not shown.
func Assets(s Settings, p Page) []Asset {
	if !Enabled(s, p) {
		return nil
	}
	var out []Asset
	if url, path, load := FontAwesome(s, p); load {
		out = append(out, Asset{Handle: FontAwesomeHandle, Path: path, URL: url})
	}
	out = append(out, Asset{Handle: Handle, Path: StylePath, After: CSS(s)})
	out = append(out, Asset{
		Script: true, Handle: Handle, Path: ScriptPath,
		Async: !s["javascript_async"].IsEmpty(),
		Data:  DataScript(ScriptData(s, p)),
	})
	return out
}

// L10n is the script's data as the JSON object `wp_localize_script()` is
// given; each value is text already, as it prints them.
func L10n(data []Datum) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, d := range data {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(d.Name) + ":" + JSONString(d.Value))
	}
	b.WriteByte('}')
	return b.String()
}

// StyleTag is the tag WordPress prints for a stylesheet enqueued at url
// with the plugin's version, for one the host cannot enqueue: a file on
// another site.
func StyleTag(handle, url string) string {
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	href := EscURL(url + sep + "ver=" + Version)
	return "<link rel='stylesheet' id='" + EscAttr(handle+"-css") + "' href='" + href + "' media='all' />\n"
}
