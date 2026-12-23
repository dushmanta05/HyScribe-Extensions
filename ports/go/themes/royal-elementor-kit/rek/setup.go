// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

// Slug is the theme's folder and text domain.
const Slug = "royal-elementor-kit"

// StyleVersion is the version functions.php enqueues style.css with.
const StyleVersion = "1.0"

// ActivationOption is the option rek_activation_time() adds.
const ActivationOption = "rek_activation_time"

// tr is __( $text, 'royal-elementor-kit' ).
func tr(h Host, text string) string { return h.Translate(text, "") }

// escTr is esc_html__( $text, 'royal-elementor-kit' ).
func escTr(h Host, text string) string { return EscHTML(tr(h, text)) }

// Setup is royal_elementor_kit_setup(), on after_setup_theme.
func Setup(h Host) error {
	supports := [][2]string{
		{"automatic-feed-links", ""},
		{"title-tag", ""},
		{"post-thumbnails", ""},
		{"custom-logo", `{"height":100,"width":350,"flex-height":true,"flex-width":true}`},
		{"custom-header", ""},
		{"custom-background", `{"default-color":""}`},
	}
	for _, s := range supports {
		if err := h.AddSupport(s[0], s[1]); err != nil {
			return err
		}
	}
	if err := h.SetContentWidth(960); err != nil {
		return err
	}
	if err := h.RegisterNavMenu("main", tr(h, "Main Menu")); err != nil {
		return err
	}
	supports = [][2]string{
		{"html5", `["comment-form","comment-list","gallery","caption"]`},
		{"responsive-embeds", ""},
		{"align-wide", ""},
		{"woocommerce", ""},
		{"wc-product-gallery-zoom", ""},
		{"wc-product-gallery-lightbox", ""},
		{"wc-product-gallery-slider", ""},
	}
	for _, s := range supports {
		if err := h.AddSupport(s[0], s[1]); err != nil {
			return err
		}
	}
	return nil
}

// Activation is rek_activation_time(), on after_setup_theme and
// after_switch_theme: the time the theme was first loaded, kept once.
func Activation(h Host) error {
	_, ok, err := h.Option(ActivationOption)
	if err != nil || ok {
		return err
	}
	now, err := h.Time()
	if err != nil {
		return err
	}
	_, err = h.AddOption(ActivationOption, I(now))
	return err
}

// Styles is royal_elementor_kit_scripts(), on wp_enqueue_scripts.
func Styles(h Host) error {
	if err := h.EnqueueStyle(Slug+"-style", "style.css", StyleVersion); err != nil {
		return err
	}
	for _, name := range []string{"is_singular", "comments_open"} {
		if yes, err := h.Is(name); err != nil || !yes {
			return err
		}
	}
	threaded, _, err := h.Option("thread_comments")
	if err != nil || !Truthy(threaded) {
		return err
	}
	return h.EnqueueScript("comment-reply")
}
