<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Classic Widgets 0.3 answers, as TSV, in the oracle with
// oracle.php active: each filter's answer over a set of values, the priority
// `__return_false` is added at, and `wp_use_widgets_block_editor()`.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

function cw_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

$cw_filters = array( 'gutenberg_use_widgets_block_editor', 'use_widgets_block_editor' );
foreach ( $cw_filters as $filter ) {
	foreach ( array( true, false, null, 1, '0', array() ) as $given ) {
		echo "answer\t", $filter, "\t", cw_json( $given ), "\t", cw_json( apply_filters( $filter, $given ) ), "\n";
	}
}
foreach ( $cw_filters as $filter ) {
	$priority = has_filter( $filter, '__return_false' );
	echo "priority\t", $filter, "\t", false === $priority ? 'none' : $priority, "\n";
}
echo "wp_use_widgets_block_editor\t", cw_json( wp_use_widgets_block_editor() ), "\n";
