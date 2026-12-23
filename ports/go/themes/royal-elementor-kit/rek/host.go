// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

// Part is the kind of a template part function.
type Part uint8

const (
	Header Part = iota
	Footer
)

// Host is what the theme asks of HyScribe, by WordPress's names.
type Host interface {
	// Is is a conditional tag.
	Is(name string, args ...Value) (bool, error)
	// Print is a template tag that prints: the bytes PHP prints.
	Print(name string, args ...Value) (string, error)
	// Get is a template tag that answers a value.
	Get(name string, args ...Value) (Value, error)
	// Context is a function of the request (wp_get_theme and the other site facts).
	Context(name string, args ...Value) (Value, error)
	HavePosts() bool
	ThePost()
	// Part is get_header() or get_footer(): the file to render, "" for none.
	Part(kind Part, slug string) string
	// Option is get_option(): ok is false when the option does not exist.
	Option(name string) (v Value, ok bool, err error)
	// AddOption is add_option() with the default autoload.
	AddOption(name string, v Value) (bool, error)
	// Time is time(), the request's.
	Time() (int64, error)
	Translate(text, context string) string
	// AddSupport is add_theme_support(); args is JSON or "".
	AddSupport(feature, args string) error
	RegisterNavMenu(location, description string) error
	SetContentWidth(width uint32) error
	// EnqueueStyle is wp_enqueue_style() of a file of the theme.
	EnqueueStyle(handle, src, version string) error
	// EnqueueScript is wp_enqueue_script() of a registered handle.
	EnqueueScript(handle string) error
}
