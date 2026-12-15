<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs one sequence of sequences.list with Action Scheduler loaded in PHP
// WordPress, from empty tables: `php sequences.php <sequence> [plain]` in
// the oracle's container, Action Scheduler unpacked in /tmp/action-scheduler.
// It prints each call's answer (`call`), each statement $wpdb ran on the
// four tables (`sql`)
// with its answer (`columns` and `row`, `answer` or `error`), then the
// four tables' rows (`table`). Unless `plain`, the statements HyScribe's
// checker refuses run in the port's forms: `FROM DUAL` and the row locks
// dropped, the claim's columns named with their table. Cells print as writes.php prints them; dates and Unix times
// within a day of the run are `%now%`.

$sequence = $argv[1] ?? '';
$plain    = 'plain' === ( $argv[2] ?? '' );
$_SERVER['HTTP_HOST'] = 'localhost';
require '/var/www/html/wp-load.php';
update_option( 'action_scheduler_migration_status', 'complete' );
require '/tmp/action-scheduler/action-scheduler.php';
if ( ! did_action( 'action_scheduler_init' ) ) {
	do_action( 'init' );
}

const TABLES = array( 'actionscheduler_actions', 'actionscheduler_claims', 'actionscheduler_groups', 'actionscheduler_logs' );
$now = time();

function cell( $value ) {
	if ( null === $value ) {
		return '%null%';
	}
	return preg_replace_callback(
		'/[^\x21-\x7e]|[\\\\=]/',
		function ( $m ) {
			return sprintf( '\\x%02x', ord( $m[0] ) );
		},
		(string) $value
	);
}

function mask( $value ) {
	global $now;
	if ( null === $value ) {
		return null;
	}
	$value = preg_replace_callback(
		'/\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/',
		function ( $m ) use ( $now ) {
			$t = strtotime( $m[0] . ' UTC' );
			return abs( $t - $now ) < DAY_IN_SECONDS ? '%now%' : $m[0];
		},
		(string) $value
	);
	return preg_replace_callback(
		'/(?<!\d)\d{10}(?!\d)/',
		function ( $m ) use ( $now ) {
			return abs( (int) $m[0] - $now ) < DAY_IN_SECONDS ? '%now%' : $m[0];
		},
		$value
	);
}

// The port's forms of the statements the checker refuses.
function ported( $query ) {
	$query = str_replace( "\nWHERE ( SELECT NULL FROM DUAL ) IS NULL", '', $query );
	$query = preg_replace( '/\nSELECT (.*) FROM DUAL$/s', "\nVALUES ( $1 )", $query );
	$query = str_replace( " FROM DUAL\nWHERE (", " FROM ( SELECT 1 ) AS one\nWHERE (", $query );
	$query = preg_replace( '/ t2\.action_id SET claim_id=(.*), last_attempt_gmt=(.*), last_attempt_local=/', ' t2.action_id SET t1.claim_id=$1, t1.last_attempt_gmt=$2, t1.last_attempt_local=', $query );
	return str_replace( array( ' FOR UPDATE SKIP LOCKED', ' FOR UPDATE' ), '', $query );
}

$recording = false;
$pending   = null;

function finish() {
	global $wpdb, $pending;
	if ( null === $pending ) {
		return;
	}
	echo 'sql', "\t", cell( mask( $pending ) ), "\n";
	if ( '' !== $wpdb->last_error ) {
		echo 'error', "\t", cell( $wpdb->last_error ), "\n";
	} elseif ( preg_match( '/^\s*SELECT/i', $pending ) ) {
		$names = array();
		foreach ( (array) $wpdb->col_info as $column ) {
			$names[] = cell( $column->name );
		}
		echo implode( "\t", array_merge( array( 'columns' ), $names ) ), "\n";
		foreach ( (array) $wpdb->last_result as $row ) {
			$cells = array( 'row' );
			foreach ( (array) $row as $value ) {
				$cells[] = cell( mask( $value ) );
			}
			echo implode( "\t", $cells ), "\n";
		}
	} else {
		// $wpdb->insert() zeroes insert_id before its query: ask the connection.
		$insert = preg_match( '/^\s*(INSERT|REPLACE)\s/i', $pending ) ? mysqli_insert_id( $wpdb->dbh ) : 0;
		echo 'answer', "\t", mysqli_affected_rows( $wpdb->dbh ), "\t", $insert, "\n";
	}
	$pending = null;
}

add_filter(
	'query',
	function ( $query ) use ( $plain ) {
		global $recording, $pending, $wpdb;
		finish();
		if ( ! $plain ) {
			$query = ported( $query );
		}
		if ( $recording && false !== strpos( $query, 'actionscheduler_' ) && ! preg_match( '/^\s*SHOW /i', $query ) ) {
			$pending = $wpdb->remove_placeholder_escape( $query );
		}
		return $query;
	},
	PHP_INT_MAX
);

function summary( $action ) {
	$schedule  = $action->get_schedule();
	$date      = $schedule ? $schedule->get_date() : null;
	$recurring = $schedule && $schedule->is_recurring();
	return array(
		get_class( $action ),
		$action->get_hook(),
		$action->get_args(),
		$action->get_group(),
		$action->get_priority(),
		$schedule ? get_class( $schedule ) : null,
		$date ? $date->getTimestamp() : null,
		$recurring ? $schedule->get_recurrence() : null,
		$recurring ? $schedule->get_first_date()->getTimestamp() : null,
	);
}

foreach ( TABLES as $table ) {
	$wpdb->query( "TRUNCATE TABLE {$wpdb->prefix}$table" );
}
wp_cache_flush();
$recording = true;
foreach ( file( __DIR__ . '/sequences.list', FILE_IGNORE_NEW_LINES ) as $line ) {
	if ( '' === $line || '#' === $line[0] ) {
		continue;
	}
	list( $name, $call, $json ) = explode( "\t", $line );
	if ( $name !== $sequence ) {
		continue;
	}
	$args = json_decode( $json, true );
	switch ( $call ) {
		case 'callback':
			add_action( $args[0], '__return_null' );
			continue 2;
		case 'row':
			$recording       = false;
			$args['schedule'] = preg_replace_callback(
				'/\{(\*|[A-Za-z_]+):([A-Za-z_]+)\}/',
				function ( $m ) {
					$property = "\0" . $m[1] . "\0" . $m[2];
					return 's:' . strlen( $property ) . ':"' . $property . '";';
				},
				$args['schedule']
			);
			$wpdb->insert( $wpdb->actionscheduler_actions, $args );
			finish();
			$recording = true;
			continue 2;
		case 'run':
			$runner = ActionScheduler_QueueRunner::instance();
			$batch  = new ReflectionMethod( $runner, 'do_batch' );
			$result = $batch->invoke( $runner, 25, $args[0] ?? 'WP Cron' );
			break;
		case 'fetch':
			$result = summary( ActionScheduler::store()->fetch_action( $args[0] ) );
			break;
		default:
			$result = call_user_func_array( $call, $args );
	}
	finish();
	echo 'call', "\t", $call, "\t", cell( mask( wp_json_encode( $result ) ) ), "\n";
}
$recording = false;
finish();
foreach ( TABLES as $table ) {
	foreach ( $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}$table", ARRAY_A ) as $row ) {
		$cells = array( 'table', $table );
		foreach ( $row as $column => $value ) {
			$cells[] = $column . '=' . cell( mask( $value ) );
		}
		echo implode( "\t", $cells ), "\n";
	}
}
