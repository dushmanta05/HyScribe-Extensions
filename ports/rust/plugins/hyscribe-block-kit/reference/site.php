<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for the recording. Block stylesheets print as links, not
// inlined (HyScribe does not inline an extension's stylesheet). The query
// sets the rest: `hs_rtl` a right to left site, `hs_smooth` and `hs_width`
// Getwid's smooth animation and section width settings, `hs_disabled` a
// block's disabled setting (`hs_disabled_value`, `1` by default) and
// `hs_admin` the administrator as the viewer.
add_filter( 'styles_inline_size_limit', '__return_zero' );
add_action(
	'init',
	function () {
		global $wp_locale;
		if ( isset( $_GET['hs_rtl'] ) ) {
			$wp_locale->text_direction = 'rtl';
		}
	},
	0
);
$hs_settings = array(
	'hs_smooth' => 'getwid_smooth_animation',
	'hs_width'  => 'getwid_section_content_width',
);
foreach ( $hs_settings as $hs_arg => $hs_option ) {
	if ( isset( $_GET[ $hs_arg ] ) ) {
		$hs_value = wp_unslash( $_GET[ $hs_arg ] );
		add_filter(
			"pre_option_$hs_option",
			function () use ( $hs_value ) {
				return $hs_value;
			}
		);
	}
}
if ( isset( $_GET['hs_disabled'] ) ) {
	$hs_value = isset( $_GET['hs_disabled_value'] ) ? wp_unslash( $_GET['hs_disabled_value'] ) : '1';
	add_filter(
		'pre_option_getwid/' . wp_unslash( $_GET['hs_disabled'] ) . '::disabled',
		function () use ( $hs_value ) {
			return $hs_value;
		}
	);
}
if ( isset( $_GET['hs_admin'] ) ) {
	add_action(
		'plugins_loaded',
		function () {
			wp_set_current_user( 1 );
		}
	);
}
