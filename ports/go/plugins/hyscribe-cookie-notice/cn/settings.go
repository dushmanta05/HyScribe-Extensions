// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"regexp"
	"strconv"
	"strings"
)

// The settings page's names.
const (
	PageSlug   = "cookie-notice"
	PageTitle  = "Cookie Compliance"
	MenuTitle  = "Compliance"
	Capability = "manage_options"
)

// Page is a published page as the privacy policy select lists it.
type Page struct {
	ID    int64
	Title string
}

// Field is one row of the settings form.
type Field struct {
	ID, Title string
}

// Section is one of the form's sections, as do_settings_sections() prints it.
type Section struct {
	ID, Title, Class string
	Number           int
	Fields           []Field
}

// Sections are the form's sections the port prints: those of the plugin's
// page for a site not connected to the vendor's service, less the fields
// that only serve that service.
var Sections = []Section{
	{"cookie_notice_configuration", "Notice Settings", "cn-section-container notice-section", 2, []Field{
		{"cn_message_text", "Message"},
		{"cn_accept_text", "Button text"},
		{"cn_see_more", "Privacy policy"},
		{"cn_refuse_opt", "Refuse consent"},
		{"cn_revoke_opt", "Update consent"},
		{"cn_refuse_code", "Script blocking"},
		{"cn_redirection", "Reloading"},
		{"cn_on_scroll", "On scroll"},
		{"cn_on_click", "On click"},
		{"cn_time", "Accepted expiry"},
		{"cn_time_rejected", "Rejected expiry"},
		{"cn_script_placement", "Script placement"},
		{"cn_deactivation_delete", "Deactivation"},
	}},
	{"cookie_notice_design", "Notice Design", "cn-section-container design-section", 3, []Field{
		{"cn_position", "Position"},
		{"cn_hide_effect", "Animation"},
		{"cn_colors", "Colors"},
		{"cn_css_class", "Button class"},
	}},
}

type choice struct{ value, label string }

var (
	positions        = []choice{{"top", "Top"}, {"bottom", "Bottom"}}
	revokeOpts       = []choice{{"automatic", "Automatic"}, {"manual", "Manual"}}
	links            = []choice{{"page", "Page link"}, {"custom", "Custom link"}}
	linkTargets      = []string{"_blank", "_self"}
	linkPositions    = []choice{{"banner", "Banner"}, {"message", "Message"}}
	colorFields      = []choice{{"text", "Text color"}, {"button", "Button color"}, {"bar", "Bar color"}}
	effects          = []choice{{"none", "None"}, {"fade", "Fade"}, {"slide", "Slide"}}
	scriptPlacements = []choice{{"header", "Header"}, {"footer", "Footer"}}
	displayTypes     = []string{"hide", "show"}
)

// checked is checked( $helper, $current, false ).
func checked(helper, current Value) string {
	if helper.String() == current.String() {
		return " checked='checked'"
	}
	return ""
}

func selected(helper, current Value) string {
	if helper.String() == current.String() {
		return " selected='selected'"
	}
	return ""
}

func hiddenUnless(show bool) string {
	if show {
		return ""
	}
	return ` style="display: none"`
}

// Render is the markup of one field's callback.
func Render(field string, o *Array, pages []Page, h Host) string {
	opt := func(k string) Value { return Get(o, k) }
	more := func(k string) Value { return Sub(o, "see_more_opt", k) }
	yes := Value{K: Bool, B: true}
	radios := func(indent, id, name string, list []choice, current Value) string {
		var b strings.Builder
		for _, c := range list {
			b.WriteString("\n" + indent + `<label><input id="` + id + "-" + EscAttr(c.value) + `" type="radio" name="cookie_notice_options[` + name + `]" value="` + EscAttr(c.value) + `" ` + checked(Str(c.value), current) + ` />` + EscHTML(c.label) + `</label>`)
		}
		return b.String()
	}
	switch field {
	case "cn_message_text":
		return "\n\t\t<div id=\"cn_message_text\">\n\t\t\t<textarea name=\"cookie_notice_options[message_text]\" class=\"large-text\" cols=\"50\" rows=\"5\">" + EscTextarea(opt("message_text").String()) + "</textarea>\n\t\t\t<p class=\"description\">Enter the cookie notice message.</p>\n\t\t</div>"
	case "cn_accept_text":
		return "\n\t\t<div id=\"cn_accept_text\">\n\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[accept_text]\" value=\"" + EscAttr(opt("accept_text").String()) + "\" />\n\t\t\t<p class=\"description\">The text of the option to accept the notice and make it disappear.</p>\n\t\t</div>"
	case "cn_refuse_opt":
		return "\n\t\t<fieldset>\n\t\t\t<label><input id=\"cn_refuse_opt\" type=\"checkbox\" name=\"cookie_notice_options[refuse_opt]\" value=\"1\" " + checked(yes, opt("refuse_opt")) + " />Enable to give to the user the possibility to refuse third party non functional cookies.</label>\n\t\t\t<div id=\"cn_refuse_opt_container\"" + hiddenUnless(opt("refuse_opt").Truthy()) + " class=\"cn_fieldset_content\">\n\t\t\t\t<div id=\"cn_refuse_text\">\n\t\t\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[refuse_text]\" value=\"" + EscAttr(opt("refuse_text").String()) + "\" />\n\t\t\t\t\t<p class=\"description\">The text of the button to refuse the consent.</p>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</fieldset>"
	case "cn_refuse_code":
		active := "head"
		if opt("refuse_code").Truthy() && !opt("refuse_code_head").Truthy() {
			active = "body"
		}
		tab := func(place string) (string, string) {
			if active == place {
				return " nav-tab-active", " active"
			}
			return "", ""
		}
		headTab, headPane := tab("head")
		bodyTab, bodyPane := tab("body")
		code := func(key, place string) string {
			return EscTextarea(HTMLEntityDecode(Trim(h.Kses(opt(key).String(), place))))
		}
		return "\n\t\t<div id=\"cn_refuse_code\">\n\t\t\t<div id=\"cn_refuse_code_fields\">\n\t\t\t\t<h2 class=\"nav-tab-wrapper\">\n\t\t\t\t\t<a id=\"refuse_head-tab\" class=\"nav-tab" + headTab + "\" href=\"#refuse_head\">Head</a>\n\t\t\t\t\t<a id=\"refuse_body-tab\" class=\"nav-tab" + bodyTab + "\" href=\"#refuse_body\">Body</a>\n\t\t\t\t</h2>\n\t\t\t\t<div id=\"refuse_head\" class=\"refuse-code-tab" + headPane + "\">\n\t\t\t\t\t<p class=\"description\">The code to be used in your site header, before the closing head tag.</p>\n\t\t\t\t\t<textarea name=\"cookie_notice_options[refuse_code_head]\" class=\"large-text\" cols=\"50\" rows=\"8\">" + code("refuse_code_head", "head") + "</textarea>\n\t\t\t\t</div>\n\t\t\t\t<div id=\"refuse_body\" class=\"refuse-code-tab" + bodyPane + "\">\n\t\t\t\t\t<p class=\"description\">The code to be used in your site footer, before the closing body tag.</p>\n\t\t\t\t\t<textarea name=\"cookie_notice_options[refuse_code]\" class=\"large-text\" cols=\"50\" rows=\"8\">" + code("refuse_code", "body") + "</textarea>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t<p class=\"description\">Enter non functional cookies Javascript code here (for e.g. Google Analitycs) to be used after the visitor consent is given.</p>\n\t\t</div>"
	case "cn_revoke_opt":
		return "\n\t\t<fieldset id=\"cn_revoke_opt\">\n\t\t\t<label><input id=\"cn_revoke_cookies\" type=\"checkbox\" name=\"cookie_notice_options[revoke_cookies]\" value=\"1\" " + checked(yes, opt("revoke_cookies")) + " />Enable Update consent so visitors can reopen the banner and change their consent <i>(requires &quot;Refuse consent&quot; option enabled)</i>.</label>\n\t\t\t<div id=\"cn_revoke_opt_container\"" + hiddenUnless(opt("revoke_cookies").Truthy()) + " class=\"cn_fieldset_content\">\n\t\t\t\t<textarea name=\"cookie_notice_options[revoke_message_text]\" class=\"large-text\" cols=\"50\" rows=\"2\">" + EscTextarea(opt("revoke_message_text").String()) + "</textarea>\n\t\t\t\t<p class=\"description\">Enter the Update consent message.</p>\n\t\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[revoke_text]\" value=\"" + EscAttr(opt("revoke_text").String()) + "\" />\n\t\t\t\t<p class=\"description\">The text of the Update consent button.</p>" +
			radios("\t\t\t\t", "cn_revoke_cookies", "revoke_cookies_opt", revokeOpts, opt("revoke_cookies_opt")) +
			"\n\t\t\t\t<p class=\"description\">Select how Update consent is shown — automatic (floating control) or manual using the <code>[cookies_revoke]</code> shortcode.</p>\n\t\t\t</div>\n\t\t</fieldset>"
	case "cn_redirection":
		return "\n\t\t<div id=\"cn_redirection\">\n\t\t\t<label><input type=\"checkbox\" name=\"cookie_notice_options[redirection]\" value=\"1\" " + checked(yes, opt("redirection")) + " />Enable to reload the page after the notice is accepted.</label>\n\t\t</div>"
	case "cn_see_more":
		var b strings.Builder
		b.WriteString("\n\t\t<fieldset>\n\t\t\t<label><input id=\"cn_see_more\" type=\"checkbox\" name=\"cookie_notice_options[see_more]\" value=\"1\" " + checked(yes, opt("see_more")) + " />Enable privacy policy link.</label>\n\t\t\t<div id=\"cn_see_more_opt\"" + hiddenUnless(opt("see_more").Truthy()) + " class=\"cn_fieldset_content\">\n\t\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[see_more_opt][text]\" value=\"" + EscAttr(more("text").String()) + "\" />\n\t\t\t\t<p class=\"description\">The text of the privacy policy button.</p>\n\t\t\t\t<div id=\"cn_see_more_opt_custom_link\">")
		b.WriteString(radios("\t\t\t\t\t", "cn_see_more_link", "see_more_opt][link_type", links, more("link_type")))
		linkType := more("link_type")
		b.WriteString("\n\t\t\t\t</div>\n\t\t\t\t<p class=\"description\">Select where to redirect user for more information.</p>\n\t\t\t\t<div id=\"cn_see_more_opt_page\"" + hiddenUnless(!(linkType.K == String && linkType.S == "custom")) + ">\n\t\t\t\t\t<select name=\"cookie_notice_options[see_more_opt][id]\">\n\t\t\t\t\t\t<option value=\"0\" " + selected(IntV(0), more("id")) + ">-- select page --</option>")
		for _, p := range pages {
			id := strconv.FormatInt(p.ID, 10)
			b.WriteString("\n\t\t\t\t\t\t<option value=\"" + id + "\" " + selected(IntV(p.ID), more("id")) + ">" + EscHTML(p.Title) + "</option>")
		}
		b.WriteString("\n\t\t\t\t\t</select>\n\t\t\t\t\t<p class=\"description\">Select from one of your site&#039;s pages.</p>\n\t\t\t\t\t\t<label><input id=\"cn_see_more_opt_sync\" type=\"checkbox\" name=\"cookie_notice_options[see_more_opt][sync]\" value=\"1\" " + checked(yes, more("sync")) + " />Synchronize with WordPress Privacy Policy page.</label>")
		b.WriteString("\n\t\t\t\t</div>\n\t\t\t\t<div id=\"cn_see_more_opt_link\"" + hiddenUnless(!(linkType.K == String && linkType.S == "page")) + ">\n\t\t\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[see_more_opt][link]\" value=\"" + EscAttr(more("link").String()) + "\" />\n\t\t\t\t\t<p class=\"description\">Enter the full URL starting with http(s)://</p>\n\t\t\t\t</div>\n\t\t\t\t<div id=\"cn_see_more_link_target\">")
		for _, t := range linkTargets {
			b.WriteString("\n\t\t\t\t\t<label><input id=\"cn_see_more_link_target-" + t + "\" type=\"radio\" name=\"cookie_notice_options[link_target]\" value=\"" + t + "\" " + checked(Str(t), opt("link_target")) + " />" + t + "</label>")
		}
		b.WriteString("\n\t\t\t\t\t<p class=\"description\">Select the privacy policy link target.</p>\n\t\t\t\t</div>\n\t\t\t\t<div id=\"cn_see_more_link_position\">")
		b.WriteString(radios("\t\t\t\t\t", "cn_see_more_link_position", "link_position", linkPositions, opt("link_position")))
		b.WriteString("\n\t\t\t\t\t<p class=\"description\">Select the privacy policy link position.</p>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</fieldset>")
		return b.String()
	case "cn_time", "cn_time_rejected":
		key, text := "time", "The amount of time that the cookie should be stored for when user accepts the notice."
		if field == "cn_time_rejected" {
			key, text = "time_rejected", "The amount of time that the cookie should be stored for when the user doesn&#039;t accept the notice."
		}
		var b strings.Builder
		b.WriteString("\n\t\t<div id=\"" + field + "\">\n\t\t\t<select name=\"cookie_notice_options[" + key + "]\">")
		for _, t := range times {
			// The plugin calls selected() with its echo on here, so the
			// attribute is also printed once before the option's line.
			s := selected(Str(t.key), opt(key))
			b.WriteString(s + "\n\t\t\t\t<option value=\"" + t.key + "\" " + s + ">" + EscHTML(t.label) + "</option>")
		}
		b.WriteString("\n\t\t\t</select>\n\t\t\t<p class=\"description\">" + text + "</p>\n\t\t</div>")
		return b.String()
	case "cn_script_placement":
		return "\n\t\t<div id=\"cn_script_placement\">" + radios("\t\t\t", "cn_script_placement", "script_placement", scriptPlacements, opt("script_placement")) + "\n\t\t\t<p class=\"description\">Select where all the plugin scripts should be placed.</p>\n\t\t</div>"
	case "cn_position":
		return "\n\t\t<div id=\"cn_position\">" + radios("\t\t\t", "cn_position", "position", positions, opt("position")) + "\n\t\t\t<p class=\"description\">Select location for the notice.</p>\n\t\t</div>"
	case "cn_hide_effect":
		return "\n\t\t<div id=\"cn_hide_effect\">" + radios("\t\t\t", "cn_hide_effect", "hide_effect", effects, opt("hide_effect")) + "\n\t\t\t<p class=\"description\">Select the animation style.</p>\n\t\t</div>"
	case "cn_on_scroll":
		return "\n\t\t<fieldset>\n\t\t\t<label><input id=\"cn_on_scroll\" type=\"checkbox\" name=\"cookie_notice_options[on_scroll]\" value=\"1\" " + checked(yes, opt("on_scroll")) + " />Enable to accept the notice when user scrolls.</label>\n\t\t\t<div id=\"cn_on_scroll_offset\"" + hiddenUnless(opt("on_scroll").Truthy()) + " class=\"cn_fieldset_content\">\n\t\t\t\t<input type=\"number\" min=\"0\" class=\"small-text\" name=\"cookie_notice_options[on_scroll_offset]\" value=\"" + EscAttr(opt("on_scroll_offset").String()) + "\" /> <span>px</span>\n\t\t\t\t<p class=\"description\">Number of pixels user has to scroll to accept the notice and make it disappear.</p>\n\t\t\t</div>\n\t\t</fieldset>"
	case "cn_on_click":
		return "\n\t\t<div id=\"cn_on_click\">\n\t\t\t<label><input type=\"checkbox\" name=\"cookie_notice_options[on_click]\" value=\"1\" " + checked(yes, opt("on_click")) + " />Enable to accept the notice on any click on the page.</label>\n\t\t</div>"
	case "cn_deactivation_delete":
		return "\n\t\t<div id=\"cn_deactivation_delete\">\n\t\t\t<label><input type=\"checkbox\" name=\"cookie_notice_options[deactivation_delete]\" value=\"1\" " + checked(yes, opt("deactivation_delete")) + "/>Enable if you want all plugin data to be deleted on deactivation.</label>\n\t\t</div>"
	case "cn_css_class":
		return "\n\t\t<div id=\"cn_css_class\">\n\t\t\t<input type=\"text\" class=\"regular-text\" name=\"cookie_notice_options[css_class]\" value=\"" + EscAttr(opt("css_class").String()) + "\" />\n\t\t\t<p class=\"description\">Enter additional button CSS classes separated by spaces.</p>\n\t\t</div>"
	case "cn_colors":
		var b strings.Builder
		b.WriteString("\n\t\t<fieldset>\n\t\t\t<div id=\"cn_colors\">")
		for _, c := range colorFields {
			b.WriteString("\n\t\t\t\t<div id=\"cn_colors-" + c.value + "\"><label>" + c.label + "</label><br />\n\t\t\t\t\t<input class=\"cn_color\" type=\"text\" name=\"cookie_notice_options[colors][" + c.value + "]\" value=\"" + EscAttr(Sub(o, "colors", c.value).String()) + "\" />\n\t\t\t\t</div>")
		}
		opacity := strconv.FormatInt(Intval(Sub(o, "colors", "bar_opacity")), 10)
		b.WriteString("\n\t\t\t\t<div id=\"cn_colors-bar_opacity\"><label>Bar opacity</label><br />\n\t\t\t\t\t<div><input id=\"cn_colors_bar_opacity_range\" class=\"cn_range\" type=\"range\" min=\"50\" max=\"100\" step=\"1\" name=\"cookie_notice_options[colors][bar_opacity]\" value=\"" + opacity + "\" onchange=\"cn_colors_bar_opacity_text.value = cn_colors_bar_opacity_range.value\" /><input id=\"cn_colors_bar_opacity_text\" class=\"small-text\" type=\"number\" onchange=\"cn_colors_bar_opacity_range.value = cn_colors_bar_opacity_text.value\" min=\"50\" max=\"100\" value=\"" + opacity + "\" /></div>\n\t\t\t\t</div>")
		b.WriteString("\n\t\t\t</div>\n\t\t</fieldset>")
		return b.String()
	}
	return ""
}

// Form is the settings form: the hidden fields settings_fields() gives,
// the sections and the two buttons, as the plugin's page prints them.
func Form(hidden string, o *Array, pages []Page, h Host) string {
	var b strings.Builder
	b.WriteString(`<form action="options.php" method="post">` + hidden + "\n\t\t\t<div class=\"cn-options\">")
	for _, s := range Sections {
		b.WriteString(`<div class="` + s.Class + `"><h2 id="wp-settings-section-` + s.ID + "-" + strconv.Itoa(s.Number) + `">` + s.Title + "</h2>\n" + `<table class="form-table" role="presentation">`)
		for _, f := range s.Fields {
			b.WriteString(`<tr><th scope="row">` + f.Title + `</th><td>` + Render(f.ID, o, pages, h) + `</td></tr>`)
		}
		b.WriteString("</table></div>")
	}
	b.WriteString("\n\t\t\t</div>\n\t\t\t<p class=\"submit\">" + `<input type="submit" name="save_cookie_notice_options" id="save_cookie_notice_options" class="button button-primary" value="Save Changes"  />` + " " + `<input type="submit" name="reset_cookie_notice_options" id="reset_cookie_notice_options" class="button cn-reset-settings" value="Reset to defaults"  />` + "\n\t\t\t</p>\n\t\t</form>")
	return b.String()
}

// FormInput adds to a posted form the fields of the plugin's page the
// port leaves out, as that page would post them for the stored options.
func FormInput(input, o *Array) {
	set := func(k string, v Value) {
		if !input.Isset(k) {
			input.Set(k, v)
		}
	}
	set("app_id", Str(Text(o, "app_id")))
	set("app_key", Str(Text(o, "app_key")))
	set("app_blocking_rendered", Str("1"))
	set("app_blocking_engine_rendered", Str("1"))
	var handles []string
	if v := Get(o, "excluded_handles"); v.K == Arr {
		for _, h := range v.A.Values() {
			handles = append(handles, h.String())
		}
	}
	set("excluded_handles", Str(strings.Join(handles, "\n")))
	set("conditional_display", Str(Text(o, "conditional_display")))
	for _, box := range []string{"app_blocking", "app_blocking_engine", "conditional_active", "bot_detection", "caching_compatibility", "wp_consent_api", "debug_mode", "amp_support"} {
		if Get(o, box).Truthy() {
			set(box, Str("1"))
		}
	}
}

// Saved is what validate_options() did besides its answer.
type Saved struct {
	// PrivacyPage is the page wp_page_for_privacy_policy is set to, 0 for none.
	PrivacyPage int64
	// StatusReset: cookie_notice_status goes back to its defaults and the
	// engine options are deleted.
	StatusReset bool
}

// Flag is which of the form's buttons a save came from.
type Flag int

const (
	NoFlag Flag = iota
	SaveFlag
	ResetFlag
)

// Validate is validate_options(): the row a form's input is stored as.
// current is the options the request loaded, stored the row as stored,
// and rules the conditional rules kept, which the port does not edit.
func Validate(input *Array, flag Flag, current *Array, stored Value, rules Value, h Host) (*Array, Saved) {
	var saved Saved
	switch flag {
	case ResetFlag:
		saved.StatusReset = true
		return Defaults(), saved
	case NoFlag:
		return input, saved
	}
	in := input.Copy()
	defaults := Defaults()
	def := func(k string) Value { return Get(defaults, k) }
	isset := func(k string) bool { return in.Isset(k) }

	for _, k := range []string{"app_id", "app_key"} {
		if isset(k) {
			in.Set(k, Str(SanitizeKey(Scalar(Get(in, k)))))
		} else {
			in.Set(k, def(k))
		}
	}
	if !Get(in, "app_id").Truthy() || !Get(in, "app_key").Truthy() {
		saved.StatusReset = true
	}
	for _, k := range []string{"app_blocking", "app_blocking_engine"} {
		if isset(k + "_rendered") {
			in.Set(k, Value{K: Bool, B: isset(k)})
		} else {
			in.Delete(k)
		}
		in.Delete(k + "_rendered")
	}
	if isset("excluded_handles") {
		list := NewArray()
		for _, line := range strings.Split(Scalar(Get(in, "excluded_handles")), "\n") {
			if s := h.SanitizeText(line); s != "" && s != "0" {
				list.Append(Str(s))
			}
		}
		in.Set("excluded_handles", ArrV(list))
	} else {
		in.Set("excluded_handles", def("excluded_handles"))
	}
	in.Set("conditional_active", Value{K: Bool, B: isset("conditional_active")})
	keyIn := func(k string, allowed []string) {
		v := def(k).String()
		if isset(k) {
			s := SanitizeKey(Scalar(Get(in, k)))
			for _, a := range allowed {
				if a == s {
					v = s
				}
			}
		}
		in.Set(k, Str(v))
	}
	keyIn("conditional_display", displayTypes)
	if rules.K == Arr && rules.A.Len() > 0 {
		in.Set("conditional_rules", rules)
	} else {
		in.Set("conditional_rules", ArrV(NewArray()))
	}
	for _, k := range []string{"bot_detection", "debug_mode"} {
		in.Set(k, Value{K: Bool, B: isset(k)})
	}
	// amp_support and caching_compatibility need a plugin the host never runs.
	in.Set("amp_support", Value{K: Bool})
	in.Set("caching_compatibility", Value{K: Bool})
	in.Set("wp_consent_api", Value{K: Bool, B: isset("wp_consent_api")})
	in.Set("csp_notice", Value{K: Bool, B: Get(current, "csp_notice").Truthy()})
	keyIn("position", values(positions))

	colors := NewArray()
	if v := Get(in, "colors"); v.K == Arr {
		colors = v.A.Copy()
	}
	defColors := Get(defaults, "colors").A
	for _, k := range []string{"text", "button", "bar"} {
		c := Get(defColors, k)
		if colors.Isset(k) {
			if s, ok := SanitizeHexColor(Scalar(Get(colors, k))); ok && s != "" && s != "0" {
				c = Str(s)
			}
		}
		colors.Set(k, c)
	}
	opacity := Get(defColors, "bar_opacity")
	if colors.Isset("bar_opacity") {
		opacity = IntV(Intval(Get(colors, "bar_opacity")))
	}
	if n := Intval(opacity); n < 50 || n > 100 {
		opacity = Get(defColors, "bar_opacity")
	}
	colors.Set("bar_opacity", opacity)
	in.Set("colors", ArrV(colors))

	text := func(k string, sanitize func(string) string) {
		if !isset(k) {
			in.Set(k, def(k))
			return
		}
		if s := sanitize(Scalar(Get(in, k))); s != "" {
			in.Set(k, Str(s))
		} else {
			in.Set(k, def(k))
		}
	}
	message := func(s string) string { return h.KsesPost(Trim(s)) }
	text("message_text", message)
	text("accept_text", h.SanitizeText)
	text("refuse_text", h.SanitizeText)
	text("revoke_message_text", message)
	text("revoke_text", h.SanitizeText)
	in.Set("refuse_opt", Value{K: Bool, B: isset("refuse_opt")})
	in.Set("revoke_cookies", Value{K: Bool, B: isset("revoke_cookies")})
	keyIn("revoke_cookies_opt", values(revokeOpts))
	for _, c := range [][2]string{{"refuse_code", "body"}, {"refuse_code_head", "head"}} {
		if isset(c[0]) {
			in.Set(c[0], Str(h.Kses(Trim(Scalar(Get(in, c[0]))), c[1])))
		} else {
			in.Set(c[0], def(c[0]))
		}
	}
	if isset("css_class") {
		in.Set("css_class", Str(CSSClass(Scalar(Get(in, "css_class")))))
	} else {
		in.Set("css_class", def("css_class"))
	}
	var timeKeys []string
	for _, t := range times {
		timeKeys = append(timeKeys, t.key)
	}
	keyIn("time", timeKeys)
	keyIn("time_rejected", timeKeys)
	keyIn("script_placement", values(scriptPlacements))
	keyIn("hide_effect", values(effects))
	in.Set("redirection", Value{K: Bool, B: isset("redirection")})
	in.Set("on_scroll", Value{K: Bool, B: isset("on_scroll")})
	offset := Get(defaults, "on_scroll_offset")
	if isset("on_scroll_offset") {
		offset = IntV(Intval(Get(in, "on_scroll_offset")))
	}
	if offset.I < 0 {
		offset = IntV(0)
	}
	in.Set("on_scroll_offset", offset)
	in.Set("on_click", Value{K: Bool, B: isset("on_click")})
	in.Set("deactivation_delete", Value{K: Bool, B: isset("deactivation_delete")})
	seeMore := isset("see_more")
	in.Set("see_more", Value{K: Bool, B: seeMore})

	more := NewArray()
	if v := Get(in, "see_more_opt"); v.K == Arr {
		more = v.A.Copy()
	}
	defMore := Get(defaults, "see_more_opt").A
	moreText := Get(defMore, "text")
	if more.Isset("text") {
		if s := h.SanitizeText(Scalar(Get(more, "text"))); s != "" {
			moreText = Str(s)
		}
	}
	more.Set("text", moreText)
	linkType := Text(defMore, "link_type")
	if more.Isset("link_type") {
		s := SanitizeKey(Scalar(Get(more, "link_type")))
		if s == "page" || s == "custom" {
			linkType = s
		}
	}
	more.Set("link_type", Str(linkType))
	if linkType == "custom" {
		link := ""
		if seeMore && more.Isset("link") {
			link = EscURLRaw(Scalar(Get(more, "link")))
		}
		more.Set("link", Str(link))
	} else {
		id := int64(0)
		if seeMore && more.Isset("id") {
			id = Intval(Get(more, "id"))
		}
		more.Set("id", IntV(id))
		sync := more.Isset("sync")
		more.Set("sync", Value{K: Bool, B: sync})
		if sync && id > 0 {
			saved.PrivacyPage = id
		}
	}
	in.Set("see_more_opt", ArrV(more))
	keyIn("link_target", linkTargets)
	keyIn("link_position", values(linkPositions))
	in.Set("message_text", Str(PolicyLinkShortcode(seeMore, Text(in, "link_position"), Text(in, "message_text"))))

	for _, k := range []string{"update_version", "update_notice", "review_notice", "review_notice_delay"} {
		in.Set(k, Get(current, k))
	}
	in.Set("translate", Value{K: Bool})
	if stored.K == Arr {
		for i := 0; i < stored.A.Len(); i++ {
			k, v := stored.A.At(i)
			if _, ok := in.Get(k.String()); !ok {
				in.SetKey(k, v)
			}
		}
	}
	return in, saved
}

func values(list []choice) []string {
	out := make([]string, len(list))
	for i, c := range list {
		out[i] = c.value
	}
	return out
}

// CSSClass is sanitize_css_class().
func CSSClass(value string) string {
	value = Trim(value)
	if value == "" {
		return value
	}
	if !strings.Contains(value, " ") {
		return SanitizeHTMLClass(value)
	}
	var classes []string
	seen := map[string]bool{}
	for _, c := range strings.Split(value, " ") {
		c = SanitizeHTMLClass(c)
		if c != "" && c != "0" && !seen[c] {
			seen[c] = true
			classes = append(classes, c)
		}
	}
	return strings.Join(classes, " ")
}

var trailingPolicyLink = regexp.MustCompile(` \[cookies_policy_link\][\t\n\v\f\r ]*$`)

// PolicyLinkShortcode is append_policy_link_shortcode() on the message.
func PolicyLinkShortcode(seeMore bool, position, message string) string {
	switch {
	case seeMore && position == "message" && !strings.Contains(message, "[cookies_policy_link"):
		return message + " [cookies_policy_link]"
	case seeMore && position == "banner":
		return strings.TrimRight(trailingPolicyLink.ReplaceAllString(message, ""), " \t\n\r\x00\x0B")
	}
	return message
}
