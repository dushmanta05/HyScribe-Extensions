// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: the exports, the theme's callbacks and kd.Host.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"kadence/internal/hyscribe/sdk/assets"
	"kadence/internal/hyscribe/sdk/context"
	"kadence/internal/hyscribe/sdk/guest"
	"kadence/internal/hyscribe/sdk/hooks"
	"kadence/internal/hyscribe/sdk/i18n"
	"kadence/internal/hyscribe/sdk/options"
	"kadence/internal/hyscribe/sdk/template"
	themeguest "kadence/internal/hyscribe/sdk/theme-guest"
	themesetup "kadence/internal/hyscribe/sdk/theme-setup"
	"kadence/internal/hyscribe/sdk/types"
	"kadence/kd"
)

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the theme to the component's exports: init adds every hook
// of kd.Hooks by its index and lists kd.Files. Call it from init().
func Export() {
	kd.Bind(Host{})
	guest.Exports.Init = func() unit { return result(register()) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[types.Value]) cm.Result[guest.ValueShape, types.Value, string] {
		v, err := invoke(n, fromWIT(args.Slice()))
		if err != nil {
			return cm.Err[cm.Result[guest.ValueShape, types.Value, string]](err.Error())
		}
		return cm.OK[cm.Result[guest.ValueShape, types.Value, string]](toWIT(v))
	}
	themeguest.Exports.Render = func(file string) cm.Result[cm.List[uint8], cm.List[uint8], string] {
		out, err := kd.Render(file)
		if err != nil {
			return cm.Err[cm.Result[cm.List[uint8], cm.List[uint8], string]](err.Error())
		}
		return cm.OK[cm.Result[cm.List[uint8], cm.List[uint8], string]](cm.ToList([]byte(out)))
	}
}

func register() error {
	for i, h := range kd.Hooks {
		kind := hooks.HookKindAction
		if h.Filter {
			kind = hooks.HookKindFilter
		}
		if err := check(hooks.Add(h.Name, kind, uint32(i), h.Priority, h.Accepted)); err != nil {
			return errors.New(h.Name + ": " + err.Error())
		}
	}
	files := kd.Files()
	list := make([]themesetup.TemplateFile, len(files))
	for i, f := range files {
		list[i] = themesetup.TemplateFile{File: f, Name: cm.None[string](), PostTypes: cm.ToList([]string{})}
	}
	return check(themesetup.Templates(cm.ToList(list)))
}

func invoke(n uint32, args []kd.V) (kd.V, error) {
	if int(n) >= len(kd.Hooks) {
		return kd.V{}, errors.New("no callback " + strconv.Itoa(int(n)))
	}
	v := kd.Hooks[n].Fn(args)
	return v, kd.Err()
}

func toWIT(v kd.V) types.Value {
	switch v.K {
	case kd.Bool:
		return types.Value{F0: types.ValueKindBoolean, F1: v.I}
	case kd.Int:
		return types.Value{F0: types.ValueKindInt, F1: v.I}
	case kd.Float:
		return types.Value{F0: types.ValueKindFloat, F2: v.F}
	case kd.Str:
		return types.Value{F0: types.ValueKindText, F3: v.S}
	case kd.Arr:
		return types.Value{F0: types.ValueKindJSON, F3: kd.EncodeJSON(v)}
	}
	return types.Value{F0: types.ValueKindNull}
}

func from(v types.Value) kd.V {
	switch v.F0 {
	case types.ValueKindBoolean:
		return kd.B(v.F1 != 0)
	case types.ValueKindInt:
		return kd.I(v.F1)
	case types.ValueKindFloat:
		return kd.F(v.F2)
	case types.ValueKindText:
		return kd.S(v.F3)
	case types.ValueKindJSON:
		d, _ := kd.DecodeJSON(v.F3)
		return d
	}
	return kd.V{}
}

func fromWIT(values []types.Value) []kd.V {
	out := make([]kd.V, len(values))
	for i, v := range values {
		out[i] = from(v)
	}
	return out
}

func list(values []kd.V) cm.List[types.Value] {
	out := make([]types.Value, len(values))
	for i, v := range values {
		out[i] = toWIT(v)
	}
	return cm.ToList(out)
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

// Host is kd.Host over the SDK.
type Host struct{}

// run is the chain of a hook: the theme's own callbacks here, every other
// run by the host. A filter answers the value, an action what it printed.
func run(hook string, args []kd.V, filter bool) (kd.V, string) {
	r := hooks.Chain(hook)
	ok := r.OK()
	if ok == nil {
		if len(args) > 0 {
			return args[0], ""
		}
		return kd.V{}, ""
	}
	token := ok.F0
	var printed string
	for _, link := range ok.F1.Slice() {
		var answer *kd.V
		if mine := link.Mine(); mine != nil {
			if int(*mine) < len(kd.Hooks) {
				h := kd.Hooks[*mine]
				given := args
				if int(h.Accepted) < len(given) {
					given = given[:h.Accepted]
				}
				v := h.Fn(append([]kd.V(nil), given...))
				answer = &v
			}
		} else if step := link.Others(); step != nil {
			r := hooks.RunStep(token, *step, list(args))
			if v := r.OK(); v != nil {
				x := from(*v)
				answer = &x
			}
		}
		if answer == nil {
			continue
		}
		if filter && len(args) > 0 {
			args[0] = *answer
		} else if !filter && answer.K == kd.Str {
			printed += answer.S
		}
	}
	if len(args) > 0 {
		return args[0], printed
	}
	return kd.V{}, printed
}

func (Host) Filter(hook string, value kd.V, args ...kd.V) kd.V {
	v, _ := run(hook, append([]kd.V{value}, args...), true)
	return v
}

func (Host) Do(hook string, args ...kd.V) string {
	_, out := run(hook, args, false)
	return out
}

func (Host) Is(name string, args ...kd.V) (bool, error) {
	r := template.Conditional(name, list(args))
	if e := r.Err(); e != nil {
		return false, Why(*e)
	}
	return *r.OK(), nil
}

func (Host) Print(name string, args ...kd.V) (string, error) {
	r := template.Print(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v.String(), err
			}
		}
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}

func (Host) Get(name string, args ...kd.V) (kd.V, error) {
	r := template.Get(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v, err
			}
		}
		return kd.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) Context(name string, args ...kd.V) (kd.V, error) {
	r := context.Get(name, list(args))
	if e := r.Err(); e != nil {
		return kd.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) HavePosts() bool { return template.HavePosts() }
func (Host) ThePost()        { template.ThePost() }
func (Host) RewindPosts()    { template.RewindPosts() }
func (Host) ResetPostdata()  { template.ResetPostdata() }

func (Host) Part(kind kd.Part, slug, name string, args kd.V) string {
	wit := template.PartKindTemplatePart
	switch kind {
	case kd.Header:
		wit = template.PartKindHeader
	case kd.Footer:
		wit = template.PartKindFooter
	case kd.Sidebar:
		wit = template.PartKindSidebar
	}
	given := []types.Value{}
	if args.Len() > 0 {
		given = append(given, toWIT(args))
	}
	found := template.Part(wit, slug, option(name), cm.ToList(given))
	if s := found.Some(); s != nil {
		return *s
	}
	return ""
}

func (Host) Option(name string) (kd.V, bool, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return kd.V{}, false, Why(*e)
	}
	if some := r.OK().Some(); some != nil {
		return from(*some), true, nil
	}
	return kd.V{}, false, nil
}

func (Host) UpdateOption(name string, v kd.V) error {
	return check(options.Update(name, toWIT(v), cm.None[bool]()))
}

func option(s string) cm.Option[string] {
	if s == "" {
		return cm.None[string]()
	}
	return cm.Some(s)
}

func (Host) Translate(text, ctx string) string { return i18n.Translate(text, option(ctx)) }

func (Host) Plural(single, plural string, n int64, ctx string) string {
	return i18n.TranslatePlural(single, plural, uint64(max(n, 0)), option(ctx))
}

func (Host) AddSupport(feature string, args ...kd.V) error {
	return check(themesetup.AddSupport(feature, list(args)))
}

func (Host) RegisterNavMenus(locations [][2]string) error {
	return check(themesetup.RegisterNavMenus(cm.ToList(locations)))
}

func (Host) RegisterSidebar(args kd.V) (string, error) {
	r := themesetup.RegisterSidebar(kd.EncodeJSON(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return *r.OK(), nil
}

func (Host) AddImageSize(name string, width, height uint32, crop kd.V) error {
	return check(themesetup.AddImageSize(name, width, height, toWIT(crop)))
}

func (Host) AddEditorStyle(files ...string) error {
	return check(themesetup.AddEditorStyle(cm.ToList(files)))
}

func (Host) SetContentWidth(width uint32) error { return check(themesetup.SetContentWidth(width)) }

func kind(script bool) assets.AssetKind {
	if script {
		return assets.AssetKindScript
	}
	return assets.AssetKindStyle
}

func (Host) Register(a kd.Asset) error {
	deps := a.Deps
	if deps == nil {
		deps = []string{}
	}
	placement := a.Placement
	if a.Script && placement == "1" {
		// The host reads a script's in_footer as true or false, where PHP stores its group 1.
		placement = "true"
	}
	return check(assets.Register(assets.Asset{
		Kind: kind(a.Script), Handle: a.Handle, Src: a.Src, Deps: cm.ToList(deps),
		Version: option(a.Version), Placement: placement,
	}))
}

func (Host) Enqueue(script bool, handle string) error {
	return check(assets.Enqueue(kind(script), handle))
}

func (Host) AddInline(script bool, handle, data string, before bool) error {
	return check(assets.AddInline(kind(script), handle, data, before))
}

func (Host) AddData(script bool, handle, key, value string) error {
	return check(assets.AddData(kind(script), handle, key, value))
}

func (Host) Localize(handle, name string, l10n kd.V) error {
	return check(assets.Localize(handle, name, kd.EncodeJSON(l10n)))
}
