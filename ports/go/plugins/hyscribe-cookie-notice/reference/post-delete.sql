-- SPDX-License-Identifier: AGPL-3.0-or-later
DELETE FROM wp_term_relationships WHERE object_id = 900;
DELETE FROM wp_posts WHERE ID = 900;
DELETE FROM wp_postmeta WHERE post_id = 900;
