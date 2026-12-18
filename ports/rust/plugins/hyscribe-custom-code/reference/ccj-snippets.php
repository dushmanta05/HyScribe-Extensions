<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// The snippets golden.php saves: every language, linking, place and side,
// an inactive one, a draft, the default JavaScript comment, a script tag of
// the snippet's own, a French locale and the markers the settings remove.

$ccj_default_comment = "/* Add your JavaScript code here.\n\nIf you are using the jQuery library, then don't forget to wrap your code inside jQuery.ready() as follows:\n\njQuery(document).ready(function( $ ){\n    // Your code in here\n});\n\n--\n\nIf you want to link a JavaScript file that resides on another server (similar to\n<script src=\"https://example.com/your-js-file.js\"></script>), then please use\nthe \"Add HTML Code\" page, as this is a HTML code that links a JavaScript file.\n\nEnd of comment */ \n\n";

$ccj = fn( $title, $language, $linking, $type, $sides, $content, $extra = array() ) => array_merge(
	array(
		'title'    => $title,
		'language' => $language,
		'linking'  => $linking,
		'type'     => $type,
		'sides'    => $sides,
		'content'  => $content,
		'status'   => 'publish',
		'active'   => true,
		'locale'   => 'en_US',
	),
	$extra
);

return array(
	$ccj( 'Header CSS', 'css', 'internal', 'header', array( 'frontend' ), "body {\r\n  color: #333;\r\n}\r\n" ),
	$ccj( 'Footer CSS', 'css', 'internal', 'footer', array( 'frontend', 'admin' ), "/* <!-- end Simple Custom CSS and JS -->\n */\n.a { content: \" type=\\\"text/css\\\"\"; }\n" ),
	$ccj( 'Linked CSS', 'css', 'external', 'header', array( 'frontend' ), ".ext { margin: 0 }\n" ),
	$ccj( 'Login CSS', 'css', 'external', 'footer', array( 'login', 'frontend' ), '.login { color: blue }' ),
	$ccj( 'Default comment', 'js', 'internal', 'header', array( 'frontend' ), $ccj_default_comment . "console.log( 'x' );\n" ),
	$ccj( 'Own script tag', 'js', 'internal', 'footer', array( 'frontend' ), "<script>\n/* strip me */\njQuery( function( $ ) { $( 'body' ).addClass( 'x' ); } );\n</script>\n" ),
	$ccj( 'Linked JS', 'js', 'external', 'footer', array( 'frontend' ), "var ext = 1;\n" ),
	$ccj( 'Admin JS', 'js', 'external', 'header', array( 'admin' ), 'var adm = 1;' ),
	$ccj( 'Google Analytics', 'html', 'both', 'header', array( 'frontend' ), "<!-- Global site tag (gtag.js) - Google Analytics -->\r\n<script async src=\"https://www.googletagmanager.com/gtag/js?id=G-XXXXXXXXXX\"></script>\r\n<script>\r\n    window.dataLayer = window.dataLayer || [];\r\n    function gtag() { dataLayer.push(arguments); }\r\n    gtag('js', new Date());\r\n\r\n    gtag('config', 'G-XXXXXXXXXX');\r\n</script>\r\n" ),
	$ccj( 'Footer HTML', 'html', 'both', 'footer', array( 'frontend', 'login' ), "<p>Footer note</p>\n" ),
	$ccj( 'French JS', 'js', 'internal', 'footer', array( 'admin' ), "/* commentaire */\nvar fr = 1; /* fin */\n", array( 'locale' => 'fr_FR' ) ),
	$ccj( 'Block CSS', 'css', 'internal', 'header', array( 'block', 'frontend' ), ".blk { padding: 0 }\n" ),
	$ccj( 'Inactive CSS', 'css', 'internal', 'header', array( 'frontend' ), '.off { display: none }', array( 'active' => false ) ),
	$ccj( 'Draft CSS', 'css', 'internal', 'header', array( 'frontend' ), '.draft { display: none }', array( 'status' => 'draft' ) ),
	$ccj( 'Zero HTML', 'html', 'both', 'header', array( 'frontend' ), '0' ),
	$ccj( 'Login JS', 'js', 'internal', 'header', array( 'login' ), "var l = 1;\n" ),
	$ccj( 'Start marker CSS', 'css', 'internal', 'header', array( 'admin' ), "<!-- start Simple Custom CSS and JS -->\n.m { top: 0 }\n" ),
);
