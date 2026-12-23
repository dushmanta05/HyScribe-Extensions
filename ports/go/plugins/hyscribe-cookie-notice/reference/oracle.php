<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Cookie Notice active for the run without
// writing `active_plugins`; with the cookie cn_golden_state its options are
// that state of states.php, with cn_golden_user the page is that user's,
// and at the end of the page a comment holds what the port is given (the
// merged options, the request and the page's context) and what PHP answered
// for the host's functions the port calls.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'cookie-notice/cookie-notice.php';
		return array_values( array_unique( $plugins ) );
	}
);

if ( empty( $_COOKIE['cn_golden_state'] ) ) {
	return;
}

$GLOBALS['cn_golden'] = array(
	'state' => preg_replace( '/[^a-z_]/', '', $_COOKIE['cn_golden_state'] ),
	'host'  => array(),
	'codes' => array(),
);
// The state, read once the plugin's class is loaded.
function cn_golden_state() {
	static $state = null;
	if ( null === $state ) {
		$states = ( require '/tmp/cn-states.php' )();
		$state  = $states['states'][ $GLOBALS['cn_golden']['state'] ];
	}
	return $state;
}
// A legacy row as the plugin's upgrade on load leaves it, which the write
// blocked below would otherwise store.
add_filter(
	'pre_option_cookie_notice_options',
	function () {
		$options = cn_golden_state()['options'];
		$plugin  = ( new ReflectionClass( 'Cookie_Notice' ) )->newInstanceWithoutConstructor();
		$updated = $plugin->update_legacy_options( $options );
		return false === $updated ? $options : $updated;
	}
);
add_filter( 'pre_option_cookie_notice_status', fn() => cn_golden_state()['status'] ?? array( 'status' => '', 'subscription' => 'basic', 'widget_version' => '', 'threshold_exceeded' => false, 'activation_datetime' => 0 ) );
// The legacy upgrade's write is left out of the database.
add_filter( 'pre_update_option_cookie_notice_options', fn( $value, $old ) => $old, 10, 2 );

if ( ! empty( $_COOKIE['cn_golden_user'] ) ) {
	add_filter( 'determine_current_user', fn() => (int) $_COOKIE['cn_golden_user'], 100 );
}
// The admin screens as user 1 with the capabilities of the role named.
if ( ! empty( $_COOKIE['cn_golden_role'] ) ) {
	function auth_redirect() {}
	add_filter( 'determine_current_user', fn() => 1, 100 );
	add_filter( 'user_has_cap', fn() => get_role( $_COOKIE['cn_golden_role'] )->capabilities, 0 );
}

// Whether the plugin itself made the call being recorded.
function cn_golden_from_plugin() {
	foreach ( debug_backtrace( DEBUG_BACKTRACE_IGNORE_ARGS, 12 ) as $frame ) {
		if ( isset( $frame['file'] ) && str_contains( $frame['file'], '/plugins/cookie-notice/' ) ) {
			return true;
		}
	}
	return false;
}

function cn_golden_host( $name, $args, $answer ) {
	$GLOBALS['cn_golden']['host'][] = array( $name, $args, $answer );
}

add_filter(
	'pre_kses',
	function ( $content, $allowed, $protocols ) {
		static $inside = false;
		if ( $inside || ! cn_golden_from_plugin() ) {
			return $content;
		}
		$inside = true;
		$out    = wp_kses( $content, $allowed, $protocols );
		$inside = false;
		if ( 'post' === $allowed ) {
			cn_golden_host( 'wp_kses_post', array( $content ), $out );
		} else {
			foreach ( array( 'head', 'body' ) as $type ) {
				if ( Cookie_Notice()->get_allowed_html( $type ) === $allowed ) {
					cn_golden_host( 'wp_kses_' . $type, array( $content ), $out );
				}
			}
		}
		return $content;
	},
	1,
	3
);

add_filter(
	'clean_url',
	function ( $good, $original, $context ) {
		if ( cn_golden_from_plugin() ) {
			cn_golden_host( 'display' === $context ? 'esc_url' : 'esc_url_raw', array( $original ), $good );
		}
		return $good;
	},
	PHP_INT_MAX,
	3
);

add_filter(
	'do_shortcode_tag',
	function ( $output, $tag, $attr, $m ) {
		if ( in_array( $tag, array( 'cookies_accepted', 'cookies_revoke', 'cookies_policy_link' ), true ) ) {
			$GLOBALS['cn_golden']['codes'][] = array( $tag, $attr, $m[5], $output );
		}
		return $output;
	},
	PHP_INT_MAX,
	4
);

add_action(
	'wp_footer',
	function () {
		$cn      = Cookie_Notice();
		$object  = get_queried_object();
		$post    = $GLOBALS['post'] ?? null;
		$general = $cn->options['general'];
		foreach ( array_unique( array( 0, (int) ( $general['see_more_opt']['id'] ?? 0 ), 2, 900 ) ) as $id ) {
			cn_golden_host( 'get_permalink', array( $id ), get_permalink( $id ) );
		}
		cn_golden_host( 'admin_url', array( 'admin-ajax.php' ), admin_url( 'admin-ajax.php' ) );
		cn_golden_host( 'wp_create_nonce', array( 'cn_save_cases' ), wp_create_nonce( 'cn_save_cases' ) );
		$ob = function ( $callback ) {
			ob_start();
			$callback();
			return ob_get_clean();
		};
		$golden = array(
			'state'   => $GLOBALS['cn_golden']['state'],
			'options' => $general,
			'status'  => $cn->get_status(),
			'cookie'  => $_COOKIE['cookie_notice_accepted'] ?? null,
			'agent'   => $_SERVER['HTTP_USER_AGENT'] ?? null,
			'get'     => array_keys( $_GET ),
			'context' => array(
				'front'         => is_front_page(),
				'home'          => is_home(),
				'singular'      => is_singular(),
				'page'          => is_page(),
				'preview'       => is_preview(),
				'logged_in'     => is_user_logged_in(),
				'category'      => is_category(),
				'tag'           => is_tag(),
				'tax'           => is_tax(),
				'archive_post'  => is_post_type_archive( 'post' ),
				'object'        => $object instanceof WP_Post ? array( 'ID' => $object->ID, 'post_type' => $object->post_type ) : ( $object instanceof WP_Term ? array( 'term_id' => $object->term_id, 'taxonomy' => $object->taxonomy ) : null ),
				'post'          => $post instanceof WP_Post ? $post->ID : 0,
				'revoke_in_post' => is_singular() && $post instanceof WP_Post && has_shortcode( $post->post_content, 'cookies_revoke' ),
			),
			'display' => $cn->frontend->maybe_display_banner(),
			'head'    => $ob( array( $cn->frontend, 'wp_print_header_scripts' ) ),
			'foot'    => $ob( array( $cn->frontend, 'wp_print_footer_scripts' ) ),
			'codes'   => $GLOBALS['cn_golden']['codes'],
			'host'    => $GLOBALS['cn_golden']['host'],
		);
		echo '<!--cngolden ' . base64_encode( wp_json_encode( $golden, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION ) ) . '-->';
	},
	PHP_INT_MAX
);
