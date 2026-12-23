<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// version_compare( $a, $b ) over pairs of versions, as the version write
// asks it of the stored hello_biz_theme_version (see golden.sh). Each line:
// a and b in hex, then -1, 0 or 1.

$versions = array(
	'', '0', '1', '1.0', '1.0.0', '1.', '.1', '1.2.2', '1.2.1', '1.2.10', '1.1.9', '1.2',
	'1.2.2.0', '1.2.2.1', '1.2.2-beta', '1.2.2beta1', '1.2.2RC1', '1.2.2rc', '1.2.2-dev',
	'1.2.2pl1', '1.2.2p', '1.2.2a', '1.2.2alpha2', '1.2.2b', '1.2.2#', '1.2.2-x', '2.0-beta',
	'2', '10', 'abc', 'dev', 'pl', '#', '#1', '-1', '1--2', '1__2', '1++2', '1 2', '1..2',
	'1.a', 'a.1', '1a', 'a1', '1.0a', "1.2.2\xc3\xa9", '99999999999999999999', '1.02.2', '01.2.2',
	'1.0.0.0.0', '1.0.0.0.1', 'v1.2.2', '1.2.2 ', ' 1.2.2', 'true', 'RC', 'beta', 'alpha',
);
foreach ( $versions as $a ) {
	foreach ( $versions as $b ) {
		echo bin2hex( $a ), "\t", bin2hex( $b ), "\t", version_compare( $a, $b ), "\n";
	}
}
