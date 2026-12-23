<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-HB-Variant: filters at priority 20 (after the theme's own at 10), each
// returning its value, and options answered by pre_option_.

$all = function ( $on ) {
	return array(
		'skip_link'            => $on,
		'header_footer'        => $on,
		'page_title'           => $on,
		'hello_theme'          => $on,
		'description_meta_tag' => $on,
	);
};

return array(
	'default'         => array(),
	'all-on'          => array( 'options' => array( 'ehp_theme_settings' => $all( true ) ) ),
	'all-off'         => array( 'options' => array( 'ehp_theme_settings' => $all( false ) ) ),
	'loose'           => array(
		'options' => array(
			'ehp_theme_settings' => array(
				'skip_link'            => '0',
				'header_footer'        => '',
				'page_title'           => 0,
				'hello_theme'          => 'yes',
				'description_meta_tag' => null,
			),
		),
	),
	'filters-off'     => array(
		'filters' => array(
			'hello-plus-theme/page_title'             => false,
			'hello-plus-theme/display-default-header' => false,
			'hello-plus-theme/display-default-footer' => false,
			'hello-plus-theme/enable_skip_link'       => false,
		),
	),
	'filters-values'  => array(
		'filters' => array(
			'hello-plus-theme/viewport_content'           => 'width=device-width, "x" & y',
			'hello-plus-theme/skip_link_url'              => '/?s=a&b=1',
			'hello-plus-theme/content_width'              => 1200,
			'hello-plus-theme/settings/page_title'        => false,
			'hello-plus-theme/settings/default/skip_link' => true,
		),
	),
	'settings-filter' => array(
		'filters' => array(
			'hello-plus-theme/settings' => array(
				'page_title'           => false,
				'description_meta_tag' => '0',
				'hello_theme'          => true,
			),
		),
	),
	'setup-off'       => array(
		'filters' => array(
			'hello-plus-theme/register_menus'     => false,
			'hello-plus-theme/add_theme_support'  => false,
			'hello-plus-theme/post_type_support'  => false,
		),
	),
	'no-woo'          => array( 'filters' => array( 'hello-plus-theme/add_woocommerce_support' => false ) ),
	'names'           => array(
		'options' => array(
			'blogname'        => 'Biz <b>&amp; Co\'s</b> &copy; &bogus; &#38;',
			'blogdescription' => 'Tag & <i>line</i> "q"',
		),
	),
	'empty-name'      => array( 'options' => array( 'blogname' => '' ) ),
);
