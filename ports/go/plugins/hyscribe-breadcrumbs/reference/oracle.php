<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Breadcrumb NavXT active for the run
// without writing `active_plugins`, its option and the site's options of
// the state the X-Bcn-State header names (states.php), and these answers
// on request: X-Bcn-Golden prints the trail in every variant with the facts
// the port reads (on template_redirect, before any redirect), X-Bcn-Dump
// the site as the port reads it, X-Bcn-Urls the requests to record, X-Bcn-States
// the states' names and X-Bcn-Info the plugin's data the port keeps.
// For admin.sh: X-Bcn-User logs the request in as that user without a
// cookie, X-Bcn-Cases prints admin-cases.php, X-Bcn-Seed puts the options of one
// case in place,
// X-Bcn-Site sets the site options of a state, X-Bcn-Options prints the
// plugin's options as stored, X-Bcn-Nonce the user's nonce of an action,
// X-Bcn-Pages the published pages, X-Bcn-Front the front page options and X-Bcn-Editor adds the editor (or with
// `delete`, deletes it). With X-Bcn-User, the answers of wp_kses(),
// esc_url() and sanitize_text_field() the request asked follow the page,
// after a line `<!--bcn-fn-->`, as rows of `fn-<name>, input, answer`.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'breadcrumb-navxt/breadcrumb-navxt.php';
		return array_values( array_unique( $plugins ) );
	}
);

if ( isset( $_SERVER['HTTP_X_BCN_USER'] ) && ! function_exists( 'wp_validate_auth_cookie' ) ) {
	function wp_validate_auth_cookie( $cookie = '', $scheme = '' ) {
		return (int) $_SERVER['HTTP_X_BCN_USER'];
	}
}

if ( isset( $_SERVER['HTTP_X_BCN_SEED'] ) ) {
	$bcn_case = ( require __DIR__ . '/bcn-golden/admin-cases.php' )[ $_SERVER['HTTP_X_BCN_SEED'] ];
	foreach ( array( 'bcn_options', 'bcn_options_bk', 'bcn_version' ) as $bcn_name ) {
		delete_option( $bcn_name );
	}
	foreach ( $bcn_case['seed'] as $bcn_name => $bcn_seed ) {
		add_option( $bcn_name, $bcn_seed[0], '', 'on' === $bcn_seed[1] );
	}
	exit;
}
if ( isset( $_SERVER['HTTP_X_BCN_USER'] ) ) {
	$GLOBALS['bcn_fn'] = array();
	add_filter(
		'pre_kses',
		function ( $content, $allowed ) {
			if ( empty( $GLOBALS['bcn_fn_busy'] ) ) {
				$kind = is_array( $allowed ) ? ( isset( $allowed['meta'] ) ? 'bcn' : 'array' ) : (string) $allowed;
				$GLOBALS['bcn_fn'][ "fn-kses-$kind\0$content" ] = array( $kind, $content );
			}
			return $content;
		},
		PHP_INT_MAX,
		2
	);
	add_filter(
		'clean_url',
		function ( $good, $original, $context ) {
			if ( 'display' === $context ) {
				$GLOBALS['bcn_fn'][ "fn-esc_url\0$original" ] = array( 'url', $original, $good );
			}
			return $good;
		},
		PHP_INT_MAX,
		3
	);
	add_filter(
		'sanitize_text_field',
		function ( $filtered, $str ) {
			$GLOBALS['bcn_fn'][ "fn-sanitize_text_field\0$str" ] = array( 'text', $str, $filtered );
			return $filtered;
		},
		PHP_INT_MAX,
		2
	);
	add_action(
		'shutdown',
		function () {
			$GLOBALS['bcn_fn_busy'] = true;
			$cell = fn( $s ) => strtr( (string) $s, array( '\\' => '\\\\', "\t" => '\\t', "\n" => '\\n', "\r" => '\\r' ) );
			echo "\n<!--bcn-fn-->\n";
			foreach ( $GLOBALS['bcn_fn'] as $key => $call ) {
				$name = explode( "\0", $key, 2 )[0];
				if ( 'url' === $call[0] || 'text' === $call[0] ) {
					$answer = $call[2];
				} elseif ( 'bcn' === $call[0] ) {
					$answer = wp_kses( $call[1], apply_filters( 'bcn_allowed_html', wp_kses_allowed_html( 'post' ) ) );
				} elseif ( 'array' === $call[0] ) {
					continue;
				} else {
					$answer = wp_kses( $call[1], $call[0] );
				}
				echo $name, "\t", $cell( $call[1] ), "\t", $cell( $answer ), "\n";
			}
		},
		PHP_INT_MAX
	);
}
if ( isset( $_SERVER['HTTP_X_BCN_CASES'] ) ) {
	echo wp_json_encode( require __DIR__ . '/bcn-golden/admin-cases.php', JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	exit;
}
if ( isset( $_SERVER['HTTP_X_BCN_OPTIONS'] ) ) {
	$bcn_rows = array();
	foreach ( $wpdb->get_results( "SELECT option_name, option_value, autoload FROM {$wpdb->options} WHERE option_name IN ('bcn_options', 'bcn_options_bk', 'bcn_version') ORDER BY option_name" ) as $bcn_row ) {
		$bcn_rows[ $bcn_row->option_name ] = array( maybe_unserialize( $bcn_row->option_value ), $bcn_row->autoload );
	}
	echo wp_json_encode( (object) $bcn_rows, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	exit;
}
if ( isset( $_SERVER['HTTP_X_BCN_SITE'] ) ) {
	foreach ( ( require __DIR__ . '/bcn-golden/states.php' )[ $_SERVER['HTTP_X_BCN_SITE'] ]['site'] as $bcn_name => $bcn_value ) {
		add_filter( "pre_option_$bcn_name", fn() => $bcn_value );
	}
}
if ( isset( $_SERVER['HTTP_X_BCN_NONCE'] ) ) {
	add_action(
		'init',
		function () {
			echo wp_create_nonce( $_SERVER['HTTP_X_BCN_NONCE'] );
			exit;
		},
		1
	);
}
if ( isset( $_SERVER['HTTP_X_BCN_FRONT'] ) ) {
	add_action(
		'init',
		function () {
			$front = array();
			foreach ( array( 'show_on_front', 'page_on_front', 'page_for_posts' ) as $name ) {
				$front[ $name ] = get_option( $name );
			}
			echo wp_json_encode( $front );
			exit;
		}
	);
}
if ( isset( $_SERVER['HTTP_X_BCN_PAGES'] ) ) {
	add_action(
		'init',
		function () {
			$pages = array();
			foreach ( get_pages() as $page ) {
				$pages[] = array( $page->ID, $page->post_parent, $page->post_title );
			}
			echo wp_json_encode( $pages, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
			exit;
		}
	);
}
if ( isset( $_SERVER['HTTP_X_BCN_EDITOR'] ) ) {
	add_action(
		'init',
		function () {
			$user = get_user_by( 'login', 'bcn_editor' );
			if ( 'delete' === $_SERVER['HTTP_X_BCN_EDITOR'] ) {
				require_once ABSPATH . 'wp-admin/includes/user.php';
				echo $user ? (int) wp_delete_user( $user->ID ) : 0;
			} else {
				echo $user ? $user->ID : wp_insert_user(
					array(
						'user_login' => 'bcn_editor',
						'user_pass'  => wp_generate_password(),
						'user_email' => 'bcn_editor@example.org',
						'role'       => 'editor',
					)
				);
			}
			exit;
		},
		1
	);
}

$bcn_state_name = isset( $_SERVER['HTTP_X_BCN_STATE'] ) ? $_SERVER['HTTP_X_BCN_STATE'] : '';
if ( '' !== $bcn_state_name ) {
	$bcn_states = require __DIR__ . '/bcn-golden/states.php';
	$bcn_state  = $bcn_states[ $bcn_state_name ];
	if ( array_key_exists( 'bcn_options', $bcn_state ) ) {
		add_filter( 'pre_option_bcn_options', fn() => $bcn_state['bcn_options'] );
	}
	foreach ( $bcn_state['site'] ?? array() as $bcn_name => $bcn_value ) {
		add_filter( "pre_option_$bcn_name", fn() => $bcn_value );
	}
}

if ( isset( $_SERVER['HTTP_X_BCN_GOLDEN'] ) ) {
	add_action(
		'template_redirect',
		function () {
			require __DIR__ . '/bcn-golden/golden.php';
			exit;
		},
		1
	);
}

if ( isset( $_SERVER['HTTP_X_BCN_STATES'] ) ) {
	add_action(
		'template_redirect',
		function () {
			foreach ( require __DIR__ . '/bcn-golden/states.php' as $name => $state ) {
				echo $name, isset( $state['site'] ) ? ':site' : '', ' ';
			}
			exit;
		},
		1
	);
}
foreach ( array( 'DUMP' => 'dump.php', 'URLS' => 'urls.php', 'INFO' => 'info.php' ) as $bcn_header => $bcn_file ) {
	if ( isset( $_SERVER[ "HTTP_X_BCN_$bcn_header" ] ) ) {
		add_action(
			'template_redirect',
			function () use ( $bcn_file ) {
				require __DIR__ . "/bcn-golden/$bcn_file";
				exit;
			},
			1
		);
	}
}
