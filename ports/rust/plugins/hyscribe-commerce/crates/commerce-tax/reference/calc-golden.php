<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// WC_Tax's calculation over a seeded corpus, WooCommerce's own code with the rates passed in.
// Usage: php calc-golden.php <woocommerce folder> <yes|no prices include tax> <seed> <cases>

[, $wc, $include, $seed, $cases] = $argv;

define( 'ABSPATH', '/' );
define( 'WC_ROUNDING_PRECISION', 6 );
define( 'WC_TAX_ROUNDING_MODE', 'yes' === $include ? 2 : 1 );

$GLOBALS['hs_options'] = array( 'woocommerce_prices_include_tax' => $include );
$GLOBALS['hs_filters'] = array();
$GLOBALS['hs_raw']     = false;

// With hs_raw set, WC_Tax::round() hands back its input: the taxes before rounding.
function apply_filters( $tag, $value, ...$args ) {
	if ( 'woocommerce_tax_round' === $tag && $GLOBALS['hs_raw'] ) {
		return $args[0];
	}
	return array_key_exists( $tag, $GLOBALS['hs_filters'] ) ? $GLOBALS['hs_filters'][ $tag ] : $value;
}

function get_option( $name, $fallback = false ) {
	return $GLOBALS['hs_options'][ $name ] ?? $fallback;
}

function absint( $value ) {
	return abs( (int) $value );
}

// Loads the named functions from WooCommerce's file as they are written there.
function hs_load_functions( $file, $names ) {
	$tokens = token_get_all( file_get_contents( $file ) );
	$count  = count( $tokens );
	for ( $i = 0; $i < $count; $i++ ) {
		if ( ! is_array( $tokens[ $i ] ) || T_FUNCTION !== $tokens[ $i ][0] ) {
			continue;
		}
		$j = $i + 1;
		while ( is_array( $tokens[ $j ] ) && T_WHITESPACE === $tokens[ $j ][0] ) {
			$j++;
		}
		if ( ! is_array( $tokens[ $j ] ) || ! in_array( $tokens[ $j ][1], $names, true ) ) {
			continue;
		}
		$code  = '';
		$depth = 0;
		for ( $k = $i; $k < $count; $k++ ) {
			$text  = is_array( $tokens[ $k ] ) ? $tokens[ $k ][1] : $tokens[ $k ];
			$code .= $text;
			if ( '{' === $text || ( is_array( $tokens[ $k ] ) && T_CURLY_OPEN === $tokens[ $k ][0] ) ) {
				$depth++;
			} elseif ( '}' === $text ) {
				$depth--;
				if ( 0 === $depth ) {
					break;
				}
			}
		}
		eval( 'use Automattic\WooCommerce\Utilities\NumberUtil; ' . $code );
	}
}

require $wc . '/src/Utilities/NumberUtil.php';
hs_load_functions( $wc . '/includes/wc-core-functions.php', array( 'wc_get_tax_rounding_mode', 'wc_get_rounding_precision' ) );
hs_load_functions( $wc . '/includes/wc-formatting-functions.php', array( 'wc_get_price_decimals', 'wc_round_tax_total', 'wc_string_to_bool' ) );
require $wc . '/includes/class-wc-tax.php';

use Automattic\WooCommerce\Utilities\NumberUtil;

function hs_num( $value ) {
	return var_export( (float) $value, true );
}

function hs_unit() {
	return mt_rand() / mt_getrandmax();
}

function hs_ulps( $value, $steps ) {
	if ( 0.0 === $value || 0 === $steps ) {
		return $value;
	}
	$bits = unpack( 'J', pack( 'E', $value ) )[1];
	return unpack( 'E', pack( 'J', $bits + $steps ) )[1];
}

const HS_COMMON_RATES = array( 20, 19, 7, 5, 8.25, 8.875, 10, 15, 21, 0, 2.5, 13.5, 7.25, 6, 9.5, 25, 17.5, 4.7, 11, 3.75 );

function hs_rate() {
	$pick = mt_rand( 1, 100 );
	if ( $pick <= 60 ) {
		$rate = HS_COMMON_RATES[ mt_rand( 0, count( HS_COMMON_RATES ) - 1 ) ];
	} elseif ( $pick <= 90 ) {
		$rate = mt_rand( 0, 300000 ) / 10000;
	} elseif ( $pick <= 95 ) {
		$rate = mt_rand( 0, 2000000 ) / 10000;
	} else {
		$rate = array( 0, 100, 0.0001, 99.9999, -5, 1000 )[ mt_rand( 0, 5 ) ];
	}
	return number_format( (float) $rate, 4, '.', '' );
}

function hs_rates() {
	$pick  = mt_rand( 1, 100 );
	$count = $pick <= 5 ? 0 : ( $pick <= 50 ? 1 : ( $pick <= 75 ? 2 : ( $pick <= 90 ? 3 : ( $pick <= 97 ? 4 : 5 ) ) ) );
	$rates = array();
	while ( count( $rates ) < $count ) {
		$rates[ mt_rand( 1, 99999 ) ] = array(
			'rate'     => (float) hs_rate(),
			'label'    => 'Tax',
			'shipping' => 'yes',
			'compound' => mt_rand( 1, 4 ) === 1 ? 'yes' : 'no',
		);
	}
	return $rates;
}

function hs_price( $rates, $decimals ) {
	$kind = mt_rand( 0, 9 );
	switch ( $kind ) {
		case 0:
			return (float) mt_rand( 0, 10000000 );
		case 1:
			return mt_rand( 0, 10000000 ) / pow( 10, $decimals );
		case 2:
			return ( mt_rand( 0, 1000000 ) / pow( 10, $decimals ) ) * pow( 10, $decimals );
		case 3:
		case 4:
			$first = reset( $rates );
			if ( ! $first || $first['rate'] <= 0 ) {
				return mt_rand( 0, 100000 ) / 100;
			}
			$places = 3 === $kind ? wc_get_rounding_precision() : $decimals;
			$tax    = ( mt_rand( 0, 1000000 ) + 0.5 ) / pow( 10, $places );
			return hs_ulps( $tax * 100 / $first['rate'], mt_rand( -3, 3 ) );
		case 5:
			return -1 * hs_price( $rates, $decimals );
		case 6:
			return array( 0.0, -0.0, 0.01, 1.0, 0.005, 1.005, 2.675 )[ mt_rand( 0, 6 ) ];
		case 7:
			return mt_rand() * pow( 10, mt_rand( 0, 6 ) );
		case 8:
			return mt_rand( 1, 1000 ) / 1e9;
		default:
			return hs_unit() * pow( 10, mt_rand( 0, 8 ) );
	}
}

function hs_taxes( $taxes ) {
	$out = array();
	foreach ( $taxes as $key => $value ) {
		$out[] = $key . ':' . hs_num( $value );
	}
	return implode( ' ', $out );
}

mt_srand( (int) $seed );
for ( $n = 0; $n < (int) $cases; $n++ ) {
	$decimals = array( 0, 1, 2, 2, 2, 2, 3, 4, 5 )[ mt_rand( 0, 8 ) ];
	$GLOBALS['hs_options']['woocommerce_price_num_decimals'] = $decimals;
	$rates = hs_rates();
	$price = hs_price( $rates, $decimals );
	$call  = array( 'i', 'e', 's', 'S' )[ mt_rand( 0, 3 ) ];
	$GLOBALS['hs_filters'] = array( 'woocommerce_shipping_prices_include_tax' => 'S' === $call );
	$calc  = function () use ( $call, $price, $rates ) {
		if ( 's' === $call || 'S' === $call ) {
			return WC_Tax::calc_shipping_tax( $price, $rates );
		}
		return WC_Tax::calc_tax( $price, $rates, 'i' === $call );
	};
	$GLOBALS['hs_raw'] = true;
	$raw               = $calc();
	$GLOBALS['hs_raw'] = false;
	$taxes             = $calc();
	$total = WC_Tax::get_tax_total( $taxes );
	$precision = mt_rand( 0, 6 );

	$GLOBALS['hs_options']['woocommerce_tax_round_at_subtotal'] = 'yes';
	$line_subtotal = NumberUtil::array_sum( $taxes );
	$GLOBALS['hs_options']['woocommerce_tax_round_at_subtotal'] = 'no';
	$line_rounded = NumberUtil::array_sum( array_map( 'wc_round_tax_total', $taxes ) );

	$rate_text = array();
	foreach ( $rates as $key => $rate ) {
		$rate_text[] = $key . ':' . number_format( $rate['rate'], 4, '.', '' ) . ':' . ( 'yes' === $rate['compound'] ? 'c' : 'r' );
	}
	echo implode(
		"\t",
		array(
			$include,
			$decimals,
			$call,
			hs_num( $price ),
			implode( ' ', $rate_text ),
			hs_taxes( $raw ),
			hs_taxes( $taxes ),
			hs_num( $total ),
			hs_num( $line_subtotal ),
			hs_num( $line_rounded ),
			hs_num( wc_round_tax_total( $total ) ),
			$precision,
			hs_num( wc_round_tax_total( $total, $precision ) ),
		)
	), "\n";
}
