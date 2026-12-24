// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Scroll Top: drop-in port of WPFront Scroll Top 3.1.0
// (https://wordpress.org/plugins/wpfront-scroll-top/) by WPFront Team (https://wpfront.com/).
//
// Ported by Dushmanta (https://dush.in/).
//
// A button that scrolls the page back to the top, or to an element, or
// goes to a URL: an SVG icon, an image, text or a Font Awesome icon in a
// corner of the window, shown once the page is scrolled, with the PHP
// plugin's own script and stylesheet. Settings > Scroll Top keeps its
// settings in the same option, and saves them through the same REST route
// as the PHP plugin's page does.
package main

import (
	"strconv"
	"strings"

	"hyscribe-scroll-top/hs"
	"hyscribe-scroll-top/st"
)

// The callbacks' numbers, the same in every instance.
const (
	cbEnqueue uint32 = iota
	cbHead
	cbFooter
	cbPage
	cbSave
	cbCanManage
	cbSanitizeArg
)

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbEnqueue:     enqueue,
			cbHead:        head,
			cbFooter:      footer,
			cbPage:        page,
			cbSave:        save,
			cbCanManage:   canManage,
			cbSanitizeArg: sanitizeArg,
		},
	})
}

func main() {}

func register() error {
	for _, add := range []func() error{
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 8, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error {
			return hs.AddOptionsPage(st.PageTitle, st.MenuTitle, st.Capability, st.PageSlug, cbPage)
		},
		func() error {
			return hs.RegisterRoute(st.Namespace, st.Route, []string{"POST"}, cbSave, cbCanManage, st.RouteArgs(cbSanitizeArg))
		},
	} {
		if err := add(); err != nil {
			return err
		}
	}
	return nil
}

// settings are the stored settings, as the plugin's `all()` reads them.
func settings() (st.Settings, error) {
	stored, err := storedOption()
	return st.Load(stored), err
}

func storedOption() (st.Object, error) {
	raw, err := hs.Option(st.OptionName)
	if err != nil || raw == "" {
		return nil, err
	}
	o, _ := st.ParseObject(raw)
	return o, nil
}

// current is what the front end asks of the request.
func current() st.Page {
	p := st.Page{
		Front: hs.Is("is_front_page"), Home: hs.Is("is_home"),
		Category: hs.Is("is_category"), Author: hs.Is("is_author"), Tag: hs.Is("is_tag"),
		Search: hs.Is("is_search"), Archive: hs.Is("is_archive"),
	}
	// The queried object is a post on a singular page, and on the posts
	// page when the front page is a static page.
	if hs.Is("is_singular") || p.Home && !p.Front {
		if v, err := hs.Get("get_queried_object_id"); err == nil && v.F1 > 0 {
			p.Post = strconv.FormatInt(v.F1, 10)
		}
	}
	return p
}

// enqueue is `enqueue_assets()` on wp_enqueue_scripts. A stylesheet on
// another site is printed in wp_head instead.
func enqueue([]hs.Value) (hs.Value, error) {
	s, err := settings()
	if err != nil {
		return hs.Null(), err
	}
	for _, a := range st.Assets(s, current()) {
		switch {
		case a.URL != "":
			// head prints it.
		case a.Script:
			if err := hs.Enqueue(hs.Script, a.Handle, a.Path, st.Version, "true"); err != nil {
				return hs.Null(), err
			}
			if a.Async {
				if err := hs.AddData(hs.Script, a.Handle, "strategy", "async"); err != nil {
					return hs.Null(), err
				}
			}
			if err := hs.Localize(a.Handle, st.DataName, st.L10n(st.ScriptData(s, current()))); err != nil {
				return hs.Null(), err
			}
		default:
			if err := hs.Enqueue(hs.Style, a.Handle, a.Path, st.Version, "all"); err != nil {
				return hs.Null(), err
			}
			if a.After != "" {
				if err := hs.AddInline(hs.Style, a.Handle, a.After, false); err != nil {
					return hs.Null(), err
				}
			}
		}
	}
	return hs.Null(), nil
}

// head prints the Font Awesome stylesheet when it is on another site.
func head([]hs.Value) (hs.Value, error) {
	s, err := settings()
	if err != nil {
		return hs.Null(), err
	}
	var b strings.Builder
	for _, a := range st.Assets(s, current()) {
		if a.URL != "" {
			b.WriteString(st.StyleTag(a.Handle, a.URL))
		}
	}
	return hs.Text(b.String()), nil
}

// footer is `render_scroll_top_button()` on wp_footer.
func footer([]hs.Value) (hs.Value, error) {
	s, err := settings()
	if err != nil {
		return hs.Null(), err
	}
	url, err := hs.GetText("plugins_url", hs.Text(""))
	if err != nil {
		return hs.Null(), err
	}
	return hs.Text(st.Button(s, current(), strings.TrimRight(url, "/"))), nil
}

// page is Settings > Scroll Top.
func page([]hs.Value) (hs.Value, error) {
	s, err := settings()
	if err != nil {
		return hs.Null(), err
	}
	url, err := hs.GetText("get_rest_url", hs.Null(), hs.Text(st.Namespace+st.Route))
	if err != nil {
		return hs.Null(), err
	}
	return hs.Text(st.SettingsPage(s, url, hs.CreateNonce("wp_rest"))), nil
}

// canManage is the route's permission callback.
func canManage([]hs.Value) (hs.Value, error) {
	if hs.Can(st.Capability) {
		return hs.Bool(true), nil
	}
	return hs.JSON(st.ForbiddenJSON()), nil
}

// save is the settings route: the request's parameters, sanitized by their
// schemas, normalized and stored.
func save(args []hs.Value) (hs.Value, error) {
	var params st.Object
	if len(args) > 0 {
		if request, ok := st.ParseObject(args[0].F3); ok {
			params = st.Params(request)
		}
	}
	stored, err := storedOption()
	if err != nil {
		return hs.Null(), err
	}
	now, err := hs.Now()
	if err != nil {
		return hs.Null(), err
	}
	// The host has sanitized each setting by sanitizeArg already.
	status, body, write := st.SaveAnswer(params, stored, now)
	if status != 200 {
		return hs.JSON(body), nil
	}
	if write != nil {
		if err := hs.UpdateOption(st.OptionName, write.JSON()); err != nil {
			return hs.JSON(st.ErrorJSON("save_failed", "Failed to save settings.", 500)), nil
		}
	}
	return hs.Response(status, body), nil
}

// sanitizeArg is each setting's sanitize callback: (value, request, name).
func sanitizeArg(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	return hs.FromValue(st.SanitizeArg(args[2].F3, hs.ToValue(args[0]))), nil
}
