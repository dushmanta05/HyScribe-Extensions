<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Cookie Notice 3.1.22 does outside a page view, as TSV, in the
// oracle with oracle.php active: the merge of a stored row over the
// defaults and its legacy upgrade, the settings fields of each state, the
// settings save from each form, the activation's rows, html_entity_decode()
// and the crawler check. Each row's last column lists what PHP answered for
// the host's functions the port calls. Database writes are rolled back.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

wp_set_current_user( 1 );
$cn     = Cookie_Notice();
$states = ( require '/tmp/cn-states.php' )();

function cn_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION );
}

function cn_row( ...$columns ) {
	echo implode( "\t", array_map( 'cn_json', $columns ) ), "\n";
}

function cn_print( $callback ) {
	ob_start();
	$callback();
	return ob_get_clean();
}

// What the host functions answered during $callback, recorded as oracle.php does.
function cn_recorded( $callback ) {
	$host     = array();
	$inside   = false;
	$kses     = function ( $content, $allowed, $protocols ) use ( &$host, &$inside ) {
		if ( $inside ) {
			return $content;
		}
		$inside = true;
		$out    = wp_kses( $content, $allowed, $protocols );
		$inside = false;
		if ( 'post' === $allowed ) {
			$host[] = array( 'wp_kses_post', array( $content ), $out );
		}
		foreach ( array( 'head', 'body' ) as $type ) {
			if ( Cookie_Notice()->get_allowed_html( $type ) === $allowed ) {
				$host[] = array( 'wp_kses_' . $type, array( $content ), $out );
			}
		}
		return $content;
	};
	$url      = function ( $good, $original, $context ) use ( &$host ) {
		$host[] = array( 'display' === $context ? 'esc_url' : 'esc_url_raw', array( $original ), $good );
		return $good;
	};
	$text     = function ( $filtered, $str ) use ( &$host ) {
		$host[] = array( 'sanitize_text_field', array( $str ), $filtered );
		return $filtered;
	};
	add_filter( 'pre_kses', $kses, 1, 3 );
	add_filter( 'clean_url', $url, PHP_INT_MAX, 3 );
	add_filter( 'sanitize_text_field', $text, PHP_INT_MAX, 2 );
	$out = $callback();
	remove_filter( 'pre_kses', $kses, 1 );
	remove_filter( 'clean_url', $url, PHP_INT_MAX );
	remove_filter( 'sanitize_text_field', $text, PHP_INT_MAX );
	return array( $out, $host );
}

$texts   = $cn->defaults['general'];
$raw     = ( new ReflectionClass( 'Cookie_Notice' ) )->getDefaultProperties()['defaults']['general'];
cn_row( 'defaults', $raw, $texts );

// The merge over the defaults the constructor makes, after the legacy upgrade.
$stored = array( 'missing' => false, 'text' => 'x', 'empty' => array() );
foreach ( $states['states'] as $name => $state ) {
	$stored[ $name ] = $state['options'];
}
$stored['nested'] = array( 'colors' => array( 'text' => '#111', 'extra' => 1 ), 'see_more_opt' => array( 'id' => '7', 'sync' => true ), 'conditional_rules' => array( 1 => array( 1 => array( 'param' => 'page', 'operator' => 'equal', 'value' => '2' ) ) ), 'excluded_handles' => array( 'a', 'b' ), 'on_scroll_offset' => 1.5, 'refuse_opt' => null );
foreach ( $stored as $name => $value ) {
	$upgraded = $cn->update_legacy_options( $value );
	$row      = false === $upgraded ? $value : $upgraded;
	cn_row( 'merge', $name, $value, $upgraded, is_array( $row ) ? $cn->multi_array_merge( $raw, $row ) : null );
}

// The settings fields of each state, as the classic settings page prints them.
$fields = array( 'cn_message_text', 'cn_accept_text', 'cn_see_more', 'cn_refuse_opt', 'cn_revoke_opt', 'cn_refuse_code', 'cn_redirection', 'cn_on_scroll', 'cn_on_click', 'cn_time', 'cn_time_rejected', 'cn_script_placement', 'cn_deactivation_delete', 'cn_position', 'cn_hide_effect', 'cn_colors', 'cn_css_class' );
$pages  = array_map( fn( $p ) => array( $p->ID, $p->post_title ), get_pages( array( 'sort_order' => 'ASC', 'sort_column' => 'post_title', 'hierarchical' => 0, 'child_of' => 0, 'parent' => -1, 'offset' => 0, 'post_type' => 'page', 'post_status' => 'publish' ) ) );
cn_row( 'pages', $pages );
foreach ( $states['states'] as $name => $state ) {
	$upgraded                = $cn->update_legacy_options( $state['options'] );
	$cn->options['general'] = $cn->multi_array_merge( $raw, false === $upgraded ? $state['options'] : $upgraded );
	foreach ( $fields as $field ) {
		list( $out, $host ) = cn_recorded( fn() => cn_print( array( $cn->settings, $field ) ) );
		cn_row( 'field', $name, $field, $out, $host );
	}
}

// The settings save: each form as PHP's settings page posts it over the
// stored base row, the fields the port's page leaves out posted as stored.
$base    = $states['base'];
$form    = function ( $options, $changes = array() ) {
	$input = array(
		'app_id'                       => $options['app_id'],
		'app_key'                      => $options['app_key'],
		'app_blocking_rendered'        => '1',
		'app_blocking_engine_rendered' => '1',
		'excluded_handles'             => implode( "\n", $options['excluded_handles'] ),
		'conditional_display'          => $options['conditional_display'],
		'message_text'                 => $options['message_text'],
		'accept_text'                  => $options['accept_text'],
		'refuse_text'                  => $options['refuse_text'],
		'revoke_message_text'          => $options['revoke_message_text'],
		'revoke_text'                  => $options['revoke_text'],
		'revoke_cookies_opt'           => $options['revoke_cookies_opt'],
		'refuse_code_head'             => $options['refuse_code_head'],
		'refuse_code'                  => $options['refuse_code'],
		'time'                         => $options['time'],
		'time_rejected'                => $options['time_rejected'],
		'script_placement'             => $options['script_placement'],
		'position'                     => $options['position'],
		'hide_effect'                  => $options['hide_effect'],
		'colors'                       => array_map( 'strval', $options['colors'] ),
		'css_class'                    => $options['css_class'],
		'on_scroll_offset'             => (string) $options['on_scroll_offset'],
		'see_more_opt'                 => array( 'text' => $options['see_more_opt']['text'], 'link_type' => $options['see_more_opt']['link_type'], 'id' => (string) $options['see_more_opt']['id'], 'link' => $options['see_more_opt']['link'] ),
		'link_target'                  => $options['link_target'],
		'link_position'                => $options['link_position'],
	);
	foreach ( array( 'app_blocking', 'app_blocking_engine', 'conditional_active', 'bot_detection', 'caching_compatibility', 'wp_consent_api', 'debug_mode', 'amp_support', 'refuse_opt', 'revoke_cookies', 'redirection', 'on_scroll', 'on_click', 'deactivation_delete', 'see_more' ) as $box ) {
		if ( $options[ $box ] ) {
			$input[ $box ] = '1';
		}
	}
	if ( $options['see_more_opt']['sync'] ) {
		$input['see_more_opt']['sync'] = '1';
	}
	foreach ( $changes as $key => $value ) {
		if ( null === $value ) {
			unset( $input[ $key ] );
		} elseif ( is_array( $value ) && isset( $input[ $key ] ) && is_array( $input[ $key ] ) ) {
			$input[ $key ] = array_replace( $input[ $key ], $value );
		} else {
			$input[ $key ] = $value;
		}
	}
	return $input;
};
$saves = array(
	'same'      => array( 'save', $form( $base ) ),
	'changed'   => array(
		'save',
		$form(
			$base,
			array(
				'message_text'        => "  Hello <b>you</b> & <script>x()</script> <i style=\"display:none\">i</i>  ",
				'accept_text'         => " Yes <b>please</b>\n ",
				'refuse_opt'          => '1',
				'refuse_text'         => 'Nope',
				'revoke_cookies'      => '1',
				'revoke_cookies_opt'  => 'manual',
				'revoke_message_text' => 'Revoke <a href="https://x.test" onclick="y">here</a>',
				'revoke_text'         => 'Revoke',
				'refuse_code_head'    => ' <script src="https://example.com/a.js" async></script><link rel="stylesheet" href="/a.css" onload="x"><b>bold</b><img src=x onerror=y> ',
				'refuse_code'         => '<script>var a = "b";</script><iframe src="https://example.com/v" allowfullscreen onload="z"></iframe>',
				'redirection'         => '1',
				'on_scroll'           => '1',
				'on_scroll_offset'    => '-20',
				'on_click'            => '1',
				'time'                => 'week',
				'time_rejected'       => '6months',
				'script_placement'    => 'footer',
				'deactivation_delete' => '1',
				'position'            => 'top',
				'hide_effect'         => 'slide',
				'colors'              => array( 'text' => '#ABC', 'button' => 'f00', 'bar' => '#123456', 'bar_opacity' => '75' ),
				'css_class'           => 'btn  btn-primary btn bad!class',
				'see_more'            => '1',
				'see_more_opt'        => array( 'text' => ' Policy <b>x</b> ', 'link_type' => 'custom', 'link' => " https://example.com/p?a=1&b=2'x javascript:alert(1)" ),
				'link_target'         => '_self',
				'link_position'       => 'message',
			)
		),
	),
	'page'      => array( 'save', $form( $base, array( 'see_more' => '1', 'see_more_opt' => array( 'link_type' => 'page', 'id' => '2', 'sync' => '1' ), 'link_position' => 'banner', 'message_text' => 'Hi [cookies_policy_link]   ' ) ) ),
	'nopage'    => array( 'save', $form( $base, array( 'see_more_opt' => array( 'link_type' => 'page', 'id' => '2' ) ) ) ),
	'bad'       => array(
		'save',
		$form(
			$base,
			array(
				'message_text'     => '   ',
				'accept_text'      => '<b></b>',
				'refuse_text'      => '',
				'revoke_text'      => "\t",
				'revoke_message_text' => '',
				'revoke_cookies_opt' => 'Manual!',
				'position'         => 'LEFT',
				'hide_effect'      => array( 'x' ),
				'time'             => 'forever',
				'time_rejected'    => '',
				'script_placement' => 'Footer',
				'colors'           => array( 'text' => 'red', 'button' => '', 'bar' => '#GGGGGG', 'bar_opacity' => '49' ),
				'css_class'        => '!!! ???',
				'on_scroll_offset' => 'abc',
				'see_more_opt'     => array( 'text' => '', 'link_type' => 'other', 'id' => 'x' ),
				'link_target'      => '_top',
				'link_position'    => 'Banner',
			)
		),
	),
	'opacity'   => array( 'save', $form( $base, array( 'colors' => array( 'bar_opacity' => '101' ), 'css_class' => 'one', 'see_more' => '1', 'link_position' => 'banner', 'message_text' => 'Keep [cookies_policy_link title="x"] [cookies_policy_link]' ) ) ),
	'class1'    => array( 'save', $form( $base, array( 'css_class' => '  my-class!  ' ) ) ),
	'reset'     => array( 'reset', $form( $base ) ),
	'unflagged' => array( 'none', array( 'message_text' => '<b>raw</b>' ) ),
);
global $wpdb;
foreach ( $saves as $name => list( $flag, $input ) ) {
	$wpdb->query( 'START TRANSACTION' );
	update_option( 'cookie_notice_options', $base );
	update_option( 'cookie_notice_status', $cn->defaults['data'] );
	$cn->options['general'] = $cn->multi_array_merge( $raw, $base );
	$before                  = get_option( 'wp_page_for_privacy_policy' );
	unset( $_POST['save_cookie_notice_options'], $_POST['reset_cookie_notice_options'] );
	if ( 'none' !== $flag ) {
		$_POST[ $flag . '_cookie_notice_options' ] = '1';
	}
	list( $out, $host ) = cn_recorded( fn() => $cn->settings->validate_options( $input ) );
	$after               = get_option( 'wp_page_for_privacy_policy' );
	cn_row( 'save', $name, $flag, $input, $out, $before === $after ? null : $after, $host );
	$wpdb->query( 'ROLLBACK' );
	wp_cache_flush();
}
unset( $_POST['save_cookie_notice_options'], $_POST['reset_cookie_notice_options'] );

// The activation's rows and the texts the first request after it writes.
$wpdb->query( 'START TRANSACTION' );
wp_cache_flush();
foreach ( array( 'cookie_notice_options', 'cookie_notice_privacy_consent', 'cookie_notice_status', 'cookie_notice_version' ) as $option ) {
	delete_option( $option );
}
$cn->activate_site();
$cn->options['general'] = $cn->multi_array_merge( $raw, get_option( 'cookie_notice_options' ) );
$cn->settings->load_defaults();
foreach ( $wpdb->get_results( "SELECT option_name, option_value, autoload FROM {$wpdb->options} WHERE option_name LIKE 'cookie\\_notice\\_%' ORDER BY option_name", ARRAY_A ) as $option ) {
	cn_row( 'activation', $option['option_name'], $option['option_value'], $option['autoload'] );
}
$wpdb->query( 'ROLLBACK' );

// html_entity_decode() as the scripts are printed with it.
$decode = array( '', 'plain', '&amp;lt; &lt;b&gt; &quot;&#039;&apos;', '&eacute;&Eacute;&nbsp;&euro;&hellip;&notanentity;&amp', '&#65;&#x42;&#X43;&#0;&#9;&#10;&#13;&#31;&#127;&#128;&#159;&#160;&#xD800;&#x110000;&#xFFFE;&#xFDD0;&#1114111;', '&#;&#x;&#12a;&#0000065;&#x0041;&#99999999999;', "&lt\x26gt;&#60&#x3c &AMP; &Lt; &thetasym;&lang;&rang;&sup2;" );
foreach ( $decode as $text ) {
	cn_row( 'decode', $text, html_entity_decode( $text ) );
}

// The crawler check of the user agents a page may be asked with.
$agents = array(
	'',
	'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0',
	'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36',
	'Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1',
	'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36',
	'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15',
	'Opera/9.80 (Windows NT 6.1; U; en) Presto/2.10.289 Version/12.00',
	'Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)',
	'Mozilla/5.0 (compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm)',
	'Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)',
	'Mozilla/5.0 (Linux; Android 10) YandexSearch/23.0',
	'Mozilla/5.0 YandexSearch/1.0 Yandex',
	'curl/8.5.0',
	'Wget/1.21',
	'python-requests/2.31',
	'Go-http-client/1.1',
	'facebookexternalhit/1.1',
	'Mozilla/5.0 (compatible; AhrefsBot/7.0; +http://ahrefs.com/robot/)',
	'Twitterbot/1.0',
	'Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)',
	'HeadlessChrome',
	'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0 Safari/537.36',
	'Mozilla/5.0 (Windows NT 6.1; WOW64; Trident/7.0; rv:11.0) like Gecko',
	'Dalvik/2.1.0 (Linux; U; Android 9; SM-G960F Build/PPR1.180610.011)',
	'Mozilla/5.0 (Linux; U; Android 4.0; cubot) Build/IMM76D',
	'My bot',
	'Spider',
	'   ',
	'Mozilla/5.0',
	'WhatsApp/2.23',
	'PostmanRuntime/7.36.0',
	'Mozilla/5.0 (compatible; MSIE 9.0; Windows NT 6.1; Trident/5.0)',
	'ia_archiver',
	'Mozilla/5.0 (compatible; SemrushBot/7~bl; +http://www.semrush.com/bot.html)',
	'GPTBot/1.0',
	'Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; ClaudeBot/1.0; +claudebot@anthropic.com)',
	'Lynx/2.9.0 libwww-FM/2.14',
	'okhttp/4.12.0',
	'Mozilla/5.0 (X11; U; Linux i686; en-US) Gecko/20100101 Firefox/3.6 Ubuntu',
);
$detect = new Cookie_Notice_Bot_Detect();
foreach ( $agents as $agent ) {
	cn_row( 'bot', $agent, $detect->is_crawler( $agent ) );
}
cn_row( 'regex', $detect->get_regex(), $detect->get_exclusions() );

// The tables the port carries: the tags each place of the scripts allows,
// and the named entities html_entity_decode() knows.
foreach ( array( 'head', 'body' ) as $type ) {
	cn_row( 'allowed', $type, $cn->get_allowed_html( $type ) );
}
cn_row( 'entities', array_flip( get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401, 'UTF-8' ) ) );
