<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin: each bootstrap action of a request, as it fires, with
// its number of arguments, appended to /tmp/hs-boot.tsv.

add_action(
	'all',
	function ( $hook ) {
		static $boot = array( 'plugins_loaded', 'woocommerce_blocks_loaded', 'woocommerce_loaded', 'setup_theme', 'after_setup_theme', 'init', 'before_woocommerce_init', 'woocommerce_init', 'widgets_init', 'wp_loaded' );
		if ( in_array( $hook, $boot, true ) ) {
			file_put_contents( '/tmp/hs-boot.tsv', $hook . "\t" . ( func_num_args() - 1 ) . "\n", FILE_APPEND );
		}
	}
);
