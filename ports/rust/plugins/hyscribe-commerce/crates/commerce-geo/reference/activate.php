<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Activates WooCommerce in the installed oracle.
define( 'WP_ADMIN', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
$r = activate_plugin( 'woocommerce/woocommerce.php' );
echo is_wp_error( $r ) ? $r->get_error_message() : 'activated', "\n";
