<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 and Contact Form CFDB7
// active for the run without writing `active_plugins`, and no mail sent.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		$plugins[] = 'contact-form-cfdb7/contact-form-cfdb-7.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter( 'pre_wp_mail', '__return_true' );
