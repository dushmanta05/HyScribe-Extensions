<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Page scroll to id 1.7.9 does, as TSV, in the oracle with
// oracle.php active and the instances option of the state PS2ID_STATE
// names (`db` reads the database, where the fixture has none). In every
// state: the front end's scripts and their data, the dummy offset, the menu
// links' attributes, the settings fields and page and the admin's assets.
// In `db` also: the defaults, the upgrade on admin_init from each stored
// state, the settings save from each form, the shortcodes, the action
// links and the uninstall. Every database write is rolled back.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';

$state    = getenv( 'PS2ID_STATE' );
$ps_label = $state;
$plugin = malihuPageScroll2id::get_instance();

function ps_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function ps_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

function ps_print( $callback ) {
	ob_start();
	$callback();
	return ob_get_clean();
}

// The scripts and styles registered under the plugin's handles.
function ps_assets( $deps, $kind ) {
	foreach ( $deps->registered as $handle => $dep ) {
		if ( ! str_starts_with( $handle, 'page-scroll-to-id' ) ) {
			continue;
		}
		$src = preg_replace( '#^.*/wp-content/plugins/page-scroll-to-id/#', '', $dep->src );
		ps_row( $kind, $GLOBALS['ps_label'], $handle, ps_json( $src ), ps_json( $dep->deps ), ps_json( $dep->ver ), ps_json( $dep->args ), ps_json( $dep->extra ), ps_json( in_array( $handle, $deps->queue, true ) ) );
	}
}

// The option the state reads, and the front end.
ps_row( 'option', $state, ps_json( get_option( 'page_scroll_to_id_instances', null ) ) );
do_action( 'wp_enqueue_scripts' );
ps_assets( wp_scripts(), 'script' );
ps_row( 'queue', $state, ps_json( array_values( wp_scripts()->queue ) ) );
ps_row( 'footer', $state, ps_json( has_action( 'wp_footer', array( $plugin, 'dummy_offset_element' ) ) ) );
foreach ( array( false, true ) as $bar ) {
	add_filter( 'show_admin_bar', $bar ? '__return_true' : '__return_false', 1000 );
	$GLOBALS['show_admin_bar'] = $bar;
	ps_row( 'dummy', $state, ps_json( $bar ), ps_json( ps_print( array( $plugin, 'dummy_offset_element' ) ) ) );
	remove_all_filters( 'show_admin_bar' );
}

// Menu links: each item's classes.
$classes = array(
	array(),
	array( '' ),
	array( 'menu-item', 'ps2id-offset-100' ),
	array( 'a', 'ps2id-offset-50', 'ps2id-offset-abc' ),
	array( 'ps2id-offset-abc', 'ps2id-offset-25' ),
	array( 'ps2id-offset-' ),
	array( 'x-ps2id-offset-12' ),
	array( 'ps2id-offset--20' ),
	array( 'ps2id-offset-+7' ),
	array( 'ps2id-offset-1e3' ),
	array( 'ps2id-offset-.5' ),
	array( 'ps2id-offset-1.' ),
	array( 'ps2id-offset-0x1A' ),
	array( 'ps2id-offset- 12' ),
	array( 'ps2id-offset-12 ' ),
	array( 'ps2id-offset-12ps2id-offset-3' ),
	array( 'ps2id-offset-1_000' ),
	array( 'PS2ID-OFFSET-9' ),
);
$atts    = array(
	array( 'href' => '#about' ),
	array( 'href' => '#x', 'data-ps2id-api' => 'no', 'data-ps2id-offset' => '7' ),
);
foreach ( $atts as $given ) {
	foreach ( $classes as $list ) {
		$item          = new stdClass();
		$item->ID      = 9;
		$item->classes = $list;
		$out           = apply_filters( 'nav_menu_link_attributes', $given, $item, new stdClass(), 0 );
		ps_row( 'menu', $state, ps_json( $given ), ps_json( $list ), ps_json( $out ) );
	}
}

// The settings page, as the administrator.
wp_set_current_user( 1 );
$GLOBALS['title'] = 'Page scroll to id';
$GLOBALS['admin_page_hooks']['options-general.php'] = 'settings';
$plugin->add_plugin_admin_menu();
$hook = get_plugin_page_hookname( 'page-scroll-to-id', 'options-general.php' );
ps_row( 'hook', $state, $hook );
$kses = array();
add_filter(
	'pre_kses',
	function ( $content ) use ( &$kses ) {
		$kses[] = $content;
		return $content;
	}
);
$plugin->add_plugin_settings();
global $wp_settings_sections, $wp_settings_fields;
foreach ( $wp_settings_sections['page-scroll-to-id'] as $id => $section ) {
	ps_row( 'section', $state, $id, ps_json( $section['title'] ), ps_json( $section['callback'] ) );
	foreach ( $wp_settings_fields['page-scroll-to-id'][ $id ] as $field_id => $field ) {
		$kses = array();
		$out  = ps_print(
			function () use ( $plugin, $field ) {
				$plugin->instance_field_callback( $field['args'] );
			}
		);
		ps_row( 'field', $state, $id, $field_id, ps_json( $field['title'] ), ps_json( $field['args'] ), ps_json( $kses[0] ?? null ), ps_json( $out ) );
	}
}
$kses = array();
ps_row( 'settings_fields', $state, ps_json( ps_print( fn() => settings_fields( 'page-scroll-to-id' ) ) ) );
ps_row( 'sections', $state, ps_json( ps_print( fn() => do_settings_sections( 'page-scroll-to-id' ) ) ) );
ps_row( 'page', $state, ps_json( ps_print( array( $plugin, 'display_plugin_admin_page' ) ) ) );
foreach ( array( 'dashboard', $hook ) as $screen ) {
	foreach ( array( wp_scripts(), wp_styles() ) as $deps ) {
		foreach ( array_keys( $deps->registered ) as $handle ) {
			if ( str_starts_with( $handle, 'page-scroll-to-id' ) ) {
				$deps->remove( $handle );
			}
		}
		$deps->queue = array();
	}
	set_current_screen( $screen );
	do_action( 'admin_enqueue_scripts', $screen );
	$GLOBALS['ps_label'] = "$state:$screen";
	ps_assets( wp_scripts(), 'admin_script' );
	ps_assets( wp_styles(), 'admin_style' );
	ps_row( 'admin_queue', "$state:$screen", ps_json( array_values( wp_scripts()->queue ) ), ps_json( array_values( wp_styles()->queue ) ) );
	$GLOBALS['ps_label'] = $state;
}

if ( 'db' !== $state ) {
	return;
}

ps_row( 'defaults', ps_json( $plugin->plugin_options_array( 'defaults', 0, null, null ) ) );
ps_row( 'defaults1', ps_json( $plugin->plugin_options_array( 'defaults', 1, null, null ) ) );

$links = array(
	array( 'deactivate' => '<a>Deactivate</a>' ),
	array( '<a>one</a>', 'edit' => '<a>two</a>' ),
);
foreach ( $links as $given ) {
	ps_row( 'links', ps_json( $given ), ps_json( apply_filters( 'plugin_action_links_page-scroll-to-id/malihu-pagescroll2id.php', $given ) ) );
}

// The rows of the plugin's options.
function ps_options() {
	global $wpdb;
	$rows = $wpdb->get_results( "SELECT option_name, option_value, autoload FROM $wpdb->options WHERE option_name LIKE 'page\\_scroll\\_to\\_id%' OR option_name LIKE 'malihu\\_pagescroll2id%' ORDER BY option_name", ARRAY_A );
	return array_map( fn( $row ) => array( $row['option_name'], $row['autoload'], $row['option_value'], maybe_unserialize( $row['option_value'] ) ), $rows );
}

function ps_rolled_back( $run ) {
	global $wpdb;
	$wpdb->query( 'START TRANSACTION' );
	wp_cache_flush();
	try {
		$run();
	} finally {
		$wpdb->query( 'ROLLBACK' );
		wp_cache_flush();
	}
}

$old      = array(
	'malihu_pagescroll2id_sel'                 => '.nav a',
	'malihu_pagescroll2id_scrollSpeed'         => '500',
	'malihu_pagescroll2id_autoScrollSpeed'     => '0',
	'malihu_pagescroll2id_scrollEasing'        => 'easeInQuad',
	'malihu_pagescroll2id_pageEndSmoothScroll' => 'false',
	'malihu_pagescroll2id_layout'              => 'horizontal',
);
$custom   = ( require '/tmp/ps2id-states.php' )( 'custom' );
$two      = ( require '/tmp/ps2id-states.php' )( 'two' );
$partial  = array(
	'mPS2id_instance_0' => array(
		'selector'    => array( 'value' => 'a.old', 'label' => 'Old label' ),
		'scrollSpeed' => array( 'value' => '1500' ),
		'offset'      => array( 'value' => '#hdr' ),
		'clickedClass' => array( 'value' => 'c' ),
		'legacy'      => array( 'value' => 'gone' ),
	),
);
$upgrades = array(
	'fresh'          => array(),
	'old'            => $old,
	'partial'        => array( 'page_scroll_to_id_version' => '1.6.0', 'page_scroll_to_id_instances' => $partial ),
	'same'           => array( 'page_scroll_to_id_version' => '1.7.9', 'page_scroll_to_id_instances' => $custom ),
	'no_instances'   => array( 'page_scroll_to_id_version' => '1.7.0' ),
	'two'            => array( 'page_scroll_to_id_version' => '1.7.0', 'page_scroll_to_id_instances' => $two ),
	'no_version'     => array( 'page_scroll_to_id_instances' => $custom ),
	'no_version_old' => $old + array( 'page_scroll_to_id_instances' => $custom ),
	'empty'          => array( 'page_scroll_to_id_version' => '1.7.0', 'page_scroll_to_id_instances' => array() ),
	'text'           => array( 'page_scroll_to_id_version' => '1.7.0', 'page_scroll_to_id_instances' => 'broken' ),
	'number'         => array( 'page_scroll_to_id_version' => '1.7.0', 'page_scroll_to_id_instances' => 5 ),
	'list'           => array( 'page_scroll_to_id_version' => '1.7.0', 'page_scroll_to_id_instances' => array( 'mPS2id_instance_0' => 'x' ) ),
);
foreach ( $upgrades as $name => $stored ) {
	ps_rolled_back(
		function () use ( $plugin, $name, $stored ) {
			foreach ( $stored as $option => $value ) {
				add_option( $option, $value );
			}
			wp_cache_flush();
			$error = null;
			try {
				$plugin->upgrade_plugin();
			} catch ( Throwable $thrown ) {
				$error = get_class( $thrown ) . ': ' . $thrown->getMessage();
			}
			wp_cache_flush();
			ps_row( 'upgrade', $name, ps_json( $stored ), ps_json( $error ), ps_json( ps_options() ) );
		}
	);
}

// The settings form as the page sends it, from an instance's fields.
function ps_form( $instance, $i ) {
	$form = array();
	foreach ( $instance as $field ) {
		$name = $field['id'];
		if ( 'checkbox' === $field['field_type'] ) {
			if ( 'true' === $field['value'] ) {
				$form[ $name ] = 'true';
			}
		} else {
			$form[ $name ] = (string) $field['value'];
		}
	}
	return $form;
}
$page    = array(
	'option_page'                      => 'page-scroll-to-id',
	'action'                           => 'update',
	'page_scroll_to_id_total_instances' => '1',
	'page_scroll_to_id_instances'      => '',
	'page_scroll_to_id_reset'          => 'false',
);
$default = $plugin->plugin_options_array( 'defaults', 0, null, null );
$changed = array(
	'page_scroll_to_id_0_selector'                           => "a[href*='#'] <b>bold</b>\tx  y",
	'page_scroll_to_id_0_excludeSelector'                    => '  spaced   out %41 é ',
	'page_scroll_to_id_0_scrollSpeed'                        => '1,200ms',
	'page_scroll_to_id_0_scrollEasing'                       => 'easeOutBounce',
	'page_scroll_to_id_0_scrollingEasing'                    => "it's \"raw\" \\ <i>",
	'page_scroll_to_id_0_layout'                             => 'horizontal',
	'page_scroll_to_id_0_offset'                             => '-50px',
	'page_scroll_to_id_0_highlightSelector'                  => '',
	'page_scroll_to_id_0_clickedClass'                       => 'my class!',
	'page_scroll_to_id_0_targetClass'                        => '',
	'page_scroll_to_id_0_highlightClass'                     => '%41ok-1_x',
	'page_scroll_to_id_0_scrollToHashDelay'                  => 'abc',
	'page_scroll_to_id_0_disablePluginBelow'                 => '',
	'page_scroll_to_id_0_unbindUnrelatedClickEventsSelector' => "a\\b 'q'",
	'page_scroll_to_id_0_appendHash'                         => 'on',
);
$forms   = array(
	'page'       => $page + ps_form( $default, 0 ),
	'changed'    => $page + $changed,
	'zeros'      => $page + array(
		'page_scroll_to_id_0_offset'            => '0',
		'page_scroll_to_id_0_scrollSpeed'       => '99999999999999999999999',
		'page_scroll_to_id_0_disablePluginBelow' => '0',
		'page_scroll_to_id_0_selector'          => '0',
		'page_scroll_to_id_0_clickedClass'      => '%%',
	),
	'reset'      => array( 'page_scroll_to_id_reset' => 'true', 'page_scroll_to_id_total_instances' => '1' ) + ps_form( $default, 0 ),
	'reset_only' => array( 'page_scroll_to_id_reset' => 'true' ),
	'missing'    => array( 'page_scroll_to_id_total_instances' => '1' ),
	'two'        => array( 'page_scroll_to_id_total_instances' => '2', 'page_scroll_to_id_1_selector' => 'a.second' ),
	'none'       => array( 'page_scroll_to_id_instances' => '' ),
	'zero'       => array( 'page_scroll_to_id_total_instances' => '0', 'page_scroll_to_id_instances' => 'kept' ),
	'text_total' => array( 'page_scroll_to_id_total_instances' => '1abc' ),
	'empty'      => array(),
);
// What `sanitize_text_field()` answers the form's text, for the port's test host.
add_filter(
	'sanitize_text_field',
	function ( $filtered, $str ) {
		ps_row( 'sanitize', ps_json( $str ), ps_json( $filtered ) );
		return $filtered;
	},
	10,
	2
);
foreach ( $forms as $name => $form ) {
	$_POST  = wp_slash( $form );
	$error  = null;
	try {
		$plugin->validate_plugin_settings();
	} catch ( Throwable $thrown ) {
		$error = get_class( $thrown ) . ': ' . $thrown->getMessage();
	}
	$saved = array_key_exists( 'page_scroll_to_id_instances', $_POST ) ? wp_unslash( $_POST['page_scroll_to_id_instances'] ) : null;
	ps_row( 'validate', $name, ps_json( $form ), ps_json( $error ), ps_json( $saved ) );
	$_POST = array();
}

// The shortcodes in content.
$contents = array(
	'[ps2id url="#a"]Go[/ps2id]',
	'[ps2id url="#a"]',
	'[ps2id url="#a"/]',
	'[ps2id id="t1"/]',
	'[ps2id id="t1"]',
	'[ps2id id="t0"]0[/ps2id]',
	'[ps2id id="t2" target="#nav" aria_label="Top"]Inner <b>x</b>[/ps2id]',
	'[ps2id url="/page/#s" offset="100" class="btn big" aria_label="Go &amp; see"]Go[/ps2id]',
	'[ps2id url="javascript:alert(1)"]x[/ps2id]',
	"[ps2id url=\"http://ex.com/a b?x=1&y='2'#c\"]x[/ps2id]",
	'[ps2id url="#a" shortcode_class="mine"]x[/ps2id]',
	'[ps2id url="#a" offset="0"]x[/ps2id]',
	'[ps2id url="#a" offset="#hdr"]x[/ps2id]',
	'[ps2id_wrap id="w1" target="#t" aria_label="W"]<p>[ps2id url="#b"]B[/ps2id]</p>[/ps2id_wrap]',
	'[ps2id_wrap id="w2"]a [ps2id id="in"/] b [ps2id_wrap id="w3"]deep[/ps2id_wrap][/ps2id_wrap]',
	'[ps2id_wrap id="w4"]&#91;not&#93; <span title="&#91;x&#93;">[</span>[[ps2id url="#e"]][/ps2id_wrap]',
	'[ps2id_wrap id="w5"]<!-- [ps2id url="#c"] -->[ps2id url="#d"/][ps2id url = "#sp"/][ps2id url=#bare class=\'q\' "pos" \'pos2\' tail]t[/ps2id][/ps2id_wrap]',
	'[ps2id_wrap id="w6"][ps2id url="#f" class="a<b"]x[/ps2id][ps2id url="#g" class="<b>"]y[/ps2id][ps2id url="#h"]z[/ps2id_wrap]',
	'[ps2id_wrap id="w7"][ps2id"x" url="#q"]q[/ps2id][ps2id-x url="#r"]r[/ps2id][ps2id_wrap2]s[/ps2id_wrap]',
	'[ps2id_wrap id="w8"][ps2id url="a\\"b" class="c\\\\d\\x41"/][ps2id url="#u" class="x' . "\u{a0}" . 'y"/][ps2id url="#v"/ ][ps2id url="#w" / ]',
	'[ps2id_wrap id="w9"]<a href="#">[ps2id url="#i"]i[/ps2id]</a> <![CDATA[ [x] ]]> <b [c]> [ps2id url="#j"]j[/ps2id][/ps2id_wrap]',
	'[ps2id_wrap]no id[/ps2id_wrap]',
	'[ps2id_wrap id=""]empty[/ps2id_wrap]',
	'[[ps2id url="#a"]]',
	'[ps2id URL="#up" Class="Big"]Upper[/ps2id]',
	"[ps2id url='#single' class=x]y[/ps2id]",
	'[ps2id url="#a"]one[/ps2id] and [ps2id url="#b"]two[/ps2id]',
	'[ps2id id="t3"]with [ps2id url="#z"]z[/ps2id] inside[/ps2id]',
	'[ps2id url="[x]"]brackets[/ps2id]',
	'[ps2id url="#a" class="<b>"]x[/ps2id]',
	'[ps2id url="mailto:a@b.c"]m[/ps2id]',
	'[ps2id url="ftp://x"]f[/ps2id]',
	'[ps2id url="example.com/#a"]noscheme[/ps2id]',
	'[ps2id url="page.php#a"]php[/ps2id]',
	'[ps2id url="//cdn.example/#a"]proto-rel[/ps2id]',
	'[ps2id url="http://[::1]:80/a[b]#c"]ipv6[/ps2id]',
	'[ps2id url="?q=1#a"]query[/ps2id]',
	'[ps2id url=" #lead"]lead[/ps2id]',
	'[ps2id url="java&#58;script:x"]ent[/ps2id]',
	'[ps2id url="feed:http://x.org/#a"]feed[/ps2id]',
	'[ps2id url="%0ahttp://x.org/%0D#a"]crlf[/ps2id]',
	'[ps2id url="http;//x.org/#a"]semi[/ps2id]',
	'[ps2id url="#a"]unclosed',
);
foreach ( $contents as $content ) {
	ps_row( 'shortcode', ps_json( $content ), ps_json( do_shortcode( $content ) ) );
}

// `esc_url_raw()` of the shortcode's links.
$urls = array(
	'', ' ', 'http://x.org/a b', 'https://x.org/?a=1&b=2', 'HTTP://X.ORG/', 'javascript:alert(1)', 'JaVaScRiPt:x', 'data:text/html,x',
	'tel:+123', 'urn:isbn:1', 'news:x', 'irc6://x', 'webcal://x', 'xmpp:a@b', 'sms:1', 'fax:1', 'svn://x', 'mms://x', 'rtsp://x', 'telnet://x', 'gopher://x', 'nntp://x', 'ftps://x', 'ircs://x', 'irc://x',
	'feed:feed:http://x', 'feed:feed:feed:http://x', 'feed:feed:feed:feed:http://x', 'feed:javascript:x', 'feed:', 'feed:0', 'feed: http://x',
	'java&#58;script:x', 'java&#58script:x', 'java&#x3a;script:x', 'java&#X3A;script:x', 'java&#x003a;x', 'java&#0058;x', 'java&#58;;x', 'java&#580;x', 'java&#x3ab;x', 'java&colon;script', 'java&COLON;x',
	'http&#58;//x', 'h&#116;tp://x', 'h&#x74;tp://x', 'ht&#9;tp://x', 'ht tp://x', 'ht%20tp://x', 'h&#92;0ttp://x', 'h&#9999;ttp://x', 'h&#x174;ttp://x', 'h&#;ttp://x', 'h&#x;ttp://x',
	'a/?b:c', 'a/b:c', '?a:b', '#a:b', '/a:b', 'a?b:c', 'a#b:c', ':x', '::x',
	'page.php', 'PAGE.PHP?x', 'a-b.php', '.php', 'x.phpx', 'x.ph', 'x_y.php', 'é.php', 'example.com', 'example.com:80/x', 'localhost',
	'mailto:a%0Ab@c', 'mailto:a%0ab', 'MAILTO:a%0d', '%0%0dd', '%0%0D%0aa', 'a%0Db', ';//x.org', 'http;//x.org;//y',
	'[', ']', 'a[b]', '?a[b]=1', '#a[0]', '/a[b]', '//h/[x]', '//[::1]/a[b]', 'http://u:p@h:8080/a[b]', 'http://u@h/a[b]', 'http://:p@h/a[b]', 'http://h:0080/[x]', 'http://h:99999/[x]', 'http://h:/[x]', 'http://h:8a/[x]', 'http://[::1]:80/a[b]', 'http://[::1/a[b]', 'http://[::1]x/a[b]', 'http://h/a[b]?c[d]#e[f]', 'x:y[z]', 'mailto:[a]', 'http:[a]', 'http://[a]', 'http://h[x]/a', 'h.php[x]', 'a:b/[c]', 'http://@h/[x]', 'http:///[x]', 'h:t:t:p[x]', 'http://u:p:q@h/[x]', 'http://u@v@h/[x]',
	"a\x01b", "a\0b", 'a\\0b', 'é/ü', 'http://x/é?ü#ö', "http://x\x7f/", 'a<b>"c"', "a'b", 'a{b}^c`d', 'a!$*()=,;~+@|b',
	'https://x', 'http://x', 'https:/x', 'http:x', 'HTTPS://X',
	'http://u[1]@h/x[2]', 'http://u[1]:p[2]@h/x[3]', '/x:80/[a]', 'http://x&#58;javascript:y', 'https://javascript:y',
);
foreach ( $urls as $url ) {
	ps_row( 'url', ps_json( $url ), ps_json( esc_url_raw( $url ) ) );
}

// `parse_url()`, which `esc_url()` reads a link with brackets through.
$parsed = array(
	'http://u:p@h:80/x', 'http://h:0', 'x:', 'x:y', 'a.com:80', 'a.com:80/x', 'a.com:1234567', '//h:80/x', '//h:80x/x', 'a b:8/x', 'a b:/x', '//a b:/x', 'a b?:8',
	':80', '//:80', ':', ':x', '//:x/y', 'x:99999', 'http://h:123456/', 'http://h:x/', 'http://h:-1/', 'http://h:+8/', 'http://h:-0/', 'http://:80/', 'http://[::1]/', 'http://[::1]:8/',
	'file:///c:/x', 'FILE://h/x', 'http:/x', 'http://h?x', 'x:0/a', '//x:0:5/a', '//u@:5/', 'placeholder://u@h:8/a', 'placeholder:////x', 'http://u@v@h/', 'http://u:p:q@h/', 'http://@h/',
	'http://h:8a/', 'a:b:c', 'a+b.c-d:x', '1:2', '//', '/', '', 'x', 'http://[a]', 'http://[a', 'http://a]', 'http://h:/',
	'a b:', 'a:12345', 'a:123456', ':123456', 'a b:123456', 'http://h:65535/', 'http://h:65536/', '//x?a:b', '//x:', 'a?b:5', '/x:80', '//[a]:5/', '//[/',
);
foreach ( $parsed as $url ) {
	ps_row( 'parse', ps_json( $url ), ps_json( parse_url( $url ) ) );
}

// `shortcode_parse_atts()` of the shortcode's attributes.
$texts = array(
	'', ' ', ' a="1" b=\'2\' c=3 "d" \'e\' f', 'A="x" a="y"', '0="x" 1="y"', '5="a" pos', '-1="a" b', 'a-b="c" a_b=d', 'a = "b"', "a =\t'b'", 'a = b',
	'a="b"c', "a='b'c", 'a=b"c', 'a="b', "a='b", '"x"y', "'x'y", '""', "''", '"" x', 'a=', '=a', 'a="x"' . "\n", "a=\"x\"\x0bb=\"y\"", "a=\"x\"\x0cb", "x\ny",
	"a=\"x\u{a0}y\"", "a=\"x\u{a0}\u{200b}\u{a0}y\" b", "\u{a0}a=b\u{200b}", 'é="x" a=é',
	'a="\x41\x4a\x4" b="\101\1018" c="\x3c\x3E\x22\x27" d="\074\076\042\047" e="\"\\\\"', 'a="\n\t\r\a\v\b\f\q\0\8\x\xZ"', 'a="end\\"', 'a=\x3c', 'a="\400\101\3"', 'a="x\\', 'a="\\\\x41"',
	'a="<b" c="a<b>c" d="<<b>" e="b>" f="<b>x<i" g="x<"', 'a="&lt;" b="<!-- c -->"', 'url="#a"/', '/', 'x /',
);
foreach ( $texts as $text ) {
	ps_row( 'atts', ps_json( $text ), ps_json( shortcode_parse_atts( $text ) ) );
}

// Uninstall.
ps_rolled_back(
	function () {
		add_option( 'page_scroll_to_id_version', '1.7.9' );
		add_option( 'page_scroll_to_id_instances', array( 'x' => 1 ) );
		add_option( 'malihu_pagescroll2id_sel', 'kept' );
		define( 'WP_UNINSTALL_PLUGIN', 'page-scroll-to-id/malihu-pagescroll2id.php' );
		include WP_PLUGIN_DIR . '/page-scroll-to-id/uninstall.php';
		wp_cache_flush();
		ps_row( 'uninstall', ps_json( ps_options() ) );
	}
);
