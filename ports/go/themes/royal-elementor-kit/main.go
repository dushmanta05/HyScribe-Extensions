// SPDX-License-Identifier: AGPL-3.0-or-later

// Royal Elementor Kit 1.0.152 as a HyScribe classic theme: the hooks of its
// functions.php, wired to the logic in rek.
package main

import (
	"royal-elementor-kit/hs"
	"royal-elementor-kit/rek"
)

const (
	cbSetup uint32 = iota
	cbActivation
	cbScripts
)

var host hs.Host

func none(err error) (rek.Value, error) { return rek.Value{}, err }

func register() error {
	actions := []struct {
		hook string
		cb   uint32
	}{
		{"after_setup_theme", cbSetup},
		{"wp_enqueue_scripts", cbScripts},
		{"after_switch_theme", cbActivation},
		{"after_setup_theme", cbActivation},
	}
	for _, a := range actions {
		if err := hs.AddAction(a.hook, a.cb, 10, 0); err != nil {
			return err
		}
	}
	return hs.ListTemplates(rek.Files)
}

func init() {
	hs.Export(hs.Theme{
		Init: register,
		Callbacks: []hs.Callback{
			cbSetup:      func([]rek.Value) (rek.Value, error) { return none(rek.Setup(host)) },
			cbActivation: func([]rek.Value) (rek.Value, error) { return none(rek.Activation(host)) },
			cbScripts:    func([]rek.Value) (rek.Value, error) { return none(rek.Styles(host)) },
		},
		Render: func(file string) (string, error) { return rek.Render(host, file) },
	})
}

func main() {}
