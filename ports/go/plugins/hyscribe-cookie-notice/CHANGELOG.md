# Changelog

Every release note of this port carries the credit line below.

## 3.1.22 (Unreleased)

Drop-in port for Cookie Notice & Compliance 3.1.22 by Hu-manity.co, MIT.

- Ports Cookie Notice & Compliance 3.1.22's local banner to HyScribe's extension runtime under the name HyScribe Cookie Notice (`hyscribe-cookie-notice`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its options, its consent cookie, its shortcodes and its settings page slug.
- Leaves out everything tied to the vendor's Cookie Compliance service: the port makes no outbound call.
