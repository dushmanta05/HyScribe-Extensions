<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records: `bcn_options` as stored (none in `db`,
// where the fixture has none) and the site's options each state sets by
// filter. Page IDs are the default install's (page 2) or, on the Theme Test
// Data, its Front Page (701), Blog (703) and Level 1 (174).

global $wpdb;
$ttd   = '701' === (string) $wpdb->get_var( "SELECT ID FROM {$wpdb->posts} WHERE ID = 701 AND post_name = 'front-page'" );
$front = $ttd ? 701 : 2;
$blog  = $ttd ? 703 : 0;
$deep  = $ttd ? 174 : 2;

$custom_template = '<span property="itemListElement" typeof="ListItem"><a property="item" typeof="WebPage" title="To %ftitle% (%title%)" href="%link%" class="%type% custom" bcn-aria-current><span property="name">%fhtitle% &amp; %htitle%</span></a><meta property="position" content="%position%"></span>';

return array(
	'db'        => array(),
	'empty'     => array( 'bcn_options' => array() ),
	'custom'    => array(
		'bcn_options' => array(
			'hseparator'           => ' <span class="sep">&raquo;</span> ',
			'bcurrent_item_linked' => true,
			'bpaged_display'       => true,
			'Hhome_template'       => $custom_template,
			'Hpost_post_template'  => $custom_template,
			'Hpost_page_template_no_anchor' => '<li class="%type%">%htitle% <em>%title%</em> %position% %link%</li>',
			'S404_title'           => 'Not here',
			'H404_template'        => '<span class="%type%"><b>%htitle%</b></span>',
			'Hpaged_template'      => '<span class="%type%">Page <i>%htitle%</i> of it</span>',
			'Hsearch_template'     => '<span><a href="%link%" class="%type%">Searched %htitle% %title%</a></span>',
		),
	),
	'nohome'    => array(
		'bcn_options' => array(
			'bhome_display' => false,
			'bblog_display' => false,
		),
	),
	'tags'      => array( 'bcn_options' => array( 'Epost_post_hierarchy_type' => 'post_tag' ) ),
	'date'      => array( 'bcn_options' => array( 'Epost_post_hierarchy_type' => 'BCN_DATE' ) ),
	'parent'    => array(
		'bcn_options' => array(
			'Epost_post_hierarchy_type'         => 'BCN_POST_PARENT',
			'bpost_post_hierarchy_parent_first' => true,
		),
	),
	'format'    => array( 'bcn_options' => array( 'Epost_post_hierarchy_type' => 'post_format' ) ),
	'nohier'    => array(
		'bcn_options' => array(
			'bpost_post_hierarchy_display'       => false,
			'bpost_attachment_hierarchy_display' => false,
			'bpost_page_hierarchy_display'       => false,
		),
	),
	'attach'    => array(
		'bcn_options' => array(
			'bpost_attachment_hierarchy_parent_first' => false,
			'Epost_attachment_hierarchy_type'         => 'category',
			'bpost_attachment_hierarchy_display'      => true,
		),
	),
	'roots'     => array(
		'bcn_options' => array(
			'apost_post_root' => $deep,
			'aauthor_root'    => $deep,
			'apost_page_root' => $deep,
		),
	),
	'kses'      => array(
		'bcn_options' => array(
			'hseparator'                   => '<script>x</script><b onclick="y">|</b>',
			'Htax_category_template'       => '<li onclick="bad" class="%type%"><a href="%link%" title="%title%" style="color:red" bcn-aria-current>%htitle%</a><script>alert(1)</script></li>',
			'Hpost_post_template_no_anchor' => '<span property="name" data-x="1" itemprop="name">%htitle%</span><meta itemprop="position" content="%position%" />',
			'Hhome_template_no_anchor'      => '<img src="%link%" alt="%title%"><h2 typeof="X">%htitle%</h2>',
		),
	),
	'strings'   => array(
		'bcn_options' => array(
			'bhome_display'        => '1',
			'bcurrent_item_linked' => '1',
			'bpaged_display'       => '',
			'apost_post_root'      => '0',
			'bblog_display'        => '0',
		),
	),
	'author'    => array( 'bcn_options' => array( 'Eauthor_name' => 'nickname' ) ),
	'authorbad' => array( 'bcn_options' => array( 'Eauthor_name' => 'user_email' ) ),
	'front'     => array(
		'site' => array(
			'show_on_front'  => 'page',
			'page_on_front'  => (string) $front,
			'page_for_posts' => (string) $blog,
		),
	),
	'frontdeep' => array(
		'bcn_options' => array( 'bpaged_display' => true ),
		'site'        => array(
			'show_on_front'  => 'page',
			'page_on_front'  => (string) $deep,
			'page_for_posts' => (string) $blog,
		),
	),
	'pretty'    => array( 'site' => array( 'permalink_structure' => '/%postname%/' ) ),
	'dated'     => array(
		'bcn_options' => array( 'Epost_post_hierarchy_type' => 'BCN_DATE' ),
		'site'        => array( 'permalink_structure' => '/%year%/%monthnum%/%day%/%postname%/' ),
	),
	'numeric'   => array(
		'bcn_options' => array( 'Epost_post_hierarchy_type' => 'BCN_DATE' ),
		'site'        => array( 'permalink_structure' => '/archives/%post_id%' ),
	),
);
