<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The named entities html_entity_decode() reads with its default flags
// (HTML 4.01), as `name<TAB>code point`; src/entities.rs is made from it:
//   oracle.sh run <slot> reference/entities-golden.php > tests/golden/entities.tsv
foreach ( get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401, 'UTF-8' ) as $char => $entity ) {
	if ( '&#039;' === $entity ) {
		continue;
	}
	echo substr( $entity, 1, -1 ), "\t", mb_ord( $char, 'UTF-8' ), "\n";
}
