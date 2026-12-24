# Changelog

Every release note of this port carries the credit line below.

## 3.1.0 (Unreleased)

Drop-in port for WPFront Scroll Top 3.1.0 by WPFront Team, GPLv3.

- Ports WPFront Scroll Top 3.1.0 (its 4.x code) to HyScribe's extension runtime under the name HyScribe Scroll Top (`hyscribe-scroll-top`), written in Go. See the README for what is ported and what differs.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, the option `wpfront-scroll-top-options` and its keys (legacy ones included), the settings page slug `wpfront-scroll-top`, the REST route `wpfront-scroll-top/v1/settings`, the asset handles, `wpfrontScrollTopData` and the button's markup.
- Ships the original's script, stylesheet, images and Font Awesome 4.7 unchanged, each pinned by SHA-256.
- The settings page is a plain form sending the same JSON to the same route, since HyScribe's extension pages load no enqueued scripts.
- Checks every behaviour against goldens recorded from the PHP plugin: 85 settings payloads, 190 page views, 9 requests to the settings route and 600 generated strings through its sanitizers.
