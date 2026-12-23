// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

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

// Get leaves found_posts alone: its failure on one page is answered by counting the loop.
func (h *failing) Get(name string, args ...Value) (Value, error) {
	if name != "found_posts" && h.tick() {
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
	steps := map[string]func(Host) error{
		"index.php":    func(h Host) error { _, err := Render(h, "index.php"); return err },
		"Setup":        Setup,
		"Styles":       Styles,
		"ContentWidth": ContentWidth,
		"Description":  func(h Host) error { _, err := Description(h); return err },
	}
	picked := map[string]bool{}
	for _, g := range goldens(t) {
		kind := g.fixture + " " + g.variant + " " + strings.SplitN(g.url, "=", 2)[0]
		if picked[kind] {
			continue
		}
		picked[kind] = true
		for name, step := range steps {
			for n := 0; ; n++ {
				h := &failing{fake: newFake(t, &g.facts), n: n}
				err := step(h)
				if h.calls <= n {
					if err != nil {
						t.Fatalf("%s %s: %v with no failure", g, name, err)
					}
					break
				}
				if !errors.Is(err, errBoom) {
					t.Fatalf("%s %s: call %d failed, got %v", g, name, n, err)
				}
				var tag tagError
				if errors.As(err, &tag) && !strings.HasPrefix(err.Error(), tag.name+": ") {
					t.Fatalf("%s %s: %q", g, name, err)
				}
			}
		}
	}
}
