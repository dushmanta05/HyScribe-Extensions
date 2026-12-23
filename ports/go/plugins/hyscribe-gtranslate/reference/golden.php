<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what GTranslate 5.0.2 answers, as TSV, in the oracle with
// oracle.php active and the option of the state GT_STATE names. In every
// state: the option as the host hands it to an extension, the [gtranslate]
// shortcode and its block, [gt-link], the footer selectors, the menu items,
// the head tags and the flag URLs, each with the script tags PHP prints for
// it. In `db` and a few others also: the settings page as the administrator,
// its saves, the activation and the Settings link. Every write is undone.

ini_set( 'display_errors', '0' );
$_SERVER['REQUEST_URI'] = '/?p=1';
$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';

$state = getenv( 'GT_STATE' );

function gt_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

function gt_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function gt_print( $callback ) {
	ob_start();
	$callback();
	return ob_get_clean();
}

// Each case starts with no widget scripts and the ids counting from one.
function gt_reset() {
	$GLOBALS['gt_rand']                = 0;
	$GLOBALS['gtranslate_base_loaded'] = false;
	$scripts                           = wp_scripts();
	foreach ( array_keys( $scripts->registered ) as $handle ) {
		if ( str_starts_with( $handle, 'gt_widget_script_' ) ) {
			$scripts->remove( $handle );
		}
	}
	foreach ( array( 'queue', 'done', 'to_do' ) as $list ) {
		$scripts->$list = array_values( array_filter( $scripts->$list, fn( $h ) => ! str_starts_with( $h, 'gt_widget_script_' ) ) );
	}
}

// The widget scripts enqueued since gt_reset(), as PHP prints them.
function gt_scripts() {
	$scripts = wp_scripts();
	$out     = '';
	foreach ( $scripts->queue as $handle ) {
		if ( str_starts_with( $handle, 'gt_widget_script_' ) ) {
			$out .= gt_print( fn() => $scripts->do_item( $handle ) );
		}
	}
	return $out;
}

$looks = array( 'float', 'dropdown_with_flags', 'dropdown', 'flags_dropdown', 'popup', 'popup_search', 'flags', 'globe', 'flags_code', 'flags_name', 'lang_names', 'lang_codes', 'bogus' );
$full  = in_array( $state, array( 'db', 'saved', 'cdn', 'native', 'enterprise', 'legacy', 'partial', 'types', 'scalar' ), true );

$option = get_option( 'GTranslate' );
gt_row( 'option', $state, false === $option ? 'none' : ( is_array( $option ) ? 'json' : 'text' ), is_array( $option ) ? wp_json_encode( $option ) : gt_json( $option ) );

// The [gtranslate] shortcode, as do_shortcode() hands it its attributes.
$cases = array( '', array( 'wrapper_selector' => '#x', 'position' => 'top_left' ) );
foreach ( $full ? $looks : array( 'flags' ) as $look ) {
	$cases[] = array( 'widget_look' => $look );
}
foreach ( $cases as $atts ) {
	gt_reset();
	$html = GTranslate::render_shortcode( $atts );
	gt_row( 'shortcode', $state, gt_json( $atts ), gt_json( $html ), gt_json( gt_scripts() ) );
}

// The block, rendered as a post's content renders it.
foreach ( $full ? array( 'float', 'flags', 'globe' ) : array() as $look ) {
	gt_reset();
	$html = render_block(
		array(
			'blockName'    => 'gtranslate/language-switcher',
			'attrs'        => array( 'widget_look' => $look ),
			'innerBlocks'  => array(),
			'innerHTML'    => '',
			'innerContent' => array(),
		)
	);
	gt_row( 'block', $state, gt_json( $look ), gt_json( $html ), gt_json( gt_scripts() ) );
}

// [gt-link], one or more in a page.
$links = array(
	array( array( 'lang' => 'en' ) ),
	array( array( 'lang' => 'es', 'label' => 'Español <b>' ), array( 'lang' => 'de', 'widget_look' => 'lang_codes' ) ),
	array( array( 'lang' => 'zh-CN', 'widget_look' => 'flags' ), array( 'lang' => 'pt', 'widget_look' => 'flags_code', 'current_wrapper' => '1' ) ),
	array( array( 'lang' => 'iw', 'widget_look' => 'lang_names' ), array( 'lang' => 'en', 'widget_look' => 'popup', 'current_wrapper' => '' ) ),
	array( array( 'label' => 'none' ) ),
	array( '' ),
	array( array( 'lang' => 'xx', 'widget_look' => 'flags_name' ) ),
	array( array( 'lang' => 'fr', 'label' => '"Fr" & \'co\'', 'widget_look' => 'flags_name' ) ),
);
foreach ( $full ? $links : array_slice( $links, 0, 2 ) as $list ) {
	gt_reset();
	$out = array();
	foreach ( $list as $atts ) {
		$out[] = GTranslate::render_single_item( $atts );
	}
	gt_row( 'link', $state, gt_json( $list ), gt_json( $out ), gt_json( gt_scripts() ) );
}

// wp_footer: the floating selector, then the one for a wrapper selector.
gt_reset();
$footer = '';
if ( function_exists( 'gtranslate_display_floating' ) ) {
	$footer .= gt_print( 'gtranslate_display_floating' );
}
if ( function_exists( 'gtranslate_add_inline_selector' ) ) {
	$footer .= gt_print( 'gtranslate_add_inline_selector' );
}
gt_row( 'footer', $state, gt_json( $footer ), gt_json( gt_scripts() ) );

// wp_nav_menu_items, for the chosen location and another.
if ( function_exists( 'gtranslate_menu_item' ) ) {
	foreach ( array( 'primary', 'footer' ) as $location ) {
		gt_reset();
		$out = gtranslate_menu_item( '<li class="menu-item">Home</li>', (object) array( 'theme_location' => $location ) );
		gt_row( 'menu', $state, $location, gt_json( $out ), gt_json( gt_scripts() ) );
	}
}

// walker_nav_menu_start_el, over items whose title or description holds a shortcode.
$items = array(
	array( 'post_title' => '[gtranslate]', 'description' => '' ),
	array( 'post_title' => 'Lang: [gtranslate widget_look="flags_code"] end', 'description' => '' ),
	array( 'post_title' => '[GTranslate]', 'description' => '' ),
	array( 'post_title' => 'Spanish', 'description' => '[gt-link lang="es" label="Spanish" widget_look="flags_name"]' ),
	array( 'post_title' => 'German', 'description' => 'see [gt-link lang=de widget_look=lang_codes] here' ),
	array( 'post_title' => 'About', 'description' => 'Plain text' ),
	array( 'post_title' => 'Broken', 'description' => '[gt-link label="x"]' ),
	array( 'post_title' => '', 'description' => '' ),
	array( 'post_title' => 'A [[gtranslate]] b [[gtranslate]', 'description' => '' ),
	array( 'post_title' => '[gtranslate widget_look="flags"]inner[/gtranslate] [gtranslate/] [gtranslate widget_look=globe /]', 'description' => '' ),
	array( 'post_title' => 'x', 'description' => '[gt-link lang="de"][/gt-link][[gt-link lang="fr"]] [gt-link lang="es" label="\x3cb\x3e"] [gt-link lang=\'it\' label=it\\x]' ),
	array( 'post_title' => '[gtranslatex] [gtranslate', 'description' => '[gt-link' ),
	array( 'post_title' => 'y', 'description' => '[gt-link lang="0"]' ),
);
foreach ( $full ? $items : array() as $item ) {
	gt_reset();
	$out = GTranslate::render_menu_items( '<a href="#">Item</a>', (object) $item, 0, new stdClass() );
	gt_row( 'start_el', $state, gt_json( $item ), gt_json( $out ), gt_json( gt_scripts() ) );
}

// wp_head at priority 1: the URL translation meta and the hreflang links.
$homes = array( array( 'http://127.0.0.1:8081', '127.0.0.1:8081', '/?p=1' ), array( 'https://www.example.com', 'www.example.com', '/sample-page/?a=1&b=%3Cx%3E' ), array( 'https://example.com', 'example.com', '/' ) );
foreach ( $homes as list( $home, $host, $uri ) ) {
	add_filter( 'home_url', fn( $url, $path ) => $home . $path, 10, 2 );
	$_SERVER['HTTP_HOST']   = $host;
	$_SERVER['REQUEST_URI'] = $uri;
	$head                   = '';
	if ( function_exists( 'gtranslate_url_translation_meta' ) ) {
		$head .= gt_print( 'gtranslate_url_translation_meta' );
	}
	if ( function_exists( 'gtranslate_add_hreflang_tags' ) ) {
		$head .= gt_print( 'gtranslate_add_hreflang_tags' );
	}
	remove_all_filters( 'home_url' );
	gt_row( 'head', $state, $home, $uri, gt_json( $head ) );
}
$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/?p=1';

// The script tags for another request path.
gt_reset();
$_SERVER['REQUEST_URI'] = '/sample-page/?x=%22y%22';
$html                   = GTranslate::render_shortcode( '' );
gt_row( 'uri', $state, gt_json( $_SERVER['REQUEST_URI'] ), gt_json( $html ), gt_json( gt_scripts() ) );
$_SERVER['REQUEST_URI'] = '/?p=1';

foreach ( array( 'en', 'pt', 'es', 'fr', 'de', 'zh-CN', 'iw' ) as $lang ) {
	gt_row( 'flag', $state, $lang, gt_json( GTranslate::get_flag_src( $lang ) ) );
}

if ( ! in_array( $state, array( 'db', 'saved', 'legacy', 'enterprise', 'native', 'menu', 'scalar' ), true ) ) {
	return;
}

// The settings page as the administrator, and the scripts and styles it enqueues.
wp_set_current_user( 1 );
set_current_screen( 'settings_page_gtranslate_options' );
$before = array( wp_scripts()->queue, wp_styles()->queue );
$page   = gt_print( array( 'GTranslate', 'options' ) );
$page   = preg_replace( '/name="_wpnonce" value="[0-9a-f]+"/', 'name="_wpnonce" value="%nonce%"', $page );
$queued = array(
	'scripts' => array_values( array_diff( wp_scripts()->queue, $before[0] ) ),
	'styles'  => array_values( array_diff( wp_styles()->queue, $before[1] ) ),
	'after'   => wp_scripts()->get_data( 'wp-color-picker', 'after' ),
);
gt_row( 'page', $state, gt_json( $page ), gt_json( $queued ) );

if ( 'db' !== $state ) {
	return;
}

gt_row( 'links', $state, gt_json( GTranslate::settings_link( array( 'deactivate' => '<a href="x">Deactivate</a>' ) ) ) );

// Activation, from no option and over one, in several site languages.
foreach ( array( 'en_US', 'de_DE', 'he_IL', 'pt_BR', 'zh_HK', 'xx_YY' ) as $locale ) {
	delete_option( 'GTranslate' );
	$filter = fn() => $locale;
	add_filter( 'locale', $filter );
	GTranslate::activate();
	remove_filter( 'locale', $filter );
	gt_row( 'activate', $state, $locale, 'none', '', wp_json_encode( get_option( 'GTranslate' ) ) );
}
update_option( 'GTranslate', array( 'widget_look' => 'flags' ) );
GTranslate::activate();
gt_row( 'activate', $state, 'en_US', 'json', wp_json_encode( array( 'widget_look' => 'flags' ) ), wp_json_encode( get_option( 'GTranslate' ) ) );
delete_option( 'GTranslate' );

// The settings saves: each posted form over each stored option. The
// sub-directory structure is left out: its save writes .htaccess.
$codes = 'af,sq,am,ar,hy,az,eu,be,bn,bs,bg,ca,ceb,ny,zh-CN,zh-TW,co,hr,cs,da,nl,en,eo,et,tl,fi,fr,fy,gl,ka,de,el,gu,ht,ha,haw,iw,hi,hmn,hu,is,ig,id,ga,it,ja,jw,kn,kk,km,ko,ku,ky,lo,la,lv,lt,lb,mk,mg,ms,ml,mt,mi,mr,mn,my,ne,no,ps,fa,pl,pt,pa,ro,ru,sm,gd,sr,st,sn,sd,si,sk,sl,so,es,su,sw,sv,tg,ta,te,th,tr,uk,ur,uz,vi,cy,xh,yi,yo,zu';
$posts = array(
	'minimal' => array(),
	'typical' => array(
		'widget_look'                      => 'float',
		'default_language'                 => 'en',
		'floating_language_selector'       => 'bottom_right',
		'wrapper_selector'                 => '.gtranslate_wrapper',
		'float_switcher_open_direction'    => 'top',
		'switcher_open_direction'          => 'top',
		'flag_size'                        => '24',
		'flag_style'                       => '2d',
		'globe_size'                       => '60',
		'add_new_line'                     => '1',
		'custom_css'                       => '',
		'show_in_menu'                     => '',
		'select_language_label'            => 'Select Language',
		'switcher_text_color'              => '#666',
		'switcher_arrow_color'             => '#666',
		'switcher_border_color'            => '#ccc',
		'switcher_background_color'        => '#fff',
		'switcher_background_shadow_color' => '#efefef',
		'switcher_background_hover_color'  => '#f0f0f0',
		'dropdown_text_color'              => '#000',
		'dropdown_hover_color'             => '#fff',
		'dropdown_background_color'        => '#eee',
		'globe_color'                      => '#66aaff',
		'custom_domains_data'              => '',
		'language_codes'                   => $codes,
		'language_codes2'                  => $codes,
		'incl_langs'                       => array( 'en', 'es', 'it', 'pt', 'de', 'fr', 'ru', 'nl', 'ar', 'zh-CN' ),
		'fincl_langs'                      => array( 'en', 'es', 'de' ),
	),
	'checked' => array(
		'enterprise_version'      => '1',
		'custom_domains'          => '1',
		'url_translation'         => '1',
		'add_hreflang_tags'       => '1',
		'email_translation'       => '1',
		'email_translation_debug' => '1',
		'enable_cdn'              => '1',
		'native_language_names'   => '1',
		'detect_browser_language' => '1',
		'alt_flags'               => array( 'us', 'br', 'qc' ),
		'widget_look'             => 'globe',
		'default_language'        => 'zh-TW',
		'flag_style'              => '3d',
		'flag_size'               => '48',
		'custom_domains_data'     => '{"es":"example.es"}',
	),
	'invalid' => array(
		'widget_look'                   => 'evil',
		'default_language'              => 'xx',
		'flag_style'                    => '4d',
		'float_switcher_open_direction' => 'sideways',
		'switcher_open_direction'       => 'left',
		'floating_language_selector'    => 'middle',
		'show_in_menu'                  => 'primary',
		'language_codes'                => 'en,xx',
		'language_codes2'               => 'en,de',
		'incl_langs'                    => array( 'en', '<x>' ),
		'fincl_langs'                   => array( 'de', 'en' ),
		'alt_flags'                     => array( 'us', 'zz' ),
		'switcher_text_color'           => 'red',
		'switcher_arrow_color'          => '#12345',
		'switcher_border_color'         => '#ABC',
		'globe_color'                   => '',
		'flag_size'                     => '32px',
		'globe_size'                    => 'abc',
		'pro_version'                   => 'yes',
		'enterprise_version'            => '2x',
		'custom_css'                    => '<script>alert(1)</script><b>ok</b> a > b "q" \'s\'',
		'wrapper_selector'              => " <b>.x</b>  y \t",
		'select_language_label'         => "It's <i>here</i>",
		'custom_domains_data'           => '{"es":"x.es"} <tag>',
	),
	'arrays'  => array(
		'widget_look'      => array( 'flags' ),
		'flag_size'        => array( '1' ),
		'pro_version'      => array(),
		'incl_langs'       => 'en',
		'fincl_langs'      => array( 3 => 'fr', 7 => 'de' ),
		'language_codes'   => '',
		'wrapper_selector' => '%41%zz',
	),
);
$stored = array( 'none' => false, 'legacy' => array( 'show_in_primary_menu' => 1, 'widget_look' => 'flags', 'custom' => 'kept' ) );
foreach ( $stored as $name => $value ) {
	foreach ( $posts as $case => $post ) {
		delete_option( 'GTranslate' );
		if ( false !== $value ) {
			update_option( 'GTranslate', $value );
		}
		$_POST    = wp_slash( $post + array( 'save' => 'Save Changes', '_wpnonce' => wp_create_nonce( 'gtranslate-save' ) ) );
		$_REQUEST = $_POST;
		$printed  = gt_print( array( 'GTranslate', 'control_options' ) );
		gt_row( 'save', $state, $name, $case, wp_json_encode( $_POST ), false === $value ? 'none' : wp_json_encode( $value ), gt_json( $printed ), wp_json_encode( get_option( 'GTranslate' ) ) );
	}
}
$_POST    = array();
$_REQUEST = array();
delete_option( 'GTranslate' );
