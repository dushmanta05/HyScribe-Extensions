# HyScribe Scroll Top

Drop-in port of [WPFront Scroll Top](https://wordpress.org/plugins/wpfront-scroll-top/) 3.1.0 by [WPFront Team](https://wpfront.com/), written in Go.

Ported by [Dushmanta](https://dush.in/).

## What it does

A button that appears once a visitor scrolls down, and scrolls the page back to the top, scrolls to an element, or goes to a URL:

- An SVG icon (the plugin's 28), one of its 73 images or an image URL, text, or a Font Awesome icon, in any corner of the window, with its margins, size, opacity, colours and extra CSS
- When it shows: the scroll offset, fade and scroll durations, hiding after a few idle seconds, hiding on small windows and inside iframes, and on which pages (all, only those listed or all but those listed: post IDs, `home`, `category`, `tag`, `author`, `search`, `archive`)
- Its ARIA label, title and screen reader text
- The original's own script and stylesheet (`new/assets/bundle/scroll-top.min.js` and `.css`) with the same `wpfrontScrollTopData`, and the inline CSS its `Css_Builder` writes, so the button looks and behaves the same
- **Settings → Scroll Top** edits the same option, `wpfront-scroll-top-options`, and saves it through the same REST route, `POST /wp-json/wpfront-scroll-top/v1/settings`, with the same payload, checks (`manage_options`), sanitizing and answers

This is the plugin's 4.x code (`new/`), which version 3.1.0 runs for new installs. Settings saved by its 3.x code are read through its legacy key names (`marginX`, `marginY`, `fa_button_URL`, `fa_button_exclude_URL`), as the 4.x code reads them.

## Differences from the PHP plugin

Every row of `tests/golden/oracle.jsonl`, recorded from the PHP plugin, gives the same answer in the port: settings payloads, the front end of 19 stored settings on 10 kinds of page (markup, assets, inline CSS and script data), the settings route, and 600 generated strings through the URL, colour, CSS and text sanitizers. These differences are deliberate:

- The files are served from the port's folder, `wp-content/plugins/hyscribe-scroll-top/`, at the same paths inside it as in `wpfront-scroll-top/`.
- The settings page is a plain form instead of the original's React app. Its script sends the same JSON to the same REST route, with the user's REST nonce, so it needs JavaScript. Extension admin pages on HyScribe print no enqueued scripts, so the React app cannot load.
- The button is not shown in the admin: the port hooks only the front end, so **Hide on WP-Admin** has nothing to hide and is not on the form.
- **Enqueue CSS file** is not offered. The CSS is always inline after the stylesheet, as the original prints it when that setting is off. A saved value is kept but has no effect.
- After a save, the original purges the page caches of other caching plugins. The port does not, since those plugins do not run on HyScribe.
- A Font Awesome stylesheet URL on another site is printed in `wp_head` (priority 8) as the same `<link>` tag WordPress prints, because the host enqueues only a package's own files. The bundled copy is enqueued as usual.
- An image name that is not one of the shipped images is looked for in `new/assets/images/`, as the original does for a file it cannot find. The original checks the disk, so a file someone added to its icons folder would be found there.
- The filters `wpfront_scroll_top_enabled` and `wpfront_scroll_top_svg_icons` are not applied, and the readable `scroll-top.js` that `SCRIPT_DEBUG` loads is not shipped.
- The 3.x code is not ported. A site still running it (option `wpfront_scroll_top_active_version` set to `v3`) gets the 4.x button.

## Switching from WordPress

Settings carry over: the port reads the same option and the same keys. Things worth checking:

- A site that ran the plugin's 3.x code gets the 4.x markup (`<button id="wpfront-scroll-top-container">`). Custom CSS that targets the old markup may need updating.
- With **Enqueue CSS file** on, WordPress loaded the CSS from a file in uploads. The port prints it inline, with the same rules.
- A theme stylesheet or custom CSS that names the old folder, `wp-content/plugins/wpfront-scroll-top/`, should name `hyscribe-scroll-top/` instead.

## Goldens

`reference/golden.sh` records `tests/golden/oracle.jsonl` from WPFront Scroll Top 3.1.0 (the wordpress.org archive, pinned by SHA-256) with `reference/golden.php`. It runs in HyScribe's PHP oracle by default (`reference/default-install/php.sh up` over a fresh `db.sh up` in HyScribe). `HYSCRIBE_PHP_CONTAINER` and `WP_ROOT` point it at another WordPress container. WordPress loads with this plugin alone active and no theme. Its version options are given by filters, so its installer writes nothing:

1. 85 settings payloads and what the plugin keeps of them.
2. 19 stored settings (given through `pre_option_wpfront-scroll-top-options`) on 10 pages (home, a post, a page, category, tag, author, search, date, 404 and another post), each with the button's markup, the queued scripts and styles with their inline CSS and localized data, the CSS and the script data.
3. 9 requests to the settings route (admin, author and logged out users, typed and string values, nothing or only unknown keys), each in a database transaction that is rolled back.
4. 600 strings built from tricky pieces with a fixed seed, through the sanitizers of a URL, CSS, a colour and text, and `esc_url()`.

The plugins URL is written as `{plugins}`. The script prints the option as it is left after the run: absent.

## Layout

- `main.go`: the hooks, the settings page, the REST route and the callbacks
- `st/`: the plugin's logic, with no host calls: settings and their sanitizers (`sanitize_text_field()`, `sanitize_textarea_field()`, `esc_url()`, `sanitize_hex_color()` as WordPress has them), the CSS, the button, the script data, the settings page and the route's answers. `st/icons.go` holds the original's SVG icons
- `hs/`: a thin layer over the SDK's generated bindings and the `cabi_realloc` export
- `reference/` and `tests/golden/`: the PHP recorder and its goldens
- `public.sha256`: the files of the original's archive the package ships, each with its SHA-256
- `wit/` and `internal/`: made by `build.sh` from HyScribe's `sdk.wit` at the pinned tag, ignored by git

## Build and test

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and sha256sum, and `HYSCRIBE_SRC` set to a HyScribe checkout with the tag `v0.2.8` (SDK 0.8). Inside this folder:

```
go test -cover ./st
go test -run='^$' -fuzz='^FuzzSettings$' -fuzztime=3m ./st
go test -run='^$' -fuzz='^FuzzEscURL$' -fuzztime=3m ./st
HYSCRIBE_SRC=../../../../../HyScribe ./build.sh
```

`build.sh` downloads the pinned archive (or reads `ST_ZIP`) and prints the path of `hyscribe-scroll-top-3.1.0.hyx`, in `target/packages` at the repository root by default; two builds give the same bytes. `go vet ./...` runs after one build, once the bindings exist.

## Install

```
hyscribe plugin install --unsigned target/packages/hyscribe-scroll-top-3.1.0.hyx
```

Then activate **HyScribe Scroll Top** on the Plugins screen and turn the button on under **Settings → Scroll Top**.

## Licence

WPFront Scroll Top is GPL-3.0-only. The package ships its script, stylesheet, images and licence unchanged, and the port's SVG icons are its own (`st/icons.go`), all under that licence. It also ships Font Awesome 4.7 as the original does (CSS under MIT, font under the SIL OFL 1.1). See `THIRD-PARTY-NOTICES`. The port's own code is AGPL-3.0-or-later; section 13 of the GPL version 3 allows the two to be combined.
