<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The JSON each WooCommerce object crosses a hook as: `wp_json_encode()` of
// its get_data() (WC_Data's own __toString), or of the object itself for
// WC_Cart. A line is `<case>\t<json>`; `php shapes.php` in the oracle's
// container with WooCommerce active.

$_SERVER['HTTP_HOST']   = 'localhost';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

$set = new WC_Product_Simple();
$set->set_props(
	array(
		'name'          => "Tee / \"quoted\" \u{e9} \u{1F600} <b>&amp;</b>\t",
		'regular_price' => '19.50',
		'date_created'  => 1762837782,
		'menu_order'    => -3,
		'virtual'       => true,
	)
);
$set->add_meta_data( 'colour', array( 'red', 'x' => 1.5 ) );
$order = new WC_Order();
$order->set_props(
	array(
		'billing_first_name' => "Zo\u{eb}",
		'total'              => '10.10',
		'date_paid'          => '2026-11-11T05:09:42+05:30',
	)
);
// get_data() reads the props saved, not the changes pending.
$set->apply_changes();
$order->apply_changes();

$cases = array(
	'product-simple'    => new WC_Product_Simple(),
	'product-variable'  => new WC_Product_Variable(),
	'product-grouped'   => new WC_Product_Grouped(),
	'product-external'  => new WC_Product_External(),
	'product-variation' => new WC_Product_Variation(),
	'order'             => new WC_Order(),
	'customer'          => new WC_Customer(),
	'coupon'            => new WC_Coupon(),
	'product-set'       => $set,
	'order-set'         => $order,
);
foreach ( $cases as $name => $object ) {
	echo $name, "\t", wp_json_encode( $object->get_data() ), "\n";
}
// Floats around the points where PHP's encoder turns to exponents.
$floats = array( 1.5, 1.0, -0.0, 0.0, 0.1, 0.5, 0.05, 0.0001, 0.00001, 1e15, 1e16, 1e17, 1.0e25, -2.5e-10, 123456789012345678901.0, PHP_FLOAT_MAX, PHP_FLOAT_MIN, 5e-324, 1 / 3, -12.25, 100.0 );
echo "floats\t", wp_json_encode( $floats ), "\n";
echo "text\t", wp_json_encode( "\x00\x01\x08\x09\x0a\x0b\x0c\x0d\x1f \x7f\"\\/'<>&\u{80}\u{7ff}\u{800}\u{2028}\u{ffff}\u{10000}\u{10ffff}" ), "\n";
echo "cart\t", wp_json_encode( new WC_Cart() ), "\n";
