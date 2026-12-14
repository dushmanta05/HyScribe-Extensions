# Changelog

Every release note of this port carries the credit line below.

## 11.3.2 (unreleased)

Drop-in port for WooCommerce 11.3.2 by Automattic and the WooCommerce contributors, GPL-3.0-or-later.

- Starts the port of WooCommerce 11.3.2 to HyScribe's extension runtime under the name HyScribe Commerce (`hyscribe-commerce`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.
- Activation, deactivation and uninstall as WooCommerce writes them: its tables, default options, transients, the customer role, administrators' capabilities and the default tax classes. The pages, default terms, placeholder image, upload folders and shop manager role are left out.
