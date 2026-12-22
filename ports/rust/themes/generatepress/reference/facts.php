<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for reference/golden.sh: where the template loader has
// picked one of GeneratePress's templates, the answers of the host tags the
// port asks are written to /tmp/gp-facts, one line each,
// fact<TAB>kind<TAB>name<TAB>args<TAB>value, kind `is`, `get`, `print`,
// `option` or `printed`; arguments and values as tokens: b1, b0, n, i<int>,
// s<hex>. Those of the loop are its first post's. The `generate_settings`
// a request's `_gp` option gives (JSON) are set by filter, and the
// `generate_spacing_settings` of `_gps`. It only reads.
$gp_facts   = array();
$gp_options = array();
if ( isset( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] ) ) {
	parse_str( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'], $gp_options );
}
function gp_token( $value ) {
	if ( is_bool( $value ) ) {
		return $value ? 'b1' : 'b0';
	}
	if ( is_int( $value ) ) {
		return 'i' . $value;
	}
	if ( null === $value ) {
		return 'n';
	}
	if ( is_array( $value ) ) {
		$value = wp_json_encode( $value );
	}
	return 's' . bin2hex( (string) $value );
}
function gp_fact( $kind, $name, $args, $value ) {
	$GLOBALS['gp_facts'][] = implode( "\t", array( 'fact', $kind, $name, implode( ',', array_map( 'gp_token', $args ) ), gp_token( $value ) ) );
}
function gp_calls( $kind, $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		gp_fact( $kind, $tag, $call, 'is' === $kind ? (bool) call_user_func_array( $tag, $call ) : call_user_func_array( $tag, $call ) );
	}
}
function gp_printed( $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		ob_start();
		call_user_func_array( $tag, $call );
		gp_fact( 'print', $tag, $call, ob_get_clean() );
	}
}
// Settings over the stored ones, as the Customizer would save them.
if ( ! empty( $gp_options['_gp'] ) ) {
	$gp_set = json_decode( $gp_options['_gp'], true );
	add_filter( 'option_generate_settings', fn( $stored ) => array_merge( (array) $stored, $gp_set ) );
	add_filter( 'default_option_generate_settings', fn() => $gp_set );
}
if ( ! empty( $gp_options['_gps'] ) ) {
	$gp_spacing = json_decode( $gp_options['_gps'], true );
	add_filter( 'option_generate_spacing_settings', fn( $stored ) => array_merge( (array) $stored, $gp_spacing ) );
	add_filter( 'default_option_generate_spacing_settings', fn() => $gp_spacing );
}
// No cached CSS, so each variant's CSS is made from its own settings.
add_filter( 'pre_option_generate_dynamic_css_output', fn() => '' );
// A current install: GeneratePress's upgrade routine, which the port does
// not carry, finds nothing to migrate.
add_filter( 'pre_option_generate_db_version', fn() => GENERATE_VERSION );
add_filter(
	'template_include',
	function ( $template ) {
		if ( 0 !== strpos( $template, get_template_directory() . '/' ) ) {
			return $template;
		}
		gp_calls( 'is', array( array( 'is_singular' ), array( 'is_single' ), array( 'is_page' ), array( 'is_front_page' ), array( 'is_home' ), array( 'is_search' ), array( 'is_archive' ), array( 'is_category' ), array( 'is_tag' ), array( 'is_author' ), array( 'is_attachment' ), array( 'is_rtl' ), array( 'has_nav_menu', 'primary' ) ) );
		foreach ( array( 'sidebar-1', 'sidebar-2', 'header', 'footer-1', 'footer-2', 'footer-3', 'footer-4', 'footer-5', 'footer-bar', 'top-bar' ) as $area ) {
			gp_fact( 'is', 'is_active_sidebar', array( $area ), is_active_sidebar( $area ) );
		}
		foreach ( array( 'thread_comments', 'page_for_posts', 'date_format', 'time_format' ) as $name ) {
			gp_fact( 'option', $name, array(), get_option( $name ) );
		}
		gp_calls( 'get', array( array( 'get_bloginfo', 'name' ), array( 'get_bloginfo', 'description' ), array( 'get_search_query' ) ) );
		gp_printed( array( array( 'language_attributes' ), array( 'bloginfo', 'charset' ), array( 'body_class' ), array( 'the_archive_title' ), array( 'the_archive_description' ), array( 'wp_body_open' ) ) );
		gp_fact( 'check', 'template', array(), substr( $template, strlen( get_template_directory() . '/' ) ) );
		gp_fact( 'check', 'time', array(), time() );
		global $_wp_theme_features, $wp_registered_sidebars;
		gp_fact( 'printed', 'supports', array(), $_wp_theme_features );
		gp_fact( 'printed', 'sidebars', array(), array_values( $wp_registered_sidebars ) );
		gp_fact( 'printed', 'menus', array(), get_registered_nav_menus() );
		gp_fact( 'printed', 'editor_styles', array(), $GLOBALS['editor_styles'] ?? array() );
		global $wp_query;
		gp_fact( 'get', 'max_num_pages', array(), (int) $wp_query->max_num_pages );
		gp_fact( 'get', 'get_queried_object_id', array(), get_queried_object_id() );
		$GLOBALS['gp_template'] = true;
		return $template;
	},
	PHP_INT_MAX
);
add_action(
	'the_post',
	function ( $post, $query ) {
		static $done = false;
		if ( $done || empty( $GLOBALS['gp_template'] ) || ! $query->is_main_query() ) {
			return;
		}
		$done = true;
		gp_calls( 'is', array( array( 'has_post_thumbnail' ), array( 'comments_open' ), array( 'pings_open' ), array( 'have_comments' ) ) );
		gp_fact( 'is', 'post_type_supports', array(), post_type_supports( get_post_type(), 'author' ) );
		gp_calls( 'get', array( array( 'get_post_type' ), array( 'get_comments_number' ), array( 'get_the_title' ), array( 'get_permalink' ), array( 'get_the_date', 'c' ), array( 'get_the_date' ), array( 'get_the_author' ), array( 'get_the_category_list', ', ' ), array( 'get_the_tag_list', '', ', ' ), array( 'get_the_post_thumbnail', null, 'full' ) ) );
		gp_fact( 'get', 'get_author_posts_url', array(), get_author_posts_url( get_the_author_meta( 'ID' ) ) );
		gp_printed( array( array( 'post_class' ), array( 'the_excerpt' ), array( 'the_content' ), array( 'the_post_thumbnail', 'full' ) ) );
		// The theme's filters over fixed input, as the test calls them.
		gp_fact( 'filter', 'excerpt_more', array(), apply_filters( 'excerpt_more', ' [&hellip;]' ) );
		gp_fact( 'filter', 'the_content_more_link', array(), apply_filters( 'the_content_more_link', '<a class="more-link">More</a>', 'More' ) );
		$parent = (object) array( 'classes' => array( 'menu-item', 'menu-item-has-children' ) );
		$leaf   = (object) array( 'classes' => array( 'menu-item' ) );
		foreach ( array( 'primary', 'other' ) as $location ) {
			$menu = (object) array( 'theme_location' => $location, 'container_class' => 'main-nav' );
			foreach ( array( 0, 1 ) as $depth ) {
				gp_fact( 'filter', 'nav_menu_item_title', array( $location, $depth ), apply_filters( 'nav_menu_item_title', 'Item', $parent, $menu, $depth ) );
			}
			gp_fact( 'filter', 'nav_menu_link_attributes', array( $location ), apply_filters( 'nav_menu_link_attributes', array( 'href' => '#' ), $parent, $menu, 0 ) );
		}
		$other = (object) array( 'theme_location' => 'primary', 'container_class' => 'other' );
		gp_fact( 'filter', 'nav_menu_item_title', array( 'other-container', 0 ), apply_filters( 'nav_menu_item_title', 'Item', $parent, $other, 0 ) );
		gp_fact( 'filter', 'nav_menu_item_title', array( 'leaf', 0 ), apply_filters( 'nav_menu_item_title', 'Item', $leaf, (object) array( 'theme_location' => 'primary', 'container_class' => 'main-nav' ), 0 ) );
		gp_fact( 'filter', 'nav_menu_link_attributes', array( 'other-container' ), apply_filters( 'nav_menu_link_attributes', array( 'href' => '#' ), $parent, $other, 0 ) );
		gp_fact( 'filter', 'navigation_markup_template', array(), apply_filters( 'navigation_markup_template', '<nav class="navigation %1$s">%3$s</nav>', 'pagination' ) );
		gp_fact( 'filter', 'img_caption_shortcode_width', array(), apply_filters( 'img_caption_shortcode_width', 310, array(), '' ) );
	},
	10,
	2
);
add_action(
	'shutdown',
	function () {
		if ( ! empty( $GLOBALS['gp_template'] ) ) {
			file_put_contents( '/tmp/gp-facts', implode( "\n", $GLOBALS['gp_facts'] ) . "\n" );
		}
	},
	0
);
// What wp_head() and wp_footer() print is the host's, which reference/cut.py
// cuts out by these marks; the theme's own callbacks on them print again
// here, as facts of kind `printed`.
add_action( 'wp_head', fn() => print( '<!--gp:wp_head-->' ), PHP_INT_MIN );
add_action( 'wp_footer', fn() => print( '<!--gp:wp_footer-->' ), PHP_INT_MIN );
add_action(
	'wp_head',
	function () {
		foreach ( array( 'generate_add_viewport', 'generate_pingback_header' ) as $callback ) {
			ob_start();
			$callback();
			gp_fact( 'printed', $callback, array(), ob_get_clean() );
		}
		gp_fact( 'printed', 'generate-style-inline-css', array(), wp_styles()->get_data( 'generate-style', 'after' ) );
		// The theme's queued styles and scripts, and comment-reply: kind,
		// handle, file in the theme, version, inline data before.
		$queued = array();
		foreach ( array( 'style' => wp_styles(), 'script' => wp_scripts() ) as $kind => $deps ) {
			foreach ( $deps->queue as $handle ) {
				$item = $deps->registered[ $handle ] ?? null;
				$at   = $item ? strpos( (string) $item->src, '/themes/generatepress/' ) : false;
				if ( false === $at && 'comment-reply' !== $handle ) {
					continue;
				}
				$file     = false === $at ? '' : substr( $item->src, $at + strlen( '/themes/generatepress/' ) );
				$queued[] = array( $kind, $handle, $file, (string) $item->ver, $deps->get_data( $handle, 'before' ) );
			}
		}
		gp_fact( 'printed', 'queued', array(), $queued );
	},
	PHP_INT_MAX
);
add_action(
	'wp_footer',
	function () {
		foreach ( array( 'generate_do_a11y_scripts', 'generate_clone_sidebar_navigation', 'generate_do_search_modal' ) as $callback ) {
			ob_start();
			function_exists( $callback ) && $callback();
			gp_fact( 'printed', $callback, array(), ob_get_clean() );
		}
		print( '<!--/gp:wp_footer-->' );
	},
	PHP_INT_MAX
);
