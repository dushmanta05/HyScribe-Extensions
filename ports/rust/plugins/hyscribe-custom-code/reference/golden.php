<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Prints what Simple Custom CSS and JS 3.56 does, as TSV, in the oracle with
// oracle.php active: its activation's roles, its post type, the snippets of
// snippets.php saved through its own save action, the tree it builds, what
// each tree key prints in each state and where it hooks. Everything it writes
// to the database is rolled back; golden.sh removes the files it saves.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

function ccj_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function ccj_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

global $wpdb, $wp_roles;
$wpdb->query( 'START TRANSACTION' );

// Activation, first as a user who may not update plugins, then as the
// administrator, then again once the role exists.
$roles_key = $wpdb->prefix . 'user_roles';
$before    = get_option( $roles_key );
wp_set_current_user( 0 );
CustomCSSandJS_Install::create_roles();
ccj_row( 'activate', 'visitor', ccj_json( get_option( $roles_key ) === $before ) );
wp_set_current_user( 1 );
CustomCSSandJS_Install::create_roles();
$after = get_option( $roles_key );
ccj_row( 'role', 'css_js_designer', ccj_json( $after['css_js_designer'] ) );
$added = array_diff_key( $after['administrator']['capabilities'], $before['administrator']['capabilities'] );
ccj_row( 'role', 'administrator', ccj_json( $added ) );
$wp_roles = new WP_Roles();
CustomCSSandJS_Install::create_roles();
ccj_row( 'activate', 'again', ccj_json( get_option( $roles_key ) === $after ) );

add_filter(
	'register_post_type_args',
	function ( $args, $name ) {
		if ( 'custom-css-js' === $name ) {
			ccj_row( 'post_type', ccj_json( $args ) );
		}
		return $args;
	},
	10,
	2
);
CustomCSSandJS_Install::register_post_type();

ccj_row( 'links', ccj_json( apply_filters( 'plugin_action_links_custom-css-js/custom-css-js.php', array( 'deactivate' => '<a>Deactivate</a>' ) ) ) );
ccj_row( 'links', ccj_json( apply_filters( 'plugin_action_links_custom-css-js/custom-css-js.php', array( '<a>one</a>', 'edit' => '<a>two</a>', 5 => '<a>three</a>' ) ) ) );

// Where each kind of tree key is printed.
$probe              = new CustomCSSandJS();
$probe->search_tree = array();
foreach ( array( 'frontend', 'admin', 'login', 'block' ) as $side ) {
	foreach ( array( 'css', 'js', 'html' ) as $language ) {
		foreach ( array( 'header', 'footer', 'body_open' ) as $type ) {
			foreach ( array( 'internal', 'external', 'both' ) as $linking ) {
				$probe->search_tree[ "$side-$language-$type-$linking" ] = array( '1.css' );
			}
		}
	}
}
$probe->search_tree['jquery'] = true;
$probe->print_code_actions();
$actions = array( 'wp_head', 'wp_footer', 'wp_body_open', 'admin_head', 'admin_footer', 'admin_body_open', 'login_head', 'login_footer', 'login_body_open' );
foreach ( array_keys( $probe->search_tree ) as $key ) {
	$found = array();
	foreach ( $actions as $action ) {
		$priority = has_action( $action, array( $probe, 'print_' . $key ) );
		if ( false !== $priority ) {
			$found[] = "$action:$priority";
		}
	}
	ccj_row( 'action', $key, implode( ',', $found ) );
}

// The snippets, saved as the editor's form posts them.
$admin = include_once WP_PLUGIN_DIR . '/custom-css-js/includes/admin-screens.php';
wp_mkdir_p( CCJ_UPLOAD_DIR );
$snippets = require __DIR__ . '/ccj-snippets.php';
foreach ( $snippets as $at => $snippet ) {
	$_POST = array(
		'custom-css-js_meta_box_nonce' => wp_create_nonce( 'options_save_meta_box_data' ),
		'post_type'                    => 'custom-css-js',
		'content'                      => wp_slash( $snippet['content'] ),
		'custom_code_language'         => $snippet['language'],
		'custom_code_linking'          => $snippet['linking'],
		'custom_code_type'             => $snippet['type'],
		'custom_code_priority'         => '5',
	);
	foreach ( $snippet['sides'] as $side ) {
		$_POST[ 'custom_code_side-' . $side ] = '1';
	}
	$locale = fn() => $snippet['locale'];
	add_filter( 'locale', $locale );
	$id = wp_insert_post(
		array(
			'post_type'    => 'custom-css-js',
			'post_status'  => $snippet['status'],
			'post_title'   => $snippet['title'],
			'post_content' => wp_slash( $snippet['content'] ),
			'post_date'    => sprintf( '2024-01-01 00:00:%02d', $at ),
		)
	);
	remove_filter( 'locale', $locale );
	if ( ! $snippet['active'] ) {
		update_post_meta( $id, '_active', 'no' );
	}
	$post = get_post( $id );
	ccj_row(
		'post',
		$id,
		$post->post_status,
		$snippet['locale'],
		ccj_json( $post->post_content ),
		ccj_json( get_post_meta( $id, 'options', true ) ),
		ccj_json( get_post_meta( $id, '_active' ) )
	);
}
$_POST = array();

// The tree as a trash or restore rebuilds it, over the published posts in
// the order the query gives them.
$admin->trash_post( 0 );
$tree = get_option( 'custom-css-js-tree' );
ccj_row( 'tree', ccj_json( $tree ) );
foreach ( get_posts( array( 'post_type' => 'custom-css-js', 'post_status' => 'publish', 'nopaging' => true ) ) as $post ) {
	ccj_row( 'found', $post->ID );
}
ccj_row( 'upload_dir', ccj_json( wp_upload_dir() ) );
ccj_row( 'jquery', ccj_json( isset( $tree['jquery'] ) && true === $tree['jquery'] ) );

// What each key prints, with or without the theme's html5 script and style
// support, the comments setting and the protocol filter.
foreach ( array( 'theme', 'none' ) as $html5 ) {
	if ( 'none' === $html5 ) {
		remove_theme_support( 'html5' );
	}
	foreach ( array( 'unset', 'kept', 'removed' ) as $comments ) {
		if ( 'unset' === $comments ) {
			delete_option( 'ccj_settings' );
		} else {
			update_option( 'ccj_settings', array( 'remove_comments' => 'removed' === $comments ) );
		}
		foreach ( array( 'relative', 'absolute' ) as $protocol ) {
			if ( 'absolute' === $protocol ) {
				add_filter( 'ccj_default_url_protocol', '__return_true' );
			}
			$state = "$html5,$comments,$protocol";
			ccj_row( 'supports', $state, ccj_json( current_theme_supports( 'html5', 'script' ) ), ccj_json( current_theme_supports( 'html5', 'style' ) ) );
			$plugin = new CustomCSSandJS();
			foreach ( array_keys( $tree ) as $key ) {
				ob_start();
				$plugin->{'print_' . $key}();
				ccj_row( 'print', $state, $key, ccj_json( ob_get_clean() ) );
			}
			remove_filter( 'ccj_default_url_protocol', '__return_true' );
		}
	}
}

// The URLs printed for linked files, through esc_url().
$base = wp_upload_dir()['baseurl'] . '/custom-css-js';
foreach ( $tree as $key => $files ) {
	if ( false === strpos( $key, 'external' ) ) {
		continue;
	}
	foreach ( $files as $file ) {
		foreach ( array( $base, str_replace( array( 'https://', 'http://' ), '//', $base ) ) as $url ) {
			ccj_row( 'esc_url', ccj_json( "$url/$file" ), ccj_json( esc_url( "$url/$file" ) ) );
		}
	}
}

// The block editor rebuild runs once, on admin_init.
ccj_row( 'admin_init', ccj_json( has_action( 'admin_init', array( $admin, 'update_custom_codes_for_block_editor' ) ) ) );
delete_option( 'ccj-custom_codes_for_block_editor' );
$admin->update_custom_codes_for_block_editor();
ccj_row( 'block_editor_rebuilt', ccj_json( get_option( 'ccj-custom_codes_for_block_editor' ) ) );

$wpdb->query( 'ROLLBACK' );
