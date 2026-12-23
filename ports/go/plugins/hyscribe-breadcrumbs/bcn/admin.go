// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	_ "embed"
	"strconv"
	"strings"
)

// The settings page of bcn_admin and mtekk\adminKit: its slug, its
// capability and what its saves, undo, reset and fix write.
const (
	PageSlug   = "breadcrumb-navxt"
	Capability = "bcn_manage_options"
	Version    = "7.5.2"
	fullName   = "Breadcrumb NavXT Settings"
	pagePath   = "options-general.php?page=" + PageSlug
)

// AllowedHTML is what the `bcn_allowed_html` filter answers of the post
// context, as JSON: the HTML templates and the separator keep.
//
//go:embed data/allowed-html.json
var AllowedHTML string

//go:embed data/trail-opt.json
var trailOpt string

// PageItem is a published page as wp_dropdown_pages() lists it.
type PageItem struct {
	ID, Parent int64
	Title      string
}

// AdminSite is what the settings page asks the host.
type AdminSite interface {
	// GetOption is get_option() of the plugin's options: ok false when
	// the option does not exist, an array as *Opts or []any.
	GetOption(name string) (v any, ok bool)
	// UpdateOption and AddOption are WordPress's, autoload "" for none.
	UpdateOption(name string, v any, autoload string) bool
	AddOption(name string, v any, autoload string) bool
	Option(name string) string
	AdminURL(path string) string
	Nonce(action string) string
	// CheckReferer is check_admin_referer( $action ) for `_wpnonce`.
	CheckReferer(action string) bool
	Can(capability string) bool
	SettingsFields(group string) string
	EscURL(url string) string
	Kses(html string) string
	KsesPost(html string) string
	SanitizeText(text string) string
	Pages() []PageItem
	// Dismissed is get_transient() of a dismissible message's uid.
	Dismissed(uid string) bool
}

type message struct {
	contents, kind, uid string
}

// Die is a wp_die() the request ends with.
type Die struct {
	Message string
	Status  int
}

// Admin is the plugin on its settings page's request after admin_init:
// its settings' values, its options and the messages it prints.
type Admin struct {
	site     AdminSite
	settings []Setting
	values   *Opts
	opt      *Opts
	// messages print on admin_notices once an action asked for them
	// (notify), else at the page's top.
	messages []message
	notify   bool
	// Scripts are the handles the page enqueues for its messages.
	Scripts []string
}

// Request is what the settings page reads of its request: the posted
// fields (unslashed, as the host gives $_POST) and the query.
type Request struct {
	Post  *Opts
	Query map[string]string
}

func (r Request) posted(key string) bool {
	if r.Post == nil {
		return false
	}
	_, ok := r.Post.Get(key)
	return ok
}

// NewAdmin runs what Breadcrumb NavXT does on init and admin_init for its
// settings page: the settings loaded, then a reset, undo, fix or save the
// request asks for. A Die ends the request.
func NewAdmin(site AdminSite, req Request) (*Admin, *Die) {
	a := &Admin{site: site}
	front, posts := site.Option("page_on_front"), site.Option("page_for_posts")
	a.settings = Settings(Int(front), Int(posts))
	a.values = DefaultOpts(a.settings)
	if req.posted("bcn_admin_reset") || req.posted("bcn_admin_options") || req.posted("bcn_admin_settings_export") || req.posted("bcn_admin_settings_import") {
		// get_settings() would break the reset, so a posting request starts
		// from bcn_breadcrumb_trail's own options.
		a.opt = ParseOpts(trailOpt)
		a.opt.Set("apost_page_root", front)
		a.opt.Set("apost_post_root", posts)
	} else {
		a.opt = Load(a.stored(), DefaultOpts(a.settings), front, posts)
		for _, k := range a.opt.Keys() {
			v, _ := a.opt.Get(k)
			if s := a.setting(k); s != nil {
				a.values.Set(k, a.validate(*s, v, nil))
			}
		}
	}
	var die *Die
	switch {
	case req.posted("bcn_admin_reset"):
		die = a.reset()
	case req.posted("bcn_admin_settings_export"), req.posted("bcn_admin_settings_import"):
		// Export and import are not ported: their form is in a help tab.
	case req.Query["bcn_admin_undo"] != "":
		die = a.undo()
	case req.Query["bcn_admin_upgrade"] != "", req.Query["bcn_admin_fix"] != "":
		die = a.fix()
	case req.posted("bcn_admin_options"):
		die = a.save(req.Post)
	}
	if die != nil {
		return nil, die
	}
	a.opt = parseArgs(a.stored(), a.opt)
	var unknown []string
	for _, k := range a.opt.Keys() {
		v, _ := a.opt.Get(k)
		if s := a.setting(k); s != nil {
			a.values.Set(k, a.validate(*s, v, nil))
		} else {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		a.messages = append(a.messages, message{
			"Found " + strconv.Itoa(len(unknown)) + " unknown legacy settings: " + strings.Join(unknown, ", "),
			"warning", "bcn_unknown_legacy_settings",
		})
	}
	return a, nil
}

func (a *Admin) optionValue(name string) any {
	if v, ok := a.site.GetOption(name); ok {
		return v
	}
	return false
}

// stored is get_option( 'bcn_options' ) as wp_parse_args() reads it.
func (a *Admin) stored() *Opts {
	v, _ := a.site.GetOption("bcn_options")
	o, _ := v.(*Opts)
	return o
}

func (a *Admin) setting(key string) *Setting {
	for i := range a.settings {
		if a.settings[i].Key == key {
			return &a.settings[i]
		}
	}
	return nil
}

// parseArgs is adminKit::parse_args( $args, $defaults ).
func parseArgs(args, defaults *Opts) *Opts {
	o := NewOpts()
	for _, k := range defaults.Keys() {
		v, _ := defaults.Get(k)
		o.Set(k, v)
	}
	if args != nil {
		for _, k := range args.Keys() {
			v, _ := args.Get(k)
			o.Set(k, v)
		}
	}
	return o
}

// validate is a setting's validate(): current is its value now, which an
// empty value of a setting that may not be empty keeps (nil for its value
// in a.values).
func (a *Admin) validate(s Setting, v any, current any) any {
	if current == nil {
		current, _ = a.values.Get(s.Key)
	}
	switch s.Kind() {
	case 'b':
		return Truthy(v)
	case 'a':
		return absint(Int(v))
	case 'i':
		return Int(v)
	case 'E':
		for _, allowed := range s.Values {
			if LooseEqual(v, allowed) {
				return v
			}
		}
		return current
	case 'H', 'h':
		if s.Kind() == 'H' && isEmptyString(v) {
			return current
		}
		return a.site.Kses(stripslashes(Str(v)))
	case 'S', 's':
		if s.Kind() == 'S' && isEmptyString(v) {
			return current
		}
		return a.site.SanitizeText(Str(v))
	}
	return v
}

func isEmptyString(v any) bool {
	s, ok := v.(string)
	return ok && s == ""
}

// identical is PHP's === over the values settings hold.
func identical(x, y any) bool {
	switch a := x.(type) {
	case bool:
		b, ok := y.(bool)
		return ok && a == b
	case string:
		b, ok := y.(string)
		return ok && a == b
	case nil:
		return y == nil
	}
	if isInt(x) && isInt(y) {
		return Int(x) == Int(y)
	}
	return false
}

func isInt(v any) bool {
	switch n := v.(type) {
	case int64, int:
		return true
	case interface{ String() string }:
		_, err := strconv.ParseInt(n.String(), 10, 64)
		return err == nil
	}
	return false
}

func (a *Admin) security() *Die {
	if !a.site.Can(Capability) {
		return &Die{"Insufficient privileges to proceed.", 500}
	}
	return nil
}

func (a *Admin) checkNonce(action string) *Die {
	if !a.site.CheckReferer(action) {
		return &Die{"The link you followed has expired.", 403}
	}
	return nil
}

// anchor is adminKit::admin_anchor().
func (a *Admin) anchor(mode, title, text string) string {
	url := AddQueryArg("bcn_admin_"+mode, "true", a.site.AdminURL(pagePath))
	url = EscAttr(AddQueryArg("_wpnonce", a.site.Nonce("bcn_admin_"+mode), strings.ReplaceAll(url, "&amp;", "&")))
	return ` <a title="` + EscAttr(title) + `" href="` + a.site.EscURL(url) + `" >` + EscAttr(text) + `</a>`
}

func (a *Admin) reset() *Die {
	if d := a.security(); d != nil {
		return d
	}
	if d := a.checkNonce("bcn_admin_import_export"); d != nil {
		return d
	}
	a.site.UpdateOption("bcn_options_bk", a.optionValue("bcn_options"), "no")
	a.site.UpdateOption("bcn_options", []any{}, "yes")
	a.messages = append(a.messages, message{"Settings successfully reset to the default values." + a.anchor("undo", "Undo the options reset.", "Undo"), "success", ""})
	a.notify = true
	return nil
}

func (a *Admin) undo() *Die {
	if d := a.security(); d != nil {
		return d
	}
	if d := a.checkNonce("bcn_admin_undo"); d != nil {
		return d
	}
	current := a.optionValue("bcn_options")
	a.site.UpdateOption("bcn_options", a.optionValue("bcn_options_bk"), "yes")
	a.site.UpdateOption("bcn_options_bk", current, "no")
	a.messages = append(a.messages, message{"Settings successfully undid the last operation." + a.anchor("undo", "Undo the last undo operation.", "Undo"), "success", ""})
	a.notify = true
	return nil
}

// fix is opts_upgrade_wrapper(): the stored options merged into the
// settings' values and stored whole. Options of an older version are kept
// as they are, as the port has no upgrade from them.
func (a *Admin) fix() *Die {
	if d := a.security(); d != nil {
		return d
	}
	if d := a.checkNonce("bcn_admin_upgrade"); d != nil {
		return d
	}
	if stored, ok := a.site.GetOption("bcn_options"); ok && isArray(stored) {
		opts, _ := stored.(*Opts)
		a.opt = parseArgs(opts, a.values)
		a.site.UpdateOption("bcn_version", Version, "no")
		a.site.UpdateOption("bcn_options", a.opt, "yes")
		a.messages = append(a.messages, message{"Settings successfully migrated.", "success", ""})
	} else {
		Install(a.site)
		a.messages = append(a.messages, message{"Default settings successfully installed.", "success", ""})
	}
	a.notify = true
	return nil
}

func isArray(v any) bool {
	switch v.(type) {
	case *Opts, []any:
		return true
	}
	return false
}

// Install is adminKit::install() without its upgrade: empty options and
// the version, when there are no options.
func Install(site AdminSite) {
	if v, ok := site.GetOption("bcn_options"); ok && isArray(v) {
		return
	}
	site.AddOption("bcn_options", []any{}, "yes")
	site.AddOption("bcn_options_bk", []any{}, "no")
	site.UpdateOption("bcn_version", Version, "no")
}

// save is opts_update(): the backup, then the settings that differ from
// their defaults.
func (a *Admin) save(post *Opts) *Die {
	if d := a.security(); d != nil {
		return d
	}
	if d := a.checkNonce("bcn_options-options"); d != nil {
		return d
	}
	a.opt = parseArgs(a.stored(), a.opt)
	a.site.UpdateOption("bcn_options_bk", a.opt, "no")
	prev := a.opt
	raw, ok := post.Get("bcn_options")
	if !ok {
		return nil
	}
	input, _ := raw.(*Opts)
	if input == nil {
		input = NewOpts()
	}
	defaults := NewOpts()
	for _, k := range a.values.Keys() {
		v, _ := a.values.Get(k)
		defaults.Set(k, v)
	}
	for _, s := range a.settings {
		v, isset := input.Get(s.Key)
		isset = isset && v != nil
		if s.Kind() == 'b' {
			a.values.Set(s.Key, v == true || (isset && v == "1"))
			continue
		}
		if isset {
			if text, ok := v.(string); ok {
				v = addslashes(text)
			}
			a.values.Set(s.Key, a.validate(s, v, nil))
		}
	}
	diff := NewOpts()
	for _, k := range a.values.Keys() {
		v, _ := a.values.Get(k)
		d, _ := defaults.Get(k)
		if !identical(v, d) {
			diff.Set(k, v)
		}
	}
	a.opt = diff
	updated := a.site.UpdateOption("bcn_options", diff, "yes")
	var unknown []string
	for _, k := range input.Keys() {
		if a.setting(k) == nil {
			unknown = append(unknown, k)
		}
	}
	prevUnknown := false
	for _, k := range prev.Keys() {
		if a.setting(k) == nil {
			prevUnknown = true
		}
	}
	switch {
	case updated && len(unknown) == 0:
		a.messages = append(a.messages, message{"Settings successfully saved." + a.anchor("undo", "Undo the options save.", "Undo"), "success", ""})
	case !updated && !prevUnknown:
		a.messages = append(a.messages, message{"Settings did not change, nothing to save.", "info", ""})
	case !updated:
		a.messages = append(a.messages, message{"Settings were not saved.", "error", ""})
	default:
		a.messages = append(a.messages, message{"Some settings were not saved." + a.anchor("undo", "Undo the options save.", "Undo"), "warning", ""})
		list := "The following settings were not saved:"
		for _, k := range unknown {
			list += "<br />" + k
		}
		a.messages = append(a.messages, message{list + `<br />Please include this message in your <a title="Go to the Breadcrumb NavXT support forum." href="https://wordpress.org/support/plugin/breadcrumb-navxt/">bug report</a>.`, "info", ""})
	}
	a.notify = true
	return nil
}

func stripslashes(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		i++
		if i < len(s) {
			if s[i] == '0' {
				b.WriteByte(0)
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

func addslashes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'', '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(s[i])
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// render prints messages as adminKit's message::render() does.
func (a *Admin) render(list []message) string {
	var b strings.Builder
	for _, m := range list {
		if m.uid == "" {
			b.WriteString(`<div class="notice notice-` + EscAttr(m.kind) + `"><p>` + a.site.KsesPost(m.contents) + `</p></div>`)
			continue
		}
		if a.site.Dismissed(m.uid) {
			continue
		}
		a.Scripts = append(a.Scripts, "mtekk_adminkit_messages")
		b.WriteString(`<div class="notice notice-` + EscAttr(m.kind) + ` is-dismissible"><p>` + a.site.KsesPost(m.contents) + `</p><meta property="uid" content="` + EscAttr(m.uid) + `"><meta property="nonce" content="` + EscAttr(a.site.Nonce(m.uid+"_dismiss")) + `"></div>`)
	}
	return b.String()
}

// Notices is what the plugin prints on admin_notices: its messages, once
// a reset, undo, fix or save asked for them.
func (a *Admin) Notices() string {
	if !a.notify {
		return ""
	}
	out := a.render(a.messages)
	a.messages = nil
	return out
}

func (a *Admin) value(key string) any {
	v, _ := a.values.Get(key)
	return v
}

// valid is settings_validate(): every value as its own validate() keeps it.
func (a *Admin) valid() bool {
	for _, s := range a.settings {
		v := a.value(s.Key)
		if !identical(v, a.validate(s, v, v)) {
			return false
		}
	}
	return true
}

// versionCheck is version_check() of the stored version, its messages
// printed into the page.
func (a *Admin) versionCheck(b *strings.Builder) bool {
	stored, ok := a.site.GetOption("bcn_version")
	version := ""
	if ok {
		version = Str(stored)
	} else {
		a.site.AddOption("bcn_version", Version, "no")
	}
	var list []message
	pass := true
	switch {
	case Truthy(version) && VersionCompare(version, Version) < 0:
		list = append(list, message{"Your settings are for an older version of this plugin and need to be migrated." + a.anchor("upgrade", "Migrate the settings now.", "Migrate now."), "warning", ""})
		pass = false
	case Truthy(version) && VersionCompare(version, Version) > 0:
		list = append(list, message{"Your settings are for a newer version of this plugin." + a.anchor("upgrade", "Migrate the settings now.", "Attempt back migration now."), "warning", ""})
	case !a.valid():
		list = append(list, message{"One or more of your plugin settings are invalid." + a.anchor("fix", "Attempt to fix settings now.", "Fix now."), "error", ""})
		pass = false
	}
	b.WriteString(a.render(list))
	return pass
}

// deprecatedWarn is deprecated_settings_warn().
func (a *Admin) deprecatedWarn() {
	if Truthy(a.value("blimit_title")) {
		a.messages = append(a.messages, message{`Error: The deprecated setting &quot;Title Length&quot; (see Miscellaneous &gt; Deprecated) has no effect in this version Breadcrumb NavXT. Please <a title="Go to the guide on trimming breadcrumb title lengths with CSS" href="https://mtekk.us/archives/guides/trimming-breadcrumb-title-lengths-with-css/">use CSS instead</a>.`, "error", ""})
	}
	for _, s := range a.settings {
		if s.Key[0] != 'H' || !strings.Contains(s.Key, "_template") {
			continue
		}
		v := Str(a.value(s.Key))
		var found, use []string
		if strings.Contains(v, "%ftitle%") {
			found, use = append(found, "%ftitle%"), append(use, "%title%")
		}
		if strings.Contains(v, "%fhtitle%") {
			found, use = append(found, "%fhtitle%"), append(use, "%htitle%")
		}
		if len(found) > 0 {
			link := `<a href="#` + s.Key + `">` + s.Title + `</a>`
			a.messages = append(a.messages, message{"Error: The deprecated template tag " + strings.Join(found, " and ") + " found in setting " + link + ". Please use " + strings.Join(use, " and ") + " instead.", "error", ""})
		}
	}
}
