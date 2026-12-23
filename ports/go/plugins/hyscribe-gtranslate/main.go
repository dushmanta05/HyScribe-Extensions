// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe GTranslate: GTranslate 5.0.2's language switcher, its shortcodes,
// block, menu items and head tags, and its settings page. The plugin's own
// logic is in package gt; this file wires it to the host.
package main

import (
	"hyscribe-gtranslate/gt"
	"hyscribe-gtranslate/hs"
)

const (
	option    = "GTranslate"
	nonceName = "gtranslate-save"
	pageHook  = "settings_page_" + gt.PageSlug
)

// The callback numbers, the same in every instance.
const (
	cbShortcode uint32 = iota
	cbLink
	cbFooter
	cbHead
	cbMenuItems
	cbStartEl
	cbBlock
	cbSettingsLink
	cbPage
	cbLoad
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode:    shortcode,
			cbLink:         link,
			cbFooter:       footer,
			cbHead:         head,
			cbMenuItems:    menuItems,
			cbStartEl:      startEl,
			cbBlock:        block,
			cbSettingsLink: settingsLink,
			cbPage:         page,
			cbLoad:         load,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddShortcode("GTranslate", cbShortcode) },
		func() error { return hs.AddShortcode("gtranslate", cbShortcode) },
		func() error { return hs.AddShortcode("gt-link", cbLink) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 1, 0) },
		func() error { return hs.AddFilter("wp_nav_menu_items", cbMenuItems, 10, 2) },
		func() error { return hs.AddFilter("walker_nav_menu_start_el", cbStartEl, 10, 4) },
		func() error { return hs.RegisterBlock("blocks/language-switcher", cbBlock) },
		func() error {
			return hs.AddFilter("plugin_action_links_gtranslate/gtranslate.php", cbSettingsLink, 10, 1)
		},
		func() error {
			return hs.AddOptionsPage("GTranslate Options", "GTranslate", "administrator", gt.PageSlug, cbPage)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// fromHost is a value the host handed over as gt reads PHP's.
func fromHost(v hs.Value) gt.Value {
	switch v.F0 {
	case hs.KindBool:
		return gt.Value{K: gt.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return gt.IntV(v.F1)
	case hs.KindFloat:
		return gt.Value{K: gt.Float, F: v.F2}
	case hs.KindText:
		return gt.Str(v.F3)
	case hs.KindJSON:
		decoded, _ := gt.DecodeJSON(v.F3, true)
		return decoded
	}
	return gt.Value{}
}

// toHost is an array as the host takes it.
func toHost(a *gt.Array) hs.Value {
	encoded, _ := gt.EncodeJSON(gt.ArrV(a))
	return hs.JSON(encoded)
}

func text(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v).String()
}

var site *gt.Site

// current is the request's site: a fresh instance serves each request, so
// this is read once a request, as PHP's globals live for one.
func current() *gt.Site {
	if site != nil {
		return site
	}
	s := &gt.Site{
		PluginURL: text("plugins_url", hs.Text("")),
		SiteURL:   text("site_url"),
		HomeURL:   text("home_url"),
		Locale:    text("get_locale"),
		AdminURL:  func(path string) string { return text("admin_url", hs.Text(path)) },
		EscURL:    func(url string) string { return text("esc_url", hs.Text(url)) },
		KsesPost:  func(html string) string { return text("wp_kses_post", hs.Text(html)) },
		SanitizeText: func(s string) string {
			return text("sanitize_text_field", hs.Text(s))
		},
		AddQueryArg: func(uri string) string { return text("add_query_arg", hs.JSON("[]"), hs.Text(uri)) },
		Rand: func(min, max int64) int64 {
			v, _ := hs.Get("wp_rand", hs.Int(min), hs.Int(max))
			return v.F1
		},
	}
	s.RequestURI, _ = hs.Server("REQUEST_URI")
	if v, ok, err := hs.GetOption(option); err == nil && ok {
		s.Option = fromHost(v)
	}
	site = s
	return s
}

func printed(o gt.Output) (hs.Value, error) { return hs.Text(o.HTML + o.Scripts), nil }

// atts is a shortcode's attributes: none for an empty tag, as PHP's ”.
func atts(args []hs.Value) *gt.Array {
	if len(args) == 0 {
		return nil
	}
	return fromHost(args[0]).A
}

func shortcode(args []hs.Value) (hs.Value, error) { return printed(current().Shortcode(atts(args))) }

func link(args []hs.Value) (hs.Value, error) { return printed(current().SingleItem(atts(args))) }

func footer([]hs.Value) (hs.Value, error) { return printed(current().Footer(false)) }

func head([]hs.Value) (hs.Value, error) {
	s := current()
	// The home URL's host stands in for HTTP_HOST, which needs the client
	// grant; they differ only behind a proxy that rewrites the host.
	return hs.Text(s.Head(gt.HostPort(s.HomeURL))), nil
}

func arg(args []hs.Value, i int) gt.Value {
	if i < len(args) {
		return fromHost(args[i])
	}
	return gt.Value{}
}

func menuItems(args []hs.Value) (hs.Value, error) {
	s := current()
	items := arg(args, 0).String()
	if !s.WhichHooks(false).Menu {
		return hs.Text(items), nil
	}
	location, _ := arg(args, 1).A.Get("theme_location")
	return printed(s.MenuItems(items, location))
}

func startEl(args []hs.Value) (hs.Value, error) {
	item := arg(args, 1).A
	title, _ := item.Get("post_title")
	description, _ := item.Get("description")
	return printed(current().StartEl(arg(args, 0).String(), title.String(), description.String()))
}

// block renders gtranslate/language-switcher as PHP's render callback does,
// through the [gtranslate] shortcode of its look.
func block(args []hs.Value) (hs.Value, error) {
	look, _ := arg(args, 0).A.Get("widget_look")
	return printed(current().DoShortcode(`[gtranslate widget_look="` + gt.EscAttr(look.String()) + `"]`))
}

func settingsLink(args []hs.Value) (hs.Value, error) {
	links := gt.NewArray()
	if a := arg(args, 0); a.K == gt.Arr {
		links = a.A.Copy()
	}
	links.Append(gt.Str(current().SettingsLink()))
	return toHost(links), nil
}

// saved is what a save printed in this request's load- action.
var saved string

// load saves a posted form before the page renders, as options() calls
// control_options() first, behind check_admin_referer().
func load([]hs.Value) (hs.Value, error) {
	raw, err := hs.Post()
	if err != nil {
		return hs.Null(), err
	}
	post, _ := gt.DecodeJSON(raw, true)
	if v, ok := post.A.Get("save"); !ok || !v.Truthy() {
		return hs.Null(), nil
	}
	if ok, _ := hs.Get("check_admin_referer", hs.Text(nonceName), hs.Text("_wpnonce")); !fromHost(ok).Truthy() {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	s := current()
	message, data := s.Save(post.A)
	if err := hs.UpdateOption(option, toHost(data)); err != nil {
		return hs.Null(), err
	}
	saved = message
	s.Option = gt.ArrV(data)
	return hs.Null(), nil
}

const colorPicker = `jQuery(document).ready(function($) {$(".color-field").wpColorPicker({change:function(e,c){$("#"+e.target.getAttribute("id")+"_hidden").val(c.color.toString());e.target.value = c.color.toString();RefreshDoWidgetCode();}});});`

func page([]hs.Value) (hs.Value, error) {
	s := current()
	// What the page enqueues; a host that refuses a core handle still shows the page.
	for _, handle := range []string{"jquery-ui-sortable", "jquery-effects-core", "wp-color-picker", "thickbox"} {
		_ = hs.EnqueueScript(handle)
	}
	_ = hs.EnqueueStyle("wp-color-picker")
	_ = hs.EnqueueStyle("thickbox")
	_ = hs.AddInlineScript("wp-color-picker", colorPicker)
	return hs.Text(s.OptionsPage(saved, s.NonceField(hs.CreateNonce(nonceName)))), nil
}

func activate() error {
	s := current()
	if s.Option.K != gt.Null {
		return nil
	}
	return hs.AddOption(option, toHost(s.Activated()))
}
