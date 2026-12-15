<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// After the import: what the sample data lacks for the catalogue goldens,
// product tags, featured products, a review, and pages holding shortcodes.
// Run with `wp eval-file`.
$by_slug = function ( $slug ) {
	$post = get_page_by_path( $slug, OBJECT, 'product' );
	if ( ! $post ) {
		fwrite( STDERR, "no product $slug\n" );
		exit( 1 );
	}
	return wc_get_product( $post->ID );
};
foreach ( array(
	'hot'  => array( 'hoodie', 'hoodie-with-logo', 'beanie' ),
	'gift' => array( 'album', 'single', 'belt' ),
) as $tag => $slugs ) {
	foreach ( $slugs as $slug ) {
		wp_set_object_terms( $by_slug( $slug )->get_id(), $tag, 'product_tag', true );
	}
}
foreach ( array( 't-shirt', 'cap' ) as $slug ) {
	$p = $by_slug( $slug );
	$p->set_featured( true );
	$p->save();
}
// The importer renumbers posts but not the group's children meta.
$grouped = $by_slug( 'logo-collection' );
$grouped->set_children( array( $by_slug( 'hoodie-with-logo' )->get_id(), $by_slug( 't-shirt' )->get_id(), $by_slug( 'beanie' )->get_id() ) );
$grouped->save();
$one = $by_slug( 't-shirt' )->get_id();
$ids = implode( ',', array( $by_slug( 'hoodie-with-logo' )->get_id(), $one, $by_slug( 'beanie' )->get_id() ) );
wp_insert_comment( array(
	'comment_post_ID'      => $by_slug( 'beanie' )->get_id(),
	'comment_author'       => 'Reviewer',
	'comment_author_email' => 'reviewer@example.test',
	'comment_content'      => 'Warm and soft.',
	'comment_type'         => 'review',
	'comment_approved'     => 1,
	'comment_meta'         => array( 'rating' => 5, 'verified' => 0 ),
) );
$pages = array(
	'sc-products'        => '[products]',
	'sc-products-cols'   => '[products limit="4" columns="2"]',
	'sc-products-price'  => '[products limit="6" columns="3" orderby="price" order="DESC"]',
	'sc-products-cat'    => '[products category="hoodies" limit="3"]',
	'sc-products-sale'   => '[products on_sale="true"]',
	'sc-products-ids'    => '[products ids="%ids%"]',
	'sc-products-tag'    => '[products tag="hot"]',
	'sc-products-feat'   => '[products visibility="featured"]',
	'sc-products-title'  => '[products limit="3" orderby="title" order="ASC" class="demo"]',
	'sc-products-page'   => '[products limit="4" paginate="true"]',
	'sc-product-page'    => '[product_page id="%one%"]',
	'sc-product-cat'     => '[product_category category="music"]',
	'sc-product-single'  => '[product id="%one%"]',
	'sc-sale-products'   => '[sale_products limit="4"]',
	'sc-featured'        => '[featured_products]',
	'sc-recent'          => '[recent_products limit="4"]',
	'sc-categories'      => '[product_categories]',
	'sc-add-to-cart'     => '[add_to_cart id="%one%"]',
);
foreach ( $pages as $slug => $content ) {
	$content = strtr( $content, array( '%ids%' => $ids, '%one%' => $one ) );
	wp_insert_post( array(
		'post_type'    => 'page',
		'post_status'  => 'publish',
		'post_title'   => $slug,
		'post_name'    => $slug,
		'post_content' => $content,
	) );
}
