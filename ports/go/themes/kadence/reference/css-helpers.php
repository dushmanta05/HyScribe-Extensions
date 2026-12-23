<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What Kadence_CSS's helpers answer for the cases of css-helpers.list on
// standard input, into tests/golden/css-helpers.tsv: method, arguments and
// answer as JSON, by tabs. add_property's answer is the CSS of one rule on
// selector a. Run in the oracle with the theme copied in (golden.sh with
// KD_KEEP=1); only reads:
//   docker exec -i <container> sh -c 'cat > /tmp/kd-css-helpers.php' < reference/css-helpers.php
//   docker exec -i <container> php /tmp/kd-css-helpers.php < reference/css-helpers.list \
//     > tests/golden/css-helpers.tsv
require '/var/www/html/wp-load.php';
require_once get_theme_root() . '/kadence/inc/class-kadence-css.php';

$kd_flags = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;
foreach ( file( 'php://stdin', FILE_IGNORE_NEW_LINES ) as $kd_line ) {
	if ( '' === $kd_line || '#' === $kd_line[0] ) {
		continue;
	}
	list( $kd_method, $kd_json ) = explode( "\t", $kd_line, 2 );
	$kd_args = json_decode( $kd_json, true );
	$kd_css  = new Kadence\Kadence_CSS();
	if ( 'add_property' === $kd_method ) {
		$kd_css->set_selector( 'a' );
		$kd_css->add_property( ...$kd_args );
		$kd_answer = $kd_css->css_output();
	} else {
		$kd_answer = $kd_css->$kd_method( ...$kd_args );
	}
	echo $kd_method, "\t", json_encode( $kd_args, $kd_flags ), "\t", json_encode( $kd_answer, $kd_flags ), "\n";
}
