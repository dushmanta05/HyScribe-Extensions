<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes kd/icons_gen.go: the SVG icons of Kadence's icons component that
// this port may ship, as Kadence\kadence()->get_icon() prints them, each with the
// place of its title marked and its default title. Only the Feather icons
// (MIT, a 24 by 24 grid) and the IcoMoon Free icons (GPL, a 16 or 32 grid)
// are written; the Font Awesome icons (SIL OFL 1.1, a grid 28 high) and the
// brand and payment marks of no stated licence are left out, and print the
// empty wrapper PHP prints for a name it does not know. In the PHP oracle
// with Kadence active, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/icons.php > kd/icons_gen.go && gofmt -w kd/icons_gen.go

// Kadence active through HyScribe's reference/pages/options.php, which golden.sh adds.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=kadence&stylesheet=kadence';
require '/var/www/html/wp-load.php';
$source = file_get_contents( get_template_directory() . '/inc/components/icons/component.php' );
preg_match_all( "/^\t\t\tcase '([^']+)':/m", $source, $m );
$go   = fn( $s ) => wp_json_encode( $s, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$out  = array();
$kept = array();
$left = array();
foreach ( $m[1] as $name ) {
	$plain = Kadence\kadence()->get_icon( $name, '', false, false );
	if ( ! preg_match( '/viewBox="([^"]*)"/', $plain, $box ) ) {
		continue;
	}
		$ok   = '0 0 24 24' === $box[1] || in_array( $box[1], array( '0 0 16 16', '0 0 32 32' ), true );
	if ( ! $ok ) {
		if ( preg_match( '/class="kadence-svg-icon ([^ "]+)"/', $plain, $class ) ) {
			$left[] = $class[1];
		}
		continue;
	}
	$mark  = "\x01";
	$body  = fn( $aria ) => substr( Kadence\kadence()->get_icon( $name, $mark, false, $aria ), strlen( '<span class="kadence-svg-iconset">' ), -strlen( '</span>' ) );
	$title = preg_match( '/<title>(.*?)<\/title>/s', $plain, $t ) ? $t[1] : '';
	$out[] = "\t" . $go( $name ) . ': {' . $go( $body( false ) ) . ', ' . $go( $body( true ) ) . ', ' . $go( $title ) . '},';
	$kept[] = $name;
}
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/icons.php from the PHP oracle.\n\n";
echo "package kd\n\n";
echo "// icons are the icons kept, by name: the markup without and with aria, \\x01\n";
echo "// where the title goes, and the default title.\n";
echo "var icons = map[string]svgIcon{\n", implode( "\n", $out ), "\n}\n\n";
echo "// leftOut are the classes of the icons not shipped (see reference/icons.php).\n";
echo 'var leftOut = []string{', implode( ', ', array_map( $go, $left ) ), "}\n";
