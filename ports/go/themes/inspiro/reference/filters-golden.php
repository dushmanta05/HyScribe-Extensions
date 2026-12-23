<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Inspiro's filter callbacks over cases, outside any page (every
// conditional false): hook, theme mods, the filter's arguments and what the
// callbacks answer, as JSON by tabs. The theme.json filters run over the
// theme's own data and answer it as get_data() does. Then the builders'
// layouts as get_layout_data() reads stored settings, and the PHP and
// WordPress helpers the port carries. In the PHP oracle with
// Inspiro in its themes folder, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/filters-golden.php > tests/golden/filters.tsv

$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=inspiro&stylesheet=inspiro';
// Nothing is written and nothing leaves the oracle (see data.php).
$insp_hook = fn( $fn, $n = 1 ) => array( 10 => array( array( 'function' => $fn, 'accepted_args' => $n ) ) );
$wp_filter = array(
	'pre_option_fresh_site' => $insp_hook( fn() => '0' ),
	'pre_http_request'      => $insp_hook( fn() => new WP_Error( 'insp_offline', 'offline' ) ),
);
require '/var/www/html/wp-load.php';

$insp_mods = array();
add_filter( 'option_theme_mods_inspiro', fn() => $GLOBALS['insp_mods'], 1000 );
add_filter( 'default_option_theme_mods_inspiro', fn() => $GLOBALS['insp_mods'], 1000 );

$flags = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;
function insp_row( $hook, $mods, $args, $result ) {
	global $flags;
	echo $hook, "\t", wp_json_encode( (object) $mods, $flags ), "\t", wp_json_encode( $args, $flags ), "\t", wp_json_encode( $result, $flags ), "\n";
}

// The callbacks Inspiro adds to a hook, in order, over the arguments.
function insp_apply( $hook, $args ) {
	global $wp_filter;
	$value = $args[0];
	foreach ( $wp_filter[ $hook ]->callbacks as $callbacks ) {
		foreach ( $callbacks as $cb ) {
			$name = is_string( $cb['function'] ) ? $cb['function'] : '';
			if ( ! str_starts_with( $name, 'inspiro' ) ) {
				continue;
			}
			$given    = $args;
			$given[0] = $value;
			$value    = call_user_func_array( $cb['function'], array_slice( $given, 0, $cb['accepted_args'] ) );
		}
	}
	return $value;
}

$mod_cases = array(
	array(),
	array( 'container_width' => 1400, 'container_width_narrow' => 800, 'colorscheme_hex' => '#c0392b' ),
	array( 'container_width' => '1000', 'colorscheme_hex' => 'not a colour' ),
	array( 'container_width' => 1100.5, 'colorscheme_hex' => '#ABC' ),
);

$GLOBALS['post'] = get_post( 1 );
setup_postdata( $GLOBALS['post'] );
insp_row( 'excerpt_more', array(), array( ' [&hellip;]', get_permalink(), get_the_title() ), insp_apply( 'excerpt_more', array( ' [&hellip;]' ) ) );

foreach ( array( 'Excerpt', 'Full Content', 'None', 'excerpt', 'full-content', 'none', 'other', '' ) as $v ) {
	insp_row( 'theme_mod_display_content', array(), array( $v ), insp_apply( 'theme_mod_display_content', array( $v ) ) );
}
$img = '<img src="http://example.org/h.jpg" width="2000" height="1200" alt="" sizes="(max-width: 2000px) 100vw, 2000px" />';
foreach ( array( array( 'sizes' => '(max-width: 2000px) 100vw, 2000px' ), array( 'alt' => '' ) ) as $attr ) {
	$args = array( $img, (object) array( 'url' => 'http://example.org/h.jpg' ), $attr );
	insp_row( 'get_header_image_tag', array(), array( $img, array( 'url' => 'http://example.org/h.jpg' ), $attr ), insp_apply( 'get_header_image_tag', $args ) );
}
foreach ( array( array( 'src' => 'a.jpg', 'class' => 'x' ), array(), null ) as $attr ) {
	insp_row( 'wp_get_attachment_image_attributes', array(), array( $attr ), insp_apply( 'wp_get_attachment_image_attributes', array( $attr, null, 'full' ) ) );
}
foreach ( array( array(), array( 'number' => 5, 'unit' => 'px' ), null ) as $a ) {
	insp_row( 'widget_tag_cloud_args', array(), array( $a ), insp_apply( 'widget_tag_cloud_args', array( $a ) ) );
}
foreach ( array( 'https://vimeo.com/123', 'http://player.vimeo.com/video/1', 'https://www.youtube.com/watch?v=x', 'https://example.org/v.mp4', 'https://vimeo.com', 'https://notvimeo.com/1' ) as $url ) {
	$s = array( 'mimeType' => 'video/mp4', 'videoUrl' => $url, 'l10n' => array( 'play' => 'Play', 'pause' => 'Pause' ), 'width' => 2000 );
	insp_row( 'header_video_settings', array(), array( $s ), insp_apply( 'header_video_settings', array( $s ) ) );
	unset( $s['l10n'] );
	insp_row( 'header_video_settings', array(), array( $s ), insp_apply( 'header_video_settings', array( $s ) ) );
}
foreach ( array( array( 'menu-item', 'menu-item-has-children' ), array( 'page_item', 'page_item_has_children' ), array( 'menu-item' ) ) as $classes ) {
	foreach ( array( 'primary', 'footer' ) as $location ) {
		$item = array( 'classes' => $classes, 'title' => 'Item' );
		$args = array( 'theme_location' => $location );
		insp_row( 'nav_menu_item_title', array(), array( 'Item', $item, $args, 0 ), insp_apply( 'nav_menu_item_title', array( 'Item', (object) $item, (object) $args, 0 ) ) );
	}
}
$theme = WP_Theme_JSON_Resolver::get_theme_data( array(), array( 'with_supports' => false ) )->get_data();
foreach ( $mod_cases as $mods ) {
	$GLOBALS['insp_mods'] = $mods;
	foreach ( array( 'wp_theme_json_data_theme', 'wp_theme_json_data_user' ) as $hook ) {
		$out = insp_apply( $hook, array( new WP_Theme_JSON_Data( $theme, 'user' === substr( $hook, -4 ) ? 'custom' : 'theme' ) ) );
		insp_row( $hook, $mods, array( $theme ), $out->get_data() );
	}
}

// get_media_embedded_in_content(), which the port carries.
$insp_media = array(
	'<p>a</p><video src="a.mp4"></video><iframe src="x"></iframe>',
	'<audio controls><source src="a.mp3"></audio> <audio src="b.mp3" />',
	'<embed src="a.swf" /><object data="o"><param name="p"></object>',
	'<video><source></video><video src="b"></video>',
	'<iframe src="a"><iframe src="b"></iframe></iframe>',
	'<videox></videox><video', '<embed src="x"   />', '<embed <b>', 'no media', '',
	"<iframe\nsrc=\"multi\nline\"></iframe>", '<VIDEO src="a"></VIDEO>', '<audio>no end',
);
foreach ( $insp_media as $insp_text ) {
	foreach ( array( array( 'audio' ), array( 'video', 'object', 'embed', 'iframe' ) ) as $insp_types ) {
		insp_row( 'media', array(), array( $insp_text, $insp_types ), get_media_embedded_in_content( $insp_text, $insp_types ) );
	}
}

// Icons through Inspiro's filters: what they hand wp_kses().
$insp_kses = null;
add_filter(
	'pre_kses',
	function ( $content ) {
		$GLOBALS['insp_kses'] = $content;
		return $content;
	}
);
foreach ( array( '', '#ff0000' ) as $insp_color ) {
	foreach ( array( 'search', 'angle-down', 'cross', 'play', 'thumb-tack' ) as $insp_icon ) {
		$insp_cb = fn() => $insp_color;
		add_filter( 'inspiro_svg_icon_color', $insp_cb );
		$insp_kses = null;
		$insp_out  = inspiro_get_theme_svg( $insp_icon );
		remove_filter( 'inspiro_svg_icon_color', $insp_cb );
		insp_row( 'svg', array(), array( $insp_icon, $insp_color ), array( $insp_kses, $insp_out ) );
	}
}

// The builders' layouts as get_layout_data() reads the stored settings.
$insp_layouts = array(
	'header' => array( 'Inspiro_Lite_Header_Builder', 'inspiro_header_builder_header_main_header_row' ),
	'footer' => array( 'Inspiro_Lite_Footer_Builder', 'inspiro_footer_builder_settings' ),
);
$insp_values  = array(
	null, 'not json', '[]', '"a string"', '{"desktop":"x"}',
	'{"desktop":{"left":["logo","bogus","menu"],"center":"x","right":[]},"mobile":{"left":["hamburger"]}}',
	'{"desktop":{"main":{"left":["widget-1","logo","search"],"center":[],"right":"x"},"bottom":{"left":["copyright"],"center":["menu","copyright",""],"right":["custom_html"]}}}',
	'{"desktop":{"main":"x","bottom":{"left":"x","center":[],"right":[]}},"tablet":{"bottom":{"left":[],"center":["logo"]}},"mobile":[]}',
	'{"desktop":{"top":{"left":["logo"]},"bottom":{"right":["copyright","custom_html","custom_html"]}},"tablet":"x","mobile":{"main":{"left":["custom_html"]}}}',
	'{"desktop":{"bottom":{"left":["custom_html"],"center":["custom_html"]}},"tablet":{"bottom":"x"},"mobile":{"bottom":{"left":[],"right":"x"}}}',
);
foreach ( $insp_layouts as $insp_kind => $insp_layout ) {
	$insp_method = new ReflectionMethod( $insp_layout[0], 'get_layout_data' );
	foreach ( $insp_values as $insp_value ) {
		$GLOBALS['insp_mods'] = null === $insp_value ? array() : array( $insp_layout[1] => $insp_value );
		insp_row( $insp_kind . '_layout', $GLOBALS['insp_mods'], array( $insp_value ), $insp_method->invoke( $insp_layout[0]::get_instance() ) );
	}
}

// PHP's and WordPress's helpers the port carries.
foreach ( array( 'abc', 'a b%20c', 'Ünï-cødé_1', '%zz%2', '-_', '', '1a', 'wpz_menu_left' ) as $insp_s ) {
	insp_row( 'sanitize_html_class', array(), array( $insp_s ), sanitize_html_class( $insp_s ) );
}
foreach ( array( '#abc', '#ABCDEF', 'abc', 'abcdef', '#abcd', 'red', '', '#12345g', 'ffffff', 'blank' ) as $insp_s ) {
	insp_row( 'sanitize_hex_color', array(), array( $insp_s ), (string) sanitize_hex_color( $insp_s ) );
	insp_row( 'maybe_hash_hex_color', array(), array( $insp_s ), maybe_hash_hex_color( $insp_s ) );
}
foreach ( array( '12', '-7', '3.9', 'x', '', '80px', -2.5 ) as $insp_s ) {
	insp_row( 'absint', array(), array( $insp_s ), absint( $insp_s ) );
}
foreach ( array( 'a b+c/d', 'Ünï', '300,400', '~-_.', '%' ) as $insp_s ) {
	insp_row( 'rawurlencode', array(), array( $insp_s ), rawurlencode( $insp_s ) );
}
foreach ( array( array( '%s and %s', 'a', 'b' ), array( '%2$s %1$s', 'a', 'b' ), array( '100%% %d', '12px' ), array( '%d', '-3' ), array( '%1$d%%', '7' ) ) as $insp_a ) {
	insp_row( 'sprintf', array(), $insp_a, sprintf( ...$insp_a ) );
}
foreach ( array( 0, 1798761600, -1, -86400, 951782400, 4102444800, -62135596800 ) as $insp_t ) {
	insp_row( 'year', array(), array( $insp_t ), date( 'Y', $insp_t ) );
}
