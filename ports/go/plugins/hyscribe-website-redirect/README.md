# HyScribe Website Redirect

Drop-in port for [Simple Website Redirect](https://wordpress.org/plugins/simple-website-redirect/) 1.3.2, written in Go.

Ported by [Dushmanta](https://dush.in/). Licence: AGPL-3.0-or-later.

## What it does

- Sends every front end request to the URL set in **Settings → Website Redirect**, keeping its path and query unless "Preserve URL Paths" is "No"
- Leaves alone the admin, login, REST and cron paths (`/wp-admin`, `/hs-admin`, `/wp-login.php`, `/hs-login`, `/wp-json`, `/wp-cron.php`), the paths and query parameters listed in the settings, previews, the Customizer and Elementor's editor
- A destination on the site's own host gets a real 301 or 302. HyScribe's SDK 0.8 sends any other host to the admin instead and refuses a 3xx from a plugin, so another host gets a page that redirects at once (`<meta refresh>` with no delay, `location.replace`, a canonical `Link` header and `X-Redirect-By`)
- The settings screen has the PHP plugin's fields and options, saved and sanitized as PHP does, so WordPress reads what HyScribe saved

## Differences from the PHP plugin

- A port in the destination URL is kept (PHP drops it)
- Excluded paths match whole segments: `/news` excludes `/news/x`, not `/newsletter`
- An off-site redirect is the instant redirect page described above, not a `Location` header

## Layout

- `main.go`: the plugin's hooks, settings screen and callbacks
- `redirect/`: everything that does not call the host (decisions, URL handling, markup, sanitizing), with its tests and fuzz targets
- `hs/`: a thin layer over the SDK's generated bindings and the `cabi_realloc` export
- `wit/` and `internal/`: made by `build.sh` from HyScribe's `sdk.wit` at the pinned tag, ignored by git

## Build and test

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, zip and sha256sum, and `HYSCRIBE_SRC` set to a HyScribe checkout with the tag `v0.2.8` (SDK 0.8). Inside this folder:

```
go test -cover ./redirect
go test -run='^$' -fuzz='^FuzzDecide$' -fuzztime=3m ./redirect
go test -run='^$' -fuzz='^FuzzSanitize$' -fuzztime=3m ./redirect
HYSCRIBE_SRC=../../../../../HyScribe ./build.sh
```

`build.sh` prints the path of `hyscribe-website-redirect-1.3.2.hyx`, in `target/packages` at the repository root by default; two builds give the same bytes. `go vet ./...` runs after one build, once the bindings exist.

## Install

```
hyscribe plugin install --unsigned target/packages/hyscribe-website-redirect-1.3.2.hyx
```

Then activate **HyScribe Website Redirect** on the Plugins screen.

## Licence

Simple Website Redirect is GPLv2 or later; this port ships none of its files (see `THIRD-PARTY-NOTICES`). The port is AGPL-3.0-or-later.
