<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Classic Widgets active for the run without
// writing `active_plugins`, and outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'classic-widgets/classic-widgets.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );
