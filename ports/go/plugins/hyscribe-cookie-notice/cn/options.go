// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

// The option names the plugin keeps.
const (
	OptionName    = "cookie_notice_options"
	StatusName    = "cookie_notice_status"
	ConsentName   = "cookie_notice_privacy_consent"
	VersionName   = "cookie_notice_version"
	AppDesignName = "cookie_notice_app_design"
	Version       = "3.1.22"
)

// rawDefaults is Cookie_Notice::$defaults['general'] as the plugin loads it,
// before load_defaults() sets its texts.
const rawDefaults = `{"global_override":false,"global_cookie":false,"app_id":"","app_key":"","app_blocking":true,"app_blocking_engine":true,"conditional_active":false,"conditional_display":"hide","conditional_rules":[],"amp_support":false,"bot_detection":true,"caching_compatibility":true,"debug_mode":false,"wp_consent_api":true,"excluded_handles":[],"position":"bottom","message_text":"","css_class":"","accept_text":"","refuse_text":"","refuse_opt":false,"refuse_code":"","refuse_code_head":"","revoke_cookies":false,"revoke_cookies_opt":"automatic","revoke_message_text":"","revoke_text":"","redirection":false,"see_more":false,"link_target":"_blank","link_position":"banner","time":"month","time_rejected":"month","hide_effect":"fade","on_scroll":false,"on_scroll_offset":100,"on_click":false,"colors":{"text":"#fff","button":"#00a99d","bar":"#32323a","bar_opacity":100},"see_more_opt":{"text":"","link_type":"page","id":0,"link":"","sync":false},"script_placement":"header","translate":true,"deactivation_delete":false,"review_notice":true,"review_notice_delay":0,"update_version":8,"update_notice":true,"update_notice_diss":false,"update_delay_date":0,"update_threshold_date":0,"csp_notice":false,"ui_mode":"legacy","displayType":"floating"}`

// The rows activate_site() adds besides the options.
const (
	StatusDefaults  = `{"status":"","subscription":"basic","widget_version":"","threshold_exceeded":false,"activation_datetime":0}`
	ConsentDefaults = `{"wordpress_active":true,"wordpress_active_type":"all","contactform7_active":false,"contactform7_active_type":"all","mailchimp_active":false,"mailchimp_active_type":"all","wpforms_active":false,"wpforms_active_type":"all","woocommerce_active":false,"woocommerce_active_type":"all","formidableforms_active":false,"formidableforms_active_type":"all","easydigitaldownloads_active":false,"easydigitaldownloads_active_type":"all"}`
)

// texts are the English texts load_defaults() gives the defaults.
var texts = [][2]string{
	{"message_text", "We use cookies to ensure that we give you the best experience on our website. If you continue to use this site we will assume that you are happy with it."},
	{"accept_text", "Ok"},
	{"refuse_text", "No"},
	{"revoke_message_text", "You can change your consent any time using the Update consent button."},
	{"revoke_text", "Update consent"},
}

const policyText = "Privacy policy"

func decoded(raw string) *Array {
	v, _ := DecodeJSON(raw, true)
	return v.A
}

// RawDefaults is the defaults before load_defaults().
func RawDefaults() *Array { return decoded(rawDefaults) }

// Defaults is the defaults after load_defaults(), with the texts.
func Defaults() *Array {
	d := RawDefaults()
	for _, t := range texts {
		d.Set(t[0], Str(t[1]))
	}
	sub(d, "see_more_opt").Set("text", Str(policyText))
	return d
}

// sub is the array under key, set in place, as PHP's $a[$key][...] = writes it.
func sub(a *Array, key string) *Array {
	if v, ok := a.Get(key); ok && v.K == Arr {
		c := v.A.Copy()
		a.Set(key, ArrV(c))
		return c
	}
	c := NewArray()
	a.Set(key, ArrV(c))
	return c
}

// Translate is the write load_defaults() makes while `translate` is set:
// the texts, and `translate` false.
func Translate(row *Array) *Array {
	row = row.Copy()
	row.Set("translate", Value{K: Bool})
	for _, t := range texts {
		row.Set(t[0], Str(t[1]))
	}
	sub(row, "see_more_opt").Set("text", Str(policyText))
	return row
}

// UpgradeLegacy is update_legacy_options(): the row changed, or nil when
// nothing changed.
func UpgradeLegacy(stored Value) *Array {
	if stored.K != Arr {
		return Defaults()
	}
	o := stored.A.Copy()
	changed := false
	for _, p := range []string{"refuse_opt", "on_scroll", "on_click", "deactivation_delete", "see_more"} {
		if v, ok := o.Get(p); ok && v.K != Bool {
			o.Set(p, Value{K: Bool, B: v.K == String && v.S == "yes"})
			changed = true
		}
	}
	if v, ok := o.Get("banner_size"); ok {
		o.Set("displayType", v)
		o.Delete("banner_size")
		changed = true
	} else if _, ok := o.Get("displayType"); !ok {
		o.Set("displayType", Str("floating"))
		changed = true
	}
	if o.Isset("hide_banner") {
		hide, _ := o.Get("hide_banner")
		if hide.Truthy() && !o.Isset("conditional_active") {
			o.Set("conditional_active", Value{K: Bool, B: true})
			o.Set("conditional_display", Str("hide"))
			rule := NewArray()
			rule.Set("param", Str("user_type"))
			rule.Set("operator", Str("equal"))
			rule.Set("value", Str("logged_in"))
			group, rules := NewArray(), NewArray()
			group.Set("1", ArrV(rule))
			rules.Set("1", ArrV(group))
			o.Set("conditional_rules", ArrV(rules))
		}
		o.Delete("hide_banner")
		changed = true
	}
	if !changed {
		return nil
	}
	return o
}

// Merge is multi_array_merge( $defaults, $array ): the defaults' keys, each
// taking the stored value of the same type; an empty array default takes
// any stored array.
func Merge(defaults, stored *Array) *Array {
	out := defaults.Copy()
	for i := 0; i < defaults.Len(); i++ {
		k, d := defaults.At(i)
		v, ok := stored.Get(k.String())
		if !ok || v.K == Null {
			continue
		}
		switch {
		case d.K == v.K && (d.K == String || d.K == Bool || d.K == Int):
			out.SetKey(k, v)
		case d.K == Arr && v.K == Arr:
			if d.A.Len() == 0 {
				out.SetKey(k, v)
			} else {
				out.SetKey(k, ArrV(Merge(d.A, v.A)))
			}
		}
	}
	return out
}

// Load is the general options as the plugin holds them for a request, from
// the stored row (ok false for none): the legacy upgrade, the merge over
// the defaults, then the texts while `translate` is set.
func Load(stored Value, ok bool) *Array {
	if !ok {
		stored = ArrV(RawDefaults())
	}
	if up := UpgradeLegacy(stored); up != nil {
		stored = ArrV(up)
	}
	o := Merge(RawDefaults(), stored.A)
	if v, _ := o.Get("translate"); v.Truthy() {
		o = Translate(o)
	}
	return o
}

// Status is get_status() over the stored cookie_notice_status: "active",
// "pending" or "". A row that is not an array makes PHP ask the vendor's
// service, which the port never does: it reads as no status.
func Status(stored Value, ok bool) string {
	if !ok {
		return ""
	}
	if stored.K != Arr {
		return ""
	}
	v, _ := stored.A.Get("status")
	s := SanitizeKey(Scalar(v))
	if s == "active" || s == "pending" {
		return s
	}
	return ""
}

// Scalar is (string) of a scalar, "" for an array, as sanitize_key() takes it.
func Scalar(v Value) string {
	if v.K == Arr {
		return ""
	}
	return v.String()
}

// Get is $o[$key], null when absent.
func Get(o *Array, key string) Value {
	v, _ := o.Get(key)
	return v
}

// Text is $o[$key] as a string.
func Text(o *Array, key string) string { return Get(o, key).String() }

// Sub is $o[$a][$b], null when either is absent.
func Sub(o *Array, a, b string) Value {
	if v := Get(o, a); v.K == Arr {
		return Get(v.A, b)
	}
	return Value{}
}
