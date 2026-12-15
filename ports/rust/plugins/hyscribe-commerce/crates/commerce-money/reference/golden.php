<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Records commerce-money's goldens: WooCommerce 11.3.2's own money functions
// in plain PHP 8.4 over the seeded corpora of corpus.php. Run by golden.sh:
//   php golden.php <woocommerce folder> <crate folder> [<golden> <chunk>]
// With a golden and a chunk it prints that chunk's cases instead.

error_reporting( E_ALL & ~E_WARNING & ~E_NOTICE & ~E_DEPRECATED );

require __DIR__ . '/corpus.php';

const CHUNK = 1000;
const SHOWN = 100;

$wc    = $argv[1];
$crate = $argv[2];

define( 'ABSPATH', '/usr/src/wordpress/' );
define( 'WPINC', 'wp-includes' );
define( 'WC_ROUNDING_PRECISION', 6 );
define( 'WC_DISCOUNT_ROUNDING_MODE', 2 );
// WooCommerce defines it from woocommerce_prices_include_tax once per
// request; 'auto' reads the same option on every call.
define( 'WC_TAX_ROUNDING_MODE', 'auto' );

$GLOBALS['wc_options'] = array();

function get_option( $name, $default = false ) {
	if ( 'blog_charset' === $name ) {
		return 'UTF-8';
	}
	return array_key_exists( $name, $GLOBALS['wc_options'] ) ? $GLOBALS['wc_options'][ $name ] : $default;
}

function __( $text, $domain = 'default' ) {
	return $text;
}

function wc_tax_enabled() {
	return false;
}

function WC() {
	return new class() {
		public function plugin_path() {
			return $GLOBALS['wc'];
		}
	};
}

require ABSPATH . WPINC . '/plugin.php';
require ABSPATH . WPINC . '/compat.php';
require ABSPATH . WPINC . '/utf8.php';
require ABSPATH . WPINC . '/formatting.php';
require ABSPATH . WPINC . '/kses.php';
require $wc . '/src/Utilities/NumberUtil.php';

/** The source of the named top-level functions of a PHP file. */
function functions_of( string $file, array $names ): string {
	$tokens = token_get_all( file_get_contents( $file ) );
	$code   = '';
	$found  = array();
	foreach ( $tokens as $i => $token ) {
		if ( ! is_array( $token ) || T_FUNCTION !== $token[0] ) {
			continue;
		}
		$name = $tokens[ $i + 2 ][1] ?? '';
		if ( ! in_array( $name, $names, true ) ) {
			continue;
		}
		$depth = 0;
		for ( $j = $i; ; $j++ ) {
			$text  = is_array( $tokens[ $j ] ) ? $tokens[ $j ][1] : $tokens[ $j ];
			$code .= $text;
			if ( '{' === $text || ( is_array( $tokens[ $j ] ) && in_array( $tokens[ $j ][0], array( T_CURLY_OPEN, T_DOLLAR_OPEN_CURLY_BRACES ), true ) ) ) {
				++$depth;
			} elseif ( '}' === $text && 0 === --$depth ) {
				break;
			}
		}
		$code   .= "\n";
		$found[] = $name;
	}
	$missing = array_diff( $names, $found );
	if ( $missing ) {
		fwrite( STDERR, 'Not found in ' . $file . ': ' . implode( ', ', $missing ) . "\n" );
		exit( 1 );
	}
	return $code;
}

eval( functions_of( ABSPATH . WPINC . '/functions.php', array( 'wp_parse_args', '__return_true', '__return_false', 'is_utf8_charset', '_canonical_charset' ) ) . functions_of( ABSPATH . WPINC . '/load.php', array( 'absint' ) ) );
eval(
	'use Automattic\WooCommerce\Utilities\NumberUtil;' .
	functions_of( $wc . '/includes/wc-core-functions.php', array( 'wc_get_tax_rounding_mode', 'wc_get_rounding_precision', 'wc_add_number_precision', 'wc_remove_number_precision', 'wc_add_number_precision_deep', 'wc_remove_number_precision_deep', 'wc_round_discount', 'get_woocommerce_currency', 'get_woocommerce_currencies', 'get_woocommerce_currency_symbols', 'get_woocommerce_currency_symbol' ) ) .
	functions_of( $wc . '/includes/wc-formatting-functions.php', array( 'wc_trim_zeros', 'wc_round_tax_total', 'wc_format_decimal', 'wc_format_localized_price', 'wc_format_localized_decimal', 'wc_clean', 'get_woocommerce_price_format', 'wc_get_price_thousand_separator', 'wc_get_price_decimal_separator', 'wc_get_price_decimals', 'wc_price' ) )
);

use Automattic\WooCommerce\Utilities\NumberUtil;

function esc( string $text ): string {
	$out = '';
	for ( $i = 0, $n = strlen( $text ); $i < $n; $i++ ) {
		$c = $text[ $i ];
		$b = ord( $c );
		if ( '\\' === $c ) {
			$out .= '\\\\';
		} elseif ( "\t" === $c ) {
			$out .= '\t';
		} elseif ( "\n" === $c ) {
			$out .= '\n';
		} elseif ( "\r" === $c ) {
			$out .= '\r';
		} elseif ( $b < 0x20 || 0x7f === $b ) {
			$out .= sprintf( '\x%02x', $b );
		} else {
			$out .= $c;
		}
	}
	return $out;
}

function enc( $value ): string {
	if ( null === $value ) {
		return 'n';
	}
	if ( is_bool( $value ) ) {
		return $value ? 'b:1' : 'b:0';
	}
	if ( is_int( $value ) ) {
		return 'i:' . $value;
	}
	if ( is_float( $value ) ) {
		return is_nan( $value ) ? 'd:nan' : 'd:' . bin2hex( pack( 'E', $value ) );
	}
	if ( is_string( $value ) ) {
		return 's:' . esc( $value );
	}
	$items = array();
	foreach ( $value as $key => $item ) {
		$items[] = enc( $key ) . '>' . enc( $item );
	}
	return 'a[' . implode( ',', $items ) . ']';
}

/** Sets the options a case reads, missing where null. */
function options( array $options ): void {
	$GLOBALS['wc_options'] = array_filter( $options, fn( $value ) => null !== $value );
}

function decimals( Corpus $g ): int {
	$kind = $g->below( 10 );
	if ( $kind < 7 ) {
		return $g->below( 5 );
	}
	if ( 7 === $kind ) {
		return $g->below( 9 );
	}
	return 8 === $kind ? 9 + $g->below( 14 ) : 23 + $g->below( 28 );
}

const POSITIONS = array( 'left', 'right', 'left_space', 'right_space', 'LEFT', ' left', '', '0', 'right_space ' );
const FORMATS   = array( '%1$s%2$s', '%2$s%1$s', '%1$s&nbsp;%2$s', '%2$s&nbsp;%1$s' );

// Each golden: seed, cases, the case's arguments, and what PHP answers.
$goldens = array(
	'round'                 => array(
		1,
		100000,
		function ( Corpus $g ) {
			if ( $g->below( 10 ) < 6 ) {
				$places = $g->below( 9 );
				$value  = $g->half( $places );
				if ( 0 === $g->below( 4 ) ) {
					$places = $g->places();
				}
			} else {
				$value  = $g->float();
				$places = $g->places();
			}
			return array( $value, $places, 1 + $g->below( 4 ) );
		},
		fn( $v, $places, $mode ) => round( $v, $places, $mode ),
	),
	'number_util_round'     => array(
		2,
		100000,
		function ( Corpus $g ) {
			$value  = $g->mixed();
			$places = $g->places();
			return array( $value, $places, 1 + $g->below( 4 ) );
		},
		fn( $v, $places, $mode ) => NumberUtil::round( $v, $places, $mode ),
	),
	'floor'                 => array( 3, 100000, fn( Corpus $g ) => array( $g->mixed() ), fn( $v ) => NumberUtil::floor( $v ) ),
	'ceil'                  => array( 4, 100000, fn( Corpus $g ) => array( $g->mixed() ), fn( $v ) => NumberUtil::ceil( $v ) ),
	'normalize'             => array( 5, 100000, fn( Corpus $g ) => array( $g->mixed() ), fn( $v ) => NumberUtil::normalize( $v ) ),
	'number_format'         => array(
		6,
		100000,
		function ( Corpus $g ) {
			$value = 0 === $g->below( 5 ) ? (float) $g->int() : $g->float();
			$kind  = $g->below( 10 );
			if ( $kind < 6 ) {
				$decimals = $g->below( 9 );
			} elseif ( 6 === $kind ) {
				$decimals = $g->below( 61 ) - 30;
			} elseif ( 7 === $kind ) {
				$decimals = 300 + $g->below( 40 );
			} elseif ( 8 === $kind ) {
				$decimals = $g->pick( array( -2147483649, PHP_INT_MIN, -2147483648, -400, -19, -20, -21 ) );
			} else {
				$decimals = $g->below( 25 );
			}
			$point = $g->pick( Corpus::SEPARATORS );
			return array( $value, $decimals, $point, $g->pick( Corpus::SEPARATORS ) );
		},
		fn( $v, $decimals, $point, $thousands ) => number_format( $v, $decimals, $point, $thousands ),
	),
	'sprintf'               => array(
		7,
		100000,
		function ( Corpus $g ) {
			$value = $g->float();
			return array( $value, $g->below( 70 ) );
		},
		fn( $v, $precision ) => sprintf( '%.' . $precision . 'f', $v ),
	),
	'strval'                => array( 8, 100000, fn( Corpus $g ) => array( $g->float() ), fn( $v ) => (string) $v ),
	'numbers'               => array(
		9,
		100000,
		fn( Corpus $g ) => array( $g->junk( Corpus::NUMBERS ) ),
		fn( $text ) => new Answers( array( is_numeric( $text ), (float) $text, (int) $text ) ),
	),
	'cent_precision'        => array(
		23,
		420,
		function ( Corpus $g ) {
			static $i = 0;
			$decimals = $i < 400 ? $i : $g->pick( array( 1000, 2147483647, 4294967295 ) );
			++$i;
			return array( $decimals );
		},
		function ( $decimals ) {
			options( array( 'woocommerce_price_num_decimals' => (string) $decimals ) );
			// Rounding leaves a power this large as it is: pow( 10, $decimals ).
			return wc_add_number_precision( 1.0, false );
		},
	),
	'add_number_precision'  => array(
		10,
		100000,
		function ( Corpus $g ) {
			$decimals = decimals( $g );
			$value    = 0 === $g->below( 20 ) ? null : $g->float();
			return array( $value, 1 === $g->below( 2 ), $decimals );
		},
		function ( $v, $round, $decimals ) {
			options( array( 'woocommerce_price_num_decimals' => (string) $decimals ) );
			return wc_add_number_precision( $v, $round );
		},
	),
	'remove_number_precision' => array(
		11,
		100000,
		function ( Corpus $g ) {
			$value = $g->mixed();
			return array( $value, decimals( $g ) );
		},
		function ( $v, $decimals ) {
			options( array( 'woocommerce_price_num_decimals' => (string) $decimals ) );
			return wc_remove_number_precision( $v );
		},
	),
	'add_number_precision_deep' => array(
		12,
		20000,
		function ( Corpus $g ) {
			$tree  = $g->tree( 3 );
			$round = 1 === $g->below( 2 );
			return array( $tree, $round, decimals( $g ) );
		},
		function ( $v, $round, $decimals ) {
			options( array( 'woocommerce_price_num_decimals' => (string) $decimals ) );
			return wc_add_number_precision_deep( $v, $round );
		},
	),
	'remove_number_precision_deep' => array(
		13,
		20000,
		function ( Corpus $g ) {
			$tree = $g->tree( 3 );
			return array( $tree, decimals( $g ) );
		},
		function ( $v, $decimals ) {
			options( array( 'woocommerce_price_num_decimals' => (string) $decimals ) );
			return wc_remove_number_precision_deep( $v );
		},
	),
	'format_decimal'        => array( 14, 100000, fn( Corpus $g ) => format_decimal_case( $g, price_number( $g ) ), 'format_decimal_answer' ),
	'format_decimal_tags'   => array( 15, 5000, fn( Corpus $g ) => format_decimal_case( $g, $g->junk( array_merge( Corpus::PIECES, Corpus::TAGS ) ) ), 'format_decimal_answer' ),
	'round_tax_total'       => array(
		16,
		100000,
		function ( Corpus $g ) {
			$value     = $g->mixed();
			$precision = 0 === $g->below( 4 ) ? null : $g->places();
			$inclusive = 1 === $g->below( 2 );
			return array( $value, $precision, $inclusive, $g->decimals_option( true ) );
		},
		function ( $v, $precision, $inclusive, $decimals ) {
			options(
				array(
					'woocommerce_prices_include_tax' => $inclusive ? 'yes' : 'no',
					'woocommerce_price_num_decimals' => $decimals,
				)
			);
			return wc_round_tax_total( $v, $precision );
		},
	),
	'round_discount'        => array(
		17,
		100000,
		function ( Corpus $g ) {
			$value = $g->mixed();
			return array( $value, $g->places() );
		},
		fn( $v, $precision ) => wc_round_discount( $v, $precision ),
	),
	'settings'              => array(
		18,
		20000,
		fn( Corpus $g ) => settings_case( $g, true ),
		function ( $currency, $position, $decimals, $point, $thousands ) {
			settings_options( $currency, $position, $decimals, $point, $thousands );
			return new Answers( array( wc_get_price_decimals(), wc_get_price_decimal_separator(), wc_get_price_thousand_separator(), get_woocommerce_price_format(), wc_get_rounding_precision() ) );
		},
	),
	'price'                 => array(
		19,
		100000,
		function ( Corpus $g ) {
			$settings = settings_case( $g );
			$trim     = 1 === $g->below( 2 );
			$args     = array();
			if ( 0 === $g->below( 3 ) ) {
				$args['decimals'] = $g->below( 10 ) - 3;
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['decimal_separator'] = $g->pick( Corpus::SEPARATORS );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['thousand_separator'] = $g->pick( Corpus::SEPARATORS );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['currency'] = $g->pick( Corpus::CODES );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['price_format'] = $g->pick( FORMATS );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['in_span'] = 1 === $g->below( 2 );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['aria-hidden'] = 1 === $g->below( 2 );
			}
			if ( 0 === $g->below( 3 ) ) {
				$args['ex_tax_label'] = 1 === $g->below( 2 );
			}
			$price = $g->mixed();
			return array_merge( $settings, array( $trim, $args, $price ) );
		},
		function ( $currency, $position, $decimals, $point, $thousands, $trim, $args, $price ) {
			settings_options( $currency, $position, $decimals, $point, $thousands );
			remove_all_filters( 'woocommerce_price_trim_zeros' );
			add_filter( 'woocommerce_price_trim_zeros', $trim ? '__return_true' : '__return_false' );
			return wc_price( $price, $args );
		},
	),
	'trim_zeros'            => array(
		20,
		100000,
		function ( Corpus $g ) {
			if ( $g->below( 4 ) < 2 ) {
				$price = $g->mixed();
			} else {
				$price  = $g->digits( 1 + $g->below( 6 ) ) . $g->pick( Corpus::SEPARATORS );
				$price .= str_repeat( '0', $g->below( 4 ) ) . $g->pick( array( '', '', "\n", '5', "0\n" ) );
			}
			return array( $price, $g->option( Corpus::SEPARATORS ) );
		},
		function ( $price, $point ) {
			options( array( 'woocommerce_price_decimal_sep' => $point ) );
			return wc_trim_zeros( $price );
		},
	),
	'localized'             => array(
		21,
		100000,
		function ( Corpus $g ) {
			$value = $g->mixed();
			return array( $value, $g->option( Corpus::SEPARATORS ) );
		},
		function ( $value, $point ) {
			options( array( 'woocommerce_price_decimal_sep' => $point ) );
			return new Answers( array( wc_format_localized_price( $value ), wc_format_localized_decimal( $value ) ) );
		},
	),
	'currency_symbol'       => array(
		22,
		5000,
		function ( Corpus $g ) {
			$codes    = array_keys( get_woocommerce_currency_symbols() );
			$currency = 1 === $g->below( 2 ) ? $g->pick( $codes ) : $g->pick( Corpus::CODES );
			return array( $currency, $g->option( Corpus::CODES ) );
		},
		function ( $currency, $store ) {
			options( array( 'woocommerce_currency' => $store ) );
			return get_woocommerce_currency_symbol( $currency );
		},
	),
);

function settings_case( Corpus $g, bool $large = false ): array {
	$currency  = $g->option( Corpus::CODES );
	$position  = $g->option( POSITIONS );
	$decimals  = $g->decimals_option( $large );
	$point     = $g->option( Corpus::SEPARATORS );
	$thousands = $g->option( Corpus::SEPARATORS );
	return array( $currency, $position, $decimals, $point, $thousands );
}

function settings_options( $currency, $position, $decimals, $point, $thousands ): void {
	options(
		array(
			'woocommerce_currency'           => $currency,
			'woocommerce_currency_pos'       => $position,
			'woocommerce_price_num_decimals' => $decimals,
			'woocommerce_price_decimal_sep'  => $point,
			'woocommerce_price_thousand_sep' => $thousands,
		)
	);
}

function price_number( Corpus $g ) {
	$kind = $g->below( 10 );
	if ( $kind < 3 ) {
		return $g->float();
	}
	if ( 3 === $kind ) {
		return $g->int();
	}
	if ( $kind < 6 ) {
		return $g->numeric_text();
	}
	if ( $kind < 8 ) {
		return $g->junk( Corpus::PIECES );
	}
	if ( 8 === $kind ) {
		$point = $g->pick( array( ',', '٫', '.', ' ' ) );
		$text  = $g->signed( $g->decimal() );
		return str_replace( '.', $point, $text );
	}
	return $g->mixed();
}

function format_decimal_case( Corpus $g, $number ): array {
	$kind = $g->below( 10 );
	if ( $kind < 4 ) {
		$places = false;
	} elseif ( 4 === $kind ) {
		$places = '';
	} elseif ( $kind < 9 ) {
		$places = $g->below( 7 );
	} else {
		$places = $g->below( 41 ) - 20;
	}
	$trim  = 1 === $g->below( 2 );
	$point = $g->option( Corpus::SEPARATORS );
	return array( $number, $places, $trim, $point, $g->decimals_option() );
}

function format_decimal_answer( $number, $places, $trim, $point, $decimals ) {
	options(
		array(
			'woocommerce_price_decimal_sep'  => $point,
			'woocommerce_price_num_decimals' => $decimals,
		)
	);
	return wc_format_decimal( $number, $places, $trim );
}

// What wc_clean() is given and gives back in the current case.
$GLOBALS['cleaned'] = array();
add_filter(
	'sanitize_text_field',
	function ( $filtered, $text ) {
		$GLOBALS['cleaned'][] = array( $text, $filtered );
		return $filtered;
	},
	10,
	2
);

/** Several answers of one case, written one after another. */
final class Answers {
	public function __construct( public array $values ) {}
}

function answer( callable $evaluate, array $args ): string {
	try {
		$result = $evaluate( ...$args );
	} catch ( Throwable $e ) {
		return 'E:' . get_class( $e );
	}
	return $result instanceof Answers ? implode( "\t", array_map( 'enc', $result->values ) ) : enc( $result );
}

function record( string $name, array $golden, ?int $only ): ?string {
	[ $seed, $count, $make, $evaluate ] = $golden;
		$g      = new Corpus( $seed );
	$shown  = '';
	$chunks = '';
	$cleans = '';
	$chunk  = '';
	for ( $i = 0; $i < $count; $i++ ) {
		$args               = $make( $g );
		$GLOBALS['cleaned'] = array();
		$line               = implode( "\t", array_map( 'enc', $args ) ) . "\t" . answer( $evaluate, $args ) . "\n";
		foreach ( $GLOBALS['cleaned'] as [ $text, $filtered ] ) {
			$cleans .= '#clean' . "\t" . $i . "\t" . enc( $text ) . "\t" . enc( $filtered ) . "\n";
		}
		if ( $i < SHOWN ) {
			$shown .= $line;
		}
		$chunk .= $line;
		if ( 0 === ( $i + 1 ) % CHUNK || $i + 1 === $count ) {
			$index = intdiv( $i, CHUNK );
			if ( $only === $index ) {
				return $chunk;
			}
			$chunks .= '#chunk' . "\t" . $index . "\t" . hash( 'fnv1a64', $chunk ) . "\n";
			$chunk   = '';
		}
	}
	if ( null !== $only ) {
		return null;
	}
	$head = '# ' . $name . ': ' . $count . ' cases from seed ' . $seed . ', recorded by reference/golden.php from WooCommerce 11.3.2 on PHP ' . PHP_VERSION . "\n";
	return $head . $shown . $chunks . ( 'format_decimal_tags' === $name ? $cleans : '' );
}

if ( isset( $argv[3] ) ) {
	echo record( $argv[3], $goldens[ $argv[3] ], (int) $argv[4] );
	exit;
}

foreach ( $goldens as $name => $golden ) {
	file_put_contents( $crate . '/tests/golden/' . $name . '.tsv', record( $name, $golden, null ) );
}

$table = '';
foreach ( get_woocommerce_currencies() as $code => $name ) {
	$table .= "C\t" . esc( $code ) . "\t" . esc( $name ) . "\n";
}
foreach ( get_woocommerce_currency_symbols() as $code => $symbol ) {
	$table .= "S\t" . esc( $code ) . "\t" . esc( $symbol ) . "\n";
}
file_put_contents( $crate . '/tests/golden/currencies.tsv', $table );
