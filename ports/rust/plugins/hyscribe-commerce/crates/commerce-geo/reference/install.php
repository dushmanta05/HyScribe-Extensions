<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Installs WordPress and activates WooCommerce in the oracle.
$_SERVER['HTTP_HOST'] = 'localhost';
define( 'WP_INSTALLING', true );
require '/var/www/html/wp-load.php';
require ABSPATH . 'wp-admin/includes/upgrade.php';
wp_install( 'Oracle', 'admin', 'admin@example.com', true, '', 'pw' );
update_option( 'siteurl', 'http://localhost' );
update_option( 'home', 'http://localhost' );
