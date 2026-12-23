<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes kd/defaults_gen.go: Kadence's option defaults as PHP holds them
// after wp_loaded (Kadence\Options\Component::defaults(), with the per post
// type defaults it adds) and its default palette, as JSON. In the PHP oracle
// with Kadence active, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/defaults.php > kd/defaults_gen.go

// Kadence active through HyScribe's reference/pages/options.php, which golden.sh adds.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=kadence&stylesheet=kadence';
require '/var/www/html/wp-load.php';
$flags = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE;
$go    = fn( $s ) => wp_json_encode( $s, $flags );
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/defaults.php from the PHP oracle.\n\n";
echo "package kd\n\n";
echo "// defaultsJSON are Kadence's option defaults.\n";
echo 'const defaultsJSON = ', $go( wp_json_encode( Kadence\Options\Component::defaults(), $flags ) ), "\n\n";
echo "// paletteJSON is Kadence's default palette.\n";
echo 'const paletteJSON = ', $go( Kadence\Options\Component::palette_defaults() ), "\n";
