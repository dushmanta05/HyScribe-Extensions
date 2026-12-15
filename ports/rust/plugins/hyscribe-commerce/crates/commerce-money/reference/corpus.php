<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// The seeded corpora of commerce-money's goldens. tests/corpus/mod.rs makes
// the same cases in the same order: change both together.

/** A xorshift32 generator and the values the corpora are made of. */
final class Corpus {
	const PIECES = array( '0', '1', '5', '9', '00', '12', '.', ',', '-', '+', 'e', 'E', ' ', "\t", "\n", "\0", "\v", "\f", '%', '%2', '%20', '%41', '%2C', 'a', 'x', 'é', '٫', "'", '"', '&', '#', ';', '$', '€', '\\', '1,234.56', '0.0', '1e3', '.5', '5.', '--', '..', '1.005', '&#36;', '&nbsp;' );
	const TAGS   = array( '<', '>', '<b>', '</b>', '<p title="9">', '<script>7</script>', '<style>8', '</style>', '<!--3-->', '<?php 4 ?>', '<!doctype>', '< 2', '<<', '<5', '<?xml 6?>', "<\n", '<a href=\'1\'>' );
	const NUMBERS = array( ' ', "\t", "\n", "\v", "\f", "\r", "\0", '+', '-', '0', '00', '1', '9', '123', '.', 'e', 'E', 'e-', 'e+', '5', '0x1A', 'inf', 'nan', 'abc', '99999999999999999999', '9223372036854775807', '9223372036854775808', '-9223372036854775808', '1e308', '1e309', '1e-400', '4.9e-324', ',', '٫', '0.1', '2.5', '1e400' );
	const PADS   = array( '', '', '', ' ', "\t", "\n", "\r", "\v", "\f", "\0", '  ' );
	const SEPARATORS = array( '.', ',', '', ' ', '&nbsp;', "'", '٫', 'ab', '\\,', '0' );
	const CODES  = array( 'USD', 'EUR', 'GBP', 'JPY', 'INR', 'BHD', 'LBP', 'AED', 'BTC', 'CHF', 'ZAR', 'KWD', 'VND', 'XOF', 'USDT', 'usd', 'XYZ', '', '0' );

	private int $x;

	public function __construct( int $seed ) {
		$this->x = $seed;
	}

	public function next(): int {
		$x  = $this->x;
		$x ^= ( $x << 13 ) & 0xffffffff;
		$x ^= $x >> 17;
		$x ^= ( $x << 5 ) & 0xffffffff;
		return $this->x = $x;
	}

	public function below( int $n ): int {
		return $this->next() % $n;
	}

	public function pick( array $items ) {
		return $items[ $this->below( count( $items ) ) ];
	}

	public function bits(): int {
		$high = $this->next();
		return ( $high << 32 ) | $this->next();
	}

	public function int(): int {
		return $this->bits() >> $this->below( 64 );
	}

	public function digits( int $n ): string {
		$text = '';
		for ( $i = 0; $i < $n; $i++ ) {
			$text .= (string) $this->below( 10 );
		}
		return $text;
	}

	public function decimal(): string {
		$whole    = $this->digits( 1 + $this->pick( array( 0, 0, 1, 2, 3, 5, 8, 14 ) ) );
		$fraction = $this->below( 13 );
		return $fraction ? $whole . '.' . $this->digits( $fraction ) : $whole;
	}

	public function signed( string $text ): string {
		return 0 === $this->below( 4 ) ? '-' . $text : $text;
	}

	public static function from_bits( int $bits ): float {
		return unpack( 'E', pack( 'J', $bits ) )[1];
	}

	public static function to_bits( float $value ): int {
		return unpack( 'J', pack( 'E', $value ) )[1];
	}

	/** A value at the half of the `$places`-th decimal, or one ulp to either side. */
	public function half( int $places ): float {
		$text  = $this->digits( 1 + $this->below( 16 - $places ) ) . '.' . $this->digits( $places ) . '5';
		$value = self::from_bits( self::to_bits( (float) $text ) + $this->below( 3 ) - 1 );
		return 0 === $this->below( 4 ) ? -$value : $value;
	}

	public function special(): float {
		return $this->pick( array( 0.0, -0.0, INF, -INF, NAN, 1.0, -1.0, 0.5, -0.5, 1.5, 2.5, 1.005, 1.015, 0.285, 1.955, 5.055, 1e15, 1e16, 9999999999999998.0, 4503599627370496.0, 4503599627370497.0, 9.2233720368547758E18, -9.2233720368547758E18, 1.7976931348623157E308, 4.9E-324, 2.2250738585072014E-308, 0.1, 0.7, 1e22, 1e23, 123456789.125 ) );
	}

	public function float(): float {
		$kind = $this->below( 10 );
		if ( $kind < 5 ) {
			return $this->half( $this->below( 9 ) );
		}
		if ( $kind < 7 ) {
			return (float) $this->signed( $this->decimal() );
		}
		if ( 7 === $kind ) {
			return self::from_bits( $this->bits() );
		}
		if ( 8 === $kind ) {
			return $this->special();
		}
		return (float) $this->int();
	}

	public function junk( array $pieces ): string {
		$text = '';
		for ( $n = $this->below( 7 ); $n > 0; $n-- ) {
			$text .= $this->pick( $pieces );
		}
		return $text;
	}

	public function numeric_text(): string {
		return $this->pick( self::PADS ) . $this->signed( $this->decimal() ) . $this->pick( self::PADS );
	}

	public function mixed() {
		$kind = $this->below( 20 );
		if ( $kind < 9 ) {
			return $this->float();
		}
		if ( $kind < 11 ) {
			return $this->int();
		}
		if ( $kind < 14 ) {
			return $this->numeric_text();
		}
		if ( $kind < 17 ) {
			return $this->junk( self::PIECES );
		}
		return array( null, true, false )[ $kind - 17 ];
	}

	public function places(): int {
		$kind = $this->below( 10 );
		if ( $kind < 7 ) {
			return $this->below( 9 );
		}
		if ( 7 === $kind ) {
			return $this->below( 41 ) - 20;
		}
		if ( 8 === $kind ) {
			return $this->below( 801 ) - 400;
		}
		return $this->pick( array( PHP_INT_MAX, PHP_INT_MIN, 2147483647, 2147483648, -2147483648, -2147483647, -2147483649, 22, 23, -22, -23, 308, 309, 325 ) );
	}

	/** An option's value, or null for a missing option. */
	public function option( array $values ) {
		return 0 === $this->below( 8 ) ? null : $this->pick( $values );
	}

	/** The decimals option; `$large` adds one too large to format a price with. */
	public function decimals_option( bool $large = false ) {
		$values = array( '2', '0', '1', '3', '4', '8', ' 3', '3 ', '3abc', '-4', '1e1', '2.9', 'abc', '', '0x10', '+5', '1e400' );
		return $this->option( $large ? array_merge( $values, array( '4294967295' ) ) : $values );
	}

	public function tree( int $depth ) {
		if ( 0 === $depth || 0 === $this->below( 3 ) ) {
			return $this->mixed();
		}
		$items = array();
		for ( $i = 0, $n = $this->below( 4 ); $i < $n; $i++ ) {
			$key           = $this->below( 2 ) ? $i : 'k' . $i;
			$items[ $key ] = $this->tree( $depth - 1 );
		}
		return $items;
	}
}
