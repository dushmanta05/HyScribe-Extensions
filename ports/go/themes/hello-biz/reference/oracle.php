<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: sets up the state X-HB-Variant names
// (variants.php) and, after the page, prints what Hello Biz asked of
// WordPress on it as a comment: <!--hello-biz-facts {json}-->.

$hb_variants = require __DIR__ . '/hello-biz-variants.php';
$hb_variant  = $hb_variants[ $_SERVER['HTTP_X_HB_VARIANT'] ?? 'default' ] ?? array();
$hb_comments = null;

foreach ( $hb_variant['filters'] ?? array() as $hook => $value ) {
	add_filter( $hook, fn() => $value, 20 );
}
foreach ( $hb_variant['options'] ?? array() as $name => $value ) {
	add_filter( "pre_option_$name", fn() => $value, 20 );
}

// The comments facts once comments_template() has queried them.
add_filter(
	'comments_template',
	function ( $file ) {
		global $hb_comments;
		$hb_comments = array(
			'supports' => post_type_supports( get_post_type(), 'comments' ),
			'have'     => have_comments(),
			'open'     => comments_open(),
			'number'   => get_comments_number(),
		);
		return $file;
	},
	1
);

add_action(
	'shutdown',
	function () use ( $hb_variant ) {
		global $wp_query, $hb_comments, $_wp_theme_features;
		if ( ! did_action( 'wp_footer' ) ) {
			return;
		}
		$posts = array();
		foreach ( $wp_query->posts as $post ) {
			$posts[] = array(
				'id'    => $post->ID,
				'tag'   => has_tag( '', $post ),
				'thumb' => has_post_thumbnail( $post ),
			);
		}
		$menu = fn( $location ) => (bool) wp_nav_menu(
			array(
				'theme_location' => $location,
				'fallback_cb'    => false,
				'container'      => false,
				'echo'           => false,
			)
		);
		$excerpt = is_singular() ? get_queried_object()->post_excerpt : '';
		$styles  = array_values( array_filter( wp_styles()->done, fn( $h ) => str_starts_with( $h, 'hello-biz' ) ) );
		$facts   = array(
			'is'            => array(
				'is_singular'     => is_singular(),
				'is_archive'      => is_archive(),
				'is_home'         => is_home(),
				'is_search'       => is_search(),
				'is_rtl'          => is_rtl(),
				'is_admin'        => is_admin(),
				'has_custom_logo' => has_custom_logo(),
			),
			'name'          => get_bloginfo( 'name' ),
			'tagline'       => get_bloginfo( 'description', 'display' ),
			'home'          => home_url( '/' ),
			'query'         => get_search_query(),
			'found'         => (int) $wp_query->found_posts,
			'pages'         => (int) $wp_query->max_num_pages,
			'posts'         => $posts,
			'comments'      => $hb_comments,
			'settings'      => get_option( 'ehp_theme_settings', null ),
			'thread'        => get_option( 'thread_comments' ),
			'menu1'         => $menu( 'menu-1' ),
			'menu2'         => $menu( 'menu-2' ),
			'filters'       => (object) ( $hb_variant['filters'] ?? array() ),
			'excerpt'       => $excerpt,
			'stripped'      => wp_strip_all_tags( $excerpt ),
			'content_width' => $GLOBALS['content_width'] ?? null,
			'styles'        => $styles,
			'features'      => array_keys( $_wp_theme_features ),
			'html5'         => get_theme_support( 'html5' ),
			'logo'          => get_theme_support( 'custom-logo' ),
			'locations'     => get_registered_nav_menus(),
		);
		echo '<!--hello-biz-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), '-->';
	},
	0
);
