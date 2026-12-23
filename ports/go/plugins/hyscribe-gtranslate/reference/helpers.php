<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints, as TSV, what PHP and WordPress answer for the helpers the port
// reimplements, over edge cases: each row the function, its arguments and
// its answer, each value tagged with its type and strings in base64.
// Only reads.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

function h_enc( $v ) {
	if ( is_string( $v ) ) {
		return array( 's' => base64_encode( $v ) );
	}
	if ( is_int( $v ) ) {
		return array( 'i' => (string) $v );
	}
	if ( is_float( $v ) ) {
		return array( 'f' => bin2hex( pack( 'E', $v ) ) );
	}
	if ( is_array( $v ) ) {
		$pairs = array();
		foreach ( $v as $k => $item ) {
			$pairs[] = array( h_enc( $k ), h_enc( $item ) );
		}
		return array( 'a' => $pairs );
	}
	return $v;
}

function h_row( $name, $args, $answer ) {
	echo $name, "\t", json_encode( h_enc( $args ) ), "\t", json_encode( h_enc( $answer ) ), "\n";
}

$strings = array( '', 'a & b', '&amp;', '&#039;', '&#39;', '&#x27;', '&#X27;', '&apos;', '&nbsp;', '&foo;', '&#0000065;', '&#00000065;', '&#x110000;', '&#55296;', '&#x0;', '&#9;', '&#X41;', '&#;', '&#x;', '& ;', '&#65', '&#x00000041;', "\xff", '<b>"q"</b> \'s\'', "line\r\nnext\n", 'a\\b', "a\\'b\\\"c\\\\d\\0e", '\\', "\x00", 'é', "\\x41\\101\\n\\t\\q\\", '\\x', '\\x4G', '\\8', "\\r\\a\\v\\b\\f", 'Iñtërnâtiônàlizætiøn', '&#x1F600;', '&#128512;', '&eacute;&Eacute;&thetasym;' );
foreach ( $strings as $s ) {
	h_row( 'esc_html', array( $s ), esc_html( $s ) );
	h_row( 'esc_js', array( $s ), esc_js( $s ) );
	h_row( 'esc_textarea', array( $s ), esc_textarea( $s ) );
	h_row( 'stripslashes', array( $s ), stripslashes( $s ) );
	h_row( 'stripcslashes', array( $s ), stripcslashes( $s ) );
	h_row( 'strtoupper', array( $s ), strtoupper( $s ) );
}

$numbers = array( '12abc', ' 12', "\n7", '1e3', '1e', '1e+', '-1.9e2', '.5', '-.5e1', '+5', '  -3 ', '-0x1A', '0b11', '9999999999999999999', '-9999999999999999999', '1.9', '', 'abc', '1.5e30', '-', '+', '0012', ' ', '1 ', '5.', 1.9, -2.5, 1e20, -1e20, 1e18, NAN, INF, true, false, null, array(), array( 1 ) );
foreach ( $numbers as $n ) {
	h_row( 'intval', array( $n ), intval( $n ) );
	if ( ! is_array( $n ) ) {
		h_row( 'strval', array( $n ), (string) $n );
	}
}
foreach ( array( 1e14, 1e15, 1e16, 1234567.5, 0.0001, 0.00001, 1e22, 0.1 + 0.2, -1.5, 1e-7, 123456789012345678.0, 2.5, 100.0, -0.0, 24.5, 1e100, 3.0e-5 ) as $f ) {
	h_row( 'strval', array( $f ), (string) $f );
	h_row( 'json_encode', array( $f ), json_encode( $f ) );
}

$loose = array( null, true, false, 0, 1, -1, '0', '1', '', 'a', '1e1', '10', ' 1', '1 ', 'abc', 0.0, 1.5, '1.5', '00', '0.0', 'null', ' ', "\n1", '1abc', '+1', '-0', 'INF', '1e1000' );
foreach ( $loose as $a ) {
	foreach ( $loose as $b ) {
		h_row( 'eq', array( $a, $b ), $a == $b );
	}
}

foreach ( array( '#fff', '#FFFFFF', '#ffff', 'fff', '#ggg', '', "#abc\n", '#abcdef ', 1, null, '#12345' ) as $c ) {
	h_row( 'sanitize_hex_color', array( $c ), sanitize_hex_color( $c ) );
}

foreach ( array( 'http://example.com', 'http://example.com/', 'https://example.com/a/b?x#y', '//example.com/x', 'HTTP://Example.com/p', 'ftp://example.com/x', '/relative', 'http:///x', 'example.com/a', 'http://u:p@h:8080/z', '' ) as $u ) {
	h_row( 'wp_make_link_relative', array( $u ), wp_make_link_relative( $u ) );
	h_row( 'host', array( $u ), wp_parse_url( $u, PHP_URL_HOST ) );
	h_row( 'scheme', array( $u ), wp_parse_url( $u, PHP_URL_SCHEME ) );
	h_row( 'strtok', array( $u ), strtok( $u, '?' ) );
}
foreach ( array( '?a=1', '??x', '/p?q', '/' ) as $u ) {
	h_row( 'strtok', array( $u ), strtok( $u, '?' ) );
}

$json = array( '{"a":1,"b":[1,2,{"c":null}],"1":"x","-1":2,"01":3}', '[1.0, 1e2, -0, 0.5, 12345678901234567890, -12345678901234567890]', '"\u00e9\ud83d\ude00\/\b\f\n\r\t\"\\\\"', '"\ud800"', '"\udc00"', '"\ud800\u0041"', '{"a":1,}', ' [ ] ', '', 'tru', '{"":1}', '{"a":1,"a":2}', '[1,2', '01', '-', '1.', '1.e5', "\"\x01\"", "\"\xff\"", '{"a" 1}', '[1 2]', 'nul', 'true ', ' false', '{}', '[]', '"\u0000"', '{"\u00e9":"x"}', '[1e400]', '"\x"', '"\u12"', str_repeat( '[', 511 ) . str_repeat( ']', 511 ), str_repeat( '[', 512 ) . str_repeat( ']', 512 ), str_repeat( '[', 513 ) . str_repeat( ']', 513 ), '1E2', '-1.5e-3', '{"a":{"b":{}}}', "\t[\n1\r]" );
foreach ( $json as $j ) {
	$decoded = json_decode( $j, true );
	h_row( 'json_decode', array( $j ), array( null === $decoded && JSON_ERROR_NONE !== json_last_error() ? 'error' : 'ok', json_encode( $decoded ) ) );
}
foreach ( array( "a\x01\x1f\x7f\u{2028}", "\xff", array( 1 => 'a' ), array( 'a', 'b' ), array(), (object) array(), array( 0 => 'x', 2 => 'y' ) ) as $v ) {
	h_row( 'json_encode', array( $v ), json_encode( $v ) );
}

$atts = array( '', ' ', ' a="1" b=\'2\' c=3 d', ' "x" \'y\' z', ' A="B"', ' a = "1" ', ' a="1"b="2"', ' a="x" ', ' 0="x" 1=y', ' a="<b>" c="<b" d="a>b<c>d"', " a=\"x\"\u{00a0}b=\"y\"\u{200b}c=z", ' a="\\n"', ' lang=de widget_look=lang_codes', ' a=', ' ""', " ''", ' a="1', ' a=\'1', ' -x=1 a-b="2" _c=\'3\'', ' a=b"c', " \t a='x'\n", ' a="\x3cb\x3e" b=\'\74\' c=\x d=\101 e="\\\\" f="\x4" g="\777"', ' a="x\\"' );
foreach ( $atts as $a ) {
	h_row( 'shortcode_parse_atts', array( $a ), shortcode_parse_atts( $a ) );
}
