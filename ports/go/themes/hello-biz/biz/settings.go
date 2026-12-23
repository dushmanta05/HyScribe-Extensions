// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

// The option Settings_Controller keeps the theme's settings in.
const SettingsOption = "ehp_theme_settings"

// The settings and their defaults, in Settings_Controller::get_default_setting()'s order.
var settingDefaults = []struct {
	name string
	on   bool
}{
	{"skip_link", false},
	{"header_footer", false},
	{"page_title", true},
	{"hello_theme", false},
	{"description_meta_tag", false},
}

// setting is Settings_Controller::get_option( $name ): the stored settings,
// or the defaults when there are none, through the settings filters.
func setting(h Host, name string) (Value, error) {
	defaults := "{"
	for i, d := range settingDefaults {
		v := h.Filter("hello-plus-theme/settings/default/"+d.name, B(d.on))
		if i > 0 {
			defaults += ","
		}
		defaults += Quote(d.name) + ":" + jsonOf(v)
	}
	defaults += "}"
	settings, ok, err := h.Option(SettingsOption)
	if err != nil {
		return Value{}, err
	}
	if !ok {
		settings = J(defaults)
	}
	settings = h.Filter("hello-plus-theme/settings", settings)
	v := B(false)
	if settings.Kind == JSON {
		if found, ok := member(settings.S, name); ok && found.Kind != Null {
			v = found
		}
	}
	return h.Filter("hello-plus-theme/settings/"+name, v), nil
}

// settingOn is the truthiness of setting(): the should_*() checks.
func settingOn(h Host, name string) (bool, error) {
	v, err := setting(h, name)
	return Truthy(v), err
}

// jsonOf is a value as JSON.
func jsonOf(v Value) string {
	switch v.Kind {
	case Null:
		return "null"
	case Bool:
		if v.N != 0 {
			return "true"
		}
		return "false"
	case Text:
		return Quote(v.S)
	case JSON:
		return v.S
	}
	return PHPString(v)
}

// DisplayHeaderFooter is Module::display_header_footer().
func DisplayHeaderFooter(h Host) (bool, error) {
	hide, err := settingOn(h, "header_footer")
	return !hide, err
}
