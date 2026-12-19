# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The lines of a page that are Getwid's: its stylesheets' and scripts' tags
# (with their inline code), jQuery's, which its slider needs, and the marks
# a disabled block leaves in the content.
BEGIN { keep = 0 }
keep { print; if ($0 ~ end) keep = 0; next }
/<style id="(getwid|slick|animate)/ { print; keep = ($0 !~ /<\/style>/); end = "</style>"; next }
/<script id="(getwid|slick)[^"]*-js-(before|after)"/ { print; keep = ($0 !~ /<\/script>/); end = "</script>"; next }
/<link rel='stylesheet' id='(getwid|slick|animate)/ { print; next }
/<script[^>]* id="(getwid|slick|jquery-core|jquery-migrate)[^"]*-js"/ { print; next }
/block is disabled/ { print; next }
