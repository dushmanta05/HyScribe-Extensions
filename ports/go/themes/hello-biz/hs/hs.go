// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: the exports, one table of callbacks, and biz.Host.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hello-biz/biz"
	"hello-biz/internal/hyscribe/sdk/assets"
	"hello-biz/internal/hyscribe/sdk/context"
	"hello-biz/internal/hyscribe/sdk/guest"
	"hello-biz/internal/hyscribe/sdk/hooks"
	"hello-biz/internal/hyscribe/sdk/i18n"
	"hello-biz/internal/hyscribe/sdk/options"
	"hello-biz/internal/hyscribe/sdk/template"
	themeguest "hello-biz/internal/hyscribe/sdk/theme-guest"
	themesetup "hello-biz/internal/hyscribe/sdk/theme-setup"
	"hello-biz/internal/hyscribe/sdk/types"
)

// Callback is a function the host may call back, by its number.
type Callback func(args []biz.Value) (biz.Value, error)

// Theme is what the component exports. Callbacks is indexed by the numbers
// given to AddAction and AddFilter, so it is the same in every instance: a
// fresh instance serves each request and never runs Init again.
type Theme struct {
	Init      func() error
	Callbacks []Callback
	Render    func(file string) (string, error)
}

var callbacks []Callback

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the theme to the component's exports. Call it from init().
func Export(t Theme) {
	callbacks = t.Callbacks
	guest.Exports.Init = func() unit { return result(t.Init()) }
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
		out, err := t.Render(file)
		if err != nil {
			return cm.Err[cm.Result[cm.List[uint8], cm.List[uint8], string]](err.Error())
		}
		return cm.OK[cm.Result[cm.List[uint8], cm.List[uint8], string]](cm.ToList([]byte(out)))
	}
}

func invoke(n uint32, args []biz.Value) (biz.Value, error) {
	if int(n) >= len(callbacks) {
		return biz.Value{}, errors.New("no callback " + strconv.Itoa(int(n)))
	}
	return callbacks[n](args)
}

func toWIT(v biz.Value) types.Value {
	return types.Value{F0: types.ValueKind(v.Kind), F1: v.N, F2: v.F, F3: v.S}
}

func fromWIT(values []types.Value) []biz.Value {
	out := make([]biz.Value, len(values))
	for i, v := range values {
		out[i] = biz.Value{Kind: biz.Kind(v.F0), N: v.F1, F: v.F2, S: v.F3}
	}
	return out
}

func list(values []biz.Value) cm.List[types.Value] {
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

// AddFilter is add_filter().
func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// ListTemplates tells the host the theme's template files, in init.
func ListTemplates(files []string) error {
	list := make([]themesetup.TemplateFile, len(files))
	for i, f := range files {
		list[i] = themesetup.TemplateFile{File: f, Name: cm.None[string](), PostTypes: cm.ToList([]string{})}
	}
	return check(themesetup.Templates(cm.ToList(list)))
}

// Host is biz.Host over the SDK.
type Host struct{}

// run is the chain of a hook: the theme's own callbacks here, every other run by the host.
func run(hook string, args []biz.Value, filter bool) []biz.Value {
	r := hooks.Chain(hook)
	ok := r.OK()
	if ok == nil {
		return args
	}
	token := ok.F0
	for _, link := range ok.F1.Slice() {
		var answer *biz.Value
		if mine := link.Mine(); mine != nil {
			if v, err := invoke(*mine, args); err == nil {
				answer = &v
			}
		} else if step := link.Others(); step != nil {
			r := hooks.RunStep(token, *step, list(args))
			if v := r.OK(); v != nil {
				answer = &fromWIT([]types.Value{*v})[0]
			}
		}
		if answer != nil && filter && len(args) > 0 {
			args[0] = *answer
		}
	}
	return args
}

func (Host) Filter(hook string, v biz.Value, args ...biz.Value) biz.Value {
	return run(hook, append([]biz.Value{v}, args...), true)[0]
}

func (Host) Fire(hook string) { run(hook, nil, false) }

func (Host) Is(name string, args ...biz.Value) (bool, error) {
	r := template.Conditional(name, list(args))
	if e := r.Err(); e != nil {
		return false, Why(*e)
	}
	return *r.OK(), nil
}

func (Host) Print(name string, args ...biz.Value) (string, error) {
	r := template.Print(name, list(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}

func (Host) Get(name string, args ...biz.Value) (biz.Value, error) {
	r := template.Get(name, list(args))
	if e := r.Err(); e != nil {
		return biz.Value{}, Why(*e)
	}
	return fromWIT([]types.Value{*r.OK()})[0], nil
}

func (Host) Context(name string, args ...biz.Value) (biz.Value, error) {
	r := context.Get(name, list(args))
	if e := r.Err(); e != nil {
		return biz.Value{}, Why(*e)
	}
	return fromWIT([]types.Value{*r.OK()})[0], nil
}

func (Host) HavePosts() bool { return template.HavePosts() }
func (Host) ThePost()        { template.ThePost() }
func (Host) RewindPosts()    { template.RewindPosts() }

func (Host) Part(kind biz.Part, slug string) string {
	wit := template.PartKindTemplatePart
	switch kind {
	case biz.Header:
		wit = template.PartKindHeader
	case biz.Footer:
		wit = template.PartKindFooter
	}
	found := template.Part(wit, slug, cm.None[string](), cm.ToList([]types.Value{}))
	if s := found.Some(); s != nil {
		return *s
	}
	return ""
}

func (Host) Option(name string) (biz.Value, bool, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return biz.Value{}, false, Why(*e)
	}
	if some := r.OK().Some(); some != nil {
		return fromWIT([]types.Value{*some})[0], true, nil
	}
	return biz.Value{}, false, nil
}

func (Host) UpdateOption(name string, v biz.Value) error {
	return check(options.Update(name, toWIT(v), cm.None[bool]()))
}

func option(s string) cm.Option[string] {
	if s == "" {
		return cm.None[string]()
	}
	return cm.Some(s)
}

func (Host) Translate(text, ctx string) string { return i18n.Translate(text, option(ctx)) }

func (Host) Plural(single, plural string, n uint64, ctx string) string {
	return i18n.TranslatePlural(single, plural, n, option(ctx))
}

func (Host) AddSupport(feature, args string) error {
	var values []types.Value
	if args != "" {
		values = []types.Value{toWIT(biz.J(args))}
	}
	return check(themesetup.AddSupport(feature, cm.ToList(values)))
}

func (Host) RegisterNavMenu(location, description string) error {
	return check(themesetup.RegisterNavMenus(cm.ToList([][2]string{{location, description}})))
}

func (Host) SetContentWidth(width uint32) error { return check(themesetup.SetContentWidth(width)) }

func (Host) EnqueueStyle(handle, src, version string) error {
	a := assets.Asset{
		Kind: assets.AssetKindStyle, Handle: handle, Src: src,
		Deps: cm.ToList([]string{}), Version: cm.Some(version), Placement: "all",
	}
	if err := check(assets.Register(a)); err != nil {
		return err
	}
	return check(assets.Enqueue(assets.AssetKindStyle, handle))
}

func (Host) EnqueueScript(handle string) error {
	return check(assets.Enqueue(assets.AssetKindScript, handle))
}
