<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: GTranslate active for the run without
// writing `active_plugins`, its option one of the states of states.php when
// GT_STATE names one, and wp_rand() counting up from its minimum so the
// widgets' ids are the ones the port's tests give.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'gtranslate/gtranslate.php';
		return array_values( array_unique( $plugins ) );
	}
);

$gt_state = getenv( 'GT_STATE' );
if ( $gt_state && 'db' !== $gt_state ) {
	add_filter(
		'pre_option_GTranslate',
		function () use ( $gt_state ) {
			$states = require '/tmp/gt-states.php';
			return $states[ $gt_state ];
		}
	);
}

$GLOBALS['gt_rand'] = 0;
function wp_rand( $min = null, $max = null ) {
	++$GLOBALS['gt_rand'];
	return (int) $min + $GLOBALS['gt_rand'];
}
