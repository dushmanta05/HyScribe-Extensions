// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Taxonomy Switcher: drop-in port of Taxonomy Switcher 1.1.1,
// written in Go from its observed behavior.
//
// Ported by Dushmanta (https://dush.in, https://github.com/dushmanta05).
//
// Tools > Taxonomy Switcher moves terms from one taxonomy to another: every
// term of the "from" taxonomy, or only the term IDs given, or only the
// descendants of a parent term (whose direct children then become top
// level, since the parent stays behind). Menu items that link to a moved
// term follow it. The form is sent with GET as in PHP, handled on the
// page's `load-tools_page_taxonomy-switcher` action, which checks the
// user's `manage_options` and a nonce, then redirects back to the page
// with the result.
package main

import (
	"hyscribe-taxonomy-switcher/hs"
	"hyscribe-taxonomy-switcher/switcher"
)

// The callbacks' numbers, the same in every instance.
const (
	cbPage uint32 = iota
	cbLoad
)

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbPage: page,
			cbLoad: load,
		},
	})
}

func main() {}

func register() error {
	if err := hs.AddManagementPage("Taxonomy Switcher", "Taxonomy Switcher", "manage_options",
		switcher.PageSlug, cbPage); err != nil {
		return err
	}
	return hs.AddAction(switcher.LoadHook, cbLoad, 10, 0)
}

// load is `load-tools_page_taxonomy-switcher`: runs a switch the form asked
// for.
func load([]hs.Value) (hs.Value, error) {
	get, err := hs.QueryJSON()
	if err != nil {
		return hs.Null(), err
	}
	r := switcher.ReadRequest(switcher.ParseQuery(get))
	if !r.Run || r.From == "" || r.To == "" {
		return hs.Null(), nil
	}
	if !hs.Can("manage_options") {
		return hs.Null(), hs.WpDie("Sorry, you are not allowed to switch taxonomies.", 403)
	}
	if !hs.VerifyNonce(r.Nonce, switcher.NonceAction) {
		return hs.Null(), hs.WpDie("The link you followed has expired.", 403)
	}
	outcome, err := switcher.Switch(hs.Site{}, r)
	if err != nil {
		return hs.Null(), err
	}
	to, err := hs.AdminURL(switcher.ResultPath(r, outcome))
	if err != nil {
		return hs.Null(), err
	}
	return hs.Null(), hs.WpSafeRedirect(to, 302)
}

// page is Tools > Taxonomy Switcher.
func page([]hs.Value) (hs.Value, error) {
	get, err := hs.QueryJSON()
	if err != nil {
		return hs.Null(), err
	}
	list, err := switcher.Taxonomies(hs.Site{})
	if err != nil {
		return hs.Null(), err
	}
	nonce := hs.CreateNonce(switcher.NonceAction)
	return hs.Text(switcher.Page(list, switcher.ParseQuery(get), nonce)), nil
}
