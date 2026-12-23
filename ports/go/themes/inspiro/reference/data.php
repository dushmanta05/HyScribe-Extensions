<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes insp/data_gen.go: Inspiro's Customizer defaults as PHP holds them
// after init (Inspiro_Customizer::$customizer_data), its colour palettes,
// system fonts and interface icons, as JSON. The defaults that are the
// site's name or tagline are left out: the port reads them from the site.
// The icons are also kept as inspiro_get_theme_svg() prints them, after
// wp_kses(). In the PHP oracle with Inspiro active, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/data.php > insp/data_gen.go

// Inspiro active through HyScribe's reference/pages/options.php, which golden.sh adds.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=inspiro&stylesheet=inspiro';
// Nothing is written and nothing leaves the oracle: the fresh site's mods
// and Google's fonts are left alone, by hooks set before WordPress loads.
$insp_hook = fn( $fn, $n = 1 ) => array( 10 => array( array( 'function' => $fn, 'accepted_args' => $n ) ) );
$wp_filter = array(
	'pre_option_fresh_site' => $insp_hook( fn() => '0' ),
	'pre_http_request'      => $insp_hook( fn() => new WP_Error( 'insp_offline', 'offline' ) ),
);
require '/var/www/html/wp-load.php';

$flags    = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;
$go       = fn( $v ) => wp_json_encode( wp_json_encode( $v, $flags ), $flags );
$site     = array( 'header_site_title', 'header_site_description', 'custom_logo_text' );
$defaults = array();
foreach ( Inspiro_Customizer::$customizer_data as $name => $args ) {
	if ( ! in_array( $name, $site, true ) ) {
		$defaults[ $name ] = Inspiro_Customizer::get_theme_mod_default_value( $name );
	}
}
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/data.php from the PHP oracle.\n\n";
echo "package insp\n\n";
echo "// defaultsJSON are the Customizer's defaults, by setting.\n";
echo 'const defaultsJSON = ', $go( (object) $defaults ), "\n\n";
echo "// palettesJSON are inspiro_get_color_palettes() before its filter.\n";
remove_all_filters( 'inspiro_color_palettes' );
echo 'const palettesJSON = ', $go( inspiro_get_color_palettes() ), "\n\n";
echo "// systemFontsJSON are Inspiro_Font_Family_Manager::get_system_fonts().\n";
echo 'const systemFontsJSON = ', $go( Inspiro_Font_Family_Manager::get_system_fonts() ), "\n\n";
echo "// iconsJSON are Inspiro_SVG_Icons::\$ui_icons.\n";
echo 'const iconsJSON = ', $go( Inspiro_SVG_Icons::$ui_icons ), "\n\n";
$printed = array();
foreach ( array_keys( Inspiro_SVG_Icons::$ui_icons ) as $name ) {
	$printed[ $name ] = inspiro_get_theme_svg( $name );
}
echo "// printedIconsJSON are the icons as inspiro_get_theme_svg() prints them.\n";
echo 'const printedIconsJSON = ', $go( $printed ), "\n";
