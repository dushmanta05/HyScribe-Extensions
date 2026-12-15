#!/bin/bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Records tests/golden/ from a private oracle in memory. Run from a build machine
# with its rootless Docker (DOCKER_HOST) and the WooCommerce 11.3.2 archive in WC_ZIP.
#   SLOT=65 WC_ZIP=woocommerce.11.3.2.zip reference/golden.sh
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
SLOT=${SLOT:-65}
trap '"$HERE/oracle.sh" down' EXIT
"$HERE/oracle.sh" up
"$HERE/oracle.sh" run golden.php
docker cp "hs-ref-php-$SLOT":/tmp/golden/. "$HERE/../tests/golden/"
