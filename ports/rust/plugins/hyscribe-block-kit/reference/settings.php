<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// For each line `kind<TAB>value` of the list named as the argument (the
// value with C escapes), prints the line and what Getwid makes of the value
// as its option: `width` the section rule, `smooth` the animation rules,
// `disabled` whether the Testimonial block is disabled. Run in the PHP
// container with Getwid active.
require '/var/www/html/wp-load.php';
foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	list( $kind, $raw ) = explode( "\t", $line, 2 );
	$value = stripcslashes( $raw );
	$names = array(
		'width'    => 'getwid_section_content_width',
		'smooth'   => 'getwid_smooth_animation',
		'disabled' => 'getwid/testimonial::disabled',
	);
	$filter = function () use ( $value ) {
		return $value;
	};
	add_filter( 'pre_option_' . $names[ $kind ], $filter );
	if ( 'width' === $kind ) {
		$result = getwid_generate_section_content_width_css();
	} elseif ( 'smooth' === $kind ) {
		$result = getwid_generate_smooth_animation_css();
	} else {
		$blocks = getwid()->blocksManager()->getBlocks();
		$result = $blocks['getwid/testimonial']->is_disabled() ? 'yes' : 'no';
	}
	remove_filter( 'pre_option_' . $names[ $kind ], $filter );
	echo $kind, "\t", $raw, "\t", $result, "\n";
}
