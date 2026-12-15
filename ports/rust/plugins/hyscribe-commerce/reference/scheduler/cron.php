<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The next run dates of the cron-expression library Action Scheduler
// bundles, in /tmp/action-scheduler: for each expression of cron.list and
// 300 drawn from a seeded generator, a `string` line with what it reads as
// (or `error`), then a line for each start and whether the start itself may
// match: the Unix time of the next run, or `error`. An expression prints as
// writes.php prints cells.

spl_autoload_register(
	function ( $class ) {
		require "/tmp/action-scheduler/lib/cron-expression/$class.php";
	}
);

function cell( $value ) {
	return preg_replace_callback(
		'/[^\x21-\x7e]|[\\\\=]/',
		function ( $m ) {
			return sprintf( '\\x%02x', ord( $m[0] ) );
		},
		$value
	);
}

$expressions = array();
foreach ( file( __DIR__ . '/cron.list', FILE_IGNORE_NEW_LINES ) as $line ) {
	if ( '' !== $line && '#' !== $line[0] ) {
		$expressions[] = $line;
	}
}

mt_srand( 69 );
$pick  = function ( array $items ) {
	return $items[ mt_rand( 0, count( $items ) - 1 ) ];
};
$field = function ( $min, $max, array $names ) use ( $pick ) {
	$n = function () use ( $min, $max ) {
		return mt_rand( $min, $max );
	};
	switch ( mt_rand( 0, 7 ) ) {
		case 0:
			return '*';
		case 1:
			return (string) $n();
		case 2:
			return $n() . '-' . $n();
		case 3:
			return '*/' . mt_rand( 1, 12 );
		case 4:
			return $n() . '-' . $n() . '/' . mt_rand( 1, 5 );
		case 5:
			return $n() . ',' . $n() . ',' . $n();
		case 6:
			return $names ? $pick( $names ) : (string) $n();
		default:
			return $n() . '/' . mt_rand( 1, 9 );
	}
};
$months = array( 'JAN', 'feb', 'MAR', 'Apr', 'JUN', 'AUG-OCT', 'NOV,DEC' );
$days   = array( 'SUN', 'mon', 'TUE-THU', 'FRI,SAT', '3L', '1#2', '4#4', '5L' );
$dates  = array( 'L', '10W', '28W', '?', '1W' );
for ( $i = 0; $i < 300; $i++ ) {
	$parts = array(
		$field( 0, 59, array() ),
		$field( 0, 23, array() ),
		$field( 1, 31, $dates ),
		$field( 1, 12, $months ),
		$field( 0, 7, $days ),
	);
	if ( 0 === mt_rand( 0, 9 ) ) {
		$parts[] = (string) mt_rand( 2029, 2032 );
	}
	$expressions[] = implode( ' ', $parts );
}

$starts = array(
	1900000000, // 2030-03-17 17:46:40, a Sunday.
	gmmktime( 23, 59, 30, 2, 28, 2028 ),
	gmmktime( 23, 59, 0, 12, 31, 2030 ),
	gmmktime( 12, 0, 0, 1, 31, 2031 ),
	gmmktime( 0, 0, 0, 2, 28, 2029 ),
);

foreach ( $expressions as $expression ) {
	try {
		$cron = CronExpression::factory( $expression );
		echo cell( $expression ), "\tstring\t", cell( (string) $cron ), "\n";
	} catch ( Throwable $e ) {
		echo cell( $expression ), "\tstring\terror\n";
		continue;
	}
	foreach ( $starts as $start ) {
		foreach ( array( 0, 1 ) as $allow ) {
			try {
				$next = $cron->getNextRunDate( new DateTime( '@' . $start ), 0, (bool) $allow )->getTimestamp();
			} catch ( Throwable $e ) {
				$next = 'error';
			}
			echo cell( $expression ), "\t", $start, "\t", $allow, "\t", $next, "\n";
		}
	}
}
