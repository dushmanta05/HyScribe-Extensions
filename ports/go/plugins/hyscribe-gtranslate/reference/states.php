<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The GTranslate option of each state golden.php runs in. `db` is not here:
// it reads the fixture, which has no GTranslate option.

$langs = array( 'en', 'es', 'de', 'fr', 'zh-CN', 'iw' );
$saved = array(
	'pro_version'                      => '',
	'enterprise_version'               => '',
	'custom_domains'                   => '',
	'url_translation'                  => '',
	'add_hreflang_tags'                => '',
	'email_translation'                => '',
	'email_translation_debug'          => '',
	'enable_cdn'                       => '',
	'native_language_names'            => '',
	'detect_browser_language'          => '',
	'add_new_line'                     => 1,
	'flag_size'                        => 24,
	'globe_size'                       => 60,
	'globe_color'                      => '#66aaff',
	'switcher_text_color'              => '#666',
	'switcher_arrow_color'             => '#666',
	'switcher_border_color'            => '#ccc',
	'switcher_background_color'        => '#fff',
	'switcher_background_shadow_color' => '#efefef',
	'switcher_background_hover_color'  => '#f0f0f0',
	'dropdown_text_color'              => '#000',
	'dropdown_hover_color'             => '#fff',
	'dropdown_background_color'        => '#eee',
	'custom_css'                       => '',
	'wrapper_selector'                 => '.gtranslate_wrapper',
	'custom_domains_data'              => '',
	'select_language_label'            => 'Select Language',
	'show_in_menu'                     => '',
	'floating_language_selector'       => 'bottom_left',
	'default_language'                 => 'en',
	'widget_look'                      => 'float',
	'flag_style'                       => '2d',
	'float_switcher_open_direction'    => 'top',
	'switcher_open_direction'          => 'top',
	'language_codes'                   => 'af,sq,am,ar,hy,az,eu,be,bn,bs,bg,ca,ceb,ny,zh-CN,zh-TW,co,hr,cs,da,nl,en,eo,et,tl,fi,fr,fy,gl,ka,de,el,gu,ht,ha,haw,iw,hi,hmn,hu,is,ig,id,ga,it,ja,jw,kn,kk,km,ko,ku,ky,lo,la,lv,lt,lb,mk,mg,ms,ml,mt,mi,mr,mn,my,ne,no,ps,fa,pl,pt,pa,ro,ru,sm,gd,sr,st,sn,sd,si,sk,sl,so,es,su,sw,sv,tg,ta,te,th,tr,uk,ur,uz,vi,cy,xh,yi,yo,zu',
	'language_codes2'                  => 'af,sq,am,ar,hy,az,eu,be,bn,bs,bg,ca,ceb,ny,zh-CN,zh-TW,co,hr,cs,da,nl,en,eo,et,tl,fi,fr,fy,gl,ka,de,el,gu,ht,ha,haw,iw,hi,hmn,hu,is,ig,id,ga,it,ja,jw,kn,kk,km,ko,ku,ky,lo,la,lv,lt,lb,mk,mg,ms,ml,mt,mi,mr,mn,my,ne,no,ps,fa,pl,pt,pa,ro,ru,sm,gd,sr,st,sn,sd,si,sk,sl,so,es,su,sw,sv,tg,ta,te,th,tr,uk,ur,uz,vi,cy,xh,yi,yo,zu',
	'incl_langs'                       => $langs,
	'fincl_langs'                      => $langs,
	'alt_flags'                        => array(),
);

$states = array( 'saved' => $saved );
foreach ( array( 'dropdown_with_flags', 'popup', 'popup_search', 'dropdown', 'flags', 'flags_dropdown', 'flags_name', 'flags_code', 'lang_names', 'lang_codes', 'globe' ) as $i => $look ) {
	$positions                 = array( 'bottom_left', 'bottom_right', 'top_left', 'top_right' );
	$states[ 'look_' . $look ] = array_merge(
		$saved,
		array(
			'widget_look'                => $look,
			'floating_language_selector' => $positions[ $i % 4 ],
		)
	);
}
$states['cdn']        = array_merge( $saved, array( 'enable_cdn' => 1, 'flag_style' => '3d', 'flag_size' => 32, 'widget_look' => 'flags' ) );
$states['native']     = array_merge( $saved, array( 'native_language_names' => 1, 'detect_browser_language' => 1, 'add_new_line' => '', 'alt_flags' => array( 'us', 'br', 'qc', 'mx' ), 'flag_style' => '3d', 'flag_size' => 48 ) );
$states['css']        = array_merge( $saved, array( 'custom_css' => "a.gt-current-lang{display:none}\n</style><script>x</script> \"é\" & 'q' /", 'select_language_label' => 'Pick <b>"one"</b> & go', 'widget_look' => 'dropdown', 'floating_language_selector' => 'no' ) );
$states['wrapper']    = array_merge( $saved, array( 'wrapper_selector' => '.site-footer .lang', 'floating_language_selector' => 'no', 'widget_look' => 'popup' ) );
$states['wrapper2']   = array_merge( $saved, array( 'wrapper_selector' => '#lang', 'floating_language_selector' => 'top_right', 'widget_look' => 'globe', 'globe_size' => 40, 'globe_color' => '#a1b2c3' ) );
$states['blank']      = array_merge( $saved, array( 'wrapper_selector' => '   ', 'floating_language_selector' => 'no' ) );
$states['enterprise'] = array_merge( $saved, array( 'enterprise_version' => 1, 'custom_domains' => 1, 'custom_domains_data' => '{\"es\":\"example.es\",\"de\":\"beispiel.de\"}', 'url_translation' => 1, 'add_hreflang_tags' => 1 ) );
$states['enterprise2'] = array_merge( $saved, array( 'enterprise_version' => 1, 'url_translation' => 1, 'add_hreflang_tags' => 1, 'default_language' => 'iw', 'widget_look' => 'flags_dropdown', 'incl_langs' => array( 'iw', 'jw', 'en' ), 'fincl_langs' => array( 'en', 'de' ) ) );
$states['baddomains'] = array_merge( $saved, array( 'enterprise_version' => 1, 'custom_domains' => 1, 'custom_domains_data' => '{not json' ) );
$states['menu']       = array_merge( $saved, array( 'show_in_menu' => 'primary', 'floating_language_selector' => 'no' ) );
foreach ( array( 'flags_name', 'lang_codes', 'popup', 'dropdown_with_flags', 'flags', 'lang_names', 'flags_code' ) as $look ) {
	$states[ 'menu_' . $look ] = array_merge( $states['menu'], array( 'widget_look' => $look, 'native_language_names' => 'lang_names' === $look ? 1 : '' ) );
}
// Older or hand made options, read as load_defaults() reads them.
$states['legacy']   = array(
	'show_in_primary_menu'       => 1,
	'floating_language_selector' => 'bottom_right_sticky',
	'flag_size'                  => '16',
	'globe_size'                 => '40px',
	'globe_color'                => 'blue',
	'native_language_names'      => '1',
	'language_codes'             => 'en,de',
	'widget_look'                => 'flags_name',
	'default_language'           => 'de',
);
$states['partial']  = array( 'widget_look' => 'lang_names', 'incl_langs' => array( 2 => 'fr', 5 => 'en' ), 'floating_language_selector' => 'top_left' );
$states['bogus']    = array_merge( $saved, array( 'widget_look' => 'bogus' ) );
$states['scalar']   = 'not an array';
$states['empty']    = array();
$states['nofloat']  = array_merge( $saved, array( 'floating_language_selector' => 'no' ) );
$states['types']    = array_merge( $saved, array( 'flag_size' => 24.5, 'native_language_names' => true, 'detect_browser_language' => false, 'add_new_line' => null, 'fincl_langs' => array( 'en', 'xx' ) ) );
return $states;
