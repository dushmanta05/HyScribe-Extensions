<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Loads WordPress and WooCommerce 11.3.2 in the oracle (oracle.sh run).
$_SERVER['HTTP_HOST'] = '127.0.0.1:' . '18067';
require '/var/www/html/wp-load.php';
require_once WP_PLUGIN_DIR . '/woocommerce/woocommerce.php';

/**
 * A value as the goldens write it: n, b0, b1, i5, d1.5, s<hex>, a[k=v,...]
 * with keys i5 or s<hex>, D<timestamp>@<offset> for a WC_DateTime.
 */
function dump( $v ) {
	if ( null === $v ) {
		return 'n';
	}
	if ( is_bool( $v ) ) {
		return $v ? 'b1' : 'b0';
	}
	if ( is_int( $v ) ) {
		return 'i' . $v;
	}
	if ( is_float( $v ) ) {
		return 'd' . var_export( $v, true );
	}
	if ( is_string( $v ) ) {
		return 's' . bin2hex( $v );
	}
	if ( $v instanceof WC_DateTime ) {
		return 'D' . $v->getTimestamp() . '@' . $v->getOffset();
	}
	if ( is_array( $v ) ) {
		$parts = array();
		foreach ( $v as $k => $x ) {
			$parts[] = ( is_int( $k ) ? 'i' . $k : 's' . bin2hex( $k ) ) . '=' . dump( $x );
		}
		return 'a[' . implode( ',', $parts ) . ']';
	}
	if ( $v instanceof WC_Meta_Data ) {
		return dump( $v->get_data() );
	}
	return '?' . gettype( $v );
}

/** The value of a dump, read at $i. */
function undump( $s, &$i = 0 ) {
	$c = $s[ $i ];
	if ( 'a' === $c ) {
		$i += 2;
		$out = array();
		if ( ']' === $s[ $i ] ) {
			++$i;
			return $out;
		}
		while ( true ) {
			$eq  = strpos( $s, '=', $i );
			$key = substr( $s, $i, $eq - $i );
			$i   = $eq + 1;
			$val = undump( $s, $i );
			$out[ 'i' === $key[0] ? (int) substr( $key, 1 ) : hex2bin( substr( $key, 1 ) ) ] = $val;
			$end = $s[ $i++ ];
			if ( ']' === $end ) {
				return $out;
			}
		}
	}
	preg_match( '/[^,\]=]*/', $s, $m, 0, $i );
	$tok = $m[0];
	$i  += strlen( $tok );
	switch ( $c ) {
		case 'n':
			return null;
		case 'b':
			return '1' === substr( $tok, 1 );
		case 'i':
			return (int) substr( $tok, 1 );
		case 'd':
			return (float) substr( $tok, 1 );
		default:
			return hex2bin( substr( $tok, 1 ) );
	}
}
