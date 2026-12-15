<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Fixes the dates a build wrote, so two builds make the same dump: every
// date and ten digit Unix time from an hour before the build started to 181
// days after it becomes the install time, plus whole days for what lies a
// day or more ahead (an option's lifespan). Values keep their length:
//   php snap.php <build start, Unix time> '<Y-m-d H:i:s>' < dump > snapped dump
$start = (int) $argv[1];
$at    = ( new DateTimeImmutable( $argv[2], new DateTimeZone( 'UTC' ) ) )->getTimestamp();
$sql   = stream_get_contents( STDIN );
$map   = function ( $t ) use ( $start, $at ) {
	if ( $t < $start - 3600 || $t > $start + 181 * 86400 ) {
		return $t;
	}
	$ahead = $t - $start;
	return $ahead < 86400 ? $at : $at + intdiv( $ahead, 86400 ) * 86400;
};
$sql = preg_replace_callback(
	'/\d{4}-\d\d-\d\d \d\d:\d\d:\d\d/',
	function ( $x ) use ( $map, $start ) {
		$t = ( new DateTimeImmutable( $x[0], new DateTimeZone( 'UTC' ) ) )->getTimestamp();
		return $t < $start - 3600 || $t > $start + 181 * 86400 ? $x[0] : gmdate( 'Y-m-d H:i:s', $map( $t ) );
	},
	$sql
);
$sql = preg_replace_callback(
	'/(?<!\d)\d{10}(?!\d)/',
	fn( $x ) => (string) $map( (int) $x[0] ),
	$sql
);
echo $sql;
