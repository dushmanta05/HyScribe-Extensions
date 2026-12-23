<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The PHP and WordPress functions the port carries its own copy of, over
// edge cases: one row per call, its kind, input and answer as JSON, into
// tests/golden/helpers.tsv (text that is valid UTF-8 only, as the rows
// are JSON). Run in the PHP oracle's container from the
// WordPress folder; only reads:
//   docker exec -i -w /var/www/html <php> php /dev/stdin < reference/helpers-golden.php > tests/golden/helpers.tsv
require 'wp-load.php';

function row( $kind, $input, $output ) {
	echo json_encode( $kind ), "\t", json_encode( $input ), "\t", json_encode( $output ), "\n";
}

$urls = array(
	'http://example.com/a b', ' https://example.com/x?a=1&b=2', 'javascript:alert(1)', 'jAvAsCript:', 'java&#115;cript:x',
	'javascript&#58;x', 'javascript&#x3A;x', 'javascript&#0000058;x', 'javascript&colon;x', 'javascript&COLON;x', 'jav&#x09;ascript:x',
	"jav\tascript:x", "\x00javascript:x", 'java%00script:x', 'feed:http://example.com/', 'feed:javascript:x', 'feed:feed:feed:http://x/',
	'feed:', 'http://[::1]:8080/a[b]', '//example.com/x[1]', 'ex[am]ple.com/a', 'a b.php?x', 'index.php', 'mailto:a@b.c%0Dx', 'mailto:a@b.c',
	'http://a.com/%0a%0Dx', '%0A', '%0%0a0a', 'http://a.com/?q=a;//b', 'http;//a.com/', 'ftp://x/y', 'irc://x', 'HTTPS://X/Y', 'http:/x', ':foo',
	'?a=1', '#x', '/x/y', 'example.com', 'data:text/html,x', 'tel:+123', 'sms:1', 'svn+ssh://x', 'git://x', 'x/?:y', 'a/?b:c', '&#58;x',
	'https://exämple.com/ü', 'http://a.com/<b>"x"', 'http://a.com/{x}^`', '', ' ', '0', 'http://', 'https://a.com:',
	'webcal://x', 'urn:x', 'news:x', 'HTTP://a.com/x', 'feed:hTtP://x', 'javascript :x', ' javascript:x', 'java script:x',
	"java\x01script:x", "\x0bjavascript:x", 'java\\0script:x', 'java\\\\00script:x', 'a\\0', 'javascript&#x3a ;x', 'javascript&#X3A;x',
	'javascript&#x00003a;x', 'javascript&#59;x', 'javascript&#0058x', 'java&amp;script:x', 'http://a.com/&#58;&#x3a;&colon;', '9http://x',
	'a+b://x', '-a://x', 'a.b-c://x/[y]', 'http://[x]/[y]', '/[a]', 'h@x://y', 'java&#92;0script:x', 'java&#92;&#92;00script:x', 'a&#92;b:c', 'a&#1;b:c',
);
foreach ( $urls as $url ) {
	row( 'esc_url_raw', $url, esc_url_raw( $url ) );
}

$json = array(
	'{"a":1,"b":[true,false,null],"c":{"d":"e"}}', '[]', '{}', '[1,2,3]', '{"0":"a","1":"b"}', '{"1":"a","0":"b"}', '{"a":{}}', '[[],{}]',
	'"\u00e9\u20ac\ud83d\ude00"', '"\ud83d"', '"\ude00"', '"\ud83dx"', '"\u12"', '"\uZZZZ"', '"a\/b\\\\c\"d\b\f\n\r\t"', '"\x"', '"tab	in"',
	'1', '-1', '1.5', '1e3', '1E-2', '-0', '-0.0', '0.1', '12345678901234567890', '-12345678901234567890', '1.0', '01', '1.', '.5', '-', '1e', '+1',
	'true', 'false', 'null', 'tru', 'nul', ' [ 1 , 2 ] ', "\t{\n\"a\"\r:1}", '[1,]', '{"a":1,}', '{"a" 1}', '{a:1}', '[1 2]', '"unterminated', '',
	'{"a":1}x', '"é"', '{"":1}', '{"a":1,"a":2}', '{"-5":1,"05":2,"9223372036854775808":3}', '[0.30000000000000004,1e300,5e-324]',
	str_repeat( '[', 600 ) . str_repeat( ']', 600 ), '"\u0000"', '"<>&\'"', '"\ud83d\u0041"', '{"a"', '[', '{', '["a"', '{"a":', '"\ud83d\\', '[1,2', '1e400',
);
foreach ( $json as $s ) {
	$decoded = json_decode( $s, true );
	row( 'json', $s, null === $decoded && 'null' !== trim( $s ) ? false : json_encode( $decoded ) );
}

foreach ( array( 0.1, 0.75, 1.0, -0.0, 1e20, 1.5e-7, 123456789012345.678, 0.30000000000000004, 1e15, 1e14, 100.0, 2.5e+25, -1.5e-10, 0.5, 1e100 ) as $f ) {
	// A float that json_encode() writes as an integer is read back as one.
	$s = json_encode( $f );
	row( 'strval', preg_match( '/[.eE]/', $s ) ? $s : $s . '.0', (string) $f );
}
row( 'strval', '1e400', (string) INF );
row( 'strval', '-1e400', (string) -INF );

$ints = array(
	' 12abc', '+5', '--5', '1e3', '1.9e2x', '9223372036854775807', '9223372036854775808', '-9223372036854775809', '1e30', '-1e30', '0x1A', '',
	'.5', '5.', 'abc', "\n7", "\x0b7", '1e', '1e+', '-', '- 1', '3.99', '-3.99', '1e-3', '00012', '1_000', ' ', '9.9e18', '-9.9e18', '1.5e400',
);
foreach ( $ints as $s ) {
	row( 'intval', json_encode( $s ), (int) $s );
}
foreach ( array( 'true', 'false', 'null', '[]', '[1]', '1.9', '-1.9', '1e19', '-1e19', '3e30', '1.8446744073709552e19', '-2.5e19', '1e400', '-1e400' ) as $s ) {
	row( 'intval', $s, (int) json_decode( $s, true ) );
}

foreach ( array( '0', '', '0.0', '00', ' ', 'a', '0', '[]', '[0]', 'null', '0.0', '-0.0', 'false', '1' ) as $i => $s ) {
	$input = $i < 6 ? json_encode( $s ) : $s;
	row( 'truthy', $input, (bool) json_decode( $input, true ) );
}

foreach ( array( '\n\t\x41\101\\\\\q\a\v\f\e\0', 'end\\', '\x', '\xZ', '\x4', '\x414', '\400', '\08', '\r\b', '\x4a\x4A\x6f', 'plain', '\\', '\\\\\\' ) as $s ) {
	row( 'stripcslashes', $s, stripcslashes( $s ) );
}

foreach ( array( '%20a b', 'a%2Fb', '-_', 'ünï', 'Ab-9_c', '%zz', '%', 'a%41b', '', '<x>' ) as $s ) {
	row( 'sanitize_html_class', $s, sanitize_html_class( $s ) );
}

foreach ( array( 'a&amp;b<c>"\'', '&#65; &lt; &bogus; &', 'é', '' ) as $s ) {
	row( 'esc_textarea', $s, esc_textarea( $s ) );
}

foreach ( array( '&amp; &#x41; &#65; &bogus; & &#xZZ; &#; &#1114112; &#x110000; &AMP; &aMp; &nbsp; &#0; &#x0; &apos; &APOS;', "a<b>'\"", 'plain' ) as $s ) {
	row( 'esc_attr', $s, esc_attr( $s ) );
}

$atts = array(
	'a=1 b=\'2\' c="3" 4 "5" \'6\'', 'a = "x"', 'a=b=c', 'x="unclosed', '  ', '', '[]', '"a" b', '<x>', 'a="1" a="2"', 'A="B"', 'a=1/', 'é="ü"',
	'a="x\\"y"', "a='x\\'y'", 'a="<b>"', 'a="1" b', 'a-b="1" c_d=2 e:f=3', "a=\xc2\xa0x", 'title="x" link="/p/" class="a b"', '"x" = "y"',
	'0', 'a="1" "', "a=\"1\"\nb=\"2\"", 'a=', '=x', 'a="1"b="2"',
);
foreach ( $atts as $s ) {
	row( 'shortcode_parse_atts', $s, shortcode_parse_atts( $s ) );
}
