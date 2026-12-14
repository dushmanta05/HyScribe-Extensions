<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What WooCommerce answers for the catalogue's parts, as text, one row per fact:
//   kind<TAB>subject<TAB>key<TAB>JSON value
// Run through `wp eval-file`, in the fixture, with the site's own options.
$out = function ( $kind, $subject, $key, $value ) {
	echo $kind, "\t", $subject, "\t", $key, "\t", wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION ), "\n";
};
$plain = function ( $value ) {
	return json_decode( wp_json_encode( $value ), true );
};

// Registrations: the post types and taxonomies with their arguments.
foreach ( array( 'product', 'product_variation' ) as $type ) {
	$object = get_post_type_object( $type );
	$out( 'post_type', $type, 'args', $plain( $object ) );
	$out( 'post_type', $type, 'taxonomies', get_object_taxonomies( $type ) );
	$out( 'post_type', $type, 'supports', array_keys( get_all_post_type_supports( $type ) ) );
}
foreach ( get_taxonomies( array(), 'objects' ) as $name => $taxonomy ) {
	if ( in_array( 'product', (array) $taxonomy->object_type, true ) ) {
		$out( 'taxonomy', $name, 'args', $plain( $taxonomy ) );
		$terms = get_terms( array( 'taxonomy' => $name, 'hide_empty' => false, 'orderby' => 'term_id' ) );
		$out( 'taxonomy', $name, 'terms', array_map( fn( $t ) => array( $t->term_id, $t->name, $t->slug, $t->parent, $t->count ), $terms ) );
	}
}
foreach ( array( 'wc-pending', 'publish' ) as $status ) {
	$out( 'post_status', $status, 'object', $plain( get_post_status_object( $status ) ) );
}

// Products, as WC_Product reads them from meta and the lookup tables.
global $wpdb;
$ids = $wpdb->get_col( "SELECT ID FROM {$wpdb->posts} WHERE post_type = 'product' ORDER BY ID" );
foreach ( $ids as $id ) {
	$p = wc_get_product( $id );
	$s = $p->get_slug();
	$out( 'product', $s, 'type', $p->get_type() );
	foreach ( array( 'name', 'status', 'catalog_visibility', 'featured', 'sku', 'price', 'regular_price', 'sale_price', 'date_on_sale_from', 'date_on_sale_to', 'total_sales', 'tax_status', 'tax_class', 'manage_stock', 'stock_quantity', 'stock_status', 'backorders', 'sold_individually', 'weight', 'length', 'width', 'height', 'virtual', 'downloadable', 'category_ids', 'tag_ids', 'image_id', 'gallery_image_ids', 'upsell_ids', 'cross_sell_ids', 'parent_id', 'children', 'average_rating', 'rating_counts', 'review_count', 'purchase_note', 'menu_order', 'reviews_allowed', 'shipping_class_id', 'product_url', 'button_text', 'default_attributes' ) as $field ) {
		$getter = 'get_' . $field;
		if ( method_exists( $p, $getter ) ) {
			$value = $p->$getter();
			$out( 'product', $s, $field, is_object( $value ) ? (string) $value : $value );
		}
	}
	foreach ( array( 'is_on_sale', 'is_in_stock', 'is_purchasable', 'is_visible', 'is_featured', 'is_virtual', 'is_downloadable', 'managing_stock', 'backorders_allowed', 'is_sold_individually', 'has_child', 'has_dimensions', 'has_weight', 'needs_shipping', 'is_taxable', 'supports_ajax_add_to_cart' ) as $check ) {
		if ( method_exists( $p, $check ) ) {
			$out( 'product', $s, $check, $p->$check() );
		}
	}
	$out( 'product', $s, 'price_html', $p->get_price_html() );
	$out( 'product', $s, 'permalink', $p->get_permalink() );
	$out( 'product', $s, 'add_to_cart_url', $p->add_to_cart_url() );
	$out( 'product', $s, 'add_to_cart_text', $p->add_to_cart_text() );
	$out( 'product', $s, 'add_to_cart_description', $p->add_to_cart_description() );
	$out( 'product', $s, 'availability', $p->get_availability() );
	$out( 'product', $s, 'stock_html', wc_get_stock_html( $p ) );
	$out( 'product', $s, 'formatted_name', $p->get_formatted_name() );
	$out( 'product', $s, 'rating_html', wc_get_rating_html( $p->get_average_rating(), $p->get_rating_count() ) );
	$out( 'product', $s, 'dimensions', wc_format_dimensions( $p->get_dimensions( false ) ) );
	$out( 'product', $s, 'related', array_values( wc_get_related_products( $p->get_id(), 5 ) ) );
	$out( 'product', $s, 'category_list', wc_get_product_category_list( $p->get_id() ) );
	$out( 'product', $s, 'attributes', array_map(
		fn( $a ) => array( $a->get_name(), $a->get_options(), $a->get_position(), $a->get_visible(), $a->get_variation(), $a->is_taxonomy(), $a->get_slugs(), wc_attribute_label( $a->get_name() ) ),
		array_values( $p->get_attributes() )
	) );
	ob_start();
	wc_display_product_attributes( $p );
	$out( 'product', $s, 'attributes_html', ob_get_clean() );
	$out( 'product', $s, 'meta_lookup', $wpdb->get_row( $wpdb->prepare( "SELECT * FROM {$wpdb->prefix}wc_product_meta_lookup WHERE product_id = %d", $id ), ARRAY_A ) );
	$out( 'product', $s, 'attributes_lookup', $wpdb->get_results( $wpdb->prepare( "SELECT taxonomy, term_id, is_variation_attribute, in_stock FROM {$wpdb->prefix}wc_product_attributes_lookup WHERE product_id = %d ORDER BY taxonomy, term_id", $id ), ARRAY_A ) );
	if ( $p->is_type( 'variable' ) ) {
		$out( 'product', $s, 'variation_prices', $p->get_variation_prices( true ) );
		$out( 'product', $s, 'variation_prices_raw', $p->get_variation_prices( false ) );
		$out( 'product', $s, 'available_variations', $p->get_available_variations( 'array' ) );
		$out( 'product', $s, 'variation_attributes', $p->get_variation_attributes() );
		$out( 'product', $s, 'variation_default_attributes', $p->get_variation_default_attributes() );
		foreach ( $p->get_children() as $child ) {
			$v = wc_get_product( $child );
			$out( 'variation', $v->get_slug(), 'data', array( $v->get_id(), $v->get_parent_id(), $v->get_name(), $v->get_attributes(), $v->get_price(), $v->get_regular_price(), $v->get_sale_price(), $v->get_stock_status(), $v->get_stock_quantity(), $v->get_sku(), $v->get_variation_description(), $v->get_price_html(), wc_get_formatted_variation( $v, true ) ) );
		}
	}
}
foreach ( $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}wc_category_lookup ORDER BY category_tree_id, category_id", ARRAY_A ) as $row ) {
	$out( 'category_lookup', $row['category_tree_id'] . '-' . $row['category_id'], 'row', $row );
}

// Prices: wc_price() over amounts and arguments, under the site's options and under others.
$amounts = array( 0, 0.5, 1, 9.99, 10, 1234.5, 1234567.891, -3.2, '12.345', '1e3' );
$sets    = array(
	'default'    => array(),
	'eur_right'  => array( 'woocommerce_currency' => 'EUR', 'woocommerce_currency_pos' => 'right_space', 'woocommerce_price_thousand_sep' => '.', 'woocommerce_price_decimal_sep' => ',' ),
	'jpy_none'   => array( 'woocommerce_currency' => 'JPY', 'woocommerce_price_num_decimals' => '0' ),
	'gbp_three'  => array( 'woocommerce_currency' => 'GBP', 'woocommerce_currency_pos' => 'left_space', 'woocommerce_price_num_decimals' => '3' ),
	'aud_right'  => array( 'woocommerce_currency' => 'AUD', 'woocommerce_currency_pos' => 'right' ),
);
foreach ( $sets as $label => $options ) {
	$filters = array();
	foreach ( $options as $name => $value ) {
		$filters[ $name ] = fn() => $value;
		add_filter( 'pre_option_' . $name, $filters[ $name ] );
	}
	foreach ( $amounts as $amount ) {
		$out( 'price', $label, "wc_price($amount)", wc_price( $amount ) );
		$out( 'price', $label, "wc_price($amount,trim)", wc_price( $amount, array( 'trim_zeros' => true ) ) );
		$out( 'price', $label, "wc_price($amount,ex_tax)", wc_price( $amount, array( 'ex_tax_label' => true, 'decimals' => 1 ) ) );
		$out( 'price', $label, "wc_price($amount,USD)", wc_price( $amount, array( 'currency' => 'USD' ) ) );
	}
	$out( 'price', $label, 'format_sale_price', wc_format_sale_price( 20, 15 ) );
	$out( 'price', $label, 'format_price_range', wc_format_price_range( 10, 20 ) );
	$out( 'price', $label, 'symbol', get_woocommerce_currency_symbol() );
	foreach ( $filters as $name => $filter ) {
		remove_filter( 'pre_option_' . $name, $filter );
	}
}
foreach ( array( '1,5', '1.234,5', '1 234', '0.10', '', 'abc', 12.5000 ) as $raw ) {
	$out( 'format', 'wc_format_decimal', (string) $raw, wc_format_decimal( $raw ) );
	$out( 'format', 'wc_format_decimal_trim', (string) $raw, wc_format_decimal( $raw, 2, true ) );
}

// The block templates the plugin registers, with their content.
$slugs = array( 'single-product', 'archive-product', 'taxonomy-product_cat', 'taxonomy-product_tag', 'taxonomy-product_attribute', 'product-search-results', 'order-confirmation', 'page-cart', 'page-checkout', 'page-coming-soon', 'single-product-v2' );
foreach ( get_block_templates( array(), 'wp_template' ) as $template ) {
	if ( 'plugin' === $template->source || in_array( $template->slug, $slugs, true ) ) {
		$out( 'template', $template->slug, 'meta', array( $template->id, $template->theme, $template->source, $template->origin, $template->type, $template->title, $template->description, $template->status, $template->has_theme_file, $template->is_custom, $template->post_types, $template->area ) );
		$out( 'template', $template->slug, 'content', $template->content );
	}
}
foreach ( get_block_templates( array(), 'wp_template_part' ) as $part ) {
	if ( 'plugin' === $part->source ) {
		$out( 'template_part', $part->slug, 'meta', array( $part->id, $part->theme, $part->source, $part->title, $part->area ) );
		$out( 'template_part', $part->slug, 'content', $part->content );
	}
}
$registry = WP_Block_Type_Registry::get_instance();
foreach ( $registry->get_all_registered() as $name => $type ) {
	if ( str_starts_with( $name, 'woocommerce/' ) && $type->is_dynamic() ) {
		$out( 'block', $name, 'dynamic', array( $type->api_version, $type->title, $type->category, $type->attributes, $type->uses_context, $type->provides_context, $type->supports ) );
	}
}
