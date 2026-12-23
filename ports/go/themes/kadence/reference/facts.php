<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-KD-Variant names a state of
// variants.php: theme mods added to the stored ones, options and filters,
// all answered by filters so that nothing is written. After a page Kadence
// printed, it appends what the port asks of WordPress on it as a comment,
// <!--kadence-facts {json}-->: the answer of every call of calls/*.list,
// once for the page and once for each post of the main query, and what the
// theme handed WordPress (its inline CSS, styles, scripts, classes).

$kd_variants = array();
foreach ( glob( __DIR__ . '/kadence/variants-*.php' ) as $kd_file ) {
	$kd_variants = array_merge( $kd_variants, require $kd_file );
}
$kd_name     = $_SERVER['HTTP_X_KD_VARIANT'] ?? 'default';
$kd_variant  = $kd_variants[ $kd_name ] ?? array();
if ( isset( $_SERVER['HTTP_X_KD_MODS'] ) ) {
	$kd_variant['mods'] = json_decode( base64_decode( $_SERVER['HTTP_X_KD_MODS'] ), true );
}

add_filter(
	'option_theme_mods_kadence',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['kd_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_kadence',
	fn( $mods ) => empty( $GLOBALS['kd_variant']['mods'] ) ? $mods : $GLOBALS['kd_variant']['mods'],
	1
);
foreach ( $kd_variant['options'] ?? array() as $kd_option => $kd_value ) {
	add_filter( "pre_option_$kd_option", fn() => $kd_value, 20 );
}
foreach ( $kd_variant['filters'] ?? array() as $kd_hook => $kd_value ) {
	add_filter( $kd_hook, fn() => $kd_value, 20 );
}
// Public post types a variant registers, as a plugin would.
foreach ( $kd_variant['post_types'] ?? array() as $kd_type ) {
	add_action( 'init', fn() => register_post_type( $kd_type, array( 'public' => true, 'has_archive' => true ) ), 0 );
}

// Post meta a variant gives each post that lacks it (its 'meta'), as if stored.
foreach ( $kd_variant['meta'] ?? array() as $kd_key => $kd_value ) {
	add_filter(
		'default_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $kd_key ? ( $single ? $kd_value : array( $kd_value ) ) : $value,
		20,
		4
	);
}

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['kd_template'] = str_replace( get_template_directory() . '/', '', $template );
		return $template;
	},
	1000
);

// The body classes before Kadence's filter.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['kd_core_body'] = $classes;
		return $classes;
	},
	-1000
);
$kd_post_classes = array();
add_filter(
	'post_class',
	function ( $classes, $class, $post_id ) {
		$GLOBALS['kd_post_classes'][ $post_id ] = $classes;
		return $classes;
	},
	-1000,
	3
);

// One call of calls.list: what PHP answers.
function kd_fact( $kind, $name, $args ) {
	switch ( $kind ) {
		case 'is':
			return (bool) call_user_func_array( $name, $args );
		case 'get':
			return call_user_func_array( $name, $args );
		case 'print':
			ob_start();
			$r = call_user_func_array( $name, $args );
			$o = ob_get_clean();
			return '' === $o && is_string( $r ) ? $r : $o;
		case 'option':
			return get_option( $name, null );
	}
	return null;
}

function kd_facts( $scope ) {
	$out = array();
	$lines = array();
	foreach ( glob( __DIR__ . '/kadence/calls-*.list' ) as $file ) {
		$lines = array_merge( $lines, file( $file, FILE_IGNORE_NEW_LINES ) );
	}
	foreach ( $lines as $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		$c = explode( "\t", $line );
		if ( $c[0] !== $scope ) {
			continue;
		}
		foreach ( kd_expand( $c[3] ?? '', $scope ) as $text ) {
			$args = '' !== $text ? json_decode( $text, true ) : array();
			$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = kd_fact( $c[1], $c[2], $args );
		}
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post scope) or the queried object's (page scope), and a line
// with "%cat%" is recorded once for each category of that post.
function kd_expand( $text, $scope ) {
	$id   = 'post' === $scope ? get_the_ID() : get_queried_object_id();
	$text = str_replace( '"%id%"', (string) (int) $id, $text );
	if ( ! str_contains( $text, '"%cat%"' ) ) {
		return array( $text );
	}
	$terms = get_the_terms( (int) $id, 'category' );
	$out   = array();
	foreach ( is_array( $terms ) ? $terms : array() as $term ) {
		$out[] = str_replace( '"%cat%"', (string) $term->term_id, $text );
	}
	return $out;
}

add_action(
	'shutdown',
	function () {
		global $wp_query, $post;
		if ( ! did_action( 'wp_footer' ) || 'kadence' !== get_template() ) {
			return;
		}
		$page  = kd_facts( 'page' );
		$posts = array();
		foreach ( $wp_query->posts as $p ) {
			$post = $p;
			setup_postdata( $p );
			$posts[] = array(
				'id'      => $p->ID,
				'facts'   => kd_facts( 'post' ),
				'classes' => $GLOBALS['kd_post_classes'][ $p->ID ] ?? null,
			);
		}
		wp_reset_postdata();
		$meta = array();
		$ids  = array_merge( array( get_queried_object_id(), get_option( 'page_on_front' ), get_option( 'page_for_posts' ) ), wp_list_pluck( $wp_query->posts, 'ID' ) );
		// The logos' attachments, whose alt text the header reads.
		foreach ( array( 'custom_logo', 'transparent_header_logo', 'transparent_header_mobile_logo', 'header_sticky_logo', 'header_sticky_mobile_logo', 'mobile_logo' ) as $kd_logo ) {
			$ids[] = get_theme_mod( $kd_logo );
		}
		foreach ( array_unique( array_map( 'intval', $ids ) ) as $id ) {
			if ( $id > 0 ) {
				$meta[ $id ] = (object) ( get_post_meta( $id ) + array_map( fn( $v ) => array( $v ), $GLOBALS['kd_variant']['meta'] ?? array() ) );
			}
		}
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => str_starts_with( $h, 'kadence' ) || str_starts_with( $h, 'kad-' );
		$assets  = array();
		foreach ( array( 'style' => $styles, 'script' => $scripts ) as $kind => $deps ) {
			foreach ( $deps->registered as $handle => $dep ) {
				if ( ! $own( $handle ) ) {
					continue;
				}
				$assets[] = array(
					'kind'    => $kind,
					'handle'  => $handle,
					'src'     => $dep->src,
					'deps'    => $dep->deps,
					'ver'     => $dep->ver,
					'args'    => $dep->args,
					'done'    => in_array( $handle, $deps->done, true ),
					'extra'   => $dep->extra,
				);
			}
		}
		$facts = array(
			'page'      => $page,
			'posts'     => $posts,
			'mods'      => get_option( 'theme_mods_kadence', null ),
			'meta'      => (object) $meta,
			'body_core' => $GLOBALS['kd_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'width'     => $GLOBALS['content_width'] ?? null,
			'features'  => $GLOBALS['_wp_theme_features'],
			'menus'     => get_registered_nav_menus(),
			'sidebars'  => array_values( $GLOBALS['wp_registered_sidebars'] ),
			'sizes'     => wp_get_additional_image_sizes(),
			'css'       => $styles->get_data( 'kadence-global', 'after' ),
			'template'  => $GLOBALS['kd_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['kd_variant']['filters'] ?? array() ),
		);
		echo '<!--kadence-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ), '-->';
	},
	0
);
