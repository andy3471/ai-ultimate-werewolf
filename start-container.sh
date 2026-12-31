#!/bin/sh
set -eu

APP_BIN="./out"
if [ ! -x "$APP_BIN" ]; then
    APP_BIN="./app"
fi

"$APP_BIN" migrate --force

if [ -z "${QUEUE_CONCURRENCY:-}" ]; then
    case "${DATABASE_URL:-} ${DB_CONNECTION:-}" in
        *sqlite*) QUEUE_CONCURRENCY=1 ;;
        *) QUEUE_CONCURRENCY=10 ;;
    esac
fi
export QUEUE_CONCURRENCY

(
    while true; do
        "$APP_BIN" schedule:work || true
        sleep 1
    done
) &

(
    while true; do
        "$APP_BIN" queue:work --sleep=3 --max-time=3600 --concurrency="$QUEUE_CONCURRENCY" || true
        sleep 1
    done
) &

# Reverb runs in this container on port 8080. Start it for a Reverb setup, or
# when a Pusher-compatible client points at this container.
if [ "${BROADCAST_CONNECTION:-}" = "pusher" ] && [ -n "${PUSHER_HOST:-}" ] && [ "${PUSHER_HOST}" != "localhost" ] && [ "${PUSHER_HOST}" != "127.0.0.1" ]; then
    :
elif [ -n "${REVERB_APP_ID:-}" ] || [ -n "${PUSHER_APP_ID:-}" ]; then
    (
        while true; do
            "$APP_BIN" reverb:start --host="${REVERB_SERVER_HOST:-0.0.0.0}" --port="${REVERB_SERVER_PORT:-8080}" || true
            sleep 1
        done
    ) &
fi

exec "$APP_BIN"
