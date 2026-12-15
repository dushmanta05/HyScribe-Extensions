<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// After the import: the edge products of the F1 fixture, a scheduled and an
// ended sale, a variable product with an any-value attribute, stock states,
// products of every visibility and status, a third category level, brands
// and a second review. Run with `wp eval-file`.
$fail = function ( $what ) {
	fwrite( STDERR, "$what\n" );
	exit( 1 );
};
$term = function ( $name, $taxonomy, $parent = 0 ) use ( $fail ) {
	$made = wp_insert_term( $name, $taxonomy, array( 'parent' => $parent ) );
	if ( is_wp_error( $made ) ) {
		$fail( "term $name: " . $made->get_error_message() );
	}
	return $made['term_id'];
};
$by_slug = function ( $slug ) {
	$post = get_page_by_path( $slug, OBJECT, 'product' );
	return $post ? wc_get_product( $post->ID ) : null;
};
$hoodies = get_term_by( 'slug', 'hoodies', 'product_cat' );
$zipped  = $term( 'Zipped', 'product_cat', $hoodies->term_id );
if ( ! taxonomy_exists( 'product_brand' ) ) {
	$fail( 'no product_brand taxonomy' );
}
$acme   = $term( 'Acme', 'product_brand' );
$globex = $term( 'Globex', 'product_brand' );

$simple = function ( $slug, $name, $price, $set = null ) {
	$p = new WC_Product_Simple();
	$p->set_name( $name );
	$p->set_slug( $slug );
	$p->set_sku( 'edge-' . $slug );
	$p->set_regular_price( $price );
	$p->set_status( 'publish' );
	if ( $set ) {
		$set( $p );
	}
	$p->save();
	return $p;
};
$in = function ( $p, $cat ) {
	wp_set_object_terms( $p->get_id(), (int) $cat, 'product_cat', true );
};
$brand = function ( $p, $id ) {
	wp_set_object_terms( $p->get_id(), (int) $id, 'product_brand' );
};

$p = $simple( 'sale-scheduled', 'Scheduled sale', '30', function ( $p ) {
	$p->set_sale_price( '20' );
	$p->set_date_on_sale_from( '2037-03-01 00:00:00' );
	$p->set_date_on_sale_to( '2037-03-31 23:59:59' );
} );
$in( $p, $zipped );
$brand( $p, $acme );
$p = $simple( 'sale-ended', 'Ended sale', '30', function ( $p ) {
	$p->set_sale_price( '20' );
	$p->set_date_on_sale_from( '2026-01-01 00:00:00' );
	$p->set_date_on_sale_to( '2026-02-01 23:59:59' );
} );
$brand( $p, $globex );
$simple( 'out-of-stock', 'Out of stock', '12', function ( $p ) {
	$p->set_manage_stock( true );
	$p->set_stock_quantity( 0 );
	$p->set_stock_status( 'outofstock' );
} );
$p = $simple( 'on-backorder', 'On backorder', '14', function ( $p ) {
	$p->set_manage_stock( true );
	$p->set_stock_quantity( 0 );
	$p->set_backorders( 'notify' );
	$p->set_stock_status( 'onbackorder' );
} );
$brand( $p, $acme );
$simple( 'sold-individually', 'Sold individually', '9', function ( $p ) {
	$p->set_sold_individually( true );
} );
$simple( 'hidden-product', 'Hidden product', '8', function ( $p ) {
	$p->set_catalog_visibility( 'hidden' );
} );
$simple( 'private-product', 'Private product', '7', function ( $p ) {
	$p->set_status( 'private' );
} );
$p = $simple( 'password-product', 'Password protected', '6' );
wp_update_post( array( 'ID' => $p->get_id(), 'post_password' => 'secret' ) );
$simple( 'draft-product', 'Draft product', '5', function ( $p ) {
	$p->set_status( 'draft' );
} );

$v = new WC_Product_Variable();
$v->set_name( 'Any style' );
$v->set_slug( 'any-style' );
$v->set_sku( 'edge-any-style' );
$v->set_status( 'publish' );
$attribute = new WC_Product_Attribute();
$attribute->set_name( 'Style' );
$attribute->set_options( array( 'Plain', 'Fancy' ) );
$attribute->set_visible( true );
$attribute->set_variation( true );
$v->set_attributes( array( $attribute ) );
$v->save();
foreach ( array( array( '', '15' ), array( 'Plain', '18' ) ) as $i => $row ) {
	$variation = new WC_Product_Variation();
	$variation->set_parent_id( $v->get_id() );
	$variation->set_attributes( $row[0] === '' ? array( 'style' => '' ) : array( 'style' => $row[0] ) );
	$variation->set_regular_price( $row[1] );
	$variation->set_sku( 'edge-any-style-' . $i );
	$variation->save();
}
WC_Product_Variable::sync( $v->get_id() );

$tshirt = $by_slug( 't-shirt' );
wp_insert_comment( array(
	'comment_post_ID'      => $tshirt->get_id(),
	'comment_author'       => 'Second reviewer',
	'comment_author_email' => 'second@example.test',
	'comment_content'      => 'Fits well.',
	'comment_type'         => 'review',
	'comment_approved'     => 1,
	'comment_meta'         => array( 'rating' => 3, 'verified' => 0 ),
) );
