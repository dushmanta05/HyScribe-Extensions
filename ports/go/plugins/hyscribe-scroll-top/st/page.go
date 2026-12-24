// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"strconv"
	"strings"
)

// The settings page and the route it saves to, as in PHP.
const (
	PageSlug   = "wpfront-scroll-top"
	PageTitle  = "WPFront Scroll Top"
	MenuTitle  = "Scroll Top"
	Capability = "manage_options"
	Namespace  = "wpfront-scroll-top/v1"
	Route      = "/settings"
)

// field is one control of the settings page.
type field struct {
	name, label, kind string
	// choices are a select's values and labels.
	choices [][2]string
	help    string
}

type section struct {
	title  string
	fields []field
}

var yesNo = "checkbox"

func numbered(labels ...string) [][2]string {
	out := make([][2]string, len(labels))
	for i, l := range labels {
		out[i] = [2]string{strconv.Itoa(i + 1), l}
	}
	return out
}

func iconChoices() [][2]string {
	var out [][2]string
	for _, n := range IconNames() {
		out = append(out, [2]string{n, n})
	}
	return out
}

func imageChoices() [][2]string {
	var out [][2]string
	for _, n := range Images {
		out = append(out, [2]string{n + ".png", n + ".png"})
	}
	return append(out, [2]string{"custom", "Custom URL"})
}

// sections are the page's controls, grouped as the PHP plugin's tabs are.
var sections = []section{
	{"Display", []field{
		{name: "enabled", label: "Enabled", kind: yesNo},
		{name: "javascript_async", label: "Load the script asynchronously", kind: yesNo},
		{name: "scroll_offset", label: "Scroll offset", kind: "number", help: "Pixels scrolled before the button shows."},
		{name: "button_width", label: "Button width", kind: "number", help: "Pixels; 0 keeps the natural size."},
		{name: "button_height", label: "Button height", kind: "number", help: "Pixels; 0 keeps the natural size."},
		{name: "button_opacity", label: "Button opacity", kind: "number", help: "0 to 100."},
		{name: "button_fade_duration", label: "Fade duration", kind: "number", help: "Milliseconds."},
		{name: "scroll_duration", label: "Scroll duration", kind: "number", help: "Milliseconds."},
		{name: "auto_hide", label: "Hide when idle", kind: yesNo},
		{name: "auto_hide_after", label: "Hide after", kind: "number", help: "Seconds."},
		{name: "hide_small_window", label: "Hide on small windows", kind: yesNo},
		{name: "small_window_width", label: "Small window width", kind: "number", help: "Pixels."},
		{name: "hide_iframe", label: "Hide inside iframes", kind: yesNo},
	}},
	{"Button", []field{
		{name: "button_style", label: "Style", kind: "select", choices: [][2]string{
			{"svg", "SVG icon"}, {"image", "Image"}, {"text", "Text"}, {"font-awesome", "Font Awesome"}}},
		{name: "svg_icon", label: "SVG icon", kind: "select", choices: iconChoices()},
		{name: "svg_icon_color", label: "SVG icon colour", kind: "text"},
		{name: "svg_icon_hover_color", label: "SVG icon hover colour", kind: "text"},
		{name: "svg_icon_css", label: "SVG icon CSS", kind: "textarea"},
		{name: "image", label: "Image", kind: "select", choices: imageChoices()},
		{name: "custom_url", label: "Custom image URL", kind: "url"},
		{name: "image_alt", label: "Image alt text", kind: "text"},
		{name: "image_title", label: "Image title", kind: "text"},
		{name: "text_button_text", label: "Button text", kind: "text"},
		{name: "text_button_text_color", label: "Text colour", kind: "text"},
		{name: "text_button_background_color", label: "Background colour", kind: "text"},
		{name: "text_button_hover_color", label: "Hover background colour", kind: "text"},
		{name: "text_button_css", label: "Text button CSS", kind: "textarea"},
		{name: "fa_button_class", label: "Font Awesome classes", kind: "text", help: "For example fa fa-arrow-circle-up fa-3x."},
		{name: "fa_button_url", label: "Font Awesome stylesheet URL", kind: "url", help: "Empty loads the copy this plugin ships."},
		{name: "fa_button_exclude_url", label: "Do not load a Font Awesome stylesheet", kind: yesNo, help: "When the theme loads one already."},
		{name: "fa_button_text_color", label: "Font Awesome icon colour", kind: "text"},
		{name: "fa_button_css", label: "Font Awesome CSS", kind: "textarea"},
	}},
	{"Action", []field{
		{name: "button_action", label: "On click", kind: "select", choices: [][2]string{
			{"top", "Scroll to the top"}, {"element", "Scroll to an element"}, {"url", "Go to a URL"}}},
		{name: "button_action_element_selector", label: "Element selector", kind: "text"},
		{name: "button_action_container_selector", label: "Scroll container selector", kind: "text"},
		{name: "button_action_element_offset", label: "Element offset", kind: "number", help: "Pixels; may be negative."},
		{name: "button_action_page_url", label: "Page URL", kind: "url"},
	}},
	{"Location", []field{
		{name: "location", label: "Corner", kind: "select", choices: numbered("Bottom right", "Bottom left", "Top right", "Top left")},
		{name: "margin_x", label: "Horizontal margin", kind: "number", help: "Pixels."},
		{name: "margin_y", label: "Vertical margin", kind: "number", help: "Pixels."},
	}},
	{"Filter", []field{
		{name: "display_pages", label: "Show on", kind: "select", choices: numbered("All pages", "Only the pages listed", "All but the pages listed")},
		{name: "include_pages", label: "Pages to show on", kind: "text", help: "Comma separated: post IDs, home, category, tag, author, search, archive."},
		{name: "exclude_pages", label: "Pages to hide on", kind: "text", help: "Same as above."},
	}},
	{"Accessibility", []field{
		{name: "accessibility_aria_label", label: "ARIA label", kind: "text", help: "Empty gives \"Scroll to top\"."},
		{name: "accessibility_title", label: "Title", kind: "text"},
		{name: "accessibility_screen_reader_text", label: "Screen reader text", kind: "text"},
	}},
	{"CSS", []field{
		{name: "css_extra_css", label: "Extra CSS", kind: "textarea"},
	}},
}

// SettingsPage is the page's markup: a form of the settings, which its
// script sends to the settings route as JSON with the user's REST nonce,
// as the PHP plugin's React page does.
func SettingsPage(s Settings, restURL, nonce string) string {
	var b strings.Builder
	b.WriteString(`<div class="wrap" id="wpfront-scroll-top-settings"><h1>` + EscHTML(PageTitle) + `</h1>`)
	b.WriteString(`<div id="wpfst-notice" role="status" aria-live="polite"></div>`)
	b.WriteString(`<form id="wpfst-form" novalidate>`)
	for _, sec := range sections {
		b.WriteString(`<h2 class="title">` + EscHTML(sec.title) + `</h2><table class="form-table" role="presentation"><tbody>`)
		for _, f := range sec.fields {
			id := "wpfst-" + f.name
			b.WriteString(`<tr><th scope="row"><label for="` + id + `">` + EscHTML(f.label) + `</label></th><td>`)
			value := s.str(f.name, "")
			switch f.kind {
			case "checkbox":
				checked := ""
				if !s[f.name].IsEmpty() {
					checked = " checked"
				}
				b.WriteString(`<input type="checkbox" id="` + id + `" name="` + f.name + `" data-kind="boolean"` + checked + `>`)
			case "number":
				b.WriteString(`<input type="number" class="small-text" id="` + id + `" name="` + f.name + `" data-kind="number" value="` + EscAttr(value) + `">`)
			case "select":
				b.WriteString(`<select id="` + id + `" name="` + f.name + `" data-kind="` + selectKind(f) + `">`)
				for _, c := range f.choices {
					sel := ""
					if c[0] == value {
						sel = " selected"
					}
					b.WriteString(`<option value="` + EscAttr(c[0]) + `"` + sel + `>` + EscHTML(c[1]) + `</option>`)
				}
				b.WriteString(`</select>`)
			case "textarea":
				b.WriteString(`<textarea class="large-text code" rows="4" id="` + id + `" name="` + f.name + `" data-kind="string">` + EscHTML(value) + `</textarea>`)
			default:
				b.WriteString(`<input type="` + f.kind + `" class="regular-text" id="` + id + `" name="` + f.name + `" data-kind="string" value="` + EscAttr(value) + `">`)
			}
			if f.help != "" {
				b.WriteString(`<p class="description">` + EscHTML(f.help) + `</p>`)
			}
			b.WriteString(`</td></tr>`)
		}
		b.WriteString(`</tbody></table>`)
	}
	b.WriteString(`<p class="submit"><button type="submit" class="button button-primary">Save Changes</button></p></form></div>`)
	b.WriteString(`<script>(function(){var f=document.getElementById("wpfst-form"),n=document.getElementById("wpfst-notice");` +
		`f.addEventListener("submit",function(e){e.preventDefault();var d={};` +
		`Array.prototype.forEach.call(f.elements,function(el){if(!el.name)return;var k=el.getAttribute("data-kind");` +
		`d[el.name]=k==="boolean"?el.checked:k==="number"?Number(el.value||0):el.value;});` +
		`n.innerHTML="";fetch(` + JSONString(restURL) + `,{method:"POST",credentials:"same-origin",` +
		`headers:{"Content-Type":"application/json","X-WP-Nonce":` + JSONString(nonce) + `},body:JSON.stringify(d)})` +
		`.then(function(r){return r.json().then(function(j){return{ok:r.ok,j:j};});})` +
		`.then(function(a){var p=document.createElement("div");p.className="notice "+(a.ok?"notice-success":"notice-error");` +
		`var t=document.createElement("p");t.textContent=a.j&&a.j.message?a.j.message:(a.ok?"Saved.":"The settings were not saved.");` +
		`p.appendChild(t);n.appendChild(p);})` +
		`.catch(function(){n.innerHTML='<div class="notice notice-error"><p>The settings were not saved.</p></div>';});});})();</script>`)
	return b.String()
}

// selectKind is the JSON type a select's value is sent as: a number where
// the setting is one.
func selectKind(f field) string {
	for _, k := range keys {
		if k.name == f.name && k.def.K == Int {
			return "number"
		}
	}
	return "string"
}

// SaveAnswer is the settings route's answer to a request whose parameters
// (already sanitized by their schema, as `get_params()` gives them) are
// params: the status, its JSON body, and the settings to store (nil when
// none are). stored is the option as it is.
func SaveAnswer(params Object, stored Object, now int64) (int, string, Settings) {
	if len(params) == 0 {
		return 400, ErrorJSON("invalid_params", "No parameters provided.", 400), nil
	}
	saved := Normalize(params)
	saved["last_updated"] = IntV(now)
	current := Load(stored)
	current["last_updated"] = saved["last_updated"]
	var write Settings
	if !saved.Equal(current) {
		write = saved
	}
	all := saved
	if write == nil {
		all = current
	}
	// `all()` reads the stored option back: last_updated is text there.
	all = Load(all.Object())
	return 200, `{"success":true,"message":"Settings saved successfully.","settings":` + all.JSON() + `}`, write
}

// ErrorJSON is a WP_Error as the REST API answers it.
func ErrorJSON(code, message string, status int) string {
	return `{"code":` + JSONString(code) + `,"message":` + JSONString(message) +
		`,"data":{"status":` + strconv.Itoa(status) + `}}`
}

// ForbiddenJSON is the route's answer to a user who may not manage options.
func ForbiddenJSON() string {
	return ErrorJSON("rest_forbidden", "You do not have permission to manage plugin settings.", 403)
}

// RouteArgs is the route's argument schemas: each setting's type, after its
// default, and sanitize, the callback that does what PHP's
// `rest_sanitize_request_arg` does (SanitizeArg).
func RouteArgs(sanitize uint32) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		t := "string"
		switch k.def.K {
		case Bool:
			t = "boolean"
		case Int:
			t = "number"
		}
		b.WriteString(JSONString(k.name) + `:{"type":"` + t + `","required":false,"sanitize_callback":` + strconv.FormatUint(uint64(sanitize), 10) + `}`)
	}
	b.WriteByte('}')
	return b.String()
}
