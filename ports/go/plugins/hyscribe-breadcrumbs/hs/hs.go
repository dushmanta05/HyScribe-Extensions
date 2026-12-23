// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/admin"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/assets"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/auth"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/blocks"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/context"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/dates"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/guest"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/hooks"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/options"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/query"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/rest"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/rewrite"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/roles"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/superglobals"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/transients"
	"hyscribe-breadcrumbs/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// Kinds of a Value.
const (
	KindNull  = types.ValueKindNull
	KindBool  = types.ValueKindBoolean
	KindInt   = types.ValueKindInt
	KindFloat = types.ValueKindFloat
	KindText  = types.ValueKindText
	KindJSON  = types.ValueKindJSON
)

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init, Activate, Uninstall func() error
	Callbacks                 []Callback
}

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

func run(f func() error) unit {
	if f == nil {
		return result(nil)
	}
	return result(f())
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	guest.Exports.Init = func() unit { return run(p.Init) }
	guest.Exports.Activate = func() unit { return run(p.Activate) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return run(p.Uninstall) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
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

func answer[S, T any](r cm.Result[S, T, types.SdkError]) (T, error) {
	if e := r.Err(); e != nil {
		var zero T
		return zero, Why(*e)
	}
	return *r.OK(), nil
}

// AddFilter is add_filter().
func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// ApplyFilters is apply_filters() of a hook the plugin fires, over the
// other extensions' callbacks on it; ran is false when there are none.
// The plugin's own callbacks are never on its own hooks.
func ApplyFilters(hook string, value Value, args ...Value) (out Value, ran bool) {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return value, false
	}
	for _, link := range chain.F1.Slice() {
		step := link.Others()
		if step == nil {
			continue
		}
		ran = true
		next, err := answer(hooks.RunStep(chain.F0, *step, cm.ToList(append([]Value{value}, args...))))
		if err == nil {
			value = next
		}
	}
	return value, ran
}

// RegisterBlock is register_block_type() of a folder of the package with
// its block.json, rendered by cb.
func RegisterBlock(path string, cb uint32) error { return check(blocks.Register(path, cm.Some(cb))) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (v Value, ok bool) {
	o, err := answer(options.Get(name))
	if err != nil {
		return v, false
	}
	if some := o.Some(); some != nil {
		return *some, true
	}
	return v, false
}

func autoload(a string) cm.Option[bool] {
	switch a {
	case "yes":
		return cm.Some(true)
	case "no":
		return cm.Some(false)
	}
	return cm.None[bool]()
}

// UpdateOption is update_option( $name, $value, $autoload ), autoload
// "yes", "no" or "" for none: false when nothing changed.
func UpdateOption(name string, v Value, load string) bool {
	changed, err := answer(options.Update(name, v, autoload(load)))
	return err == nil && changed
}

// AddOption is add_option(), which leaves an option that exists as it is.
func AddOption(name string, v Value, load string) bool {
	added, err := answer(options.Add(name, v, autoload(load)))
	return err == nil && added
}

// DeleteOption is delete_option().
func DeleteOption(name string) error { return check(options.Delete(name)) }

// GetTransient is get_transient(): ok false for none.
func GetTransient(name string) (Value, bool) {
	o, err := answer(transients.Get(name, false))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// Is answers a conditional tag such as is_singular.
func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// QueryVar is get_query_var() of the request's query string.
func QueryVar(name string) (string, bool) {
	o := rewrite.QueryVar(name)
	if some := o.Some(); some != nil {
		return *some, true
	}
	return "", false
}

// DateFromGMT is get_date_from_gmt( $date, 'Y-m-d H:i:s' ).
func DateFromGMT(date string) string {
	local, err := answer(dates.DateFromGmt(date, "Y-m-d H:i:s"))
	if err != nil {
		return ""
	}
	return local
}

// Post is what get_post() answers of a post the plugin may read.
type Post = query.Post

// GetPost is get_post( $id ).
func GetPost(id int64) (Post, bool) {
	o, err := answer(query.GetPost(uint64(id)))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

// Posts is new WP_Query( $args ), args as JSON.
func Posts(args string) []Post {
	found, err := answer(query.Posts(args))
	if err != nil {
		return nil
	}
	return found.Posts.Slice()
}

// Server is $_SERVER[ $name ], "" when it is not set.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// PostJSON and GetJSON are wp_unslash( $_POST ) and $_GET as JSON.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

// Can is current_user_can() with its arguments.
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// CreateNonce is wp_create_nonce().
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// AddCap is get_role( $role )->add_cap( $cap ) when the role lacks it.
func AddCap(role, capability string) error {
	caps, err := answer(roles.Get(role))
	if err != nil {
		return err
	}
	if list := caps.Some(); list != nil {
		for _, c := range list.Slice() {
			if c.F0 == capability {
				return nil
			}
		}
		return check(roles.AddCap(role, capability, true))
	}
	return nil
}

// AddOptionsPage is add_options_page().
func AddOptionsPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("options-general.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// RegisterSetting is register_setting( $group, $name ) with no arguments.
func RegisterSetting(group, name string) error {
	return check(admin.RegisterSetting(group, name, "{}", cm.None[uint32]()))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) string {
	out, err := answer(admin.SettingsFields(group))
	if err != nil {
		return ""
	}
	return string(out.Slice())
}

// WPDie is wp_die() in a load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

// RegisterScript and RegisterStyle are wp_register_script( $handle, $src,
// $deps, $version, true ) and wp_register_style( $handle, $src, $deps,
// $version ), src a path in public/.
func RegisterScript(handle, src string, deps []string, version string) error {
	return check(assets.Register(assets.Asset{
		Kind: assets.AssetKindScript, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: "true",
	}))
}

func RegisterStyle(handle, src string, deps []string, version string) error {
	return check(assets.Register(assets.Asset{
		Kind: assets.AssetKindStyle, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: "all",
	}))
}

// EnqueueScript and EnqueueStyle are wp_enqueue_script() and
// wp_enqueue_style() of a registered handle.
func EnqueueScript(handle string) error {
	return check(assets.Enqueue(assets.AssetKindScript, handle))
}

func EnqueueStyle(handle string) error {
	return check(assets.Enqueue(assets.AssetKindStyle, handle))
}

// LocalizeScript is wp_localize_script(), l10n a JSON object.
func LocalizeScript(handle, name, l10n string) error {
	return check(assets.Localize(handle, name, l10n))
}

// RestError is new WP_Error( $code, $message, array( 'status' => $status ) ).
func RestError(code, message string, status int) Value {
	return JSON(`{"code":` + strconv.Quote(code) + `,"message":` + strconv.Quote(message) +
		`,"data":{"status":` + strconv.Itoa(status) + `}}`)
}

// RegisterRoute is register_rest_route() of one route.
func RegisterRoute(namespace, path string, methods []string, cb, permission uint32, args string) error {
	return check(rest.Register(rest.Route{
		Namespace: namespace, Path: path, Methods: cm.ToList(methods),
		Callback: cb, Permission: permission, Args: args,
	}))
}
