<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by oracle.php: the site as the port reads it through the host, as
// JSON, for the port's native tests. Each post a visitor may reach (its
// type, status, parent, date, raw title, the_title_attribute(), its link and
// get_the_title() for checking), each term of the taxonomies the trail reads
// with its link, each post's terms as get_the_terms() orders them, and each
// author's name and archive link.

global $wpdb;
$site  = array(
	'home'     => home_url(),
	'blogname' => get_option( 'blogname' ),
	'posts'    => array(),
	'terms'    => array(),
	'users'    => array(),
);
$taxes = array( 'category', 'post_tag', 'post_format' );
$ids   = $wpdb->get_col( "SELECT ID FROM {$wpdb->posts} WHERE post_type IN ('post','page','attachment') AND post_status IN ('publish','inherit','private','draft') ORDER BY ID" );
foreach ( $ids as $id ) {
	$post  = get_post( (int) $id );
	$entry = array(
		'type'       => $post->post_type,
		'status'     => $post->post_status,
		'parent'     => $post->post_parent,
		'date'       => $post->post_date,
		'date_gmt'   => $post->post_date_gmt,
		'title'      => $post->post_title,
		'title_attr' => the_title_attribute( array( 'post' => $post, 'echo' => false ) ),
		'the_title'  => get_the_title( $post ),
		'link'       => get_permalink( $post ),
		'terms'      => array(),
	);
	foreach ( $taxes as $tax ) {
		$terms = get_the_terms( $post, $tax );
		if ( is_array( $terms ) ) {
			$entry['terms'][ $tax ] = array_map( fn( $t ) => $t->term_id, $terms );
		}
	}
	$entry['terms']                    = (object) $entry['terms'];
	$site['posts'][ (string) $post->ID ] = $entry;
}
foreach ( $taxes as $tax ) {
	foreach ( get_terms( array( 'taxonomy' => $tax, 'hide_empty' => false ) ) as $term ) {
		$site['terms'][ (string) $term->term_id ] = array(
			'taxonomy' => $term->taxonomy,
			'name'     => $term->name,
			'slug'     => $term->slug,
			'parent'   => $term->parent,
			'link'     => get_term_link( $term ),
		);
	}
}
foreach ( get_users() as $user ) {
	$site['users'][ (string) $user->ID ] = array(
		'display_name' => $user->display_name,
		'nickname'     => $user->nickname,
		'first_name'   => $user->first_name,
		'last_name'    => $user->last_name,
		'link'         => get_author_posts_url( $user->ID ),
	);
}
echo wp_json_encode( $site, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT ), "\n";
