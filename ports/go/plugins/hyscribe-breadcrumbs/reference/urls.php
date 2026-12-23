<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by oracle.php: the requests golden.sh records on this fixture, one
// path and query a line, with plain links. Every published post, page and
// attachment a visitor sees, each term of the categories, tags and post
// formats, each author, each year, month and day with posts, searches, the
// second page of each archive that has one, a paginated post's second page
// and a few that are not found.

global $wpdb;
$urls = array( '/', '/?paged=2', '/?p=999999', '/?cat=999999', '/?author=999999', '/?tag=no-such-tag' );
$rows = $wpdb->get_results(
	"SELECT p.ID, p.post_type, p.post_status, p.post_content, p.post_parent FROM {$wpdb->posts} p
	LEFT JOIN {$wpdb->posts} parent ON parent.ID = p.post_parent
	WHERE ( p.post_type IN ('post','page') AND p.post_status = 'publish' AND p.post_password = '' )
	OR ( p.post_type = 'attachment' AND p.post_status = 'inherit' AND ( p.post_parent = 0 OR ( parent.post_status = 'publish' AND parent.post_password = '' ) ) )
	ORDER BY p.ID"
);
foreach ( $rows as $row ) {
	if ( 'page' === $row->post_type ) {
		$urls[] = "/?page_id={$row->ID}";
	} elseif ( 'attachment' === $row->post_type ) {
		$urls[] = "/?attachment_id={$row->ID}";
	} else {
		$urls[] = "/?p={$row->ID}";
		if ( str_contains( $row->post_content, '<!--nextpage-->' ) ) {
			$urls[] = "/?p={$row->ID}&page=2";
		}
	}
}
$per_page = (int) get_option( 'posts_per_page' );
foreach ( array( 'category' => 'cat', 'post_tag' => 'tag', 'post_format' => 'post_format' ) as $tax => $var ) {
	foreach ( get_terms( array( 'taxonomy' => $tax, 'hide_empty' => true ) ) as $term ) {
		$value  = 'cat' === $var ? $term->term_id : $term->slug;
		$urls[] = "/?$var=" . rawurlencode( $value );
		if ( $term->count > $per_page ) {
			$urls[] = "/?$var=" . rawurlencode( $value ) . '&paged=2';
		}
	}
}
foreach ( $wpdb->get_col( "SELECT DISTINCT post_author FROM {$wpdb->posts} WHERE post_type = 'post' AND post_status = 'publish' ORDER BY post_author" ) as $author ) {
	$urls[] = "/?author=$author";
}
$dates = $wpdb->get_col( "SELECT DISTINCT DATE_FORMAT(post_date, '%Y%m%d') FROM {$wpdb->posts} WHERE post_type = 'post' AND post_status = 'publish' ORDER BY 1" );
$seen  = array();
foreach ( $dates as $day ) {
	foreach ( array( substr( $day, 0, 4 ), substr( $day, 0, 6 ), $day ) as $m ) {
		if ( ! isset( $seen[ $m ] ) ) {
			$seen[ $m ] = true;
			$urls[]     = "/?m=$m";
		}
	}
}
$first   = reset( $dates );
$urls[]  = '/?year=' . substr( $first, 0, 4 ) . '&monthnum=' . substr( $first, 4, 2 ) . '&day=' . substr( $first, 6, 2 );
$urls[]  = '/?year=' . substr( $first, 0, 4 ) . '&monthnum=' . substr( $first, 4, 2 );
$urls[]  = '/?year=' . substr( $first, 0, 4 );
$urls[]  = '/?m=' . substr( $first, 0, 4 ) . '&paged=2';
foreach ( array( 'Hello', 'Template', 'a', '<b>x</b> "q" & \'s\'', 'zzzzqqq' ) as $search ) {
	$urls[] = '/?s=' . rawurlencode( $search );
}
$urls[] = '/?s=a&paged=2';
echo implode( "\n", array_unique( $urls ) ), "\n";
