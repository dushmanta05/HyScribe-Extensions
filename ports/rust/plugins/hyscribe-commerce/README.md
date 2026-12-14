# HyScribe Commerce

Drop-in port for WooCommerce 11.3.2 by Automattic and the WooCommerce contributors, GPL-3.0-or-later.

HyScribe Commerce is a HyScribe plugin that ports the WordPress plugin WooCommerce. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: WooCommerce 11.3.2, https://wordpress.org/plugins/woocommerce/
- Pinned archive: https://downloads.wordpress.org/plugin/woocommerce.11.3.2.zip (SHA-256 fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455); its `readme.txt` still says "Stable tag: 11.3.1" while its plugin header and wordpress.org's listing say 11.3.2
- Original authors and copyright holders: the plugin header names Automattic as author; `readme.txt` lists the contributors automattic, woocommerce and others; `license.txt` says "Copyright 2015 by the contributors", "WooCommerce is Copyright (c) 2015 WooThemes" and, for the work it incorporates, "Jigoshop is Copyright (c) 2011 Jigowatt Ltd."
- Original licence: GPL-3.0-or-later. `readme.txt` says "License: GPLv3" with the GPL version 3 URI; `license.txt` grants "version 3 of the License, or (at your option) any later version", followed by the GPL version 3 text; its notices for Jigoshop and WooThemes' WooCommerce say "released under the GPL" without a version.
- This port is AGPL-3.0-or-later (GPLv3 section 13 lets GPLv3 code be combined with AGPLv3 code). The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Commerce is an independent port. It is not made, endorsed, sponsored or supported by Automattic or the authors of WooCommerce, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, taxonomies, meta keys, shortcodes, block names, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Ported: activation, deactivation and uninstall (`commerce-install`), compared with what PHP's WooCommerce writes on WordPress 7.2.

- Activation creates the 32 tables of `WC_Install::get_schema()` and Action Scheduler's 4 tables through dbDelta(), with the statements PHP sends byte for byte, then writes the same 150 default options with the same values and autoload, the schema, version and install options, the transients, the `customer` role and WooCommerce's 54 capabilities for administrators, and on a new shop the Reduced rate and Zero rate tax classes; it takes off the events `clear_cron_jobs()` takes off, and keeps what a site saved on reactivation, as PHP does
- Deactivation takes off the three events WooCommerce's deactivation hooks take off
- Uninstall takes off the events `uninstall.php` takes off and keeps the shop's data, as PHP does without `WC_REMOVE_ALL_DATA`

Left out, as the extension runtime cannot write them yet:

- The Shop, Cart, Checkout, My account and Refund and Returns Policy pages and their page id options
- The default terms (product types, product visibility, the Uncategorized product category), `default_product_cat` and `product_cat_children`
- The placeholder image, its attachment and `woocommerce_placeholder_image`; the `woocommerce_uploads` folder and its files, the approved download folders and their mode option
- The `shop_manager` role, whose core capabilities an extension cannot grant
- `woocommerce_store_id` and the remote inbox variant assignments, which need random values
- The three indexes WooCommerce adds to the comments table
- Action Scheduler's first action, its group, log and queue event, and its store demarkation option
- The theme support option and the rewrite flush flag, which belong to the catalogue
- Removing all data on uninstall with `WC_REMOVE_ALL_DATA`, which the runtime cannot read
- Translated tax class names and slugs, and the database updates of earlier WooCommerce versions

The other crates hold nothing yet.

## Goldens

`reference/install/golden.sh` records, in HyScribe's PHP oracle over a fresh WordPress 7.2 install, every row each step changes into `crates/commerce-install/tests/golden/` (ids, dates and random values masked), the tables activation creates and the statements it gives dbDelta(). MariaDB and MySQL record the same rows; only the tables' definitions differ (`tables.tsv`, `tables-mysql.tsv`).

## Crates

Each part of the shop is a crate under `crates/`: `commerce-money`, `commerce-geo`, `commerce-tax`, `commerce-shipping`, `commerce-coupons`, `commerce-totals` and `commerce-testkit` without the SDK, and `commerce-model`, `action-scheduler`, `commerce-session`, `commerce-storeapi`, `commerce-front`, `commerce-checkout`, `commerce-emails`, `commerce-admin`, `commerce-rest`, `commerce-analytics` and `commerce-install` on it. This folder's crate is the component: it hands the life cycle and the callbacks to them.

- Each crate lists what it needs of the host in its `grants.toml`, in the manifest's tables; `build.sh` merges them after `extension.toml` into `hyscribe.ext.toml`, each array joined in crate order without repeats
- Each crate lists its callbacks in a `callbacks.list`, one line each with a name and the function that runs it; `build.sh` numbers them in crate order into `src/callbacks.rs`
- `build.sh manifest` and `build.sh callbacks` print the two files, and a test fails when the files kept here differ from them

## Bundled third-party parts

What the original's archive bundles, each with its licence as the archive states it and whether this port takes it. Nothing below is packaged.

- Its own PHP (`woocommerce.php`, `includes/`, `src/`, `templates/`, `uninstall.php`), patterns, sample data and its built scripts and styles in `assets/`: GPL-3.0-or-later as `license.txt` says; ported in part, as listed above
- `packages/action-scheduler` (Action Scheduler 4.1.0): GPL-3.0-or-later by its `composer` entry, with the GPL version 3 text; ported in part, as listed above; it bundles `lib/cron-expression` (MIT, Michael Dowling and contributors), not ported
- `packages/email-editor` (2.19.0): GPL-2.0-or-later; it bundles in `vendor-prefixed/` Emogrifier, Sabberworm's CSS parser, Symfony's CssSelector and Php80 polyfill (MIT); not ported
- `packages/blueprint` (0.0.1): states no licence of its own; not ported
- `packages/woocommerce-admin`: part of WooCommerce's own code; not ported
- `lib/packages` and `lib/classes`, copied in by Mozart: mobiledetect (MIT), League's iso3166 (MIT), Emogrifier (MIT), Sabberworm's CSS parser (MIT), PSR container (MIT), Symfony's CssSelector and Php80 polyfill (MIT); not ported
- `vendor/automattic` (block-delimiter, jetpack-a8c-mc-stats, jetpack-admin-ui, jetpack-assets, jetpack-autoloader, jetpack-config, jetpack-connection, jetpack-constants, jetpack-redirect, jetpack-roles, jetpack-status, tracks-shared-utils): GPL-2.0-or-later; not ported
- `vendor/maxmind-db/reader` and `vendor/opis` (json-schema, string, uri): Apache-2.0; `vendor/composer` (installers and the autoloader): MIT; not ported
- Scripts in `assets/js`: accounting.js (MIT), DOMPurify 3.2.6 (Apache-2.0 or MPL-2.0), FlexSlider (MIT), BlockUI (MIT and GPL), jquery.cookie (MIT), Flot (MIT), jquery.qrcode (MIT), serializeJSON (MIT), TipTip (MIT and GPL), Touch Punch (MIT or GPL version 2), js-cookie (MIT), Select2 and SelectWoo (MIT), Zoom (MIT), sourcebuster (MIT, its `LICENSE`); jquery.payment, PhotoSwipe, prettyPhoto, round and stupidtable carry no licence notice in their files; not packaged
- Fonts in `assets/fonts` (the WooCommerce and star icon fonts, Inter, Cardo): not packaged

Payment gateway plugins (WooPayments, PayPal Payments, Stripe) are separate plugins and not part of this port.

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
