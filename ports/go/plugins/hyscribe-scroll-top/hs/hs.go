// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks. It follows the `hs` package of HyScribe's Go plugin
// guide (docs/extensions/go/plugins.md), cut to the calls this plugin makes.
package hs

import (
	"errors"
	"strconv"

	"hyscribe-scroll-top/internal/hyscribe/sdk/admin"
	"hyscribe-scroll-top/internal/hyscribe/sdk/assets"
	"hyscribe-scroll-top/internal/hyscribe/sdk/auth"
	"hyscribe-scroll-top/internal/hyscribe/sdk/clock"
	"hyscribe-scroll-top/internal/hyscribe/sdk/context"
	"hyscribe-scroll-top/internal/hyscribe/sdk/guest"
	"hyscribe-scroll-top/internal/hyscribe/sdk/hooks"
	"hyscribe-scroll-top/internal/hyscribe/sdk/options"
	"hyscribe-scroll-top/internal/hyscribe/sdk/rest"
	"hyscribe-scroll-top/internal/hyscribe/sdk/types"
	"hyscribe-scroll-top/st"

	"go.bytecodealliance.org/cm"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value         { return Value{F0: types.ValueKindNull} }
func Text(s string) Value { return Value{F0: types.ValueKindText, F3: s} }
func JSON(s string) Value { return Value{F0: types.ValueKindJSON, F3: s} }

func Bool(b bool) Value {
	v := Value{F0: types.ValueKindBoolean}
	if b {
		v.F1 = 1
	}
	return v
}

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init      func() error
	Callbacks []Callback
}

type done = cm.Result[string, struct{}, string]

func result(err error) done {
	if err != nil {
		return cm.Err[done](err.Error())
	}
	return cm.OK[done](struct{}{})
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	none := func() done { return result(nil) }
	guest.Exports.Init = func() done {
		if p.Init == nil {
			return result(nil)
		}
		return result(p.Init())
	}
	guest.Exports.Activate = none
	guest.Exports.Deactivate = none
	guest.Exports.Uninstall = none
	guest.Exports.Upgrade = func(string) done { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[Value]) cm.Result[guest.ValueShape, Value, string] {
		if int(n) >= len(p.Callbacks) {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]]("no callback " + strconv.Itoa(int(n)))
		}
		v, err := p.Callbacks[n](args.Slice())
		if err != nil {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]](err.Error())
		}
		return cm.OK[cm.Result[guest.ValueShape, Value, string]](v)
	}
}

// Why turns an SDK error into the text a callback's error carries.
func Why(e types.SdkError) error {
	if s := e.Denied(); s != nil {
		return errors.New("denied: " + *s)
	}
	if s := e.Invalid(); s != nil {
		return errors.New("invalid: " + *s)
	}
	if s := e.Failed(); s != nil {
		return errors.New("failed: " + *s)
	}
	return errors.New("unknown error")
}

func check[S, T any](r cm.Result[S, T, types.SdkError]) error {
	if e := r.Err(); e != nil {
		return Why(*e)
	}
	return nil
}

// AddAction is `add_action()`.
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// AddOptionsPage is `add_options_page()`, a page under Settings.
func AddOptionsPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("options-general.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// RegisterRoute is `register_rest_route()`: the permission callback runs
// first, args is each argument's schema as JSON.
func RegisterRoute(ns, path string, methods []string, cb, permission uint32, args string) error {
	return check(rest.Register(rest.Route{
		Namespace: ns, Path: path, Methods: cm.ToList(methods),
		Callback: cb, Permission: permission, Args: args,
	}))
}

// Response is `new WP_REST_Response( $data, $status )`; data is JSON.
func Response(status int, data string) Value {
	return JSON(`{"status":` + strconv.Itoa(status) + `,"headers":{},"data":` + data + `}`)
}

// Get is a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	r := context.Get(name, cm.ToList(args))
	if e := r.Err(); e != nil {
		return Value{}, Why(*e)
	}
	return *r.OK(), nil
}

// GetText is Get of a function that answers a string.
func GetText(name string, args ...Value) (string, error) {
	v, err := Get(name, args...)
	return v.F3, err
}

// Is is a conditional tag such as `is_home()`; false when the host
// cannot answer it.
func Is(name string) bool {
	r := context.Conditional(name, cm.ToList([]Value{}))
	if r.Err() != nil {
		return false
	}
	return *r.OK()
}

// Can is `current_user_can()`.
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// CreateNonce is `wp_create_nonce()`.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// Now is `time()`.
func Now() (int64, error) {
	r := clock.Time()
	if e := r.Err(); e != nil {
		return 0, Why(*e)
	}
	return *r.OK(), nil
}

// Option is `get_option()` of an array option, as JSON; "" when the option
// is missing or not an array.
func Option(name string) (string, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	v := r.OK().Some()
	if v == nil || v.F0 != types.ValueKindJSON {
		return "", nil
	}
	return v.F3, nil
}

// UpdateOption is `update_option( $name, $value, true )` of a JSON object.
func UpdateOption(name, value string) error {
	return check(options.Update(name, JSON(value), cm.Some(true)))
}

// Asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Enqueue is `wp_enqueue_script()` or `wp_enqueue_style()` of a file in
// public/.
func Enqueue(kind assets.AssetKind, handle, src, version, placement string) error {
	a := assets.Asset{
		Kind: kind, Handle: handle, Src: src,
		Deps: cm.ToList([]string{}), Version: cm.Some(version), Placement: placement,
	}
	if err := check(assets.Register(a)); err != nil {
		return err
	}
	return check(assets.Enqueue(kind, handle))
}

// AddInline is `wp_add_inline_script()` or `wp_add_inline_style()`.
func AddInline(kind assets.AssetKind, handle, data string, before bool) error {
	return check(assets.AddInline(kind, handle, data, before))
}

// AddData is `wp_script_add_data()`.
func AddData(kind assets.AssetKind, handle, key, value string) error {
	return check(assets.AddData(kind, handle, key, value))
}

// Localize is `wp_localize_script()`; l10n is a JSON object.
func Localize(handle, name, l10n string) error {
	return check(assets.Localize(handle, name, l10n))
}

// ToValue is a value from the host as the settings read it; an array or
// object is known only as empty or not.
func ToValue(v Value) st.Value {
	switch v.F0 {
	case types.ValueKindBoolean:
		return st.BoolV(v.F1 != 0)
	case types.ValueKindInt:
		return st.IntV(v.F1)
	case types.ValueKindFloat:
		return st.FloatV(v.F2)
	case types.ValueKindText:
		return st.StrV(v.F3)
	case types.ValueKindJSON:
		return st.Value{K: st.Array, Empty: v.F3 == "[]" || v.F3 == "{}", Raw: v.F3}
	}
	return st.Value{}
}

// FromValue is a settings value for the host.
func FromValue(v st.Value) Value {
	switch v.K {
	case st.Bool:
		return Bool(v.B)
	case st.Int:
		return Value{F0: types.ValueKindInt, F1: v.I}
	case st.Float:
		return Value{F0: types.ValueKindFloat, F2: v.F}
	case st.String:
		return Text(v.S)
	case st.Array:
		return JSON(v.Raw)
	}
	return Null()
}
