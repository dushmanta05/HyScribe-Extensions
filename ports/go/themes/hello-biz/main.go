// SPDX-License-Identifier: AGPL-3.0-or-later

// Hello Biz 1.2.2 as a HyScribe classic theme: the hooks of its theme
// module and notifications package, wired to the logic in biz.
package main

import (
	"hello-biz/biz"
	"hello-biz/hs"
)

const (
	cbContentWidth uint32 = iota
	cbSetup
	cbStyles
	cbDescription
	cbBodyClass
	cbDisplay
	cbSwitched
	cbAdminInit
)

var host hs.Host

func none(err error) (biz.Value, error) { return biz.Value{}, err }

func first(args []biz.Value) biz.Value {
	if len(args) == 0 {
		return biz.Value{}
	}
	return args[0]
}

func register() error {
	actions := []struct {
		hook     string
		cb       uint32
		priority int32
	}{
		{"after_setup_theme", cbContentWidth, 0},
		{"after_setup_theme", cbSetup, 10},
		{"wp_enqueue_scripts", cbStyles, 10},
		{"wp_head", cbDescription, 10},
		{"after_switch_theme", cbSwitched, 10},
		{"admin_init", cbAdminInit, 10},
	}
	for _, a := range actions {
		if err := hs.AddAction(a.hook, a.cb, a.priority, 0); err != nil {
			return err
		}
	}
	for _, hook := range []string{"hello-plus-theme/display-default-footer", "hello-plus-theme/display-default-header"} {
		if err := hs.AddFilter(hook, cbDisplay, 10, 1); err != nil {
			return err
		}
	}
	if err := hs.AddFilter("body_class", cbBodyClass, 10, 1); err != nil {
		return err
	}
	return hs.ListTemplates(biz.Files)
}

func init() {
	hs.Export(hs.Theme{
		Init: register,
		Callbacks: []hs.Callback{
			cbContentWidth: func([]biz.Value) (biz.Value, error) { return none(biz.ContentWidth(host)) },
			cbSetup:        func([]biz.Value) (biz.Value, error) { return none(biz.Setup(host)) },
			cbStyles:       func([]biz.Value) (biz.Value, error) { return none(biz.Styles(host)) },
			cbDescription: func([]biz.Value) (biz.Value, error) {
				meta, err := biz.Description(host)
				return biz.T(meta), err
			},
			cbBodyClass: func(args []biz.Value) (biz.Value, error) { return biz.BodyClass(first(args)), nil },
			cbDisplay:   func(args []biz.Value) (biz.Value, error) { return biz.DisplayFilter(host, first(args)) },
			cbSwitched: func([]biz.Value) (biz.Value, error) {
				host.Fire("hello-plus-theme/after_switch_theme")
				return biz.Value{}, nil
			},
			cbAdminInit: func([]biz.Value) (biz.Value, error) {
				host.Fire("hello-plus-theme/redirect_on_first_activation")
				return biz.Value{}, nil
			},
		},
		Render: func(file string) (string, error) { return biz.Render(host, file) },
	})
}

func main() {}
