# HyScribe Taxonomy Switcher

Drop-in port for [Taxonomy Switcher](https://wordpress.org/plugins/taxonomy-switcher/) 1.1.1 by WebDevStudios, written in Go from its observed behavior; no PHP of the original is copied or packaged.

Ported by [Dushmanta](https://dush.in/). Licence: AGPL-3.0-or-later.

## What it does

**Tools → Taxonomy Switcher** moves terms from one taxonomy to another:

- Every term of the "from" taxonomy, or only the term IDs listed, or only the descendants of a parent term (by ID or slug). With a parent, its direct children become top level terms, since the parent stays behind
- Menu items that link to a moved term are updated to its new taxonomy
- The lists offer WordPress's public taxonomies and every other taxonomy that has terms, but not WordPress's internal ones (`nav_menu`, `link_category`, `wp_theme` and the like). The SDK cannot list registered taxonomies, so a custom taxonomy with no terms yet is not offered
- The page sends the form to the plugin's REST route (`POST /wp-json/taxonomy-switcher/v1/switch`) with the user's REST nonce; the route checks `manage_options`, runs the switch and answers the notice the page shows

## Differences from the PHP plugin

- The parent is a text field, without the original's search as you type
- The form is sent by a script to the REST route instead of back to the page with GET: HyScribe serves an extension's admin page only when asked with `page` alone, so the page cannot read its fields from the address. The page needs JavaScript
- A request without the user's REST nonce is refused (the original prints a nonce but never checks it)
- Switching a taxonomy to itself, or naming a parent that is not in the "from" taxonomy, is refused with a notice
- The WP-CLI command is not ported

## Layout

- `main.go`: the page, its load action and the callbacks
- `switcher/`: reading the REST request's params (a small JSON reader, checked against `encoding/json` by its fuzz target), choosing the terms, the statements and the page's markup. What it reads and writes goes through a `Site` interface, which `hs.Site` answers from the host and the tests from a fake, so `go test` covers the switch itself
- `hs/`: a thin layer over the SDK's generated bindings and the `cabi_realloc` export
- `wit/` and `internal/`: made by `build.sh` from HyScribe's `sdk.wit` at the pinned tag, ignored by git

## Build and test

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, zip and sha256sum, and `HYSCRIBE_SRC` set to a HyScribe checkout with the tag `v0.2.8` (SDK 0.8). Inside this folder:

```
go test -cover ./switcher
go test -run='^$' -fuzz='^FuzzParseQuery$' -fuzztime=3m ./switcher
HYSCRIBE_SRC=../../../../../HyScribe ./build.sh
```

`build.sh` prints the path of `hyscribe-taxonomy-switcher-1.1.1.hyx`, in `target/packages` at the repository root by default; two builds give the same bytes. `go vet ./...` runs after one build, once the bindings exist.

## Install

```
hyscribe plugin install --unsigned target/packages/hyscribe-taxonomy-switcher-1.1.1.hyx
```

Then activate **HyScribe Taxonomy Switcher** on the Plugins screen.

## Licence

Taxonomy Switcher is AGPLv3; this port ships none of its files (see `THIRD-PARTY-NOTICES`). The port is AGPL-3.0-or-later.
