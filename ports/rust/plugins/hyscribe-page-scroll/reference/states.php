<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The instances option of each golden state, built from the plugin's own
// defaults: `default`, `custom` (most settings changed, the unbind script
// and the dummy offset on, menu links off), `strings` (numbers saved as
// text, the unbind selector empty) and `two` (a second instance).

return function ( $name ) {
	$plugin   = ( new ReflectionClass( 'malihuPageScroll2id' ) )->newInstanceWithoutConstructor();
	$defaults = function ( $i ) use ( $plugin ) {
		return $plugin->plugin_options_array( 'defaults', $i, null, null );
	};
	$set      = function ( $instance, $values ) {
		foreach ( $values as $key => $value ) {
			$instance[ $key ]['value'] = $value;
		}
		return $instance;
	};
	$custom   = array(
		'selector'                           => ".menu a[href*='#'], a.go",
		'autoSelectorMenuLinks'              => 'false',
		'excludeSelector'                    => 'a[title="é &amp; ü"], a[href^=\'#tab-\']',
		'scrollSpeed'                        => 1200,
		'autoScrollSpeed'                    => 'false',
		'scrollEasing'                       => 'easeOutBounce',
		'scrollingEasing'                    => 'linear',
		'forceScrollEasing'                  => 'true',
		'layout'                             => 'auto',
		'offset'                             => '#masthead',
		'dummyOffset'                        => 'true',
		'highlightSelector'                  => '.nav a',
		'clickedClass'                       => 'clk',
		'appendHash'                         => 'true',
		'scrollToHashDelay'                  => 300,
		'disablePluginBelow'                 => '1024,600',
		'unbindUnrelatedClickEvents'         => 'true',
		'unbindUnrelatedClickEventsSelector' => 'a.anchor, .menu a[href="#x"]',
		'encodeLinks'                        => 'true',
	);
	switch ( $name ) {
		case 'default':
			return array( 'mPS2id_instance_0' => $defaults( 0 ) );
		case 'custom':
			return array( 'mPS2id_instance_0' => $set( $defaults( 0 ), $custom ) );
		case 'strings':
			$values = array(
				'scrollSpeed'                => '900',
				'offset'                     => '-40',
				'scrollToHashDelay'          => '0',
				'unbindUnrelatedClickEvents' => 'true',
				'dummyOffset'                => 'true',
			);
			return array( 'mPS2id_instance_0' => $set( $defaults( 0 ), $values ) );
		case 'two':
			return array(
				'mPS2id_instance_0' => $defaults( 0 ),
				'mPS2id_instance_1' => $set( $defaults( 1 ), $custom ),
			);
	}
	return false;
};
