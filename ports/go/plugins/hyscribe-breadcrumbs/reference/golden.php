<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by oracle.php on template_redirect: prints, as TSV rows of variant,
// arguments and answer, what Breadcrumb NavXT 7.5.2 answers on this page in
// every variant (bcn_display() and its kin, the Theme Hook Alliance filter
// and the block in each of the block variants of blocks.php), after a row
// `facts` with what the port reads of the page. Rows `fn-<name>` after them
// hold what the WordPress functions the port asks the host for answered
// here (wp_kses() with Breadcrumb NavXT's allowed HTML or `post`, esc_url()
// and wp_strip_all_tags() of each title), for the port's native tests.

function bcn_golden_cell( $text ) {
	return str_replace( array( '\\', "\t", "\n", "\r" ), array( '\\\\', '\\t', '\\n', '\\r' ), (string) $text );
}

function bcn_golden_row( $variant, $args, $answer ) {
	echo $variant, "\t", bcn_golden_cell( $args ), "\t", bcn_golden_cell( $answer ), "\n";
}

function bcn_golden_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

$conditionals = array(
	'is_front_page', 'is_home', 'is_singular', 'is_attachment', 'is_search', 'is_author', 'is_archive',
	'is_date', 'is_day', 'is_month', 'is_year', 'is_post_type_archive', 'is_category', 'is_tag', 'is_tax',
	'is_404', 'is_paged', 'in_the_loop',
);
$facts = array( 'is' => array() );
foreach ( $conditionals as $name ) {
	if ( $name() ) {
		$facts['is'][] = $name;
	}
}
$vars = array();
foreach ( array( 'paged', 'page', 'post_type', 'year', 'monthnum', 'day', 'm', 's' ) as $name ) {
	$value = get_query_var( $name, null );
	if ( null !== $value && '' !== $value && 0 !== $value ) {
		$vars[ $name ] = is_scalar( $value ) ? (string) $value : $value;
	}
}
$facts['vars']   = (object) $vars;
$facts['search'] = get_search_query();
$object          = get_queried_object();
if ( $object instanceof WP_Post ) {
	$facts['object'] = array( 'ID' => $object->ID, 'post_type' => $object->post_type );
} elseif ( $object instanceof WP_Term ) {
	$facts['object'] = array( 'term_id' => $object->term_id, 'taxonomy' => $object->taxonomy );
} elseif ( $object instanceof WP_User ) {
	$facts['object'] = array( 'ID' => $object->ID );
} else {
	$facts['object'] = null;
}
$facts['the_id']  = get_the_ID();
$facts['options'] = array();
foreach ( array( 'bcn_options', 'show_on_front', 'page_on_front', 'page_for_posts', 'permalink_structure' ) as $name ) {
	$facts['options'][ $name ] = get_option( $name );
}
$facts['search_link'] = '' === get_search_query() ? '' : get_search_link( get_search_query() );
bcn_golden_row( 'facts', '', bcn_golden_json( $facts ) );

$bcn_golden_seen = array( 'kses' => array(), 'url' => array(), 'title' => array() );
$bcn_golden_busy = false;
add_filter(
	'pre_kses',
	function ( $content, $allowed ) use ( &$bcn_golden_seen, &$bcn_golden_busy ) {
		if ( ! $bcn_golden_busy ) {
			$kind = is_array( $allowed ) ? ( isset( $allowed['meta'] ) ? 'bcn' : 'array' ) : (string) $allowed;
			$bcn_golden_seen['kses'][ $kind . "\0" . $content ] = true;
		}
		return $content;
	},
	PHP_INT_MAX,
	2
);
add_filter(
	'clean_url',
	function ( $good, $original, $context ) use ( &$bcn_golden_seen ) {
		if ( 'display' === $context ) {
			$bcn_golden_seen['url'][ $original ] = $good;
		}
		return $good;
	},
	PHP_INT_MAX,
	3
);
add_filter(
	'bcn_breadcrumb_title',
	function ( $title ) use ( &$bcn_golden_seen ) {
		$bcn_golden_seen['title'][ (string) $title ] = true;
		return $title;
	},
	PHP_INT_MAX
);

bcn_golden_row( 'display', '', bcn_display( true, true, false, true ) );
bcn_golden_row( 'unlinked', '', bcn_display( true, false, false, true ) );
bcn_golden_row( 'reverse', '', bcn_display( true, true, true, true ) );
bcn_golden_row( 'list', '', bcn_display_list( true, true, false, true ) );
bcn_golden_row( 'list-unlinked-reverse', '', bcn_display_list( true, false, true, true ) );
bcn_golden_row( 'jsonld', '', bcn_display_json_ld( true, false, true ) );
bcn_golden_row( 'jsonld-reverse', '', bcn_display_json_ld( true, true, true ) );
bcn_golden_row( 'tha', '', apply_filters( 'tha_breadcrumb_navigation', '' ) );

$blocks = require __DIR__ . '/blocks.php';
foreach ( $blocks as $name => $attrs ) {
	$block = array(
		'blockName'    => 'bcn/breadcrumb-trail',
		'attrs'        => $attrs,
		'innerBlocks'  => array(),
		'innerHTML'    => '',
		'innerContent' => array(),
	);
	bcn_golden_row( "block-$name", bcn_golden_json( (object) $attrs ), render_block( $block ) );
}

$bcn_golden_busy = true;
foreach ( array_keys( $bcn_golden_seen['kses'] ) as $key ) {
	list( $kind, $content ) = explode( "\0", $key, 2 );
	if ( 'bcn' === $kind ) {
		$answer = wp_kses( $content, apply_filters( 'bcn_allowed_html', wp_kses_allowed_html( 'post' ) ) );
	} elseif ( 'array' === $kind ) {
		continue;
	} else {
		$answer = wp_kses( $content, $kind );
	}
	bcn_golden_row( "fn-kses-$kind", $content, $answer );
}
foreach ( $bcn_golden_seen['url'] as $original => $good ) {
	bcn_golden_row( 'fn-esc_url', $original, $good );
}
foreach ( array_keys( $bcn_golden_seen['title'] ) as $title ) {
	bcn_golden_row( 'fn-wp_strip_all_tags', $title, wp_strip_all_tags( (string) $title ) );
}
