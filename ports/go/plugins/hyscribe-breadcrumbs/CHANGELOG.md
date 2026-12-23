# Changelog

Every release note of this port carries the credit line below.

## 7.5.2 (Unreleased)

Drop-in port for Breadcrumb NavXT 7.5.2 by John Havlik, GPL-2.0-or-later.

- Ports Breadcrumb NavXT 7.5.2 to HyScribe's extension runtime under the name HyScribe Breadcrumb NavXT (`hyscribe-breadcrumbs`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the options `bcn_options`, `bcn_options_bk` and `bcn_version`, the capability `bcn_manage_options`, the block name `bcn/breadcrumb-trail`, the REST namespace `bcn/v1` and the settings page slug `breadcrumb-navxt`.
