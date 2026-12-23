<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-REK-Variant: options answered by pre_option_ (the theme mods as the
// option theme_mods_royal-elementor-kit). The attachment and menu IDs are
// the Theme Test Data fixture's; golden.sh lists the names without WordPress.

$canola = function_exists( 'home_url' ) ? home_url( '/wp-content/uploads/2008/06/canola2.jpg' ) : '';

$header = array(
	'header_image'      => $canola,
	'header_image_data' => (object) array(
		'attachment_id' => 611,
		'url'           => $canola,
		'thumbnail_url' => $canola,
		'height'        => 480,
		'width'         => 640,
	),
);

$background = array(
	'background_color'      => 'e8d4b0',
	'background_image'      => $canola,
	'background_repeat'     => 'no-repeat',
	'background_position_x' => 'center',
	'background_attachment' => 'fixed',
	'background_size'       => 'cover',
);

return array(
	'default'        => array(),
	'names'          => array(
		'options' => array(
			'blogname'        => 'Kit <b>&amp; Co\'s</b> &copy; &bogus; &#38;',
			'blogdescription' => 'Tag & <i>line</i> "q"',
		),
	),
	'empty-name'     => array( 'options' => array( 'blogname' => '' ) ),
	'no-tagline'     => array( 'options' => array( 'blogdescription' => '' ) ),
	'menu'           => array( 'mods' => array( 'nav_menu_locations' => array( 'main' => 183 ) ) ),
	'menu-empty'     => array( 'mods' => array( 'nav_menu_locations' => array( 'main' => 181 ) ) ),
	'logo'           => array( 'mods' => array( 'custom_logo' => 611 ) ),
	'logo-menu'      => array(
		'mods'    => array(
			'custom_logo'        => 611,
			'nav_menu_locations' => array( 'main' => 179 ),
		),
		'options' => array( 'blogname' => '' ),
	),
	'header'         => array( 'mods' => $header ),
	'background'     => array( 'mods' => $background ),
	'color-only'     => array( 'mods' => array( 'background_color' => '1a2b3c' ) ),
	'all-mods'       => array(
		'mods' => array_merge(
			$header,
			$background,
			array(
				'custom_logo'        => 611,
				'nav_menu_locations' => array( 'main' => 183 ),
			)
		),
	),
	'threads-off'    => array( 'options' => array( 'thread_comments' => '0' ) ),
	'paged-comments' => array(
		'options' => array(
			'page_comments'     => '1',
			'comments_per_page' => '5',
		),
	),
	'date-format'    => array( 'options' => array( 'date_format' => 'Y-m-d \a\t H:i' ) ),
);
