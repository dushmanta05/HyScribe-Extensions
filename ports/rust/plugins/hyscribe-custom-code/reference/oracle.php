<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// A must-use plugin for golden.sh: Simple Custom CSS and JS active for the
// run without writing `active_plugins`, and outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'custom-css-js/custom-css-js.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );
