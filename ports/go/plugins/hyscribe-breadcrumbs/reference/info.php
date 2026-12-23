<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by oracle.php: what the port keeps as data, as JSON, for its tests to
// check: the settings' defaults as breadcrumb_navxt::setup_setting_defaults()
// makes them, the allowed HTML of the `bcn_allowed_html` filter, the entity
// names KSES keeps, the post types and taxonomies those defaults read, and
// the options bcn_breadcrumb_trail starts from, which a settings save keeps
// as its backup.

global $allowedentitynames, $wp_post_types, $wp_taxonomies;
$settings = array();
breadcrumb_navxt::setup_setting_defaults( $settings );
$types = array();
foreach ( $wp_post_types as $type ) {
	$types[] = array(
		'name'          => $type->name,
		'singular_name' => $type->labels->singular_name,
		'label'         => $type->labels->name,
		'has_archive'   => $type->has_archive,
		'hierarchical'  => $type->hierarchical,
		'builtin'       => $type->_builtin,
		'show_in_rest'  => $type->show_in_rest,
	);
}
$taxes = array();
foreach ( $wp_taxonomies as $tax ) {
	$taxes[] = array(
		'name'          => $tax->name,
		'singular_name' => $tax->labels->singular_name,
		'label'         => $tax->label,
		'public'        => $tax->public,
		'hierarchical'  => $tax->hierarchical,
		'object_type'   => array_values( $tax->object_type ),
		'query_var'     => $tax->query_var,
	);
}
echo wp_json_encode(
	array(
		'defaults'     => mtekk\adminKit\adminKit::settings_to_opts( $settings ),
		'allowed_html' => apply_filters( 'bcn_allowed_html', wp_kses_allowed_html( 'post' ) ),
		'entities'     => $allowedentitynames,
		'post_types'   => $types,
		'taxonomies'   => $taxes,
		'trail_opt'    => ( new bcn_breadcrumb_trail() )->opt,
	),
	JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT
), "\n";
