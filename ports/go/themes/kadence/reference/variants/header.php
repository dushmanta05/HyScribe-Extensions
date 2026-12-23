<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The header and footer builder's settings, as the Customizer stores
// them. The menu term ids are the Theme Test Data's (Testing Menu 183,
// Short 182, All Pages 179); the default install has none, so its pages
// show the fallback menus. Attachments 1027 (with alt text) and 1692 are
// the Theme Test Data's.

$kd_menus   = array(
	'primary'   => 183,
	'secondary' => 182,
	'mobile'    => 179,
	'footer'    => 182,
);
$kd_empty_d = array(
	'top'    => array( 'top_left' => array(), 'top_left_center' => array(), 'top_center' => array(), 'top_right_center' => array(), 'top_right' => array() ),
	'main'   => array( 'main_left' => array(), 'main_left_center' => array(), 'main_center' => array(), 'main_right_center' => array(), 'main_right' => array() ),
	'bottom' => array( 'bottom_left' => array(), 'bottom_left_center' => array(), 'bottom_center' => array(), 'bottom_right_center' => array(), 'bottom_right' => array() ),
);
$kd_social  = array(
	'items' => array(
		array( 'id' => 'facebook', 'enabled' => true, 'source' => 'icon', 'url' => '', 'imageid' => '', 'width' => 24, 'icon' => 'facebook', 'label' => 'Facebook' ),
		array( 'id' => 'twitter', 'enabled' => false, 'source' => 'icon', 'url' => '', 'imageid' => '', 'width' => 24, 'icon' => 'twitterAlt2', 'label' => 'X' ),
		array( 'id' => 'instagram', 'enabled' => true, 'source' => 'icon', 'url' => '', 'imageid' => '', 'width' => 24, 'icon' => 'instagramAlt', 'label' => 'Instagram' ),
		array( 'id' => 'phone', 'enabled' => true, 'source' => 'icon', 'url' => '', 'imageid' => '', 'width' => 24, 'icon' => 'phoneAlt', 'label' => 'Phone' ),
		array( 'id' => 'email', 'enabled' => true, 'source' => 'icon', 'url' => '', 'imageid' => '', 'width' => 24, 'icon' => 'email', 'label' => 'Email' ),
		array( 'id' => 'custom1', 'enabled' => true, 'source' => 'image', 'url' => 'https://example.com/icon.png', 'imageid' => '', 'width' => 30, 'icon' => '', 'label' => 'Custom 1' ),
		array( 'id' => 'custom2', 'enabled' => true, 'source' => 'image', 'url' => '', 'imageid' => 1692, 'width' => 20, 'icon' => '', 'label' => 'Custom 2' ),
		array( 'id' => 'custom3', 'enabled' => true, 'source' => 'svg', 'url' => '', 'imageid' => '', 'width' => 18, 'icon' => '', 'svg' => '<svg viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>', 'label' => 'Custom 3' ),
	),
);

return array(
	// Items in every row and column of both builders.
	'hdr-rows'      => array(
		'mods' => array(
			'nav_menu_locations'   => $kd_menus,
			'header_desktop_items' => array(
				'top'    => array( 'top_left' => array( 'html' ), 'top_left_center' => array( 'button' ), 'top_center' => array( 'social' ), 'top_right_center' => array( 'search' ), 'top_right' => array( 'navigation-2' ) ),
				'main'   => array( 'main_left' => array( 'logo' ), 'main_left_center' => array(), 'main_center' => array( 'navigation' ), 'main_right_center' => array(), 'main_right' => array( 'search' ) ),
				'bottom' => array( 'bottom_left' => array(), 'bottom_left_center' => array(), 'bottom_center' => array( 'html' ), 'bottom_right_center' => array(), 'bottom_right' => array() ),
			),
			'header_mobile_items'  => array(
				'popup'  => array( 'popup_content' => array( 'mobile-navigation', 'mobile-html', 'mobile-button', 'mobile-social' ) ),
				'top'    => array( 'top_left' => array( 'mobile-html' ), 'top_center' => array(), 'top_right' => array( 'mobile-social' ) ),
				'main'   => array( 'main_left' => array( 'mobile-logo' ), 'main_center' => array( 'search' ), 'main_right' => array( 'popup-toggle' ) ),
				'bottom' => array( 'bottom_left' => array(), 'bottom_center' => array( 'mobile-button' ), 'bottom_right' => array() ),
			),
			'header_top_layout'    => array( 'mobile' => '', 'tablet' => 'contained', 'desktop' => 'fullwidth' ),
			'header_main_layout'   => array( 'mobile' => 'fullwidth', 'tablet' => '', 'desktop' => 'contained' ),
			'header_bottom_layout' => array( 'mobile' => '', 'tablet' => '', 'desktop' => 'standard' ),
		),
	),
	// Navigation in every location, with its styles and dropdowns.
	'hdr-menus'     => array(
		'mods' => array(
			'nav_menu_locations'               => $kd_menus,
			'header_desktop_items'             => array_merge( $kd_empty_d, array( 'main' => array( 'main_left' => array( 'logo' ), 'main_left_center' => array(), 'main_center' => array(), 'main_right_center' => array(), 'main_right' => array( 'navigation', 'navigation-2' ) ) ) ),
			'primary_navigation_style'         => 'underline',
			'primary_navigation_open_type'     => 'click',
			'primary_navigation_stretch'       => true,
			'primary_navigation_fill_stretch'  => true,
			'secondary_navigation_style'       => 'fullheight',
			'secondary_navigation_stretch'     => true,
			'dropdown_navigation_reveal'       => 'fade-down',
			'mobile_navigation_collapse'       => false,
			'mobile_navigation_parent_toggle'  => true,
			'mobile_navigation_stretch'        => true,
			'footer_items'                     => array(
				'top'    => array( 'top_1' => array(), 'top_2' => array(), 'top_3' => array(), 'top_4' => array(), 'top_5' => array() ),
				'middle' => array( 'middle_1' => array( 'footer-navigation' ), 'middle_2' => array(), 'middle_3' => array(), 'middle_4' => array(), 'middle_5' => array() ),
				'bottom' => array( 'bottom_1' => array( 'footer-html' ), 'bottom_2' => array(), 'bottom_3' => array(), 'bottom_4' => array(), 'bottom_5' => array() ),
			),
			'footer_middle_columns'            => '1',
			'footer_navigation_stretch'        => true,
			'footer_navigation_align'          => array( 'mobile' => 'center', 'tablet' => '', 'desktop' => 'right' ),
			'footer_navigation_vertical_align' => array( 'mobile' => '', 'tablet' => 'middle', 'desktop' => 'top' ),
		),
	),
	// The primary menu alone also serves the drawer, with its toggles.
	'hdr-primary'   => array(
		'mods' => array(
			'nav_menu_locations' => array( 'primary' => 183 ),
		),
	),
	// A custom logo with the title and tagline, stacked.
	'hdr-logo'      => array(
		'mods'    => array(
			'custom_logo'          => 1027,
			'logo_layout'          => array(
				'include' => array( 'mobile' => 'logo', 'tablet' => 'logo_title', 'desktop' => 'logo_title_tagline' ),
				'layout'  => array( 'mobile' => '', 'tablet' => 'title_logo', 'desktop' => 'top_logo_title' ),
			),
			'header_sticky'        => 'main',
			'header_sticky_custom_logo' => true,
			'header_sticky_logo'   => 1692,
		),
		'options' => array( 'blogdescription' => 'A tagline & more' ),
	),
	// The tagline above the logo, and the logo alone on tablets.
	'hdr-logo-tag'  => array(
		'mods'    => array(
			'custom_logo' => 1692,
			'logo_layout' => array(
				'include' => array( 'mobile' => 'title_tagline', 'tablet' => 'logo', 'desktop' => 'logo_title_tagline' ),
				'layout'  => array( 'mobile' => 'top_title_logo_tag', 'tablet' => 'standard', 'desktop' => 'top_title_logo_tag' ),
			),
		),
		'options' => array( 'blogdescription' => 'Tagline' ),
	),
	// The title alone, reversed, and the logo icon.
	'hdr-title'     => array(
		'mods' => array(
			'use_logo_icon' => true,
			'logo_icon'     => 'custom',
			'logo_icon_custom' => '<svg viewBox="0 0 4 4"><rect width="4" height="4"/></svg>',
			'logo_layout'   => array(
				'include' => array( 'mobile' => '', 'tablet' => 'logo', 'desktop' => 'logo' ),
				'layout'  => array( 'mobile' => 'top_logo_title', 'tablet' => '', 'desktop' => 'standard' ),
			),
		),
	),
	// The mobile header's items and a fullwidth drawer from the left.
	'hdr-mobile'    => array(
		'mods' => array(
			'nav_menu_locations'          => $kd_menus,
			'header_mobile_items'         => array(
				'popup'  => array( 'popup_content' => array( 'mobile-navigation', 'mobile-button' ) ),
				'top'    => array( 'top_left' => array(), 'top_center' => array( 'mobile-social' ), 'top_right' => array() ),
				'main'   => array( 'main_left' => array( 'popup-toggle' ), 'main_center' => array( 'mobile-logo' ), 'main_right' => array( 'mobile-html' ) ),
				'bottom' => array( 'bottom_left' => array( 'mobile-button' ), 'bottom_center' => array(), 'bottom_right' => array() ),
			),
			'mobile_trigger_style'        => 'bordered',
			'mobile_trigger_icon'         => 'menu3',
			'mobile_trigger_label'        => 'Menu',
			'header_popup_layout'         => 'fullwidth',
			'header_popup_animation'      => 'slice',
			'header_popup_side'           => 'left',
			'header_popup_content_align'  => 'center',
			'header_popup_vertical_align' => 'middle',
			'mobile_html_content'         => 'Call us [ok]',
			'mobile_html_wpautop'         => false,
			'mobile_html_link_style'      => 'plain',
			'mobile_button_label'         => 'Book',
			'mobile_button_link'          => 'https://example.com/book?a=1&b=2',
			'mobile_button_style'         => 'outline',
			'mobile_button_size'          => 'small',
			'mobile_button_target'        => true,
			'mobile_button_nofollow'      => true,
			'mobile_button_visibility'    => 'loggedout',
			'mobile_header_sticky'        => 'main',
			'mobile_header_sticky_shrink' => true,
			'mobile_header_reveal_scroll_up' => true,
			'header_mobile_social_items'  => $kd_social,
			'header_mobile_social_style'  => 'outline',
			'header_mobile_social_show_label' => true,
			'header_mobile_social_brand'  => 'always',
			'phone_link'                  => '555-0100',
			'email_link'                  => 'hello@example.com',
		),
	),
	// A sidepanel from the left, the whole mobile header sticky.
	'hdr-drawer-left' => array(
		'mods' => array(
			'header_popup_side'              => 'left',
			'header_popup_animation'         => 'fade',
			'mobile_header_sticky'           => 'top_main_bottom',
			'mobile_header_sticky_shrink'    => true,
			'mobile_header_sticky_main_shrink' => array( 'size' => 50, 'unit' => 'px' ),
			'mobile_trigger_icon'            => 'menu',
		),
	),
	// A transparent and sticky header, its logos swapped.
	'hdr-sticky'    => array(
		'mods' => array(
			'transparent_header_enable'      => true,
			'transparent_header_page'        => false,
			'transparent_header_post'        => false,
			'transparent_header_archive'     => false,
			'transparent_header_custom_logo' => true,
			'transparent_header_logo'        => 1027,
			'transparent_header_custom_mobile_logo' => true,
			'transparent_header_mobile_logo' => 1692,
			'header_sticky'                  => 'top_main_bottom',
			'header_sticky_shrink'           => true,
			'header_reveal_scroll_up'        => true,
			'header_sticky_main_shrink'      => array( 'size' => 70, 'unit' => 'px' ),
			'mobile_header_sticky'           => 'top_main',
			'header_sticky_custom_mobile_logo' => true,
			'header_sticky_mobile_logo'      => 1027,
			'use_mobile_logo'                => true,
			'mobile_logo'                    => 1692,
		),
	),
	// The upper rows sticky, then the main row alone.
	'hdr-sticky-top' => array(
		'mods' => array(
			'header_sticky'          => 'top_main',
			'header_reveal_scroll_up' => false,
			'header_desktop_items'   => array_merge( $kd_empty_d, array( 'top' => array( 'top_left' => array(), 'top_left_center' => array(), 'top_center' => array( 'social' ), 'top_right_center' => array(), 'top_right' => array() ), 'main' => array( 'main_left' => array( 'logo' ), 'main_left_center' => array(), 'main_center' => array(), 'main_right_center' => array(), 'main_right' => array( 'navigation' ) ) ) ),
		),
	),
	'hdr-sticky-main' => array(
		'mods' => array(
			'header_sticky'           => 'main',
			'header_sticky_shrink'    => true,
			'header_reveal_scroll_up' => true,
		),
	),
	// The header HTML, button, social and search items with their settings.
	'hdr-items'     => array(
		'mods' => array(
			'header_desktop_items'      => array_merge( $kd_empty_d, array( 'main' => array( 'main_left' => array( 'logo', 'html' ), 'main_left_center' => array(), 'main_center' => array( 'social' ), 'main_right_center' => array(), 'main_right' => array( 'button', 'search' ) ) ) ),
			'header_html_content'       => '<p>[gallery]</p>Open <a href="/x">now</a><br />[audio]',
			'header_html_wpautop'       => false,
			'header_html_link_style'    => 'plain',
			'header_button_label'       => 'Shop & Go',
			'header_button_link'        => 'https://example.com/shop',
			'header_button_target'      => true,
			'header_button_nofollow'    => true,
			'header_button_sponsored'   => true,
			'header_button_download'    => true,
			'header_button_style'       => 'outline',
			'header_button_size'        => 'large',
			'header_button_visibility'  => 'loggedout',
			'header_social_items'       => $kd_social,
			'header_social_show_label'  => true,
			'header_social_brand'       => 'onhover',
			'header_social_style'       => 'outline',
			'social_links_open_new_tab' => true,
			'facebook_link'             => 'https://facebook.com/example',
			'phone_link'                => 'tel:555-0100',
			'email_link'                => 'mailto:hello@example.com',
			'header_search_label'       => 'Search',
			'header_search_label_visiblity' => array( 'desktop' => true, 'tablet' => false, 'mobile' => true ),
			'header_search_style'       => 'bordered',
			'header_search_icon'        => 'search2',
		),
	),
	// Buttons only for members, social brands until hover.
	'hdr-members'   => array(
		'mods' => array(
			'header_desktop_items'     => array_merge( $kd_empty_d, array( 'main' => array( 'main_left' => array( 'logo' ), 'main_left_center' => array(), 'main_center' => array( 'social' ), 'main_right_center' => array(), 'main_right' => array( 'button' ) ) ) ),
			'header_button_visibility' => 'loggedin',
			'header_social_brand'      => 'untilhover',
			'header_html_content'      => '',
		),
	),
	// Footer rows of widgets and items.
	'ftr-rows'      => array(
		'mods'    => array(
			'footer_items'             => array(
				'top'    => array( 'top_1' => array( 'footer-widget1' ), 'top_2' => array( 'footer-widget2' ), 'top_3' => array( 'footer-widget3', 'footer-social' ), 'top_4' => array(), 'top_5' => array() ),
				'middle' => array( 'middle_1' => array( 'footer-widget4' ), 'middle_2' => array( 'footer-widget5' ), 'middle_3' => array( 'footer-widget6' ), 'middle_4' => array( 'footer-navigation' ), 'middle_5' => array() ),
				'bottom' => array( 'bottom_1' => array( 'footer-html' ), 'bottom_2' => array( 'footer-social' ), 'bottom_3' => array(), 'bottom_4' => array(), 'bottom_5' => array() ),
			),
			'footer_top_columns'       => '3',
			'footer_middle_columns'    => '4',
			'footer_bottom_columns'    => '2',
			'footer_top_contain'       => array( 'mobile' => 'fullwidth', 'tablet' => '', 'desktop' => 'contained' ),
			'footer_top_layout'        => array( 'mobile' => 'row', 'tablet' => 'first-row', 'desktop' => 'left-golden' ),
			'footer_top_direction'     => array( 'mobile' => 'column', 'tablet' => '', 'desktop' => 'row' ),
			'footer_middle_collapse'   => 'rtl',
			'footer_middle_link_style' => 'normal',
			'footer_bottom_layout'     => array( 'mobile' => 'row', 'tablet' => '', 'desktop' => 'equal' ),
			'footer_widget1_align'     => array( 'mobile' => 'center', 'tablet' => 'left', 'desktop' => 'right' ),
			'footer_widget2_vertical_align' => array( 'mobile' => 'bottom', 'tablet' => '', 'desktop' => 'middle' ),
			'footer_social_items'      => $kd_social,
			'footer_social_title'      => 'Follow <em>us</em>',
			'footer_social_show_label' => true,
			'footer_social_brand'      => 'untilhover',
			'footer_social_align'      => array( 'mobile' => '', 'tablet' => 'center', 'desktop' => 'left' ),
			'phone_link'               => '555-0100',
			'email_link'               => 'not an email',
			'instagram_link'           => 'https://instagram.com/x?a=1&b=2',
		),
		'options' => array(
			'sidebars_widgets' => array(
				'wp_inactive_widgets' => array(),
				'footer1'             => array( 'block-2' ),
				'footer2'             => array( 'block-3' ),
				'footer4'             => array( 'block-5', 'block-6' ),
				'array_version'       => 3,
			),
		),
	),
	// The footer HTML's placeholders and scroll to top.
	'ftr-html'      => array(
		'mods' => array(
			'footer_html_content'    => "Copyright {copyright} {year} {site-title}.\n\nMade with care {theme-credit}",
			'footer_html_link_style' => 'plain',
			'footer_html_align'      => array( 'mobile' => 'center', 'tablet' => 'center', 'desktop' => 'right' ),
			'scroll_up'              => true,
			'scroll_up_side'         => 'left',
			'scroll_up_style'        => 'filled',
			'scroll_up_icon'         => 'chevron-up',
			'scroll_up_visiblity'    => array( 'desktop' => true, 'tablet' => false, 'mobile' => true ),
		),
	),
	// Scroll to top with its defaults, no footer HTML and no microdata.
	'ftr-plain'     => array(
		'mods' => array(
			'footer_html_content' => '',
			'scroll_up'           => true,
			'microdata'           => false,
		),
	),
);
