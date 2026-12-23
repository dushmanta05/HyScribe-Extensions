// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

// Version is HELLO_BIZ_ELEMENTOR_VERSION.
const Version = "1.2.2"

// VersionOption is Module::HELLO_BIZ_THEME_VERSION_OPTION.
const VersionOption = "hello_biz_theme_version"

// EscHTMLTranslated is esc_html__( $text, 'hello-biz' ).
func EscHTMLTranslated(h Host, text string) string { return EscHTML(h.Translate(text, "")) }

// ContentWidth is Module::content_width(), on after_setup_theme at 0.
func ContentWidth(h Host) error {
	width := PHPInt(h.Filter("hello-plus-theme/content_width", I(800)))
	if width < 0 || width > 1<<32-1 {
		width = 0
	}
	return h.SetContentWidth(uint32(width))
}

// Setup is Theme_Support::setup(), on after_setup_theme.
func Setup(h Host) error {
	admin, err := h.Is("is_admin")
	if err != nil {
		return err
	}
	if admin {
		if err := updateVersion(h); err != nil {
			return err
		}
	}
	if Truthy(h.Filter("hello-plus-theme/register_menus", B(true))) {
		if err := h.RegisterNavMenu("menu-1", EscHTMLTranslated(h, "Header")); err != nil {
			return err
		}
		if err := h.RegisterNavMenu("menu-2", EscHTMLTranslated(h, "Footer")); err != nil {
			return err
		}
	}
	// add_post_type_support( 'page', 'excerpt' ) has no SDK call; the filter still runs.
	h.Filter("hello-plus-theme/post_type_support", B(true))
	if !Truthy(h.Filter("hello-plus-theme/add_theme_support", B(true))) {
		return nil
	}
	supports := [][2]string{
		{"post-thumbnails", ""},
		{"automatic-feed-links", ""},
		{"title-tag", ""},
		{"html5", `["search-form","comment-form","comment-list","gallery","caption","script","style","navigation-widgets"]`},
		{"custom-logo", `{"height":100,"width":350,"flex-height":true,"flex-width":true}`},
		// add_editor_style() with a file path that never resolves in PHP: only its support.
		{"editor-style", ""},
		{"align-wide", ""},
		{"editor-styles", ""},
	}
	if Truthy(h.Filter("hello-plus-theme/add_woocommerce_support", B(true))) {
		supports = append(supports, [][2]string{
			{"woocommerce", ""},
			{"wc-product-gallery-zoom", ""},
			{"wc-product-gallery-lightbox", ""},
			{"wc-product-gallery-slider", ""},
		}...)
	}
	for _, s := range supports {
		if err := h.AddSupport(s[0], s[1]); err != nil {
			return err
		}
	}
	return nil
}

// updateVersion is maybe_update_theme_version_in_db().
func updateVersion(h Host) error {
	stored, _, err := h.Option(VersionOption)
	if err != nil {
		return err
	}
	if !Truthy(stored) || VersionCompare(PHPString(stored), Version) < 0 {
		return h.UpdateOption(VersionOption, T(Version))
	}
	return nil
}

// Styles is Module::scripts_styles(), on wp_enqueue_scripts.
func Styles(h Host) error {
	hide, err := settingOn(h, "hello_theme")
	if err != nil {
		return err
	}
	if !hide {
		if err := h.EnqueueStyle("hello-biz", "assets/css/theme.css", Version); err != nil {
			return err
		}
	}
	show, err := DisplayHeaderFooter(h)
	if err != nil || !show {
		return err
	}
	return h.EnqueueStyle("hello-biz-header-footer", "assets/css/header-footer.css", Version)
}

// Description is Theme_Support::add_description_meta_tag(), on wp_head: what it prints.
func Description(h Host) (string, error) {
	hide, err := settingOn(h, "description_meta_tag")
	if err != nil || hide {
		return "", err
	}
	singular, err := h.Is("is_singular")
	if err != nil || !singular {
		return "", err
	}
	id, err := h.Get("get_queried_object_id")
	if err != nil {
		return "", err
	}
	excerpt, err := h.Print("get_post_field", T("post_excerpt"), id)
	if err != nil || excerpt == "" || excerpt == "0" {
		return "", err
	}
	stripped, err := h.Print("wp_strip_all_tags", T(excerpt))
	if err != nil {
		return "", err
	}
	return `<meta name="description" content="` + EscHTML(stripped) + "\">\n", nil
}

// BodyClass is the notifications package's body_class filter.
func BodyClass(classes Value) Value {
	if classes.Kind == JSON {
		classes.S = appendText(classes.S, "ehbiz-default")
	}
	return classes
}

// DisplayFilter is Module::display_header_footer_filter(), on the
// display-default-header and display-default-footer filters.
func DisplayFilter(h Host, display Value) (Value, error) {
	show, err := DisplayHeaderFooter(h)
	return B(show && Truthy(display)), err
}
