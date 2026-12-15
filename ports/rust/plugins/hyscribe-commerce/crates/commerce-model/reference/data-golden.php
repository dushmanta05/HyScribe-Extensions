<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// WC_Data over seeded sequences of operations: props, changes, dates, meta
// data and their saves. The site is at +05:30 (gmt_offset 5.5). Each line is
// the operations (`;` apart, arguments in the dump of boot.php) and, for each,
// `result/get_data()/get_changes()` as dumps:
//   oracle.sh run <slot> reference/data-golden.php > tests/golden/data.tsv

update_option( 'timezone_string', '' );
update_option( 'gmt_offset', '5.5' );

class Test_Store {
	public $log = array();
	private $next = 100;
	public function get_internal_meta_keys() {
		return array();
	}
	public function read_meta( $o ) {
		return array();
	}
	public function add_meta( $o, $m ) {
		$this->log[] = 'add:' . $m->key;
		return $this->next++;
	}
	public function update_meta( $o, $m ) {
		$this->log[] = 'update:' . $m->key;
	}
	public function delete_meta( $o, $m ) {
		$this->log[] = 'delete:' . $m->key;
	}
}

class Test_Data extends WC_Data {
	protected $object_type = 'test';
	protected $data        = array(
		'name'    => '',
		'qty'     => 0,
		'tags'    => array(),
		'opts'    => array( 'a' => 1, 'b' => array( 'c' => 2 ) ),
		'created' => null,
		'flag'    => false,
	);
	protected $extra_data  = array(
		'note' => 'x',
		'opts' => array( 'z' => 9 ),
	);
	public function __construct() {
		parent::__construct();
		$this->data_store = new Test_Store();
	}
	public function store() {
		return $this->data_store;
	}
	public function set_name( $v ) {
		$this->set_prop( 'name', $v );
	}
	public function set_qty( $v ) {
		if ( is_int( $v ) && $v < 0 ) {
			$this->error( 'invalid_qty', 'Bad qty ' . $v );
		}
		$this->set_prop( 'qty', $v );
	}
	public function set_tags( $v ) {
		$this->set_prop( 'tags', $v );
	}
	public function set_opts( $v ) {
		$this->set_prop( 'opts', $v );
	}
	public function set_created( $v ) {
		$this->set_date_prop( 'created', $v );
	}
	public function set_flag( $v ) {
		$this->set_prop( 'flag', $v );
	}
	public function set_note( $v ) {
		$this->set_prop( 'note', $v );
	}
	public function get( $prop, $context ) {
		return $this->get_prop( $prop, $context );
	}
}

add_filter( 'woocommerce_test_get_name', function ( $v ) { return is_string( $v ) ? $v . '!' : $v; } );
add_filter( 'woocommerce_test_get_k1', function ( $v ) { return is_string( $v ) ? $v . '?' : $v; } );
$GLOBALS['hooklog'] = array();
foreach ( array( 'added', 'updated', 'deleted' ) as $event ) {
	add_action( "{$event}_test_meta", function ( $id, $oid, $key, $value ) use ( $event ) {
		$GLOBALS['hooklog'][] = "$event:$id:$oid:$key:" . dump( $value );
	}, 10, 4 );
}

mt_srand( 67 );
function pick( $list ) {
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}
function dumps( $list ) {
	return array_map( 'dump', $list );
}
$names  = dumps( array( '', 'a', 'Z', "Z\xc3\xbcrich", "it's <b>" ) );
$qtys   = dumps( array( 0, 5, -3, 5, '7', null, true ) );
$arrays = dumps(
	array(
		array(), array( 'a', 'b' ), array( 'a' => 2 ), array( 'b' => array( 'd' => 3 ) ), array( 'b' => array() ),
		array( 'z' => array( 1, 2 ) ), array( 'q' ), array( 1 => 'q' ), array( 'a' => null ), array( 'c' => array( 'e' => 1 ) ),
	)
);
$dates  = dumps(
	array(
		null, '', '0000-00-00 00:00:00', 1700000000, 0, -86400, '2026-12-04 10:30:00', '2026-12-04T10:30:00+02:00',
		'2026-12-04T10:30:00Z', '2026-12-04', '!!!', '1700000000', '1700000000.5', 1700000000.5, 1700000000.0, true,
		false, array(), array( 'a' ), '1e9', ' 12', "2026-12-04T10:30:00Z\n", '2026-13-45T25:61:61Z',
		'0070-01-01T00:00:00Z', 1.0E+25, -1, '-1.5', '2026-02-30 10:00:00', '2026-12-04T10:30:00-05:45', '12 ',
		'1700000000.1234567', 0.1, 1.5E+13, '2026-12-04 10:30', '2026-12-04t10:30:00z', '@5',
	)
);
$flags  = dumps( array( true, false, 'yes', null ) );
$keys   = array( 'k1', 'k2', 'k3', '_hidden' );
$metas  = dumps( array( null, 'v', 7, array( 'a' ), false, '' ) );
$props  = array( 'name' => $names, 'qty' => $qtys, 'tags' => $arrays, 'opts' => $arrays, 'created' => $dates, 'flag' => $flags, 'note' => $names );

function gen_op() {
	global $props, $keys, $metas, $dates, $arrays;
	switch ( mt_rand( 0, 24 ) ) {
		case 0:
		case 1:
			return 'read';
		case 2:
			return pick( array( 'apply', 'apply', 'apply' ) );
		case 3:
			return 'defaults';
		case 4:
		case 5:
		case 6:
		case 7:
		case 8:
			$p = pick( array_keys( $props ) );
			return 'set ' . $p . ' ' . pick( $props[ $p ] );
		case 9:
			return 'date ' . pick( $dates );
		case 10:
			return 'madd ' . pick( $keys ) . ' ' . pick( $metas ) . ' ' . pick( array( 'b0', 'b1' ) );
		case 11:
			return 'mupd ' . pick( $keys ) . ' ' . pick( $metas ) . ' ' . pick( array( 'i0', 'i0', 'i100', 'i101' ) );
		case 12:
			return 'mdel ' . pick( $keys );
		case 13:
			return 'mdelv ' . pick( $keys ) . ' ' . pick( $metas );
		case 14:
			return 'mdelm ' . pick( array( 'i100', 'i101', 'i5' ) );
		case 15:
			return 'save';
		case 16:
			return 'mget ' . pick( $keys ) . ' ' . pick( array( 'view', 'edit' ) );
		case 17:
			return 'mexists ' . pick( $keys );
		case 18:
			return 'get ' . pick( array( 'name', 'qty', 'created', 'nope' ) ) . ' ' . pick( array( 'view', 'edit' ) );
		case 19:
			return 'props ' . dump( array( 'name' => 'p', 'qty' => -1, 'flag' => true, 'nope' => 1, 'created' => null, 'note' => 'q' ) );
		case 20:
			return 'props ' . dump( array( 'qty' => -2, 'name' => 'n', 'meta_data' => array(), 'prop' => 1, 'created' => '!!!', 'tags' => array( 1 ) ) );
		case 21:
			return 'minit ' . dump( array( array( 7, 'k1', 'v' ), array( 8, 'k2', array( 1 ) ) ) );
		case 22:
			return 'mset ' . dump( array( array( 'id' => 9, 'key' => 'k1', 'value' => 'a' ), array( 'key' => 'k2', 'value' => 'b' ), array( 'id' => 0, 'key' => 'k3', 'value' => null ) ) );
		case 23:
			return 'id ' . dump( pick( array( 0, 42, '-7abc', 3.9 ) ) );
		default:
			return 'clone ' . pick( array( 'duplicate', 'cache' ) );
	}
}

function run_op( &$o, $op ) {
	$a = explode( ' ', $op );
	switch ( $a[0] ) {
		case 'read':
			$o->set_object_read( true );
			return 'n';
		case 'apply':
			$o->apply_changes();
			return 'n';
		case 'defaults':
			$o->set_defaults();
			return 'n';
		case 'set':
			try {
				$o->{ 'set_' . $a[1] }( undump( $a[2] ) );
			} catch ( WC_Data_Exception $e ) {
				return dump( array( $e->getErrorCode(), $e->getMessage(), $e->getErrorData() ) );
			}
			return 'n';
		case 'date':
			$o->set_created( undump( $a[1] ) );
			return 'n';
		case 'props':
			$r = $o->set_props( undump( $a[1] ) );
			if ( true === $r ) {
				return 'b1';
			}
			$out = array();
			foreach ( $r->get_error_codes() as $code ) {
				foreach ( $r->get_error_messages( $code ) as $i => $msg ) {
					$out[] = array( $code, $msg, $r->get_error_data( $code )['property_name'] );
				}
			}
			return dump( $out );
		case 'madd':
			$o->add_meta_data( $a[1], undump( $a[2] ), 'b1' === $a[3] );
			return 'n';
		case 'mupd':
			$o->update_meta_data( $a[1], undump( $a[2] ), undump( $a[3] ) );
			return 'n';
		case 'mdel':
			$o->delete_meta_data( $a[1] );
			return 'n';
		case 'mdelv':
			$o->delete_meta_data_value( $a[1], undump( $a[2] ) );
			return 'n';
		case 'mdelm':
			$o->delete_meta_data_by_mid( undump( $a[1] ) );
			return 'n';
		case 'mset':
			$o->set_meta_data( undump( $a[1] ) );
			return 'n';
		case 'minit':
			$rows = array();
			foreach ( undump( $a[1] ) as $r ) {
				$rows[] = (object) array( 'meta_id' => $r[0], 'meta_key' => $r[1], 'meta_value' => $r[2] );
			}
			$o->init_meta_data( $rows );
			return 'n';
		case 'mget':
			return dump( $o->get_meta( $a[1], true, $a[2] ) );
		case 'mexists':
			return dump( $o->meta_exists( $a[1] ) );
		case 'get':
			return dump( $o->get( $a[1], $a[2] ) );
		case 'id':
			$o->set_id( undump( $a[1] ) );
			return dump( $o->get_id() );
		case 'clone':
			$o->set_clone_mode( $a[1] );
			$o = clone $o;
			return 'n';
		case 'save':
			$o->store()->log = array();
			$GLOBALS['hooklog'] = array();
			$o->save_meta_data();
			return dump( array_merge( $o->store()->log, $GLOBALS['hooklog'] ) );
	}
	return 'n';
}

for ( $case = 0; $case < 250; $case++ ) {
	$ops = array();
	$n   = mt_rand( 3, 16 );
	for ( $i = 0; $i < $n; $i++ ) {
		$ops[] = gen_op();
	}
	$o    = new Test_Data();
	$line = array( implode( ';', $ops ) );
	foreach ( $ops as $op ) {
		$r      = run_op( $o, $op );
		$line[] = $r . '/' . dump( $o->get_data() ) . '/' . dump( $o->get_changes() );
	}
	echo implode( "\t", $line ), "\n";
}
