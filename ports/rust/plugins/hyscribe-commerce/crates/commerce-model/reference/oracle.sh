#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# A private oracle for the goldens: MariaDB 11.8 and WordPress 7.2 on PHP 8.4
# with WooCommerce 11.3.2 copied in (not activated), on a docker network of
# its own. Run with DOCKER_HOST set for the build machine:
#   oracle.sh up <slot> <woocommerce.zip>    then   oracle.sh run <slot> <script.php>
#   oracle.sh down <slot>
# A script runs inside the container, which `up` leaves with WordPress installed.
set -euo pipefail
cmd=${1:?}; slot=${2:?}
net=hs-ref-$slot; db=hs-ref-db-$slot; php=hs-ref-php-$slot; port=$((18000 + slot))
case $cmd in
  up)
    zip=$(realpath "${3:?}")
    docker network create "$net" >/dev/null
    docker run -d --name "$db" --network "$net" --network-alias db \
      -e MARIADB_ROOT_PASSWORD=root -e MARIADB_DATABASE=wordpress \
      -e MARIADB_USER=wordpress -e MARIADB_PASSWORD=reference-only mariadb:11.8 >/dev/null
    docker run -d --name "$php" --network "$net" -p "127.0.0.1:$port:80" \
      -e WORDPRESS_DB_HOST=db -e WORDPRESS_DB_NAME=wordpress \
      -e WORDPRESS_DB_USER=wordpress -e WORDPRESS_DB_PASSWORD=reference-only \
      -e WORDPRESS_CONFIG_EXTRA="define('WP_HOME','http://127.0.0.1:$port');define('WP_SITEURL','http://127.0.0.1:$port');" \
      wordpress:7.2-php8.4-apache >/dev/null
    until docker exec "$db" mariadb -uwordpress -preference-only -e 'select 1' wordpress >/dev/null 2>&1; do sleep 1; done
    until curl -s -o /dev/null "http://127.0.0.1:$port/"; do sleep 1; done
    tmp=$(mktemp -d); unzip -q "$zip" -d "$tmp"
    docker cp "$tmp/woocommerce" "$php:/var/www/html/wp-content/plugins/woocommerce"
    docker exec "$php" chown -R www-data:www-data /var/www/html/wp-content/plugins/woocommerce
    rm -rf "$tmp"
    docker run --rm --network "$net" --volumes-from "$php" -e WORDPRESS_DB_HOST=db \
      -e WORDPRESS_DB_NAME=wordpress -e WORDPRESS_DB_USER=wordpress -e WORDPRESS_DB_PASSWORD=reference-only \
      wordpress:cli-php8.4 wp --path=/var/www/html core install --url="http://127.0.0.1:$port" \
      --title=Oracle --admin_user=admin --admin_password=admin --admin_email=a@example.test --skip-email
    ;;
  run)
    docker exec -i "$php" php < "${3:?}"
    ;;
  down)
    docker rm -fv "$php" "$db" >/dev/null 2>&1 || true
    docker network rm "$net" >/dev/null 2>&1 || true
    ;;
esac
