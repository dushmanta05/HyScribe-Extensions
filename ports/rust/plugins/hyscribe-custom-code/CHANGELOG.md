# Changelog

Every release note of this port carries the credit line below.

## 3.56 (2026-12-18)

Drop-in port for Simple Custom CSS and JS 3.56 by SilkyPress, GPL-3.0-only.

- First release, porting Simple Custom CSS and JS 3.56
- Prints the saved CSS, JavaScript and HTML snippets on the front end, in the admin and on the login screen, as PHP prints them
- Keeps the snippets' tree in step when a snippet is trashed or restored, and rebuilds it once after an upgrade
- Activation adds the `css_js_designer` role and the `custom_css` capabilities
