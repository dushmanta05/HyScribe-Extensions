// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

import (
	"errors"
	"strings"
	"testing"
)

var errBoom = errors.New("failed: boom")

// failing is a fake whose n-th host call that can fail does.
type failing struct {
	*fake
	n, calls int
}

func (h *failing) tick() bool {
	h.calls++
	return h.calls-1 == h.n
}

func (h *failing) Is(name string, args ...Value) (bool, error) {
	if h.tick() {
		return false, errBoom
	}
	return h.fake.Is(name, args...)
}

func (h *failing) Print(name string, args ...Value) (string, error) {
	if h.tick() {
		return "", errBoom
	}
	return h.fake.Print(name, args...)
}

func (h *failing) Get(name string, args ...Value) (Value, error) {
	if h.tick() {
		return Value{}, errBoom
	}
	return h.fake.Get(name, args...)
}

func (h *failing) Context(name string, args ...Value) (Value, error) {
	if h.tick() {
		return Value{}, errBoom
	}
	return h.fake.Context(name, args...)
}

func (h *failing) Option(name string) (Value, bool, error) {
	if h.tick() {
		return Value{}, false, errBoom
	}
	return h.fake.Option(name)
}

func (h *failing) AddOption(name string, v Value) (bool, error) {
	if h.tick() {
		return false, errBoom
	}
	return h.fake.AddOption(name, v)
}

func (h *failing) Time() (int64, error) {
	if h.tick() {
		return 0, errBoom
	}
	return h.fake.Time()
}

func (h *failing) AddSupport(feature, args string) error {
	if h.tick() {
		return errBoom
	}
	return h.fake.AddSupport(feature, args)
}

func (h *failing) RegisterNavMenu(location, description string) error {
	if h.tick() {
		return errBoom
	}
	return h.fake.RegisterNavMenu(location, description)
}

func (h *failing) SetContentWidth(width uint32) error {
	if h.tick() {
		return errBoom
	}
	return h.fake.SetContentWidth(width)
}

func (h *failing) EnqueueStyle(handle, src, version string) error {
	if h.tick() {
		return errBoom
	}
	return h.fake.EnqueueStyle(handle, src, version)
}

func (h *failing) EnqueueScript(handle string) error {
	if h.tick() {
		return errBoom
	}
	return h.fake.EnqueueScript(handle)
}

// Every failed host call stops the page or hook with that error, and a
// template tag's is named.
func TestHostErrorsStop(t *testing.T) {
	picked := map[string]bool{}
	for _, g := range goldens(t) {
		kind := g.fixture + " " + g.variant + " " + g.facts.Template
		if picked[kind] {
			continue
		}
		picked[kind] = true
		steps := map[string]func(Host) error{
			"render":     func(h Host) error { _, err := Render(h, g.facts.Template); return err },
			"Setup":      Setup,
			"Styles":     Styles,
			"Activation": Activation,
		}
		for name, step := range steps {
			for n := 0; ; n++ {
				f := newFake(t, &g.facts)
				if name == "Activation" {
					f.f = &facts{}
				}
				h := &failing{fake: f, n: n}
				err := step(h)
				if h.calls <= n {
					if err != nil {
						t.Fatalf("%s %s: %v with no failure", g, name, err)
					}
					break
				}
				if !errors.Is(err, errBoom) {
					t.Fatalf("%s %s: call %d failed, got %v (calls %v)", g, name, n, err, f.calls)
				}
				var tag tagError
				if errors.As(err, &tag) && !strings.HasPrefix(err.Error(), tag.name+": ") {
					t.Fatalf("%s %s: %q", g, name, err)
				}
			}
		}
	}
}
