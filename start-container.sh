#!/bin/bash
set -euo pipefail

php artisan migrate --force
php artisan storage:link
php artisan optimize:clear
php artisan optimize

php artisan queue:work --sleep=3 --tries=3 --timeout=0 --max-time=3600 --no-interaction &
php artisan schedule:work --no-interaction &
if [ -n "${NIGHTWATCH_TOKEN:-}" ]; then
    php artisan nightwatch:agent &
fi

# Websockets: Reverb runs in this container on port 8080 when
# BROADCAST_CONNECTION=reverb. Browsers keep using the pusher protocol and
# VITE_PUSHER_*. Nothing else supervises it, so restart it if it exits.
if [ "${BROADCAST_CONNECTION:-null}" = "reverb" ]; then
    while true; do
        php artisan reverb:start --host="${REVERB_SERVER_HOST:-0.0.0.0}" --port="${REVERB_SERVER_PORT:-8080}" --no-interaction || true
        sleep 1
    done &
fi

exec docker-php-entrypoint --config /Caddyfile --adapter caddyfile
