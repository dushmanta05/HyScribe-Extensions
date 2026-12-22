# Changelog

Every release note of this port carries the credit line below.

## 1.1.1 (Unreleased)

Drop-in port for Taxonomy Switcher 1.1.1 by WebDevStudios, AGPLv3.

- Ports Taxonomy Switcher 1.1.1 to HyScribe's extension runtime under the name HyScribe Taxonomy Switcher (`hyscribe-taxonomy-switcher`), written in Go. See the README for what is ported and what differs.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, the Tools page slug `taxonomy-switcher` and its form's query arguments.
- Checks the form's nonce, which the original prints but never verifies, and refuses switching a taxonomy to itself.
