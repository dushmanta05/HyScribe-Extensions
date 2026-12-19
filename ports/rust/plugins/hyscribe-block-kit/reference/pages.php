<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Inserts a synced pattern for each file of patterns/, then one published
// page for each file of pages/ (its content, `%<pattern>%` naming the
// pattern's id) and a post with a banner, saved as the administrator, whom
// no content filter touches. Prints `name<TAB>id` lines, the post as `post`.
require '/var/www/html/wp-load.php';
wp_set_current_user( 1 );
$folder   = $argv[1];
$patterns = array();
foreach ( glob( "$folder/patterns/*.html" ) as $file ) {
	$name              = basename( $file, '.html' );
	$patterns[ $name ] = wp_insert_post(
		array(
			'post_title'   => $name,
			'post_content' => file_get_contents( $file ),
			'post_status'  => 'publish',
			'post_type'    => 'wp_block',
		)
	);
}
$files = glob( "$folder/pages/*.html" );
sort( $files );
foreach ( $files as $file ) {
	$content = file_get_contents( $file );
	foreach ( $patterns as $name => $id ) {
		$content = str_replace( "%$name%", (string) $id, $content );
	}
	$id = wp_insert_post(
		array(
			'post_title'   => basename( $file, '.html' ),
			'post_name'    => basename( $file, '.html' ),
			'post_content' => $content,
			'post_status'  => 'publish',
			'post_type'    => 'page',
		)
	);
	echo basename( $file, '.html' ), "\t", $id, "\n";
}
$post = wp_insert_post(
	array(
		'post_title'   => 'A post with a banner',
		'post_content' => file_get_contents( "$folder/pages/banner.html" ),
		'post_status'  => 'publish',
	)
);
echo "post\t", $post, "\n";
