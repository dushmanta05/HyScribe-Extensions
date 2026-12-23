<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states of the content templates: archive, single, page, search and
// 404 layouts, their title elements, meta and breadcrumbs, as the
// Customizer stores them, and the per post layout meta (_kad_post_*).

$kd_meta = array(
	'id'                     => 'meta',
	'enabled'                => true,
	'divider'                => 'dot',
	'author'                 => true,
	'authorLink'             => true,
	'authorImage'            => false,
	'authorImageSize'        => 25,
	'authorEnableLabel'      => true,
	'authorLabel'            => '',
	'date'                   => true,
	'dateTime'               => false,
	'dateEnableLabel'        => false,
	'dateLabel'              => '',
	'dateUpdated'            => false,
	'dateUpdatedTime'        => false,
	'dateUpdatedDifferent'   => false,
	'dateUpdatedEnableLabel' => false,
	'dateUpdatedLabel'       => '',
	'categories'             => false,
	'categoriesEnableLabel'  => false,
	'categoriesLabel'        => '',
	'comments'               => false,
	'commentsCondition'      => false,
);
$kd_meta_full = array_merge(
	$kd_meta,
	array(
		'divider'                => 'customicon',
		'authorImage'            => true,
		'authorImageSize'        => 30,
		'authorLabel'            => 'Written by',
		'dateTime'               => true,
		'dateEnableLabel'        => true,
		'dateUpdated'            => true,
		'dateUpdatedEnableLabel' => true,
		'categories'             => true,
		'categoriesEnableLabel'  => true,
		'comments'               => true,
	)
);
$kd_meta_plain = array_merge(
	$kd_meta,
	array(
		'divider'              => 'vline',
		'authorLink'           => false,
		'authorImage'          => true,
		'authorEnableLabel'    => false,
		'date'                 => false,
		'dateUpdated'          => true,
		'dateUpdatedTime'      => true,
		'dateUpdatedDifferent' => true,
		'comments'             => true,
		'commentsCondition'    => true,
	)
);
$kd_meta_updated = array_merge(
	$kd_meta,
	array(
		'divider'              => 'slash',
		'authorImage'          => true,
		'dateEnableLabel'      => true,
		'dateLabel'            => 'On',
		'dateUpdated'          => true,
		'dateUpdatedDifferent' => true,
		'categories'           => true,
	)
);

return array(
	// Archives.
	'cnt-cols1'         => array(
		'mods' => array(
			'post_archive_columns'                => '1',
			'post_archive_item_image_placement'   => 'beside',
			'post_archive_item_vertical_alignment' => 'center',
		),
	),
	'cnt-cols1-nofeat'  => array(
		'mods' => array(
			'post_archive_columns'              => '1',
			'post_archive_item_image_placement' => 'beside',
			'post_archive_element_feature'      => array( 'enabled' => false, 'ratio' => '2-3', 'size' => 'medium_large', 'imageLink' => true ),
		),
	),
	'cnt-cols1-above'   => array(
		'mods' => array(
			'post_archive_columns'              => '1',
			'post_archive_item_image_placement' => 'above',
			'post_archive_element_feature'      => array( 'enabled' => true, 'ratio' => '1-1', 'size' => 'large', 'imageLink' => false ),
		),
	),
	'cnt-cols2'         => array( 'mods' => array( 'post_archive_columns' => '2' ) ),
	'cnt-cols4'         => array(
		'mods'    => array( 'post_archive_columns' => '4' ),
		'options' => array( 'posts_per_page' => 3 ),
	),
	'cnt-loop-full'     => array(
		'mods' => array(
			'post_archive_element_meta'       => $kd_meta_full,
			'post_archive_element_categories' => array( 'enabled' => true, 'style' => 'pill', 'divider' => 'dot' ),
			'post_archive_element_excerpt'    => array( 'enabled' => true, 'words' => 20, 'fullContent' => true ),
			'post_archive_element_readmore'   => array( 'enabled' => true, 'label' => 'Keep reading' ),
			'post_archive_element_feature'    => array( 'enabled' => true, 'ratio' => '3-4', 'size' => 'full', 'imageLink' => true ),
		),
	),
	'cnt-loop-plain'    => array(
		'mods' => array(
			'post_archive_element_meta'       => $kd_meta_plain,
			'post_archive_element_categories' => array( 'enabled' => true, 'style' => 'underline', 'divider' => 'slash' ),
			'post_archive_element_excerpt'    => array( 'enabled' => true, 'words' => 10, 'fullContent' => false ),
		),
	),
	'cnt-loop-dash'     => array(
		'mods' => array(
			'post_archive_element_meta'       => $kd_meta_updated,
			'post_archive_element_categories' => array( 'enabled' => true, 'style' => 'normal', 'divider' => 'dash' ),
		),
	),
	'cnt-loop-off'      => array(
		'mods' => array(
			'post_archive_element_meta'       => array_merge( $kd_meta, array( 'enabled' => false ) ),
			'post_archive_element_categories' => array( 'enabled' => false, 'style' => 'normal', 'divider' => 'vline' ),
			'post_archive_element_title'      => array( 'enabled' => false ),
			'post_archive_element_excerpt'    => array( 'enabled' => false, 'words' => 55, 'fullContent' => false ),
			'post_archive_element_readmore'   => array( 'enabled' => false, 'label' => '' ),
			'post_archive_element_feature'    => array( 'enabled' => false, 'ratio' => '2-3', 'size' => 'medium_large', 'imageLink' => true ),
		),
	),
	// Every term meta answers a colour: the categories' colours and hover colours.
	'cnt-cat-colors'    => array(
		'mods'    => array( 'post_archive_element_categories' => array( 'enabled' => true, 'style' => 'pill', 'divider' => 'dot' ) ),
		'filters' => array( 'get_term_metadata' => '#c00000' ),
	),
	'cnt-cat-colors2'   => array(
		'mods'    => array( 'post_archive_element_categories' => array( 'enabled' => true, 'style' => 'normal', 'divider' => 'slash' ) ),
		'filters' => array( 'get_term_metadata' => '#00c000' ),
	),
	'cnt-archive-title' => array(
		'mods' => array(
			'post_archive_title_layout'             => 'normal',
			'post_archive_title_elements'           => array( 'description', 'title', 'breadcrumb' ),
			'post_archive_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => false ),
			'post_archive_title_align'              => array( 'mobile' => 'left', 'tablet' => 'center', 'desktop' => 'right' ),
			'post_archive_layout'                   => 'left',
			'post_archive_content_style'            => 'unboxed',
		),
	),
	'cnt-archive-hero'  => array(
		'mods' => array(
			'post_archive_title_inner_layout'       => 'fullwidth',
			'post_archive_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => true ),
			'post_archive_layout'                   => 'right',
			'post_archive_home_title'               => true,
			'breadcrumb_home_icon'                  => true,
		),
	),
	'cnt-search'        => array(
		'mods' => array(
			'search_archive_columns'              => '1',
			'search_archive_item_image_placement' => 'beside',
			'search_archive_title_layout'         => 'above',
			'search_archive_layout'               => 'left',
			'search_archive_element_meta'         => $kd_meta_updated,
			'search_archive_element_excerpt'      => array( 'enabled' => true, 'words' => 12, 'fullContent' => false ),
		),
	),
	'cnt-search2'       => array(
		'mods' => array(
			'search_archive_columns'       => '2',
			'search_archive_content_style' => 'unboxed',
		),
	),
	// Singles.
	'cnt-post-hero'     => array(
		'mods' => array(
			'post_title_layout'             => 'above',
			'post_title_inner_layout'       => 'contained',
			'post_title_elements'           => array( 'title', 'meta', 'categories', 'excerpt', 'breadcrumb' ),
			'post_title_element_excerpt'    => array( 'enabled' => true ),
			'post_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => true ),
			'post_title_element_meta'       => $kd_meta_full,
			'post_title_align'              => array( 'mobile' => 'center', 'tablet' => '', 'desktop' => 'left' ),
			'post_feature_position'         => 'above',
			'post_feature_ratio'            => '1-1',
			'post_feature_caption'          => true,
			'post_related'                  => false,
		),
	),
	'cnt-post-normal'   => array(
		'mods' => array(
			'post_title_element_categories' => array( 'enabled' => true, 'style' => 'pill', 'divider' => 'dot' ),
			'post_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => false ),
			'post_title_element_meta'       => $kd_meta_plain,
			'post_feature_position'         => 'below',
			'post_feature_caption'          => true,
			'post_layout'                   => 'right',
			'post_content_style'            => 'unboxed',
			'post_vertical_padding'         => 'top',
			'post_author_box'               => true,
			'post_author_box_style'         => 'center',
			'post_footer_area_boxed'        => true,
			'post_related'                  => false,
			'comment_form_before_list'      => true,
			'post_comments_date'            => false,
		),
	),
	'cnt-post-left'     => array(
		'mods' => array(
			'post_title_element_meta' => $kd_meta_updated,
			'post_layout'             => 'left',
			'post_feature_width'      => 'full',
			'post_vertical_padding'   => 'hide',
			'post_author_box'         => true,
			'post_author_box_link'    => false,
			'post_navigation'         => false,
			'post_tags'               => false,
			'post_related'            => false,
			'comment_form_remove_web' => true,
			'sidebar_link_style'      => 'plain',
		),
	),
	'cnt-post-bare'     => array(
		'mods' => array(
			'post_title'    => false,
			'post_feature'  => false,
			'post_layout'   => 'fullwidth',
			'post_comments' => false,
			'post_related'  => false,
		),
	),
	'cnt-norelated'     => array( 'mods' => array( 'post_related' => false ) ),
	'cnt-postmeta'      => array(
		'mods' => array( 'post_related' => false ),
		'meta' => array(
			'_kad_post_layout'           => 'left',
			'_kad_post_content_style'    => 'unboxed',
			'_kad_post_title'            => 'above',
			'_kad_post_feature'          => 'show',
			'_kad_post_feature_position' => 'below',
			'_kad_post_vertical_padding' => 'bottom',
			'_kad_post_sidebar_id'       => 'sidebar-secondary',
			'_kad_post_classname'        => 'kd-custom-class',
		),
	),
	'cnt-postmeta2'     => array(
		'mods' => array( 'post_related' => false ),
		'meta' => array(
			'_kad_post_layout'  => 'narrow',
			'_kad_post_title'   => 'hide',
			'_kad_post_feature' => 'hide',
		),
	),
	// Pages.
	'cnt-page'          => array(
		'mods' => array(
			'page_title_layout'             => 'normal',
			'page_title_elements'           => array( 'breadcrumb', 'title', 'meta' ),
			'page_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => true ),
			'page_title_element_meta'       => array_merge( $kd_meta, array( 'comments' => true ) ),
			'page_layout'                   => 'left',
			'page_content_style'            => 'unboxed',
			'page_comments'                 => true,
			'page_feature'                  => true,
			'page_feature_position'         => 'below',
		),
	),
	'cnt-page-hero'     => array(
		'mods' => array(
			'page_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => false ),
			'page_title_inner_layout'       => 'fullwidth',
			'page_layout'                   => 'narrow',
			'page_vertical_padding'         => 'bottom',
			'breadcrumb_home_icon'          => true,
		),
	),
	'cnt-404'           => array(
		'mods' => array(
			'404_layout'         => 'right',
			'404_content_style'  => 'unboxed',
			'404_vertical_padding' => 'hide',
		),
	),
	'cnt-attachment'    => array( 'options' => array( 'wp_attachment_pages_enabled' => 1 ) ),
	'cnt-attachment2'   => array(
		'mods'    => array( 'attachment_feature' => true, 'attachment_title_layout' => 'above', 'attachment_layout' => 'left' ),
		'options' => array( 'wp_attachment_pages_enabled' => 1 ),
		'meta'    => array( '_kad_post_content_style' => 'unboxed' ),
	),
	'cnt-static'        => array(
		'mods'    => array(
			'post_related'                   => false,
			'post_archive_title_element_breadcrumb' => array( 'enabled' => true, 'show_title' => true ),
		),
		'options' => array( 'show_on_front' => 'page', 'page_on_front' => 701, 'page_for_posts' => 703 ),
		'meta'    => array( '_kad_post_layout' => 'right' ),
	),
	'cnt-body'          => array(
		'mods' => array(
			'microdata'                 => false,
			'enable_scroll_to_id'       => false,
			'enable_footer_on_bottom'   => false,
			'enable_popup_body_animate' => true,
			'footer_social_brand'       => 'always',
			'link_color'                => array( 'highlight' => 'palette1', 'highlight-alt' => 'palette2', 'highlight-alt2' => 'palette9', 'style' => 'no-underline' ),
		),
	),
);
