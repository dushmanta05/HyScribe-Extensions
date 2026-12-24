<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records WPFront Scroll Top 3.1.0's answers (its 4.0 code, which a new
// install runs), with the PHP CLI in a WordPress root that has the plugin in
// wp-content/plugins. WordPress loads with this plugin alone active and no
// theme. Its version options are given by filters, so its installer and
// updater write nothing. Prints JSON lines:
// - "normalize": a settings payload and what the plugin keeps of it
// - "front": a stored option and a page, and what the front end does there
// - "rest": a request to its settings route, run in a database transaction
//   that is rolled back, with the user, the answer and the option it stored
// - "sanitize": a generated string and what the settings keep of it as a
//   URL, CSS, a colour and text, and esc_url() of it
// The plugins URL is written as {plugins}.

$golden_filter = function ( $value ) {
	return array(
		array(
			'function'      => function () use ( $value ) {
				return $value;
			},
			'accepted_args' => 1,
		),
	);
};
$GLOBALS['wp_filter'] = array(
	'pre_option_active_plugins'                    => array( 10 => $golden_filter( array( 'wpfront-scroll-top/wpfront-scroll-top.php' ) ) ),
	'pre_option_template'                          => array( 10 => $golden_filter( 'golden-no-theme' ) ),
	'pre_option_stylesheet'                        => array( 10 => $golden_filter( 'golden-no-theme' ) ),
	'pre_option_wpfront_scroll_top_active_version' => array( 10 => $golden_filter( 'v4' ) ),
	'pre_option_wpfront-scroll-top-version'        => array( 10 => $golden_filter( '4.0.0-RC.1128917' ) ),
	'pre_option_show_on_front'                     => array( 10 => $golden_filter( 'posts' ) ),
);

define( 'WP_USE_THEMES', false );
require getcwd() . '/wp-load.php';

if ( ! defined( 'WPFRONT_SCROLL_TOP_PLUGIN_VERSION' ) || '4.0.0-RC.1128917' !== WPFRONT_SCROLL_TOP_PLUGIN_VERSION ) {
	fwrite( STDERR, "WPFront Scroll Top 3.1.0 (4.0.0-RC.1128917) is not loaded\n" );
	exit( 1 );
}

use WPFront\ScrollTop\Container;
use WPFront\ScrollTop\Entity\Settings;
use WPFront\ScrollTop\Frontend\Css_Builder;
use WPFront\ScrollTop\Frontend\Scroll_Top;

$container = Container::get_instance();
$settings  = $container->get( Settings::class );
$builder   = $container->get( Css_Builder::class );
$front     = $container->get( Scroll_Top::class );
$plugins   = plugins_url();

function golden_print( array $row ) {
	global $plugins;
	echo str_replace( $plugins, '{plugins}', wp_json_encode( $row, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) ), "\n";
}

/** settings without the time of the last save, which differs every run. */
function golden_settings( array $settings ) {
	unset( $settings['last_updated'] );
	return $settings;
}

// 1. The payloads, each key's sanitizing.
$payloads = array(
	array(),
	array( 'enabled' => true ),
	array( 'enabled' => false ),
	array( 'enabled' => 'false' ),
	array( 'enabled' => '0' ),
	array( 'enabled' => '' ),
	array( 'enabled' => 1 ),
	array( 'enabled' => 0 ),
	array( 'enabled' => null ),
	array( 'enabled' => array() ),
	array( 'enabled' => array( 1 ) ),
	array( 'scroll_offset' => '12px' ),
	array( 'scroll_offset' => -5 ),
	array( 'scroll_offset' => '1e2' ),
	array( 'scroll_offset' => 3.7 ),
	array( 'scroll_offset' => true ),
	array( 'scroll_offset' => null ),
	array( 'scroll_offset' => array( 1 ) ),
	array( 'scroll_offset' => ' 40' ),
	array( 'button_opacity' => 150 ),
	array( 'button_opacity' => '-20' ),
	array( 'button_opacity' => '55.9' ),
	array( 'location' => 0 ),
	array( 'location' => 9 ),
	array( 'location' => '3' ),
	array( 'display_pages' => 0 ),
	array( 'display_pages' => '2' ),
	array( 'display_pages' => 7 ),
	array( 'margin_x' => '-15' ),
	array( 'margin_x' => '7.9' ),
	array( 'margin_y' => 'abc' ),
	array( 'button_action_element_offset' => '-30px' ),
	array( 'button_style' => 'text' ),
	array( 'button_style' => 'Text' ),
	array( 'button_style' => 'bogus' ),
	array( 'button_style' => ' image ' ),
	array( 'svg_icon' => 'arrow-up' ),
	array( 'svg_icon' => 'nope' ),
	array( 'button_action' => 'url' ),
	array( 'button_action' => 'element' ),
	array( 'button_action' => 'other' ),
	array( 'button_action_container_selector' => '' ),
	array( 'button_action_container_selector' => '   ' ),
	array( 'button_action_container_selector' => '#main <b>x</b>' ),
	array( 'button_action_page_url' => 'https://example.com/top?a=1&b=2' ),
	array( 'button_action_page_url' => 'javascript:alert(1)' ),
	array( 'button_action_page_url' => 'example.com/a b' ),
	array( 'button_action_page_url' => '/relative/path' ),
	array( 'button_action_page_url' => '#top' ),
	array( 'button_action_page_url' => 'ftp://files.example.com/x' ),
	array( 'button_action_page_url' => 'https://example.com/a[1]?b[]=2' ),
	array( 'button_action_page_url' => "https://example.com/x\n%0d%0a" ),
	array( 'button_action_page_url' => 'mailto:me@example.com' ),
	array( 'button_action_page_url' => 'index.php?p=1' ),
	array( 'button_action_page_url' => '  https://example.com/  ' ),
	array( 'button_action_page_url' => 'https://example.com/<script>' ),
	array( 'button_action_page_url' => 'http;//example.com' ),
	array( 'custom_url' => 'https://cdn.example.com/up.png' ),
	array( 'fa_button_url' => 'data:text/css,body{}' ),
	array( 'text_button_text_color' => '#abc' ),
	array( 'text_button_text_color' => '#ABCDEF' ),
	array( 'text_button_text_color' => '#abcd' ),
	array( 'text_button_text_color' => '#abcdef12' ),
	array( 'text_button_text_color' => 'rgba(1, 2, 3, 0.5)' ),
	array( 'text_button_text_color' => 'rgba(256,0,0,1)' ),
	array( 'text_button_text_color' => 'RGBA(0,0,0,1.00)' ),
	array( 'text_button_text_color' => 'red' ),
	array( 'text_button_text_color' => ' #fff ' ),
	array( 'text_button_text_color' => '<b>#fff</b>' ),
	array( 'svg_icon_hover_color' => '' ),
	array( 'text_button_css' => "a{color:red}\n@import url(x.css);\nb{}" ),
	array( 'svg_icon_css' => 'width:expression(alert(1));color:red' ),
	array( 'fa_button_css' => 'behavior: url(x.htc); color:blue' ),
	array( 'css_extra_css' => 'a{background:url(javascript:alert(1))} b{background:url("data:image/png;base64,AA")} c{background:url(img.png)}' ),
	array( 'css_extra_css' => "@charset \"x\";@font-face{font-family:x}d{}\n<script>x</script>e{}" ),
	array( 'css_extra_css' => "a{}\n\n  b{}  \t" ),
	array( 'text_button_text' => " Top <b>now</b>\n%20please " ),
	array( 'accessibility_aria_label' => 'Back to top' ),
	array( 'include_pages' => '5, home ,category' ),
	array( 'image' => '12.png' ),
	array( 'image' => '../x.png' ),
	array( 'unknown' => 'kept?' ),
	array( 'marginX' => 99 ),
	array( 'last_updated' => 12345 ),
	array( 'image_alt' => array( 'a' ) ),
);
foreach ( $payloads as $payload ) {
	golden_print(
		array(
			'kind' => 'normalize',
			'in'   => (object) $payload,
			'out'  => golden_settings( $settings->normalize_payload( $payload ) ),
		)
	);
}

// 2. The front end: stored options over pages.
$states = array(
	'none'           => null,
	'empty'          => array(),
	'on'             => array( 'enabled' => true ),
	'image'          => array( 'enabled' => true, 'button_style' => 'image', 'image' => '5.png', 'button_width' => 40, 'button_height' => 30, 'location' => 2, 'margin_x' => 15, 'margin_y' => 25, 'button_opacity' => 50, 'image_alt' => 'Up "top"', 'image_title' => 'Top' ),
	'image-custom'   => array( 'enabled' => true, 'button_style' => 'image', 'image' => 'custom', 'custom_url' => 'https://cdn.example.com/up.png?a=1&b=2' ),
	'image-missing'  => array( 'enabled' => true, 'button_style' => 'image', 'image' => '999.png' ),
	'text'           => array( 'enabled' => true, 'button_style' => 'text', 'text_button_text' => 'Top & <up>', 'button_height' => 30, 'location' => 3, 'text_button_css' => 'border-radius:4px;', 'text_button_hover_color' => '' ),
	'text-block-css' => array( 'enabled' => true, 'button_style' => 'text', 'text_button_text' => 'T', 'button_width' => 50, 'text_button_css' => '#x{a:b}', 'text_button_text_color' => '', 'text_button_background_color' => '' ),
	'fa'             => array( 'enabled' => true, 'button_style' => 'font-awesome', 'fa_button_class' => 'fa fa-arrow-up fa-2x', 'fa_button_text_color' => '#ff0000', 'fa_button_css' => '#y{c:d}' ),
	'fa-url'         => array( 'enabled' => true, 'button_style' => 'font-awesome', 'fa_button_class' => 'fa fa-up', 'fa_button_url' => 'https://cdn.example.com/fa.css', 'fa_button_exclude_url' => true, 'location' => 4 ),
	'svg'            => array( 'enabled' => true, 'svg_icon' => 'arrow-up', 'svg_icon_color' => '#123456', 'svg_icon_hover_color' => '#654321', 'svg_icon_css' => '#z{e:f}', 'button_width' => 48, 'hide_small_window' => true, 'small_window_width' => 500, 'css_extra_css' => '.extra{}', 'accessibility_aria_label' => 'Go up', 'accessibility_title' => 'Up', 'accessibility_screen_reader_text' => 'Scroll <up>' ),
	'url'            => array( 'enabled' => true, 'button_action' => 'url', 'button_action_page_url' => 'https://example.com/top?a=1&b=2', 'button_opacity' => 0 ),
	'element'        => array( 'enabled' => true, 'button_action' => 'element', 'button_action_element_selector' => '#main', 'button_action_container_selector' => 'html', 'button_action_element_offset' => -40, 'auto_hide' => true, 'auto_hide_after' => 5, 'javascript_async' => true, 'button_fade_duration' => 300, 'scroll_duration' => 900, 'scroll_offset' => 250, 'hide_iframe' => true ),
	'include'        => array( 'enabled' => true, 'display_pages' => 2, 'include_pages' => '5, home ,CATEGORY' ),
	'include-empty'  => array( 'enabled' => true, 'display_pages' => 2, 'include_pages' => ' , ' ),
	'exclude'        => array( 'enabled' => true, 'display_pages' => 3, 'exclude_pages' => '7,search, tag ,author,archive,05' ),
	'legacy'         => array( 'enabled' => '1', 'marginX' => 33, 'marginY' => '44', 'fa_button_URL' => 'https://cdn.example.com/legacy.css', 'button_style' => 'font-awesome', 'fa_button_class' => 'fa fa-up' ),
	'invalid'        => array( 'enabled' => 'yes', 'location' => 9, 'button_opacity' => 150, 'display_pages' => 0, 'button_style' => 'bogus', 'svg_icon' => 'nope', 'svg_icon_color' => 'red', 'scroll_offset' => '-3', 'button_action' => 'other', 'image' => '1.png' ),
	'strings'        => array( 'enabled' => 'true', 'scroll_offset' => '150', 'button_width' => '20.6', 'margin_x' => '-10', 'button_opacity' => '33' ),
);
$pages = array(
	'home'     => array( 'is_home' => true ),
	'post'     => array( 'is_single' => true, 'is_singular' => true, 'post' => 5 ),
	'page'     => array( 'is_page' => true, 'is_singular' => true, 'post' => 7, 'type' => 'page' ),
	'category' => array( 'is_archive' => true, 'is_category' => true ),
	'tag'      => array( 'is_archive' => true, 'is_tag' => true ),
	'author'   => array( 'is_archive' => true, 'is_author' => true ),
	'search'   => array( 'is_search' => true ),
	'date'     => array( 'is_archive' => true, 'is_date' => true ),
	'404'      => array( 'is_404' => true ),
	'post-5h'  => array( 'is_single' => true, 'is_singular' => true, 'post' => 50 ),
);

$property = new ReflectionMethod( Scroll_Top::class, 'get_script_data' );
$property->setAccessible( true );
$enabled = new ReflectionMethod( Scroll_Top::class, 'is_enabled' );
$enabled->setAccessible( true );

foreach ( $states as $state => $stored ) {
	remove_all_filters( 'pre_option_wpfront-scroll-top-options' );
	add_filter(
		'pre_option_wpfront-scroll-top-options',
		function ( $pre, $option, $default_value ) use ( $stored ) {
			return null === $stored ? $default_value : $stored;
		},
		10,
		3
	);
	foreach ( $pages as $page => $flags ) {
		$query = new WP_Query();
		foreach ( $flags as $flag => $value ) {
			if ( 0 === strpos( $flag, 'is_' ) ) {
				$query->$flag = $value;
			}
		}
		if ( isset( $flags['post'] ) ) {
			$query->queried_object    = new WP_Post( (object) array( 'ID' => $flags['post'], 'post_type' => $flags['type'] ?? 'post', 'filter' => 'raw' ) );
			$query->queried_object_id = $flags['post'];
		}
		$GLOBALS['wp_query']     = $query;
		$GLOBALS['wp_the_query'] = $query;
		$GLOBALS['wp_scripts']   = null;
		$GLOBALS['wp_styles']    = null;
		wp_scripts();
		wp_styles();

		$all = $settings->all();
		ob_start();
		$front->enqueue_assets();
		$front->render_scroll_top_button();
		$html = ob_get_clean();

		$assets = array();
		foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $list ) {
			foreach ( $list->queue as $handle ) {
				$item     = $list->registered[ $handle ];
				$assets[] = array(
					'kind'     => $kind,
					'handle'   => $handle,
					'src'      => $item->src,
					'ver'      => $item->ver,
					'deps'     => $item->deps,
					'args'     => $item->args,
					'strategy' => (string) $list->get_data( $handle, 'strategy' ),
					'async'    => (bool) $list->get_data( $handle, 'async' ),
					'data'     => (string) $list->get_data( $handle, 'data' ),
					'after'    => (array) $list->get_data( $handle, 'after' ),
				);
			}
		}
		golden_print(
			array(
				'kind'    => 'front',
				'state'   => $state,
				'stored'  => null === $stored ? null : (object) $stored,
				'page'    => $page,
				'flags'   => $flags,
				'enabled' => $enabled->invoke( $front, $all ),
				'html'    => $html,
				'assets'  => $assets,
				'css'     => $builder->build( $all ),
				'data'    => $property->invoke( $front, $all ),
			)
		);
	}
}

// 3. The settings route, each request rolled back.
remove_all_filters( 'pre_option_wpfront-scroll-top-options' );
do_action( 'rest_api_init', rest_get_server() );
$admin  = get_users( array( 'role' => 'administrator', 'number' => 1, 'fields' => 'ID', 'orderby' => 'ID' ) );
$author = get_users( array( 'role__not_in' => array( 'administrator' ), 'number' => 1, 'fields' => 'ID', 'orderby' => 'ID' ) );
$requests = array(
	'save'          => array( 'admin', array( 'enabled' => true, 'location' => 3, 'svg_icon' => 'caret-up', 'margin_x' => '30' ) ),
	'string-bools'  => array( 'admin', array( 'enabled' => 'false', 'auto_hide' => 'true', 'hide_iframe' => '1', 'hide_small_window' => 'yes' ) ),
	'string-ints'   => array( 'admin', array( 'scroll_offset' => '120', 'button_opacity' => '45.5', 'margin_y' => '-8' ) ),
	'bad-types'     => array( 'admin', array( 'scroll_offset' => 'abc', 'enabled' => 'maybe' ) ),
	'unknown-only'  => array( 'admin', array( 'something' => 'else' ) ),
	'empty'         => array( 'admin', array() ),
	'colors'        => array( 'admin', array( 'svg_icon_color' => 'blue', 'svg_icon_hover_color' => '#0f0' ) ),
	'not-admin'     => array( 'author', array( 'enabled' => true ) ),
	'logged-out'    => array( 'nobody', array( 'enabled' => true ) ),
);
foreach ( $requests as $name => list( $who, $body ) ) {
	$wpdb->query( 'START TRANSACTION' );
	wp_cache_flush();
	update_option( 'wpfront-scroll-top-options', array( 'enabled' => false, 'margin_x' => 11, 'image' => '3.png' ), true );
	$user = 'admin' === $who ? (int) $admin[0] : ( 'author' === $who && $author ? (int) $author[0] : 0 );
	wp_set_current_user( $user );
	$request = new WP_REST_Request( 'POST', '/wpfront-scroll-top/v1/settings' );
	$request->set_header( 'Content-Type', 'application/json' );
	$request->set_body( wp_json_encode( (object) $body ) );
	$response = rest_do_request( $request );
	$data     = rest_get_server()->response_to_data( $response, false );
	if ( isset( $data['settings'] ) ) {
		$data['settings'] = golden_settings( $data['settings'] );
	}
	wp_cache_flush();
	$stored = get_option( 'wpfront-scroll-top-options' );
	golden_print(
		array(
			'kind'   => 'rest',
			'case'   => $name,
			'user'   => $who,
			'body'   => (object) $body,
			'status' => $response->get_status(),
			'data'   => $data,
			'stored' => is_array( $stored ) ? golden_settings( $stored ) : $stored,
		)
	);
	$wpdb->query( 'ROLLBACK' );
	wp_set_current_user( 0 );
}
// 4. Generated strings through the sanitizers the settings use: URLs,
// colours, CSS and text, from a fixed seed.
mt_srand( 1767225600 );
$pieces = array( 'a', 'Z', '0', '9', ' ', "\t", "\n", "\r", '%', '%0a', '%0D', '%20', '%41', '&', '&amp;', '&#58;', '&#x3a;', '&colon;', ';', ':', '//', '/', '?', '#', '=', '[', ']', '(', ')', '{', '}', '"', "'", '<', '>', '<b>', '</b>', '<script>x</script>', '\\', '@', '!', '*', 'http', 'https:', 'javascript', 'data', 'mailto:', 'feed:', 'index.php', 'example.com', '.php', 'url(', 'expression', 'behavior', '@import ', '@font-face', 'rgba(', ',', '.5', '#', 'f', '1', 'é', "\x00", "\x0b", '|', '<?', '?>', 'xml', '<!--', '-->' );
for ( $i = 0; $i < 600; $i++ ) {
	$text = '';
	for ( $n = mt_rand( 0, 8 ); $n > 0; $n-- ) {
		$text .= $pieces[ mt_rand( 0, count( $pieces ) - 1 ) ];
	}
	$out = $settings->normalize_payload(
		array(
			'button_action_page_url' => $text,
			'css_extra_css'          => $text,
			'svg_icon_color'         => $text,
			'text_button_text'       => $text,
		)
	);
	golden_print(
		array(
			'kind'     => 'sanitize',
			'in'       => $text,
			'esc_url'  => esc_url( $text ),
			'url_raw'  => $out['button_action_page_url'],
			'css'      => $out['css_extra_css'],
			'color'    => $out['svg_icon_color'],
			'text'     => $out['text_button_text'],
		)
	);
}

wp_cache_flush();
$left = get_option( 'wpfront-scroll-top-options', 'absent' );
fwrite( STDERR, 'option after the run: ' . wp_json_encode( $left ) . "\n" );
