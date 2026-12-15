<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Records the goldens of commerce-geo from WooCommerce 11.3.2 in the oracle, into /tmp/golden/.
// The corpora are seeded: the same inputs every run.
require '/var/www/html/wp-load.php';
mt_srand( 65 );
@mkdir( '/tmp/golden' );

const JSON_FLAGS = JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION;

function canon( $v ) {
	if ( is_array( $v ) && ! array_is_list( $v ) ) {
		ksort( $v );
	}
	if ( is_array( $v ) ) {
		foreach ( $v as $k => $x ) {
			$v[ $k ] = canon( $x );
		}
	}
	return $v;
}

function pairs( $map ) {
	$out = array();
	foreach ( $map as $k => $v ) {
		$out[] = array( (string) $k, $v );
	}
	return $out;
}

function put( $file, $lines ) {
	file_put_contents( "/tmp/golden/$file", implode( "\n", $lines ) . "\n" );
}

function pick( $list ) {
	$list = array_values( $list );
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}

function fresh() {
	return new WC_Countries();
}

$wc        = fresh();
$countries = $wc->get_countries();
$codes     = array_map( 'strval', array_keys( $countries ) );

// 1. The tables.
$phone_codes = array_keys( include WP_PLUGIN_DIR . '/woocommerce/i18n/phone.php' );
$data        = array(
	'countries' => pairs( $countries ),
	'states'    => array_map(
		function ( $p ) {
			return array( $p[0], pairs( $p[1] ) );
		},
		pairs( $wc->get_states() )
	),
	'continents' => array_map(
		function ( $p ) {
			return array( $p[0], $p[1]['name'], $p[1]['countries'] );
		},
		pairs( $wc->get_continents() )
	),
	'calling'    => array_map(
		function ( $c ) use ( $wc ) {
			return array( (string) $c, $wc->get_country_calling_code( (string) $c ) );
		},
		array_values( array_unique( array_merge( $codes, array_map( 'strval', $phone_codes ), array( 'XX', '' ) ) ) )
	),
	'eu'         => $wc->get_european_union_countries(),
	'eu_vat'     => $wc->get_european_union_countries( 'eu_vat' ),
	'vat'        => $wc->get_vat_countries(),
	'formats'    => pairs( $wc->get_address_formats() ),
	'rules'      => array_map(
		function ( $p ) {
			return array( $p[0], $p[1]['pattern'], $p[1]['flags'] ?? '', $p[1]['normalization'] ?? '' );
		},
		pairs( Automattic\WooCommerce\Internal\Utilities\PostcodeValidation::get_rules() )
	),
	'continent_of' => array_map(
		function ( $c ) use ( $wc ) {
			return array( $c, $wc->get_continent_code_for_country( $c ) );
		},
		array_merge( $codes, array( 'xx', ' fr ', 'Gb', '' ) )
	),
);
put( 'data.json', array( json_encode( $data, JSON_FLAGS ) ) );

// 2. Selling and shipping settings.
function with_options( $options, $fn ) {
	$hooks = array();
	foreach ( $options as $name => $value ) {
		$cb = function () use ( $value ) {
			return $value;
		};
		add_filter( "option_$name", $cb, 10, 0 );
		$hooks[ $name ] = $cb;
	}
	$result = $fn();
	foreach ( $hooks as $name => $cb ) {
		remove_filter( "option_$name", $cb, 10 );
	}
	return $result;
}

function subset( $codes, $max ) {
	$out = array();
	for ( $i = mt_rand( 0, $max ); $i > 0; $i-- ) {
		$out[] = mt_rand( 0, 9 ) ? pick( $codes ) : pick( array( 'XX', 'zz', '', 'US' ) );
	}
	return $out;
}

$lines = array();
for ( $i = 0; $i < 400; $i++ ) {
	$s       = array(
		'allowed'       => pick( array( false, '', 'all', 'all_except', 'specific', 'specific', 'other' ) ),
		'except'        => subset( $codes, 12 ),
		'specific'      => subset( $codes, 12 ),
		'ship'          => pick( array( false, '', '', 'all', 'specific', 'specific', 'disabled', 'other' ) ),
		'ship_specific' => subset( $codes, 12 ),
	);
	$options = array(
		'woocommerce_allowed_countries'          => $s['allowed'],
		'woocommerce_all_except_countries'       => $s['except'],
		'woocommerce_specific_allowed_countries' => $s['specific'],
		'woocommerce_ship_to_countries'          => $s['ship'],
		'woocommerce_specific_ship_to_countries' => $s['ship_specific'],
	);
	$r       = with_options(
		$options,
		function () {
			$w = fresh();
			$states = function ( $map ) {
				$text = '';
				foreach ( $map as $cc => $list ) {
					$text .= $cc . ':' . implode( ',', array_map( 'strval', array_keys( $list ) ) ) . ';';
				}
				return hash( 'fnv1a64', $text );
			};
			return array(
				'allowed'    => hash( 'fnv1a64', implode( ',', array_map( 'strval', array_keys( $w->get_allowed_countries() ) ) ) ),
				'shipping'   => hash( 'fnv1a64', implode( ',', array_map( 'strval', array_keys( $w->get_shipping_countries() ) ) ) ),
				'a_states'   => $states( $w->get_allowed_country_states() ),
				's_states'   => $states( $w->get_shipping_country_states() ),
				'continents' => array_map( 'strval', array_keys( $w->get_shipping_continents() ) ),
			);
		}
	);
	$lines[] = json_encode( array( $s, $r ), JSON_FLAGS );
}
put( 'settings.jsonl', $lines );

// 3. Locale and address fields.
$visibilities = array( 'hidden', 'optional', 'required' );
$combos       = array(
	array( 'hidden', 'optional', 'required' ),
	array( 'required', 'hidden', 'hidden' ),
	array( 'optional', 'required', 'optional' ),
);
$scenarios    = array(
	array( 'allowed' => 'all', 'ship' => '', 'specific' => array(), 'ship_specific' => array() ),
	array( 'allowed' => 'specific', 'ship' => 'specific', 'specific' => array( 'FR', 'CL', 'US', 'VN' ), 'ship_specific' => array( 'AT', 'JP', 'CL' ) ),
);
$extra        = array( '', '0', 'ZZ', 'default', 'us' );
$lines        = array();
$locales      = array();
function locale_json( $loc ) {
	return array_map(
		function ( $entry ) {
			return array(
				$entry[0],
				array_map(
					function ( $field ) {
						return array( $field[0], canon( $field[1] ) );
					},
					pairs( $entry[1] )
				),
			);
		},
		pairs( $loc )
	);
}
foreach ( array( 'US', 'CL', 'AT', 'GB' ) as $base ) {
	$base_filter = function () use ( $base ) {
		return $base;
	};
	add_filter( 'woocommerce_countries_base_country', $base_filter );
	foreach ( $combos as $ci => $combo ) {
		foreach ( $scenarios as $si => $sc ) {
			$options = array(
				'woocommerce_checkout_company_field'     => $combo[0],
				'woocommerce_checkout_address_2_field'   => $combo[1],
				'woocommerce_checkout_phone_field'       => $combo[2],
				'woocommerce_allowed_countries'          => $sc['allowed'],
				'woocommerce_ship_to_countries'          => $sc['ship'],
				'woocommerce_specific_allowed_countries' => $sc['specific'],
				'woocommerce_specific_ship_to_countries' => $sc['ship_specific'],
			);
			with_options(
				$options,
				function () use ( $base, $combo, $sc, $ci, $si, $codes, $extra, &$lines, &$locales ) {
					$w         = fresh();
					$locales[] = json_encode( array( array( $base, $ci, $si ), locale_json( $w->get_country_locale() ) ), JSON_FLAGS );
					foreach ( array_merge( $codes, $extra ) as $c ) {
						foreach ( array( 'billing_', 'shipping_' ) as $kind ) {
							$fields  = $w->get_address_fields( $c, $kind );
							$lines[] = json_encode( array( $base, $ci, $si, $c, $kind, hash( 'fnv1a64', json_encode( canon( pairs( $fields ) ), JSON_FLAGS ) ) ), JSON_FLAGS );
						}
					}
				}
			);
		}
	}
	remove_filter( 'woocommerce_countries_base_country', $base_filter );
}
put( 'fields.jsonl', $lines );
put( 'locale.jsonl', $locales );

// 4. Formatted addresses.
$texts   = array(
	'', '', '', 'Ann', 'Bo', "O'Brien", 'Tom & Jerry', '<b>Bold</b>', '&amp;', '&unknown;', '&#65;', ' padded ', 'ñandú', 'ß straße',
	'tab' . "\t" . 'here', '{city}', '{name}', '{country}', '0', ',', ', ,', 'a,b', 'Line' . "\n" . 'two', '東京', 'İstanbul', 'ǆ', '"quoted"',
	'12 Rue de la Paix', 'Flat 3, Block B', ' , x, ', '00', '0.0', 'x  y   z',
);
$bases   = array( 'US', 'GB', 'FR', '' );
$seps    = array( '<br/>', "\n", ', ', '' );
$cases   = array();
$all     = array_merge( $codes, array( '', 'XX', 'default', '0', 'us', ' FR ' ) );
$states  = $wc->get_states();
for ( $i = 0; $i < 9000; $i++ ) {
	$c     = ( $i < 600 ) ? $all[ $i % count( $all ) ] : pick( $all );
	$trim  = trim( $c );
	$st    = isset( $states[ $trim ] ) && $states[ $trim ] ? array_map( 'strval', array_keys( $states[ $trim ] ) ) : array();
	$state = mt_rand( 0, 3 ) && $st ? pick( $st ) : pick( array( '', 'ZZ', 'ca', 'CA', '0', 'Ile-de-France' ) );
	$addr  = array(
		'first_name' => pick( $texts ),
		'last_name'  => pick( $texts ),
		'company'    => pick( $texts ),
		'address_1'  => pick( $texts ),
		'address_2'  => pick( $texts ),
		'city'       => pick( $texts ),
		'state'      => $state,
		'postcode'   => pick( $texts ),
		'country'    => $c,
	);
	if ( $i % 7 === 0 ) {
		$addr = array_map( function () { return ''; }, $addr );
		$addr['country'] = $c;
	}
	$base  = $i % 5 === 0 ? $trim : pick( $bases );
	$force = 0 === mt_rand( 0, 5 );
	$sep   = pick( $seps );
	$base_filter = function () use ( $base ) {
		return $base;
	};
	add_filter( 'woocommerce_countries_base_country', $base_filter );
	if ( $force ) {
		add_filter( 'woocommerce_formatted_address_force_country_display', '__return_true' );
	}
	$out = fresh()->get_formatted_address( $addr, $sep );
	remove_filter( 'woocommerce_countries_base_country', $base_filter );
	remove_filter( 'woocommerce_formatted_address_force_country_display', '__return_true' );
	$cases[] = json_encode( array( $base, $force, $sep, $addr, $out ), JSON_FLAGS );
}
put( 'address.jsonl', $cases );

// 5. Postcodes.
$samples = array(
	'AT' => '1010', 'BA' => '71000', 'BE' => '1000', 'BR' => '01310-100', 'CA' => 'K1A 0B1', 'CH' => '8001', 'CZ' => '110 00',
	'DE' => '10115', 'DK' => 'DK-1050', 'EE' => '10111', 'ES' => '28001', 'FI' => '00100', 'FR' => '75001', 'GB' => 'SW1A 1AA',
	'HU' => '1011', 'IE' => 'D02 AF30', 'IN' => '110001', 'IT' => '00118', 'JP' => '100-0001', 'KH' => '120101', 'LI' => '9490',
	'LV' => 'LV-1050', 'MN' => '15160', 'NI' => '11001', 'NL' => '1011 AB', 'NO' => '0150', 'PL' => '00-950', 'PR' => '00901',
	'PT' => '1000-001', 'SE' => '114 55', 'SI' => '1000', 'SK' => '811 01', 'US' => '90210-1234', 'AU' => '2000', 'ZZ' => 'ab1',
);
$alpha   = array_merge( str_split( '0123456789' ), str_split( 'ABCDEFGHJKLMNPRSTUVWXYZabcdefghjklmnprstuvwxyz' ), array( ' ', ' ', '-', '-', "\t", "\n", "\0", '/', '.', '_', 'é', 'ß', 'İ', 'ı', 'ǆ', '東', "\u{a0}", "\x0b", "\x0c" ) );
function mutate( $s, $alpha ) {
	$chars = preg_split( '//u', $s, -1, PREG_SPLIT_NO_EMPTY );
	for ( $n = mt_rand( 0, 3 ); $n > 0; $n-- ) {
		$p = $chars ? mt_rand( 0, count( $chars ) - 1 ) : 0;
		switch ( mt_rand( 0, 4 ) ) {
			case 0:
				array_splice( $chars, $p, 0, array( pick( $alpha ) ) );
				break;
			case 1:
				array_splice( $chars, $p, 1 );
				break;
			case 2:
				if ( $chars ) {
					$chars[ $p ] = pick( $alpha );
				}
				break;
			case 3:
				$chars = array_map( 'mb_strtolower', $chars );
				break;
			case 4:
				array_splice( $chars, $p, 0, array( pick( array( ' ', '-' ) ) ) );
				break;
		}
	}
	return implode( '', $chars );
}
$rules   = array_keys( Automattic\WooCommerce\Internal\Utilities\PostcodeValidation::get_rules() );
$lines   = array();
$run     = function ( $c, $p ) use ( &$lines ) {
	$lines[] = json_encode(
		array( $c, $p, WC_Validation::is_postcode( $p, $c ), bin2hex( wc_format_postcode( $p, $c ) ), wc_normalize_postcode( $p ) ),
		JSON_FLAGS
	);
};
foreach ( array_merge( $rules, array( 'AU', 'ZZ', '', 'gb' ), array_diff( $codes, $rules ) ) as $c ) {
	$n    = in_array( $c, $rules, true ) ? 450 : 12;
	$base = $samples[ $c ] ?? '12345';
	$run( $c, '' );
	$run( $c, $base );
	for ( $i = 0; $i < $n; $i++ ) {
		switch ( mt_rand( 0, 3 ) ) {
			case 0:
				$p = mutate( $base, $alpha );
				break;
			case 1:
				$p = mutate( pick( $samples ), $alpha );
				break;
			case 2:
				$p = '';
				for ( $k = mt_rand( 0, 12 ); $k > 0; $k-- ) {
					$p .= pick( $alpha );
				}
				break;
			default:
				$p = mutate( strtolower( $base ), $alpha );
		}
		$run( $c, $p );
	}
}
put( 'postcode.jsonl', $lines );

// 6. Phone numbers.
$phone_alpha = array_merge( str_split( '0123456789' ), array( '+', '-', '(', ')', ' ', ' ', '.', '/', '#', '_', "\t", "\n", "\r", "\0", "\x0b", "\x0c", "\x01", "\x7f", 'x', 'A', 'é', '東', "\u{a0}", '*', '~' ) );
$lines       = array();
$fixed       = array( '', '+1 (555) 123-4567', '555.123.4567', '+44 20 7946 0958', '555#12', 'ext_5', '123abc', "123\0", "\0", '12 34', ' 5 ', '+', '(', 'x', '١٢٣' );
for ( $i = 0; $i < 6000 + count( $fixed ); $i++ ) {
	if ( $i < count( $fixed ) ) {
		$p = $fixed[ $i ];
	} else {
		$p = '';
		for ( $k = mt_rand( 0, 14 ); $k > 0; $k-- ) {
			$p .= pick( $i % 3 ? array_slice( $phone_alpha, 0, 17 ) : $phone_alpha );
		}
	}
	$lines[] = json_encode( array( $p, WC_Validation::is_phone( $p ), wc_format_phone_number( $p ), wc_sanitize_phone_number( $p ) ), JSON_FLAGS );
}
put( 'phone.jsonl', $lines );

// 7. Upper case of every code point.
$lines = array();
for ( $cp = 0; $cp < 0x110000; $cp++ ) {
	if ( $cp >= 0xD800 && $cp < 0xE000 ) {
		continue;
	}
	$ch = mb_chr( $cp, 'UTF-8' );
	$up = wc_strtoupper( $ch );
	if ( $up !== $ch ) {
		$lines[] = dechex( $cp ) . "\t" . bin2hex( $up );
	}
}
put( 'upper.tsv', $lines );
echo "done\n";
