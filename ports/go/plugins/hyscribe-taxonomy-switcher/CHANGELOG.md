# Changelog

Every release note of this port carries the credit line below.

## 1.1.1 (Unreleased)

Drop-in port for Taxonomy Switcher 1.1.1 by WebDevStudios, AGPLv3.

- Ports Taxonomy Switcher 1.1.1 to HyScribe's extension runtime under the name HyScribe Taxonomy Switcher (`hyscribe-taxonomy-switcher`), written in Go. See the README for what is ported and what differs.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, the Tools page slug `taxonomy-switcher` and its form's query arguments.
- The page's form is sent by a script to the REST route `taxonomy-switcher/v1/switch`, with the user's REST nonce, since HyScribe serves an extension's admin page only when asked with `page` alone; the original sends it back to the page with GET and never checks its nonce.
- Refuses switching a taxonomy to itself.
