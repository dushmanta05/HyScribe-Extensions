// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Cookie Notice: Cookie Notice & Compliance 3.1.22's local banner,
// its scripts, consent cookie, shortcodes and settings page. The plugin's
// own logic is in package cn; this file wires it to the host.
package main

import (
	"strconv"

	"hyscribe-cookie-notice/cn"
	"hyscribe-cookie-notice/hs"
)

const handle = "cookie-notice-front"

// The callback numbers, the same in every instance.
const (
	cbHead uint32 = iota
	cbFooterScripts
	cbFooter
	cbLoginFooter
	cbEnqueue
	cbLoginEnqueue
	cbBodyClass
	cbAccepted
	cbRevoke
	cbPolicyLink
	cbPage
	cbSanitize
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbHead:          func([]hs.Value) (hs.Value, error) { return refuseCode("head") },
			cbFooterScripts: func([]hs.Value) (hs.Value, error) { return refuseCode("body") },
			cbFooter:        func([]hs.Value) (hs.Value, error) { return banner(false) },
			cbLoginFooter:   func([]hs.Value) (hs.Value, error) { return banner(true) },
			cbEnqueue:       func([]hs.Value) (hs.Value, error) { return enqueue(false) },
			cbLoginEnqueue:  func([]hs.Value) (hs.Value, error) { return enqueue(true) },
			cbBodyClass:     bodyClass,
			cbAccepted:      shortcode("cookies_accepted"),
			cbRevoke:        shortcode("cookies_revoke"),
			cbPolicyLink:    shortcode("cookies_policy_link"),
			cbPage:          page,
			cbSanitize:      sanitize,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddAction("wp_print_footer_scripts", cbFooterScripts, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 1000, 0) },
		func() error { return hs.AddAction("login_footer", cbLoginFooter, 1000, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("login_enqueue_scripts", cbLoginEnqueue, 10, 0) },
		func() error { return hs.AddFilter("body_class", cbBodyClass, 10, 1) },
		func() error { return hs.AddShortcode("cookies_accepted", cbAccepted) },
		func() error { return hs.AddShortcode("cookies_revoke", cbRevoke) },
		func() error { return hs.AddShortcode("cookies_policy_link", cbPolicyLink) },
		// PHP's menu position is the string '99.300', which sorts it after 99.
		func() error {
			return hs.AddMenuPage(cn.PageTitle, cn.MenuTitle, cn.Capability, cn.PageSlug, cbPage, "", 100)
		},
		func() error { return hs.RegisterSetting(cn.OptionName, cn.OptionName, "{}", cbSanitize) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// fromHost is a value the host handed over as cn reads PHP's.
func fromHost(v hs.Value) cn.Value {
	switch v.F0 {
	case hs.KindBool:
		return cn.Value{K: cn.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return cn.IntV(v.F1)
	case hs.KindFloat:
		return cn.Value{K: cn.Float, F: v.F2}
	case hs.KindText:
		return cn.Str(v.F3)
	case hs.KindJSON:
		decoded, _ := cn.DecodeJSON(v.F3, true)
		return decoded
	}
	return cn.Value{}
}

func toHost(v cn.Value) hs.Value {
	encoded, _ := cn.EncodeJSON(v)
	return hs.JSON(encoded)
}

func text(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v).String()
}

func option(name string) (cn.Value, bool) {
	v, ok, err := hs.GetOption(name)
	if err != nil || !ok {
		return cn.Value{}, false
	}
	return fromHost(v), true
}

// host answers cn's questions through the SDK.
type host struct{}

func (host) KsesPost(s string) string { return text("wp_kses_post", hs.Text(s)) }
func (host) Kses(s, place string) string {
	// The host takes the allowed list as JSON text.
	return text("wp_kses", hs.Text(s), hs.Text(cn.AllowedHTML(place)))
}
func (host) EscURL(s string) string { return text("esc_url", hs.Text(s)) }
func (host) Permalink(id int64) string {
	v, err := hs.Get("get_permalink", hs.Int(id))
	if err != nil {
		return ""
	}
	if f := fromHost(v); f.K == cn.String {
		return f.S
	}
	return ""
}
func (host) SanitizeText(s string) string { return text("sanitize_text_field", hs.Text(s)) }

// state is what a request reads once: a fresh instance serves each one.
type state struct {
	options *cn.Array
	stored  cn.Value
	req     *cn.Request
}

var current *state

func load() *state {
	if current != nil {
		return current
	}
	s := &state{}
	stored, ok := option(cn.OptionName)
	s.stored = stored
	s.options = cn.Load(stored, ok)
	status, ok := option(cn.StatusName)
	r := &cn.Request{Status: cn.Status(status, ok), Get: map[string]bool{}}
	r.Accepted = hs.Cookie("cookie_notice_accepted")
	r.HuConsent = hs.Cookie("hu-consent")
	if agent := hs.Server("HTTP_USER_AGENT"); agent != nil {
		r.Agent = *agent
	}
	if raw, err := hs.QueryGet(); err == nil {
		if get, _ := cn.DecodeJSON(raw, true); get.K == cn.Arr {
			for _, k := range []string{"cn_preview_mode", "fl_builder"} {
				r.Get[k] = get.A.Isset(k)
			}
		}
	}
	r.Preview = hs.Is("is_preview") || hs.Is("is_customize_preview")
	r.Front = hs.Is("is_front_page")
	r.Home = hs.Is("is_home")
	r.Singular = hs.Is("is_singular")
	r.Page = hs.Is("is_page")
	r.LoggedIn = hs.Is("is_user_logged_in")
	r.Category = hs.Is("is_category")
	r.Tag = hs.Is("is_tag")
	r.Tax = hs.Is("is_tax")
	if v, err := hs.Get("get_queried_object"); err == nil {
		if o := fromHost(v); o.K == cn.Arr {
			r.Object = queried(o.A, hs.Is("is_post_type_archive"))
		}
	}
	s.req = r
	current = s
	return s
}

// queried reads get_queried_object(): a post, a term or a post type.
func queried(o *cn.Array, archive bool) cn.Object {
	var q cn.Object
	switch {
	case o.Isset("post_type") && o.Isset("ID"):
		q.Post = true
		q.ID = cn.Intval(cn.Get(o, "ID"))
		q.PostType = cn.Text(o, "post_type")
	case o.Isset("term_id"):
		q.Term = true
		q.TermID = cn.Intval(cn.Get(o, "term_id"))
		q.Taxonomy = cn.Text(o, "taxonomy")
		q.Name = cn.Text(o, "name")
		q.Slug = cn.Text(o, "slug")
	case archive:
		q.Archive = cn.Text(o, "name")
	}
	return q
}

func position(s *state) string {
	design, _ := option(cn.AppDesignName)
	return cn.Position(s.options, design)
}

func refuseCode(place string) (hs.Value, error) {
	s := load()
	return hs.Text(cn.RefuseCode(s.options, place, s.req, host{})), nil
}

func banner(login bool) (hs.Value, error) {
	s := load()
	s.req.Login = login
	if s.req.Status == "active" || !cn.Display(s.options, s.req) {
		return hs.Null(), nil
	}
	return hs.Text(cn.Banner(s.options, s.req, position(s), host{})), nil
}

func enqueue(login bool) (hs.Value, error) {
	s := load()
	s.req.Login = login
	force := false
	if s.req.Singular {
		if v, err := hs.Get("get_queried_object_id"); err == nil {
			if p := hs.GetPost(uint64(fromHost(v).I)); p != nil {
				force = cn.ForceScripts(s.req, p.Content)
			}
		}
	}
	if !force && (s.req.Status == "active" || !cn.Display(s.options, s.req)) {
		return hs.Null(), nil
	}
	placement := ""
	if cn.Text(s.options, "script_placement") == "footer" {
		// The host's in_footer is the string "true".
		placement = "true"
	}
	if err := hs.Enqueue(hs.Script, handle, "js/front.min.js", cn.Version, placement); err != nil {
		return hs.Null(), err
	}
	args := cn.ScriptArgs(s.options, position(s), text("admin_url", hs.Text("admin-ajax.php")), hs.CreateNonce("cn_save_cases"))
	if err := hs.AddInlineScript(handle, args, true); err != nil {
		return hs.Null(), err
	}
	return hs.Null(), hs.Enqueue(hs.Style, handle, "css/front.min.css", cn.Version, "all")
}

func bodyClass(args []hs.Value) (hs.Value, error) {
	classes := cn.NewArray()
	if len(args) > 0 {
		if v := fromHost(args[0]); v.K == cn.Arr {
			classes = v.A.Copy()
		}
	}
	for _, c := range cn.BodyClasses(load().req) {
		classes.Append(cn.Str(c))
	}
	return toHost(cn.ArrV(classes)), nil
}

func shortcode(tag string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		atts, content := cn.NewArray(), ""
		if len(args) > 0 {
			if v := fromHost(args[0]); v.K == cn.Arr {
				atts = v.A
			}
		}
		if len(args) > 1 {
			content = fromHost(args[1]).String()
		}
		s := load()
		return hs.Text(cn.Run(tag, atts, content, s.options, s.req, host{})), nil
	}
}

// pages is get_pages() as the privacy policy select lists them.
func pages() []cn.Page {
	found, err := hs.Posts(`{"post_type":"page","post_status":"publish","orderby":"title","order":"ASC","posts_per_page":-1}`)
	if err != nil {
		return nil
	}
	list := make([]cn.Page, len(found))
	for i, p := range found {
		list[i] = cn.Page{ID: int64(p.ID), Title: p.Title}
	}
	return list
}

func page([]hs.Value) (hs.Value, error) {
	hidden, err := hs.SettingsFields(cn.OptionName)
	if err != nil {
		return hs.Null(), err
	}
	form := cn.Form(hidden, load().options, pages(), host{})
	return hs.Text("\n\t\t<div class=\"wrap\">\n\t\t\t<h2>" + cn.PageTitle + "</h2>\n\t\t" + form + "</div>"), nil
}

// sanitize is the setting's sanitize callback, validate_options(): a save
// from the plugin's form is checked, any other write kept as it is.
func sanitize(args []hs.Value) (hs.Value, error) {
	if len(args) == 0 {
		return hs.Null(), nil
	}
	value := fromHost(args[0])
	flag := cn.SaveFlag
	if raw, err := hs.Post(); err == nil {
		post, _ := cn.DecodeJSON(raw, true)
		switch {
		case post.K != cn.Arr || cn.Text(post.A, "option_page") != cn.OptionName:
			// A write of the plugin's own, or from a request that is not the form.
			if post.K == cn.Arr && post.A.Len() > 0 {
				flag = cn.NoFlag
			}
		case post.A.Isset("reset_cookie_notice_options"):
			flag = cn.ResetFlag
		}
	}
	if flag == cn.NoFlag || !hs.Can(cn.Capability) || value.K != cn.Arr {
		return args[0], nil
	}
	s := load()
	input := value.A.Copy()
	cn.FormInput(input, s.options)
	out, saved := cn.Validate(input, flag, s.options, s.stored, cn.Get(s.options, "conditional_rules"), host{})
	if saved.StatusReset {
		if err := hs.UpdateOption(cn.StatusName, hs.JSON(cn.StatusDefaults)); err != nil {
			return hs.Null(), err
		}
		_ = hs.DeleteOption("cookie_notice_engine_seen")
		_ = hs.DeleteOption("cookie_notice_engine_changed")
	}
	if saved.PrivacyPage > 0 {
		if err := hs.UpdateOption("wp_page_for_privacy_policy", hs.Text(strconv.FormatInt(saved.PrivacyPage, 10))); err != nil {
			return hs.Null(), err
		}
	}
	return toHost(cn.ArrV(out)), nil
}

// activate is activate_site() and the first request's load_defaults():
// the four rows, the texts written while `translate` is set, and the
// legacy options upgraded as check_legacy_options() does.
func activate() error {
	defaults := cn.Defaults()
	defaults.Set("translate", cn.Value{K: cn.Bool})
	defaults.Set("ui_mode", cn.Str("react"))
	rows := []struct {
		name  string
		value hs.Value
	}{
		{cn.OptionName, toHost(cn.ArrV(defaults))},
		{cn.ConsentName, hs.JSON(cn.ConsentDefaults)},
		{cn.StatusName, hs.JSON(cn.StatusDefaults)},
		{cn.VersionName, hs.Text(cn.Version)},
	}
	for _, row := range rows {
		if err := hs.AddOption(row.name, row.value); err != nil {
			return err
		}
	}
	stored, ok := option(cn.OptionName)
	if !ok {
		return nil
	}
	changed := false
	row := stored
	if up := cn.UpgradeLegacy(stored); up != nil {
		row, changed = cn.ArrV(up), true
	}
	if row.K == cn.Arr {
		if v := cn.Get(row.A, "translate"); v.Truthy() {
			row, changed = cn.ArrV(cn.Translate(row.A)), true
		}
		if cn.Text(row.A, "ui_mode") != "react" {
			row.A = row.A.Copy()
			row.A.Set("ui_mode", cn.Str("react"))
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return hs.UpdateOption(cn.OptionName, toHost(row))
}
