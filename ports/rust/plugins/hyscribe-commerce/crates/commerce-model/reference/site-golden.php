<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What reads the site: date strings read in four time zones, the pages of the
// shop and endpoint URLs. Each line is a tag, the inputs and the answers
// (dumps of boot.php, or hex for text). The facts of the host that the answer
// rests on are on the line, as the port reads them from the host:
//   oracle.sh run <slot> reference/site-golden.php > tests/golden/site.tsv

mt_srand( 67 );
function pick( $list ) {
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}
function row( ...$cols ) {
	echo implode( "\t", $cols ), "\n";
}
function h( $s ) {
	return bin2hex( $s );
}

// Dates in four sites: [ timezone_string, gmt_offset ].
$sites = array( array( '', '5.5' ), array( 'America/New_York', '0' ), array( 'Europe/Berlin', '0' ), array( '', '-9.75' ) );
$inputs = array(
	'2026-12-04 10:30:00', '2026-07-04 10:30:00', '2026-03-08 02:30:00', '2026-03-29 02:30:00', '2026-11-01 01:30:00', '2026-10-25 02:30:00',
	'2026-12-04T10:30:00+02:00', '2026-12-04T10:30:00Z', '2026-07-04T23:59:59-05:45', '2026-12-04', '2026-12-04 10:30:00+05:30',
	'2026-12-04 10:30:00 UTC', '!!!', '', '@1700000000', '2026-02-30 10:00:00', '0001-01-01 00:00:00', '2026-12-04T10:30:00Z' . "\n",
	'1970-01-01 00:00:00', '2038-01-19 03:14:08', '2026-13-45T25:61:61Z',
);
for ( $i = 0; $i < 150; $i++ ) {
	$inputs[] = sprintf( '%04d-%02d-%02d %02d:%02d:%02d', mt_rand( 1990, 2040 ), mt_rand( 1, 12 ), mt_rand( 1, 28 ), mt_rand( 0, 23 ), mt_rand( 0, 59 ), mt_rand( 0, 59 ) );
}
$date_re = '/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(Z|((-|\+)\d{2}:\d{2}))$/';
foreach ( $sites as $site ) {
	update_option( 'timezone_string', $site[0] );
	update_option( 'gmt_offset', $site[1] );
	foreach ( $inputs as $in ) {
		$local = '';
		$utc   = '';
		if ( 1 !== preg_match( $date_re, $in ) ) {
			$local = gmdate( 'Y-m-d H:i:s', wc_string_to_timestamp( $in ) );
			$utc   = get_gmt_from_date( $local );
		}
		$dt = wc_string_to_datetime( $in );
		row( 'datetime', h( $site[0] ), $site[1], h( $in ), h( $local ), h( $utc ), wp_date( 'Z', $dt->getTimestamp() ), $dt->getTimestamp(), $dt->getOffset(), h( (string) $dt ), h( $dt->date_i18n( 'Y-m-d' ) ), h( $dt->date_i18n( 'F j, Y g:i a' ) ), h( $dt->date( 'D, d M Y H:i' ) ) );
	}
}
update_option( 'timezone_string', '' );
update_option( 'gmt_offset', '5.5' );

// Pages.
$ids = array();
foreach ( array( 'shop', 'cart', 'checkout', 'myaccount' ) as $slug ) {
	$ids[ $slug ] = wp_insert_post( array( 'post_title' => $slug, 'post_name' => $slug, 'post_type' => 'page', 'post_status' => 'publish' ) );
}
$draft = wp_insert_post( array( 'post_title' => 'd', 'post_name' => 'd', 'post_type' => 'page', 'post_status' => 'draft' ) );
$trash = wp_insert_post( array( 'post_title' => 't', 'post_name' => 't', 'post_type' => 'page', 'post_status' => 'trash' ) );
$states = array(
	'ok'      => (string) $ids['shop'],
	'int'     => $ids['cart'],
	'zero'    => '0',
	'empty'   => '',
	'abc'     => 'abc',
	'prefix'  => $ids['checkout'] . 'abc',
	'missing' => '99999',
	'draft'   => (string) $draft,
	'trash'   => (string) $trash,
	'neg'     => '-' . $ids['cart'],
	'float'   => $ids['cart'] . '.7',
	'none'    => null,
);
$pages  = array( 'shop', 'cart', 'checkout', 'myaccount', 'pay', 'thanks', 'edit_address', 'change_password', 'lost_password', 'terms', 'view_order', 'x-y' );
$home   = get_home_url();
row( 'home', h( $home ) );
foreach ( $states as $name => $val ) {
	foreach ( $pages as $page ) {
		$real = in_array( $page, array( 'pay', 'thanks' ), true ) ? 'checkout' : ( in_array( $page, array( 'edit_address', 'change_password', 'lost_password' ), true ) ? 'myaccount' : $page );
		foreach ( array( 'shop', 'cart', 'checkout', 'myaccount', 'terms', 'view_order', 'x-y' ) as $p ) {
			delete_option( "woocommerce_{$p}_page_id" );
		}
		if ( null !== $val ) {
			update_option( "woocommerce_{$real}_page_id", $val );
		}
		$raw   = get_option( "woocommerce_{$real}_page_id" );
		$id    = wc_get_page_id( $page );
		$pid   = $id > 0 ? $id : 0;
		$link  = $pid ? get_permalink( $pid ) : '';
		// phpcs:ignore
		$a = @wc_get_page_permalink( $page );
		$b = @wc_get_page_permalink( $page, 'http://x.test/y' );
		$c = @wc_get_page_permalink( $page, '' );
		row( 'page', $page, h( false === $raw ? "\0false" : (string) $raw ), $id, h( false === $link ? '' : (string) $link ), h( $a ), h( $b ), h( $c ) );
	}
}
foreach ( array( 'shop', 'cart', 'checkout', 'myaccount' ) as $p ) {
	delete_option( "woocommerce_{$p}_page_id" );
}

// Endpoint URLs.
WC()->query = new WC_Query();
row( 'qv', dump( WC()->query->get_query_vars() ) );
$GLOBALS['post'] = get_post( $ids['myaccount'] );
$current         = get_permalink();
row( 'current', h( $current ) );
$structures = array( '', '/%postname%/', '/%year%/%postname%', '/index.php/%postname%/' );
$endpoints  = array( 'orders', 'edit-address', 'customer-logout', 'order-pay', 'view-order', 'x y', 'unknown', 'orders-x', '' );
$values     = array( '', '0', '12', 'billing', 'shipping', 'a/b', "\xc3\xa4", 'x?y', '5/', '00' );
$links      = array( '', $current, rtrim( $current, '/' ), $current . '?a=1', $current . '?a=1#f', $current . '#f', $current . '?', 'http://x.test/p/?q[]=1&r=2', 'http://x.test/p#a?b', 'http://x.test' );
foreach ( $structures as $s ) {
	update_option( 'permalink_structure', $s );
	$GLOBALS['wp_rewrite']->set_permalink_structure( $s );
	foreach ( $endpoints as $e ) {
		foreach ( $values as $v ) {
			if ( mt_rand( 0, 1 ) ) {
				continue;
			}
			$l = pick( $links );
			row( 'endpoint', h( $s ), h( $e ), h( $v ), h( $l ), h( wc_get_endpoint_url( $e, $v, $l ) ), h( get_permalink() ) );
		}
	}
}
update_option( 'permalink_structure', '' );
foreach ( array_merge( array_values( $ids ), array( $draft, $trash ) ) as $id ) {
	wp_delete_post( $id, true );
}
