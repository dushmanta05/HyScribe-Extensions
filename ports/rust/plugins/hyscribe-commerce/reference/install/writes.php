<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// One step of WooCommerce's life cycle in PHP WordPress, and every row it
// changed in every table, masked: `php writes.php <step>` in the oracle's
// container, the step one of activate, deactivate, uninstall (data kept)
// and uninstall-all (WC_REMOVE_ALL_DATA), indexes added and removed
// named first and tables created and dropped last.
// `php writes.php tables <names>` prints SHOW CREATE TABLE of the tables
// named, comma separated. Activation also writes each dbDelta() call's
// statements to /tmp/dbdelta.tsv, a line each: the call's number and the
// statement as `explode( ';' )` left it.
//
// A line is `<table>\t<+|-|~>\t<column>=<value>...`: a row added with all
// its columns, a row deleted with its key, a row changed with its key and
// the columns it changed. Bytes other than printable ASCII, `\` and `=`
// print as `\xHH`; the masks are `%id%` for an auto increment column,
// `%now%` for a date or a time stamp within a day of the step, `%uuid%`
// and `%hex%` for random UUIDs and hex strings of 32 or more digits, and
// `%rand%` for the options WooCommerce draws with wp_rand().

$step = $argv[1] ?? '';
if ( 'uninstall-all' === $step ) {
	define( 'WC_REMOVE_ALL_DATA', true );
}
define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = 'localhost';
$_SERVER['REQUEST_URI'] = '/wp-admin/plugins.php';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
wp_set_current_user( 1 );

const PLUGIN = 'woocommerce/woocommerce.php';

function cell( $value ) {
	if ( null === $value ) {
		return '%null%';
	}
	return preg_replace_callback(
		'/[^\x21-\x7e]|[\\\\=]/',
		function ( $m ) {
			return sprintf( '\\x%02x', ord( $m[0] ) );
		},
		$value
	);
}

function mask( $value, $now ) {
	if ( null === $value ) {
		return null;
	}
	$value = preg_replace_callback(
		'/\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}/',
		function ( $m ) use ( $now ) {
			$t = strtotime( $m[0] . ' UTC' );
			return ( false !== $t && abs( $t - $now ) < DAY_IN_SECONDS ) ? '%now%' : $m[0];
		},
		$value
	);
	$value = preg_replace_callback(
		'/(?<!\d)\d{10}(?:\.\d+)?(?!\d)/',
		function ( $m ) use ( $now ) {
			return abs( (int) $m[0] - $now ) < 2 * DAY_IN_SECONDS ? '%now%' : $m[0];
		},
		$value
	);
	$value = preg_replace( '/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/', '%uuid%', $value );
	return preg_replace( '/(?<![0-9a-f])[0-9a-f]{32,}(?![0-9a-f])/', '%hex%', $value );
}

// Every table: its key columns, its auto increment column and its rows by key.
function snapshot() {
	global $wpdb;
	$out = array();
	foreach ( $wpdb->get_col( 'SHOW TABLES' ) as $table ) {
		$columns = $wpdb->get_results( "SHOW COLUMNS FROM `$table`", ARRAY_A );
		$names   = array_column( $columns, 'Field' );
		$key     = array();
		$auto    = null;
		foreach ( $columns as $column ) {
			if ( 'PRI' === $column['Key'] ) {
				$key[] = $column['Field'];
			}
			if ( false !== strpos( $column['Extra'], 'auto_increment' ) ) {
				$auto = $column['Field'];
			}
		}
		// options and meta are known by their names rather than their ids.
		$natural = array(
			$wpdb->options     => array( 'option_name' ),
			$wpdb->usermeta    => array( 'user_id', 'meta_key', 'meta_value' ),
			$wpdb->postmeta    => array( 'post_id', 'meta_key', 'meta_value' ),
			$wpdb->termmeta    => array( 'term_id', 'meta_key', 'meta_value' ),
			$wpdb->commentmeta => array( 'comment_id', 'meta_key', 'meta_value' ),
		);
		if ( isset( $natural[ $table ] ) ) {
			$key = $natural[ $table ];
		}
		if ( ! $key ) {
			$key = $names;
		}
		$rows = array();
		foreach ( $wpdb->get_results( "SELECT * FROM `$table`", ARRAY_A ) as $row ) {
			$id = array();
			foreach ( $key as $k ) {
				$id[] = $row[ $k ];
			}
			$rows[ implode( "\0", $id ) ] = $row;
		}
		ksort( $rows, SORT_STRING );
		$indexes = array_unique( $wpdb->get_col( "SHOW INDEX FROM `$table`", 2 ) );
		sort( $indexes );
		$out[ $table ] = array( $key, $auto, $rows, $indexes );
	}
	return $out;
}

// Options whose values are wp_rand()'s.
const RANDOM = array( 'woocommerce_inbox_variant_assignment', 'woocommerce_remote_variant_assignment' );

function line( $table, $op, $row, $auto, $now ) {
	global $wpdb;
	$cells  = array( substr( $table, strlen( $wpdb->prefix ) ), $op );
	$random = $wpdb->options === $table && in_array( $row['option_name'] ?? '', RANDOM, true );
	foreach ( $row as $column => $value ) {
		$value   = $column === $auto ? '%id%' : mask( $value, $now );
		$value   = $random && 'option_value' === $column ? '%rand%' : $value;
		$cells[] = $column . '=' . ( in_array( $value, array( '%id%', '%rand%' ), true ) ? $value : cell( $value ) );
	}
	return implode( "\t", $cells );
}

function diff( $before, $after, $now ) {
	$lines = array();
	foreach ( $after as $table => list( $key, $auto, $rows, $indexes ) ) {
		$old = isset( $before[ $table ] ) ? $before[ $table ][2] : array();
		if ( isset( $before[ $table ] ) ) {
			foreach ( array_diff( $indexes, $before[ $table ][3] ) as $index ) {
				$lines[] = line( $table, 'index+', array( 'name' => $index ), null, $now );
			}
			foreach ( array_diff( $before[ $table ][3], $indexes ) as $index ) {
				$lines[] = line( $table, 'index-', array( 'name' => $index ), null, $now );
			}
		}
		foreach ( $rows as $id => $row ) {
			if ( ! isset( $old[ $id ] ) ) {
				$lines[] = line( $table, '+', $row, $auto, $now );
				continue;
			}
			$changed = array();
			foreach ( $row as $column => $value ) {
				if ( $old[ $id ][ $column ] !== $value ) {
					$changed[ $column ] = $value;
				}
			}
			if ( $changed ) {
				$lines[] = line( $table, '~', array_intersect_key( $row, array_flip( $key ) ) + $changed, $auto, $now );
			}
		}
		foreach ( $old as $id => $row ) {
			if ( ! isset( $rows[ $id ] ) ) {
				$lines[] = line( $table, '-', array_intersect_key( $row, array_flip( $key ) ), $auto, $now );
			}
		}
	}
	foreach ( array_diff_key( $after, $before ) as $table => $made ) {
		$lines[] = line( $table, 'created', array(), null, $now );
	}
	foreach ( array_diff_key( $before, $after ) as $table => $gone ) {
		$lines[] = line( $table, 'dropped', array(), null, $now );
	}
	return $lines;
}

if ( 'tables' === $step ) {
	foreach ( explode( ',', $argv[2] ) as $table ) {
		$create = $wpdb->get_row( "SHOW CREATE TABLE `{$wpdb->prefix}$table`", ARRAY_N );
		echo $table, "\t", cell( preg_replace( '/ AUTO_INCREMENT=\d+/', '', $create[1] ) ), "\n";
	}
	exit;
}

$before = snapshot();
$now    = time();
switch ( $step ) {
	case 'activate':
		$calls = 0;
		add_filter(
			'dbdelta_queries',
			function ( $queries ) use ( &$calls ) {
				++$calls;
				foreach ( $queries as $query ) {
					file_put_contents( '/tmp/dbdelta.tsv', $calls . "\t" . cell( $query ) . "\n", FILE_APPEND );
				}
				return $queries;
			}
		);
		$result = activate_plugin( PLUGIN );
		break;
	case 'deactivate':
		deactivate_plugins( PLUGIN );
		$result = null;
		break;
	case 'uninstall':
	case 'uninstall-all':
		$result = uninstall_plugin( PLUGIN );
		break;
	default:
		fwrite( STDERR, "usage: writes.php activate|deactivate|uninstall|uninstall-all|tables <names>\n" );
		exit( 2 );
}
if ( is_wp_error( $result ) ) {
	fwrite( STDERR, $result->get_error_message() . "\n" );
	exit( 1 );
}
wp_cache_flush();
foreach ( diff( $before, snapshot(), $now ) as $line ) {
	echo $line, "\n";
}
