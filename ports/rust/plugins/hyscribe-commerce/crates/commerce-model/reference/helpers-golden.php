<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The helper functions over seeded corpora, one line each: `tag`, then the
// input and the answer (dumps of boot.php, or hex for text):
//   oracle.sh run <slot> reference/helpers-golden.php > tests/golden/helpers.tsv

mt_srand( 67 );
function pick( $list ) {
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}
function row( ...$cols ) {
	echo implode( "\t", $cols ), "\n";
}
function h( $s ) {
	return bin2hex( $s );
}

// wc_string_to_bool and wc_bool_to_string.
$bools = array(
	null, true, false, 1, 0, 2, -1, 1.0, 0.0, 1.5, 'yes', 'YES', 'Yes', 'yEs', 'true', 'TRUE', 'True', '1', '0', 'no', '', ' yes',
	'yes ', 'y', 'on', '01', '1.0', "YE\xc5\xbf", "TRU\xc4\xb0", "\xef\xbc\xa9", 'yes' . "\0", '+1', 'ye', 'trUE',
);
foreach ( $bools as $v ) {
	row( 'bool', dump( $v ), dump( wc_string_to_bool( $v ) ), dump( wc_bool_to_string( $v ) ) );
}

// wc_strtolower.
$chars = array( 'A', 'z', 'Z', '1', ' ', "\xc3\x89", "\xc3\xa9", "\xce\xa3", "\xcf\x82", "\xcf\x83", "\xce\x91", "\xc4\xb0", 'i', "\xc7\x85",
	"\xe1\xba\x9e", "\xc3\x9f", "\xe2\x84\xaa", "\xe2\x84\xa6", "\xd0\x96", "\xe1\xbc\x88", "\xf0\x90\x90\x80", "\xe4\xb8\xad", '.', "'", "\xcc\x81", "\xc5\xbf" );
$strings = array( '', 'ABC', "\xce\x91\xce\xa3", "\xce\x91\xce\xa3.", "\xce\xa3", "\xce\x91\xce\xa3\xce\x91", "\xce\x91\xce\xa3 \xce\x91\xce\xa3" );
for ( $i = 0; $i < 600; $i++ ) {
	$s = '';
	for ( $j = mt_rand( 1, 8 ); $j > 0; $j-- ) {
		$s .= pick( $chars );
	}
	$strings[] = $s;
}
foreach ( $strings as $s ) {
	row( 'lower', h( $s ), h( wc_strtolower( $s ) ) );
}

// wc_clean and wc_sanitize_textarea over benign values.
$scalars = array( null, true, false, 0, 7, -3, 1.5, -0.25, 1.0E+25, 1.5E-7, 0.1, 100000000000000.0, 123456789012345678.0, 0.0001, 0.00001, 1.0 / 3, 'abc', 'a b', '', '0', 'Zürich', '12.50', 'x_y-z' );
$values  = $scalars;
for ( $i = 0; $i < 200; $i++ ) {
	$a = array();
	for ( $j = mt_rand( 0, 4 ); $j > 0; $j-- ) {
		$item = mt_rand( 0, 3 ) ? pick( $scalars ) : array( pick( $scalars ), 'k' => array( pick( $scalars ) ) );
		if ( mt_rand( 0, 1 ) ) {
			$a[] = $item;
		} else {
			$a[ pick( array( 'p', 'q', '5', '05', 7 ) ) ] = $item;
		}
	}
	$values[] = $a;
}
$values[] = array( 'd' => new WC_DateTime( '@5', new DateTimeZone( 'UTC' ) ), 'e' => 1 );
foreach ( $values as $v ) {
	row( 'clean', dump( $v ), dump( wc_clean( $v ) ) );
}
foreach ( array( '', 'a', "a\nb", "a\n\nb\n", "\n", "one two\nthree\n4" ) as $t ) {
	row( 'textarea', h( $t ), h( wc_sanitize_textarea( $t ) ) );
}

// html_entity_decode, htmlspecialchars.
$pieces = array(
	'&amp;', '&lt;', '&gt;', '&quot;', '&#65;', '&#x41;', '&#X41;', '&#0;', '&#x80;', '&#128;', '&#xD800;', '&#1114112;', '&#x10FFFF;',
	'&apos;', '&nbsp;', '&eacute;', '&EACUTE;', '&Eacute;', '&', '&;', '&#;', '&#x;', '&amp', '&#039;', '&#39;', '<b>', '"', "'", 'a',
	"\xc3\xa9", '&Amp;', '&#00065;', '&#x0041;', '&#65', '&#9;', '&#10;', '&#13;', '&#127;', '&#159;', '&#160;', '&thinsp;', '&hearts;',
	'&#xFFFF;', '&#xE000;', '&#xFFFE;', '&#x20;', '&#31;', '&#+65;', '&# 65;', '&#-65;', '&#xg;', '&amp;amp;', '&alpha;', '&Alpha;',
	'&euro;', '&hellip;', '&mdash;', '&zwj;', '&#99999999999;', '&#xFFFFFFFFF;', '&AMP;', '&LT;', '&bull;', '&nbsp', ';', '&&amp;',
);
$samples = array( '' );
for ( $i = 0; $i < 1500; $i++ ) {
	$s = '';
	for ( $j = mt_rand( 1, 6 ); $j > 0; $j-- ) {
		$s .= pick( $pieces );
	}
	$samples[] = $s;
}
foreach ( $samples as $s ) {
	row( 'entity', h( $s ), h( html_entity_decode( $s ) ), h( htmlspecialchars( $s ) ) );
}

// gmdate over every format character, gmmktime, strtotime and the ISO reader.
$stamps = array( 0, 1, -1, 86399, 86400, -86400, 951782400, 1700000000, 1709164800, 1735689599, 1735689600, 4102444800, -2208988800, 253402300799, -62135596800, 1609459200, -62167219200, -62167219201, -62198755200, -100000000000 );
for ( $i = 0; $i < 400; $i++ ) {
	$stamps[] = mt_rand( -20000000000, 250000000000 );
}
$formats = array( 'd D j l N S w z W F m M n t L o Y y a A B g G h H i s u v e I O P p T Z c r U', 'Y-m-d\TH:i:sP', 'Y-m-d H:i:s', '\Y\m\d jS \of F', 'D, d M Y', 'l jS F Y', "\\\\", 'jS', 'z t L o W', 'c', 'r', 'e T P p O' );
foreach ( $stamps as $ts ) {
	foreach ( $formats as $f ) {
		row( 'gmdate', $ts, h( $f ), h( gmdate( $f, $ts ) ) );
	}
}
for ( $i = 0; $i < 1500; $i++ ) {
	$f = array( mt_rand( -5, 130 ), mt_rand( -5, 130 ), mt_rand( -5, 130 ), mt_rand( -15, 30 ), mt_rand( -40, 400 ), pick( array( mt_rand( 0, 120 ), mt_rand( 100, 9999 ), mt_rand( 1960, 2100 ) ) ) );
	row( 'gmmktime', implode( ',', $f ), gmmktime( ...$f ) );
}
// The forms of strtotime() the port reads: YYYY-MM-DD, then T or a space and
// HH:MM[:SS[.f]], then a zone: Z, UTC, GMT, +HH, +HH:MM or +HHMM.
$years  = array( '0000', '0001', '0069', '0070', '0099', '0100', '0101', '1969', '1970', '2000', '2026', '2038', '9999' );
$months = array( '00', '01', '02', '12', '13', '99' );
$days   = array( '00', '01', '28', '29', '30', '31', '32', '99' );
$zones  = array( '', '', '', 'Z', ' UTC', 'UTC', ' GMT', 'GMT' );
for ( $i = 0; $i < 6000; $i++ ) {
	if ( mt_rand( 0, 9 ) < 9 ) {
		$s = pick( $years ) . '-' . pick( $months ) . '-' . pick( $days );
		if ( mt_rand( 0, 3 ) ) {
			$s .= pick( array( ' ', 'T' ) ) . sprintf( '%02d:%02d', pick( array( mt_rand( 0, 27 ), mt_rand( 0, 24 ) ) ), pick( array( mt_rand( 0, 62 ), mt_rand( 0, 59 ) ) ) );
			if ( mt_rand( 0, 3 ) ) {
				$s .= sprintf( ':%02d', pick( array( mt_rand( 0, 63 ), mt_rand( 0, 59 ) ) ) );
				if ( 0 === mt_rand( 0, 4 ) ) {
					$s .= '.' . pick( array( '5', '123', '123456', '1234567', '0' ) );
				}
			}
			$z = mt_rand( 0, 5 );
			if ( $z < 2 ) {
				$s .= pick( $zones );
			} else {
				$s .= pick( array( '+', '-' ) ) . sprintf( '%02d', mt_rand( 0, 14 ) ) . pick( array( '', sprintf( ':%02d', mt_rand( 0, 59 ) ), sprintf( '%02d', mt_rand( 0, 59 ) ) ) );
			}
		}
	} else {
		$s = pick( array( '@0', '@-5', '@1700000000', '@+5', '@1.5', '@-1.5', '@', '@x', '', '!!!', '@1700000000.1234567', '@-0.5', '@0.0', '@00012', '@-0' ) );
	}
	$t = strtotime( $s );
	row( 'strtotime', h( $s ), false === $t ? 'f' : $t );
}
$zonepart = array( 'Z', '+00:00', '-00:00', '+05:30', '-09:30', '+14:59', '-12:00', '+05:45', '+23:59', '-99:99', '+5:30', '+0530', 'z', '+05:30:00', '' );
for ( $i = 0; $i < 3000; $i++ ) {
	$s = sprintf( '%04d-%02d-%02dT%02d:%02d:%02d', pick( array( 0, 1, 69, 70, 99, 100, 1969, 1970, 2026, 9999 ) ), mt_rand( 0, 14 ), mt_rand( 0, 34 ), mt_rand( 0, 26 ), mt_rand( 0, 64 ), mt_rand( 0, 64 ) ) . pick( $zonepart );
	if ( 0 === mt_rand( 0, 12 ) ) {
		$s = substr( $s, 0, mt_rand( 1, strlen( $s ) ) );
	}
	if ( 0 === mt_rand( 0, 12 ) ) {
		$s .= pick( array( "\n", "\n\n", ' ', "\r" ) );
	}
	if ( 0 === mt_rand( 0, 12 ) ) {
		$s = str_replace( 'T', ' ', $s );
	}
	if ( 1 === preg_match( '/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(Z|((-|\+)\d{2}:\d{2}))$/', $s, $b ) ) {
		$offset = iso8601_timezone_to_offset( $b[7] );
		row( 'iso', h( $s ), (int) ( gmmktime( $b[4], $b[5], $b[6], $b[2], $b[3], $b[1] ) - $offset ) );
	} else {
		row( 'iso', h( $s ), 'f' );
	}
}
$floats = array( 0.0, -0.0, 1.0, 1.5, -1.5, 0.1, 1.0 / 3, 1.0E+14, 99999999999999.0, 1.0E+15, 123456789012345.0, 1.0E-4, 1.0E-5, 1.5E-5, 12345.6789, 1.0E+25, -1.0E+25, 2.5E-10, 100.0, 1700000000.5, 1700000000.123456, 0.30000000000000004, 1.0E+13, 123456.7890123456 );
foreach ( $floats as $f ) {
	row( 'float', dump( $f ), h( (string) $f ) );
}
row( 'float', 'dNAN', h( (string) NAN ) );
row( 'float', 'dINF', h( (string) INF ) );
row( 'float', 'd-INF', h( (string) -INF ) );
