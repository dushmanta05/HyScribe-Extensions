<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The settings page cases admin.sh records. Each case starts from the
// options of its `seed` (`bcn_options`, `bcn_options_bk` and `bcn_version`
// deleted first; each seeded one a value and its autoload) with the site
// options of its `site` state of states.php, then runs its steps in turn:
// `view` the page (GET, with `query` added), `submit` the form the last
// view printed as a browser sends it, with `changes` (null takes a field
// out, `+name` adds one) and `nonce` replacing its nonce when given,
// `get` the page with the query of `query` or `post` the fields of `post`
// to it, a `%nonce:<action>%` in either the user's nonce. The user is the administrator (1) unless `user` names the
// editor admin.sh adds.

$states    = require __DIR__ . '/states.php';
$installed = array(
	'bcn_options'    => array( array(), 'on' ),
	'bcn_options_bk' => array( array(), 'off' ),
	'bcn_version'    => array( '7.5.2', 'off' ),
);
$view      = array( array( 'do' => 'view' ) );
$cases     = array(
	'view-new'        => array(
		'seed'  => array(),
		'steps' => $view,
	),
	'view-installed'  => array(
		'seed'  => $installed,
		'steps' => $view,
	),
	'view-editor'     => array(
		'seed'  => $installed,
		'steps' => array( array( 'do' => 'view', 'user' => 'editor' ) ),
	),
	'view-front'      => array(
		'seed'  => $installed,
		'site'  => 'front',
		'steps' => $view,
	),
	'view-legacy'     => array(
		'seed'  => array_merge(
			$installed,
			array(
				'bcn_options' => array(
					array(
						'blimit_title'     => true,
						'Hhome_template'   => '<a title="Go to %ftitle%." href="%link%">%fhtitle%</a>',
						'Hdate_template'   => '<span>%fhtitle%</span>',
						'unknown_one'      => 'x',
						'Sold_setting'     => 'y',
						'amax_title_length' => 30,
					),
					'on',
				),
			)
		),
		'steps' => $view,
	),
	'view-invalid'    => array(
		'seed'  => array_merge(
			$installed,
			array( 'bcn_options' => array( array( 'Hhome_template' => '<a href="%link%" onclick="x">%htitle%</a>' ), 'on' ) )
		),
		'steps' => $view,
	),
	'view-old'        => array(
		'seed'  => array_merge( $installed, array( 'bcn_version' => array( '7.0.0', 'off' ) ) ),
		'steps' => $view,
	),
	'view-newer'      => array(
		'seed'  => array_merge( $installed, array( 'bcn_version' => array( '9.1', 'off' ) ) ),
		'steps' => $view,
	),
	'save-unchanged'  => array(
		'seed'  => $installed,
		'steps' => array(
			array( 'do' => 'view' ),
			array( 'do' => 'submit' ),
			array( 'do' => 'view' ),
			array( 'do' => 'submit' ),
		),
	),
	'save-new'        => array(
		'seed'  => array(),
		'steps' => array(
			array( 'do' => 'view' ),
			array( 'do' => 'submit' ),
		),
	),
	'save-changes'    => array(
		'seed'  => $installed,
		'steps' => array(
			array( 'do' => 'view' ),
			array(
				'do'      => 'submit',
				'changes' => array(
					'bcn_options[hseparator]'                  => ' <b class="s">/</b><script>x</script> \\ ',
					'bcn_options[bhome_display]'               => null,
					'+bcn_options[bcurrent_item_linked]'       => '1',
					'bcn_options[S404_title]'                  => "Nope <b>it's</b> \"gone\"  \\o/",
					'bcn_options[Hhome_template]'              => '<a href="%link%" title="It\'s %title%" onclick="x">%htitle%</a>',
					'bcn_options[Hpaged_template]'             => '',
					'bcn_options[Eauthor_name]'                => 'user_email',
					'bcn_options[Epost_post_hierarchy_type]'   => 'post_tag',
					'bcn_options[apost_attachment_root]'       => '-5abc',
					'+bcn_options[mystery]'                    => 'z',
				),
			),
			array( 'do' => 'view' ),
			array(
				'do'    => 'get',
				'query' => 'bcn_admin_undo=true&_wpnonce=%nonce:bcn_admin_undo%',
			),
			array(
				'do'    => 'get',
				'query' => 'bcn_admin_undo=true&_wpnonce=%nonce:bcn_admin_undo%',
			),
		),
	),
	'save-badnonce'   => array(
		'seed'  => $installed,
		'steps' => array(
			array( 'do' => 'view' ),
			array(
				'do'    => 'submit',
				'nonce' => 'bad',
			),
		),
	),
	'reset'           => array(
		'seed'  => array_merge(
			$installed,
			array( 'bcn_options' => array( array( 'hseparator' => ' / ' ), 'on' ) )
		),
		'steps' => array(
			array(
				'do'   => 'post',
				'post' => array(
					'_wpnonce'        => '%nonce:bcn_admin_import_export%',
					'bcn_admin_reset' => 'Reset',
				),
			),
		),
	),
	'fix'             => array(
		'seed'  => array_merge(
			$installed,
			array( 'bcn_options' => array( array( 'hseparator' => ' / ', 'Hhome_template' => '<a href="%link%" onclick="x">%htitle%</a>' ), 'on' ) )
		),
		'steps' => array(
			array(
				'do'    => 'get',
				'query' => 'bcn_admin_fix=true&_wpnonce=%nonce:bcn_admin_upgrade%',
			),
		),
	),
);
foreach ( array( 'custom', 'kses', 'strings', 'nohier', 'roots', 'author', 'authorbad', 'attach' ) as $state ) {
	$cases[ "view-$state" ] = array(
		'seed'  => array_merge( $installed, array( 'bcn_options' => array( $states[ $state ]['bcn_options'], 'on' ) ) ),
		'steps' => $view,
	);
}
return $cases;
