<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The attributes of each bcn/breadcrumb-trail block golden.php renders.

return array(
	'default'  => array(),
	'list'     => array( 'format' => 'list', 'pretext' => 'You are here:' ),
	'aria'     => array( 'format' => 'breadcrumblist_rdfa_wai_aria', 'pretext' => 'You are here:' ),
	'micro'    => array( 'format' => 'breadcrumblist_microdata' ),
	'plain'    => array( 'format' => 'plain', 'pretext' => '<b>Here</b> <script>alert(1)</script>&amp; "q"' ),
	'unlinked' => array( 'link' => false, 'reverseOrder' => true ),
	'hide'     => array( 'hideonHome' => true ),
	'cache'    => array( 'ignoreCache' => false, 'format' => 'list' ),
	'styled'   => array(
		'className'       => 'my-trail extra',
		'align'           => 'wide',
		'textColor'       => 'contrast',
		'backgroundColor' => 'accent-1',
		'fontSize'        => 'large',
	),
	'custom'   => array(
		'style' => array(
			'color'      => array( 'text' => '#ff0000', 'background' => '#00ff00' ),
			'typography' => array(
				'fontWeight' => '700',
				'lineHeight' => '1.5',
				'textAlign'  => 'center',
				'fontStyle'  => 'italic',
				'fontSize'   => '17px',
			),
		),
	),
	'gradient' => array( 'gradient' => 'gradient-1', 'align' => 'full' ),
	'grad2'    => array(
		'align'     => 'left',
		'textColor' => 'accent1',
		'style'     => array(
			'color'      => array( 'gradient' => 'linear-gradient(135deg,#fff 0%,#000 100%)' ),
			'typography' => array( 'lineHeight' => '2', 'textAlign' => 'right' ),
		),
	),
	'slugs'    => array(
		'backgroundColor' => 'Primary Color',
		'fontSize'        => 'xLarge2',
		'textColor'       => 'accentTwo',
		'className'       => 'a"b <c>',
	),
	'presets'  => array(
		'style' => array(
			'color' => array(
				'text'       => 'var:preset|color|accent-2',
				'background' => 'var:preset|color|accent-3',
			),
		),
	),
);
