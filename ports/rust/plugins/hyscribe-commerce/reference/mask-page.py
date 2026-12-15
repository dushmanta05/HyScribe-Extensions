# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Masks what WooCommerce makes random in a page, in place:
#   python3 -I mask-page.py <file>
# A quantity input's uniqid() and the classic related products section,
# whose products WooCommerce picks at random.
import re
import sys

path = sys.argv[1]
with open(path, "rb") as handle:
    page = handle.read()
page = re.sub(rb"quantity_[0-9a-f]{13}", b"quantity_ID", page)
page = re.sub(rb'<section class="related products">.*?</section>', b"<related-products-masked/>", page, flags=re.S)
with open(path, "wb") as handle:
    handle.write(page)
