#!/bin/bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Starts a private oracle: MariaDB and WordPress 7.2 (PHP 8.4) with WooCommerce 11.3.2
# active, and runs the scripts named as arguments inside it, from this folder.
#   DOCKER_HOST=... SLOT=65 WC_ZIP=woocommerce.11.3.2.zip oracle.sh up|run <script.php>|down
set -euo pipefail
SLOT=${SLOT:-65}
NET=hs-ref-$SLOT
DB=hs-ref-db-$SLOT
PHP=hs-ref-php-$SLOT
HERE=$(cd "$(dirname "$0")" && pwd)

case "$1" in
up)
	docker network create "$NET" >/dev/null
	docker run -d --name "$DB" --network "$NET" -e MARIADB_ROOT_PASSWORD=pw -e MARIADB_DATABASE=wp \
		--tmpfs /var/lib/mysql mariadb:11.8 >/dev/null
	docker run -d --name "$PHP" --network "$NET" -e WORDPRESS_DB_HOST="$DB" -e WORDPRESS_DB_USER=root \
		-e WORDPRESS_DB_PASSWORD=pw -e WORDPRESS_DB_NAME=wp wordpress:7.2-php8.4-apache >/dev/null
	for _ in $(seq 90); do
		docker exec "$DB" mariadb -uroot -ppw -e 'select 1' wp >/dev/null 2>&1 && break
		sleep 2
	done
	sleep 3
	mkdir -p /tmp/hs-geo-wc-$SLOT && unzip -q -o "$WC_ZIP" -d /tmp/hs-geo-wc-$SLOT
	docker cp /tmp/hs-geo-wc-$SLOT/woocommerce "$PHP":/var/www/html/wp-content/plugins/
	rm -rf /tmp/hs-geo-wc-$SLOT
	docker exec "$PHP" chown -R www-data:www-data /var/www/html/wp-content/plugins/woocommerce
	docker exec -i "$PHP" php /dev/stdin <"$HERE/install.php"
	docker exec -i "$PHP" php /dev/stdin <"$HERE/activate.php"
	;;
run)
	docker exec -i "$PHP" php -d memory_limit=1G /dev/stdin <"$HERE/$2"
	;;
down)
	docker rm -f "$PHP" "$DB" >/dev/null 2>&1 || true
	docker network rm "$NET" >/dev/null 2>&1 || true
	;;
esac
