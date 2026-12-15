<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Before the import: the global attributes the sample products' terms live in.
// Run with `wp eval-file`.
foreach ( array( 'Color' => 'color', 'Size' => 'size' ) as $name => $slug ) {
	$made = wc_create_attribute( array( 'name' => $name, 'slug' => $slug ) );
	if ( is_wp_error( $made ) ) {
		fwrite( STDERR, $made->get_error_message() . "\n" );
		exit( 1 );
	}
}
