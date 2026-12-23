// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"strconv"
	"strings"
)

// Host is what the port asks the host for, by WordPress's names.
type Host interface {
	// KsesPost is wp_kses_post().
	KsesPost(s string) string
	// Kses is wp_kses( $s, get_allowed_html( $place ) ), place "head" or "body".
	Kses(s, place string) string
	// EscURL is esc_url().
	EscURL(s string) string
	// Permalink is get_permalink( $id ), "" for false.
	Permalink(id int64) string
	// SanitizeText is sanitize_text_field().
	SanitizeText(s string) string
}

// Object is the queried object as the conditions read it.
type Object struct {
	Post     bool
	ID       int64
	PostType string
	Term     bool
	TermID   int64
	Taxonomy string
	Name     string
	Slug     string
	// Archive is the post type of a post type archive.
	Archive string
}

// Request is what a page view tells the plugin.
type Request struct {
	Status    string
	Accepted  *string // the cookie_notice_accepted cookie
	HuConsent *string // the hu-consent cookie
	Agent     string
	// Get holds the query's keys.
	Get map[string]bool
	// The conditional tags of the page.
	Preview, Front, Home, Singular, Page, LoggedIn, Login, Category, Tag, Tax bool
	Object                                                                    Object
}

// CookiesAccepted is Cookie_Notice::cookies_accepted().
func CookiesAccepted(r *Request) bool {
	if r.Status == "active" {
		if r.HuConsent == nil {
			return false
		}
		// PHP strips the slashes WordPress added to $_COOKIE; the host adds none.
		v, ok := DecodeJSON(*r.HuConsent, true)
		if !ok || v.K != Arr || v.A.Len() == 0 || !v.A.Isset("consent") {
			return false
		}
		return Get(v.A, "consent").Truthy()
	}
	return r.Accepted != nil && *r.Accepted == "true"
}

// CookiesSet is Cookie_Notice::cookies_set().
func CookiesSet(r *Request) bool {
	if r.Status == "active" {
		return r.HuConsent != nil
	}
	return r.Accepted != nil
}

// BodyClasses is what change_body_class() adds.
func BodyClasses(r *Request) []string {
	if !CookiesSet(r) {
		return []string{"cookies-not-set"}
	}
	if CookiesAccepted(r) {
		return []string{"cookies-set", "cookies-accepted"}
	}
	return []string{"cookies-set", "cookies-refused"}
}

// Display is maybe_display_banner().
func Display(o *Array, r *Request) bool {
	if r.Get["cn_preview_mode"] || r.Get["fl_builder"] || r.Preview {
		return false
	}
	if Get(o, "bot_detection").Truthy() && IsCrawler(Trim(r.Agent)) {
		return false
	}
	return conditions(o, r)
}

// conditions is check_conditions(): groups of rules, a group passing when
// each of its rules does.
func conditions(o *Array, r *Request) bool {
	if !Get(o, "conditional_active").Truthy() {
		return true
	}
	show := Get(o, "conditional_display").K == String && Text(o, "conditional_display") == "show"
	rules := Get(o, "conditional_rules")
	if !rules.Truthy() || rules.K != Arr {
		return true
	}
	access := true
	for _, group := range rules.A.Values() {
		pass := true
		if group.K == Arr {
			for _, rule := range group.A.Values() {
				if rule.K != Arr || !ruleHolds(rule.A, r) {
					pass = false
					break
				}
			}
		}
		if pass {
			return show
		}
		access = !show
	}
	return access
}

func ruleHolds(rule *Array, r *Request) bool {
	op, value := Get(rule, "operator"), Get(rule, "value")
	eq := op.K == String && op.S == "equal"
	ne := op.K == String && op.S == "not_equal"
	is := func(v string) bool { return value.K == String && value.S == v }
	switch Text(rule, "param") {
	case "page_type":
		return eq && (is("front") && r.Front || is("home") && r.Home || is("login") && r.Login) ||
			ne && (is("front") && !r.Front || is("home") && !r.Home || is("login") && !r.Login)
	case "page":
		id := Intval(value)
		if eq {
			return r.Object.Post && r.Page && r.Object.ID == id
		}
		return ne && (!r.Object.Post || !r.Page || r.Object.ID != id)
	case "post_type":
		singular := r.Singular && r.Object.Post && r.Object.PostType == value.String()
		return eq && singular || ne && !singular
	case "post_type_archive":
		archive := r.Object.Archive != "" && r.Object.Archive == value.String()
		return eq && archive || ne && !archive
	case "user_type":
		return eq && (is("logged_in") && r.LoggedIn || is("guest") && !r.LoggedIn) ||
			ne && (is("logged_in") && !r.LoggedIn || is("guest") && r.LoggedIn)
	case "taxonomy_archive":
		parts := strings.Split(value.String(), "|")
		if len(parts) != 2 {
			return false
		}
		id := stringToInt(parts[0])
		switch cat, tag := r.termIs(r.Category, id), r.termIs(r.Tag, id); {
		case parts[1] == "category" && (eq && cat || ne && !cat):
			return true
		case parts[1] == "post_tag" && (eq && tag || ne && !tag):
			return true
		}
		tax := r.Tax && (parts[1] == "" || r.Object.Term && r.Object.Taxonomy == parts[1] && r.termIs(true, id))
		return eq && tax || ne && !tax
	}
	return false
}

// termIs is is_category( $id ), is_tag( $id ) or is_tax()'s term test on
// such an archive: any term for 0, else one whose ID, name or slug is it.
func (r *Request) termIs(archive bool, id int64) bool {
	o := r.Object
	n := strconv.FormatInt(id, 10)
	return archive && (id == 0 || o.Term && (o.TermID == id || o.Name == n || o.Slug == n))
}

// Position is the banner's position: the vendor's design when one is stored.
func Position(o *Array, design Value) string {
	if design.K == Arr {
		if p := Get(design.A, "position"); p.Truthy() {
			return SanitizeKey(Scalar(p))
		}
	}
	if v, ok := o.Get("position"); ok && v.K != Null {
		return v.String()
	}
	return "bottom"
}

// times are the expiry choices: label and seconds.
var times = []struct {
	key, label string
	seconds    int64
}{
	{"hour", "An hour", 3600},
	{"day", "1 day", 86400},
	{"week", "1 week", 604800},
	{"month", "1 month", 2592000},
	{"3months", "3 months", 7862400},
	{"6months", "6 months", 15811200},
	{"year", "1 year", 31536000},
	{"infinity", "infinity", 2147483647},
}

func timeKey(v Value) (string, bool) {
	if v.K != String {
		return "", false
	}
	for _, t := range times {
		if t.key == v.S {
			return t.key, true
		}
	}
	return "", false
}

func seconds(v Value) int64 {
	if k, ok := timeKey(v); ok {
		for _, t := range times {
			if t.key == k {
				return t.seconds
			}
		}
	}
	return 2592000
}

// ScriptArgs is the inline script before front.min.js: var cnArgs.
func ScriptArgs(o *Array, position, ajaxURL, nonce string) string {
	a := NewArray()
	a.Set("ajaxUrl", Str(ajaxURL))
	a.Set("nonce", Str(nonce))
	a.Set("hideEffect", Get(o, "hide_effect"))
	a.Set("position", Str(position))
	a.Set("onScroll", Get(o, "on_scroll"))
	a.Set("onScrollOffset", IntV(Intval(Get(o, "on_scroll_offset"))))
	a.Set("onClick", Get(o, "on_click"))
	a.Set("cookieName", Str("cookie_notice_accepted"))
	a.Set("cookieTime", IntV(seconds(Get(o, "time"))))
	a.Set("cookieTimeRejected", IntV(seconds(Get(o, "time_rejected"))))
	a.Set("globalCookie", Value{K: Bool})
	a.Set("redirection", Get(o, "redirection"))
	a.Set("cache", Value{K: Bool})
	a.Set("revokeCookies", Get(o, "revoke_cookies"))
	a.Set("revokeCookiesOpt", Get(o, "revoke_cookies_opt"))
	j, _ := EncodeJSON(ArrV(a))
	return "var cnArgs = " + j + ";\n"
}

// Banner is add_cookie_notice()'s markup, for a page that shows it.
func Banner(o *Array, r *Request, position string, h Host) string {
	opt := func(k string) string { return Text(o, k) }
	colors := Get(o, "colors")
	color := func(k string) string {
		if colors.K == Arr {
			return Text(colors.A, k)
		}
		return ""
	}
	more := Get(o, "see_more_opt")
	moreOpt := func(k string) Value {
		if more.K == Arr {
			return Get(more.A, k)
		}
		return Value{}
	}
	link := ""
	if t := moreOpt("link_type"); t.K == String && t.S == "custom" {
		link = moreOpt("link").String()
	} else if t.K == String && t.S == "page" {
		link = h.Permalink(Intval(moreOpt("id")))
	}
	// The plugin tests css_class with `!== ''` for the class and `== ''` for the style.
	css := Get(o, "css_class")
	custom, style := "", ""
	if !(css.K == String && css.S == "") {
		custom = " cn-button-custom " + EscAttr(css.String())
	}
	if LooseEmpty(css) {
		style = ` style="background-color: ` + EscAttr(color("button")) + `"`
	}
	button := "cn-button" + custom
	message := opt("message_text")
	if Get(o, "see_more").Truthy() {
		message = DoShortcode(message, o, r, h)
	}
	var b strings.Builder
	b.WriteString("\r\n\t\t<!-- Cookie Compliance for WordPress (formerly Compliance by Hu-manity.co) plugin v" + Version + " https://cookie-compliance.co/ -->\r\n\t\t")
	b.WriteString(`<div id="cookie-notice" role="dialog" class="cookie-notice-hidden cookie-revoke-hidden cn-position-` + EscAttr(position) + `" aria-label="Cookie Compliance" style="background-color: __CN_BG_COLOR__">`)
	b.WriteString(`<div class="cookie-notice-container" style="color: ` + EscAttr(color("text")) + `">`)
	b.WriteString(`<span id="cn-notice-text" class="cn-text-container">` + message + `</span>`)
	b.WriteString(`<span id="cn-notice-buttons" class="cn-buttons-container"><button id="cn-accept-cookie" data-cookie-set="accept" class="cn-set-cookie ` + button + `" aria-label="` + EscAttr(opt("accept_text")) + `"` + style + `>` + EscHTML(opt("accept_text")) + `</button>`)
	if Get(o, "refuse_opt").Truthy() {
		b.WriteString(`<button id="cn-refuse-cookie" data-cookie-set="refuse" class="cn-set-cookie ` + button + `" aria-label="` + EscAttr(opt("refuse_text")) + `"` + style + `>` + EscHTML(opt("refuse_text")) + `</button>`)
	}
	if Get(o, "see_more").Truthy() && Get(o, "link_position").K == String && opt("link_position") == "banner" {
		text := moreOpt("text").String()
		b.WriteString(`<button data-link-url="` + h.EscURL(link) + `" data-link-target="` + EscAttr(opt("link_target")) + `" id="cn-more-info" class="cn-more-info ` + button + `" aria-label="` + EscAttr(text) + `"` + style + `>` + EscHTML(text) + `</button>`)
	}
	b.WriteString(`</span><button type="button" id="cn-close-notice" data-cookie-set="accept" class="cn-close-icon" aria-label="` + EscAttr(opt("refuse_text")) + `" tabindex="0"></button>`)
	b.WriteString("</div>\r\n\t\t\t")
	if Get(o, "refuse_opt").Truthy() && Get(o, "revoke_cookies").Truthy() {
		b.WriteString(`<div class="cookie-revoke-container" style="color: ` + EscAttr(color("text")) + `">`)
		if Get(o, "revoke_message_text").Truthy() {
			b.WriteString(`<span id="cn-revoke-text" class="cn-text-container">` + opt("revoke_message_text") + `</span>`)
		}
		b.WriteString(`<span id="cn-revoke-buttons" class="cn-buttons-container"><button id="cn-revoke-cookie" class="cn-revoke-cookie ` + button + `" aria-label="` + EscAttr(opt("revoke_text")) + `"` + style + `>` + EscHTML(opt("revoke_text")) + "</button></span>\r\n\t\t\t</div>")
	}
	b.WriteString("\r\n\t\t</div>\r\n\t\t<!-- / Cookie Compliance for WordPress plugin -->")
	bar, opacity := Value{}, Value{}
	if colors.K == Arr {
		bar, opacity = Get(colors.A, "bar"), Get(colors.A, "bar_opacity")
	}
	rgb, ok := hex2rgb(bar)
	if !ok {
		rgb, _ = hex2rgb(Str("#32323a"))
	}
	alpha := Value{K: Float, F: float64(Intval(opacity)) * 0.01}.String()
	return strings.ReplaceAll(h.KsesPost(b.String()), "__CN_BG_COLOR__", EscAttr("rgba("+rgb+","+alpha+");"))
}

// hex2rgb is Cookie_Notice_Frontend::hex2rgb(): "r,g,b", false for a value
// that is not a hex color.
func hex2rgb(v Value) (string, bool) {
	if v.K != String {
		return "", false
	}
	color := strings.TrimPrefix(v.S, "#")
	if noHash(color) != color {
		return "", false
	}
	var parts [3]string
	switch len(color) {
	case 6:
		parts = [3]string{color[0:2], color[2:4], color[4:6]}
	case 3:
		parts = [3]string{color[0:1] + color[0:1], color[1:2] + color[1:2], color[2:3] + color[2:3]}
	default:
		return "", false
	}
	out := make([]string, 3)
	for i, p := range parts {
		n, _ := strconv.ParseInt(p, 16, 64)
		out[i] = strconv.FormatInt(n, 10)
	}
	return strings.Join(out, ","), true
}

// noHash is sanitize_hex_color_no_hash(), "\x00" standing for null.
func noHash(color string) string {
	color = strings.TrimLeft(color, "#")
	if color == "" {
		return ""
	}
	if c, ok := SanitizeHexColor("#" + color); ok && c != "" {
		return color
	}
	return "\x00"
}

// RefuseCode is what wp_print_header_scripts() (head) or
// wp_print_footer_scripts() (body) print: the scripts kept for a visitor
// who accepted. A site connected to the vendor's service prints them for
// everyone, relying on the service's script to hold them back; the port,
// which loads no such script, prints none there.
func RefuseCode(o *Array, place string, r *Request, h Host) string {
	if r.Status == "active" || !CookiesAccepted(r) {
		return ""
	}
	key := "refuse_code"
	if place == "head" {
		key = "refuse_code_head"
	}
	code := Get(o, key)
	if !code.Truthy() {
		return ""
	}
	return HTMLEntityDecode(h.Kses(code.String(), place))
}

// ForceScripts is has_reopen_shortcode(): a post shown on its own whose
// content has [cookies_revoke] gets the scripts whatever else decides.
func ForceScripts(r *Request, content string) bool {
	return r.Singular && HasShortcode(content, "cookies_revoke")
}
