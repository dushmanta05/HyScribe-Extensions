<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Page scroll to id active for the run
// without writing `active_plugins`, and its instances option one of the
// states of states.php when PS2ID_STATE names one.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'page-scroll-to-id/malihu-pagescroll2id.php';
		return array_values( array_unique( $plugins ) );
	}
);

$ps2id_state = getenv( 'PS2ID_STATE' );
if ( $ps2id_state && 'db' !== $ps2id_state ) {
	add_filter(
		'pre_option_page_scroll_to_id_instances',
		function () use ( $ps2id_state ) {
			$states = require '/tmp/ps2id-states.php';
			return $states( $ps2id_state );
		}
	);
}
