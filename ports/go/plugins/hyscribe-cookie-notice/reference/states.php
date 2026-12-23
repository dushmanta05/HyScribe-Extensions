<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The stored options of each golden state. `base` is the row a site has
// after the activation and its first request (the defaults with the
// English texts, `ui_mode` react, `translate` false); every other state
// changes some of its keys, or with `raw` is the stored row as it is.

return function () {
	$general = ( new ReflectionClass( 'Cookie_Notice' ) )->getDefaultProperties()['defaults']['general'];
	$base    = array_replace_recursive(
		$general,
		array(
			'message_text'        => 'We use cookies to ensure that we give you the best experience on our website. If you continue to use this site we will assume that you are happy with it.',
			'accept_text'         => 'Ok',
			'refuse_text'         => 'No',
			'revoke_message_text' => 'You can change your consent any time using the Update consent button.',
			'revoke_text'         => 'Update consent',
			'see_more_opt'        => array( 'text' => 'Privacy policy' ),
			'translate'           => false,
			'ui_mode'             => 'react',
		)
	);
	$with = function ( $changes ) use ( $base ) {
		return array( 'options' => array_replace_recursive( $base, $changes ) );
	};
	$refuse = array(
		'refuse_opt'          => true,
		'refuse_text'         => 'Reject <all> & "more"',
		'revoke_cookies'      => true,
		'revoke_cookies_opt'  => 'manual',
		'revoke_message_text' => 'Change it <em>here</em>.',
		'revoke_text'         => 'Change & save',
	);
	$rules = function ( $display, $groups ) {
		return array(
			'conditional_active'  => true,
			'conditional_display' => $display,
			'conditional_rules'   => $groups,
		);
	};
	$rule = function ( $param, $operator, $value ) {
		return array( 'param' => $param, 'operator' => $operator, 'value' => $value );
	};
	$states = array(
		'base'          => $with( array() ),
		'top'           => $with( array( 'position' => 'top', 'hide_effect' => 'slide', 'colors' => array( 'text' => '#000', 'button' => '#ff0000', 'bar' => '#abc', 'bar_opacity' => 80 ) ) ),
		'refuse'        => $with( $refuse ),
		'revoke_auto'   => $with( array_replace( $refuse, array( 'revoke_cookies_opt' => 'automatic', 'revoke_message_text' => '' ) ) ),
		'css'           => $with( array_replace( $refuse, array( 'css_class' => 'btn btn-primary', 'see_more' => true, 'see_more_opt' => array( 'id' => 2 ) ) ) ),
		'policy_page'   => $with( array( 'see_more' => true, 'link_target' => '_self', 'see_more_opt' => array( 'text' => 'Read <more>', 'id' => 2 ) ) ),
		'policy_custom' => $with( array( 'see_more' => true, 'link_position' => 'message', 'message_text' => 'Cookies here. [cookies_policy_link]', 'see_more_opt' => array( 'link_type' => 'custom', 'link' => "https://example.com/privacy?a=1&b='2'" ) ) ),
		'policy_atts'   => $with( array( 'see_more' => true, 'link_position' => 'message', 'css_class' => 'x', 'message_text' => 'See [cookies_policy_link title="the policy" link="/about/" class="y"] or [cookies_policy_link]. [cookies_revoke] [unknown_code]', 'see_more_opt' => array( 'text' => '', 'id' => 2 ) ) ),
		'policy_zero'   => $with( array( 'see_more' => true, 'see_more_opt' => array( 'id' => 0 ) ) ),
		'policy_off'    => $with( array( 'message_text' => 'No policy [cookies_policy_link] here.', 'see_more' => false ) ),
		'scripts'       => $with(
			array(
				'script_placement' => 'footer',
				'refuse_code'      => "<script>console.log(\"body &amp; more\")</script>\n<iframe src=\"https://example.com/x\" title=\"x\" onload=\"bad()\"></iframe><p onclick=\"x\">t &lt;b&gt;</p>",
				'refuse_code_head' => '<script src="https://example.com/a.js" async></script><link rel="stylesheet" href="https://example.com/a.css" onload="x"><style>p{color:red}</style>&eacute; &apos;',
			)
		),
		'markup'        => $with(
			array(
				'message_text' => 'We use <b>cookies</b> & <a href="https://x.test/?a=1&b=2" onclick="bad()">links</a> <span style="display:none;color:red">hidden</span> <script>alert(1)</script>&copy;',
				'accept_text'  => 'Accept <b>it</b> & "go"',
				'refuse_opt'   => true,
				'refuse_text'  => "It's",
			)
		),
		'colors'        => $with( array( 'colors' => array( 'text' => 'red"><x', 'button' => '#12345', 'bar' => '#ABCDEF', 'bar_opacity' => 55 ) ) ),
		'bad_color'     => $with( array( 'colors' => array( 'bar' => 'nope' ) ) ),
		'effects'       => $with( array( 'hide_effect' => 'none', 'on_scroll' => true, 'on_scroll_offset' => 250, 'on_click' => true, 'redirection' => true, 'time' => 'year', 'time_rejected' => 'infinity', 'revoke_cookies' => true ) ),
		'odd_time'      => $with( array( 'time' => 'bogus', 'time_rejected' => 'hour', 'position' => 'side' ) ),
		'bot_off'       => $with( array( 'bot_detection' => false ) ),
		'hide_logged'   => $with( $rules( 'hide', array( 1 => array( 1 => $rule( 'user_type', 'equal', 'logged_in' ) ) ) ) ),
		'show_front'    => $with( $rules( 'show', array( 1 => array( 1 => $rule( 'page_type', 'equal', 'front' ) ) ) ) ),
		'hide_pages'    => $with(
			$rules(
				'hide',
				array(
					1 => array( 1 => $rule( 'page', 'equal', '2' ) ),
					2 => array( 1 => $rule( 'post_type', 'equal', 'post' ), 2 => $rule( 'user_type', 'not_equal', 'logged_in' ) ),
					3 => array( 1 => $rule( 'taxonomy_archive', 'equal', '1|category' ) ),
				)
			)
		),
		'show_mixed'    => $with(
			$rules(
				'show',
				array(
					1 => array( 1 => $rule( 'page_type', 'not_equal', 'home' ), 2 => $rule( 'page', 'not_equal', '2' ), 3 => $rule( 'user_type', 'equal', 'guest' ) ),
					2 => array( 1 => $rule( 'post_type_archive', 'equal', 'post' ) ),
					3 => array( 1 => $rule( 'taxonomy_archive', 'not_equal', '1|post_tag' ), 2 => $rule( 'page_type', 'equal', 'login' ) ),
				)
			)
		),
		'empty_rules'   => $with( $rules( 'show', array() ) ),
		'legacy'        => array(
			'raw'     => true,
			'options' => array_replace(
				$base,
				array( 'refuse_opt' => 'yes', 'on_scroll' => 'no', 'see_more' => 'yes', 'banner_size' => 'bar', 'hide_banner' => true, 'see_more_opt' => array( 'text' => 'Policy', 'link_type' => 'page', 'id' => 2, 'link' => '' ) )
			),
		),
		'types'         => array(
			'raw'     => true,
			'options' => array_replace(
				$base,
				array( 'refuse_opt' => 1, 'on_scroll_offset' => '300', 'message_text' => 42, 'colors' => array( 'bar' => '#fff', 'bar_opacity' => '70' ), 'position' => 'top', 'extra_key' => 'kept?', 'see_more_opt' => 'broken' )
			),
		),
		'partial'       => array(
			'raw'     => true,
			'options' => array( 'accept_text' => 'Fine', 'position' => 'top', 'translate' => false ),
		),
		'classic'       => $with( array( 'ui_mode' => 'legacy' ) ),
		'classic_set'   => $with( array_replace( $refuse, array( 'ui_mode' => 'legacy', 'see_more' => true, 'see_more_opt' => array( 'id' => 2, 'sync' => true ), 'refuse_code_head' => '<script>x()</script>', 'css_class' => 'a b', 'colors' => array( 'bar_opacity' => 70 ) ) ) ),
		'pending'       => array(
			'options' => $base,
			'status'  => array( 'status' => 'pending', 'subscription' => 'basic', 'widget_version' => '', 'threshold_exceeded' => false, 'activation_datetime' => 0 ),
		),
		'active'        => array(
			'options' => array_replace( $base, array( 'app_id' => 'abc', 'app_key' => 'def' ) ),
			'status'  => array( 'status' => 'active', 'subscription' => 'basic', 'widget_version' => '', 'threshold_exceeded' => false, 'activation_datetime' => 1700000000 ),
		),
	);
	return array( 'base' => $base, 'states' => $states );
};
