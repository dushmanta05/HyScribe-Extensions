<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Random states rand-1 to rand-24: each setting below takes one of its
// values, or keeps its default, as a seeded generator picks, so the same
// states are recorded on every run.

$insp_pool = array(
	'hero_enable'                   => array( true, false ),
	'overlay_show'                  => array( true, false ),
	'show_tagline'                  => array( true, false ),
	'header_button_title'           => array( '', 'Go & see' ),
	'header_button_url'             => array( '', 'https://example.org/x?y=1&z=2' ),
	'colorscheme'                   => array( 'light', 'dark', 'custom' ),
	'colorscheme_hex'               => array( '#0bb4aa', '#ff6600', '#abc', 'bad' ),
	'color_palette'                 => array( 'default', 'blue', 'brown', 'red', 'orange', 'dark-green', 'purple', 'coral', 'grey-blue', 'beige-cream' ),
	'color_menu_background'         => array( '#101010', '#336699', '' ),
	'color_footer_background'       => array( '#101010', '#fefefe' ),
	'color_general_h_tags'          => array( '', '#222222' ),
	'color_general_link_content'    => array( '', '#aa0000' ),
	'hero_gradient_opacity_control' => array( '0.3', '0', '1', 0.75 ),
	'header_textcolor'              => array( '', 'blank', 'ff0000' ),
	'body-font-family'              => array( "'Inter', sans-serif", 'Roboto', 'Arial', 'Lora', 'Serif' ),
	'body-font-variant'             => array( '400', '300', 'regular', '700italic' ),
	'body-font-size'                => array( 16, 14, 20, '18' ),
	'body-line-height'              => array( 1.8, 1.5, '2' ),
	'body-text-transform'           => array( '', 'uppercase', 'none' ),
	'headings-font-family'          => array( "'Onest', sans-serif", 'Montserrat', 'Georgia' ),
	'headings-font-weight'          => array( '600', '400', 'bold' ),
	'logo-font-family'              => array( "'Onest', sans-serif", 'Oswald' ),
	'logo-font-size'                => array( 26, 40, 12 ),
	'logo-font-size-tablet'         => array( 22, 30 ),
	'logo-font-size-mobile'         => array( 20, 18 ),
	'heading1-font-size'            => array( 45, 70, 20 ),
	'heading2-font-size'            => array( 30, 50 ),
	'heading3-font-size'            => array( 24, 28 ),
	'page-title-font-size'          => array( 45, 60 ),
	'page-title-text-align'         => array( 'left', 'center', 'right' ),
	'h1-content-font-size'          => array( 45, 55 ),
	'slider-title-font-size'        => array( 80, 120, 56 ),
	'slider-text-font-size'         => array( 20, 30 ),
	'slider-button-font-size'       => array( 16, 22 ),
	'mainmenu-font-size'            => array( 16, 22 ),
	'mobilemenu-font-size'          => array( 20, 28 ),
	'container_width'               => array( 1200, 1400, 1000 ),
	'container_width_narrow'        => array( 950, 800, 1100 ),
	'container_width_elementor'     => array( false, true ),
	'layout_blog_page'              => array( 'full', 'side-right' ),
	'layout_single_post'            => array( 'full', 'side-right' ),
	'display_content'               => array( 'excerpt', 'full-content', 'none' ),
	'blog_layout'                   => array( 'list', 'grid' ),
	'blog_grid_columns'             => array( '2', '3', '4' ),
	'blog_text_align'               => array( 'left', 'center' ),
	'blog_show_post_meta'           => array( true, false ),
	'blog_show_excerpt'             => array( true, false ),
	'display_featured_image'        => array( true, false ),
	'featured_image_position'       => array( 'header', 'above_title' ),
	'cover-size'                    => array( 'cover_fixed_height', 'cover_fullscreen' ),
	'display_author_bio'            => array( true, false ),
	'display_post_navigation'       => array( true, false ),
	'header-layout-type'            => array( 'wpz_layout_narrow', 'wpz_layout_full' ),
	'header-menu-style'             => array( 'wpz_menu_normal', 'wpz_menu_left', 'wpz_menu_left_logo_center', 'wpz_menu_center_logo_center' ),
	'header_search_show'            => array( true, false ),
	'header_hide_main_menu'         => array( false, true ),
	'custom_logo_width'             => array( 0, 120 ),
	'footer-widget-areas'           => array( 0, 1, 2, 3, 4 ),
	'footer_copyright_text_setting' => array( 'Copyright {copyright} {current-year} {site-title}', '{site-title} &amp; co', '' ),
	'back_to_top_enable'            => array( true, false ),
	'preloader_enable'              => array( false, true ),
	'topbar_enable'                 => array( false, true ),
	'topbar_left_text'              => array( '', 'Left <b>text</b>' ),
	'pre_footer_cta_enable'         => array( false, true ),
	'pre_footer_cta_visibility'     => array( 'all', 'home', 'singular' ),
	'inspiro_header_builder_enable' => array( false, true ),
	'inspiro_footer_builder_enable' => array( false, true ),
);

mt_srand( 238 );
$insp_random = array();
for ( $insp_i = 1; $insp_i <= 24; $insp_i++ ) {
	$insp_mods = array();
	foreach ( $insp_pool as $insp_key => $insp_values ) {
		$insp_pick = mt_rand( -1, count( $insp_values ) - 1 );
		if ( $insp_pick >= 0 ) {
			$insp_mods[ $insp_key ] = $insp_values[ $insp_pick ];
		}
	}
	$insp_random[ "rand-$insp_i" ] = array( 'mods' => $insp_mods );
}
return $insp_random;
