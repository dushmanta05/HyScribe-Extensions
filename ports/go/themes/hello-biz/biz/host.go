// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

// Part is the kind of a template part function.
type Part uint8

const (
	Header Part = iota
	Footer
	TemplatePart
)

// Host is what the theme asks of HyScribe, by WordPress's names.
type Host interface {
	// Filter is apply_filters(), with the theme's own callbacks among the others.
	Filter(hook string, v Value, args ...Value) Value
	// Fire is do_action().
	Fire(hook string)
	// Is is a conditional tag.
	Is(name string, args ...Value) (bool, error)
	// Print is a template tag that prints: the bytes PHP prints.
	Print(name string, args ...Value) (string, error)
	// Get is a template tag that answers a value.
	Get(name string, args ...Value) (Value, error)
	// Context is a function of the request (wp_kses and the other text helpers).
	Context(name string, args ...Value) (Value, error)
	HavePosts() bool
	ThePost()
	RewindPosts()
	// Part is get_header(), get_footer() or get_template_part(): the file to render, "" for none.
	Part(kind Part, slug string) string
	// Option is get_option(): ok is false when the option does not exist.
	Option(name string) (v Value, ok bool, err error)
	UpdateOption(name string, v Value) error
	Translate(text, context string) string
	Plural(single, plural string, n uint64, context string) string
	// AddSupport is add_theme_support(); args is JSON or "".
	AddSupport(feature, args string) error
	RegisterNavMenu(location, description string) error
	SetContentWidth(width uint32) error
	// EnqueueStyle is wp_enqueue_style() of a file of the theme.
	EnqueueStyle(handle, src, version string) error
	// EnqueueScript is wp_enqueue_script() of a registered handle.
	EnqueueScript(handle string) error
}
