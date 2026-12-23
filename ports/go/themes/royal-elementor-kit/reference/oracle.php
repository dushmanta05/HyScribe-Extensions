<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: sets up the state X-REK-Variant names
// (variants.php) and, after the page, prints what Royal Elementor Kit asked
// of WordPress on it as a comment: <!--rek-facts {json}-->.

$rek_variants = require __DIR__ . '/rek-variants.php';
$rek_variant  = $rek_variants[ $_SERVER['HTTP_X_REK_VARIANT'] ?? 'default' ] ?? array();
$rek_comments = null;
$rek_template = null;

foreach ( $rek_variant['options'] ?? array() as $name => $value ) {
	add_filter( "pre_option_$name", fn() => $value, 20 );
}
if ( isset( $rek_variant['mods'] ) ) {
	add_filter( 'pre_option_theme_mods_royal-elementor-kit', fn() => $rek_variant['mods'], 20 );
}

add_filter(
	'template_include',
	function ( $file ) {
		global $rek_template;
		$rek_template = basename( $file );
		return $file;
	},
	1000
);

// The comments facts once comments_template() has queried them.
add_filter(
	'comments_template',
	function ( $file ) {
		global $rek_comments;
		$rek_comments = array(
			'password'      => post_password_required(),
			'have'          => have_comments(),
			'pages'         => get_comment_pages_count(),
			'page_comments' => get_option( 'page_comments' ),
		);
		return $file;
	},
	1
);

add_action(
	'shutdown',
	function () {
		global $wp_query, $rek_comments, $rek_template, $_wp_theme_features;
		if ( ! did_action( 'wp_footer' ) ) {
			return;
		}
		$posts = array();
		foreach ( $wp_query->posts as $post ) {
			$posts[] = array(
				'id'    => $post->ID,
				'title' => get_the_title( $post ),
				'thumb' => has_post_thumbnail( $post ),
				'tags'  => (bool) get_the_term_list( $post->ID, 'post_tag', '<div class="post-tags">', '', '</div>' ),
			);
		}
		$queried = is_singular() ? get_queried_object() : null;
		$theme   = wp_get_theme();
		$facts   = array(
			'template'      => $rek_template,
			'is'            => array(
				'is_singular'     => is_singular(),
				'has_custom_logo' => has_custom_logo(),
				'has_nav_menu'    => has_nav_menu( 'main' ),
			),
			'name'          => get_bloginfo( 'name' ),
			'tagline'       => get_bloginfo( 'description', 'display' ),
			'home'          => home_url( '/' ),
			'theme'         => array(
				'name'       => $theme->Name,
				'author'     => $theme->Author,
				'stylesheet' => get_stylesheet(),
			),
			'posts'         => $posts,
			'open'          => $queried ? comments_open( $queried ) : false,
			'number'        => $queried ? get_comments_number( $queried ) : 0,
			'comments'      => $rek_comments,
			'thread'        => get_option( 'thread_comments' ),
			'date_format'   => get_option( 'date_format' ),
			'activation'    => false !== get_option( 'rek_activation_time' ),
			'content_width' => $GLOBALS['content_width'] ?? null,
			'styles'        => array_values( array_filter( wp_styles()->done, fn( $h ) => str_starts_with( $h, 'royal-elementor-kit' ) ) ),
			'style_src'     => wp_styles()->registered['royal-elementor-kit-style']->src ?? null,
			'reply'         => in_array( 'comment-reply', wp_scripts()->done, true ),
			'features'      => array_keys( $_wp_theme_features ),
			'html5'         => get_theme_support( 'html5' ),
			'logo'          => get_theme_support( 'custom-logo' ),
			'background'    => get_theme_support( 'custom-background' ),
			'locations'     => get_registered_nav_menus(),
		);
		echo '<!--rek-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), '-->';
	},
	0
);
