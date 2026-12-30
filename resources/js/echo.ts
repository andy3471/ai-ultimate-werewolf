import Echo from 'laravel-echo';
import Pusher from 'pusher-js';

function envString(value: unknown): string | undefined {
    if (typeof value === 'string' && value.length > 0) {
        return value;
    }

    if (typeof value === 'number' && Number.isFinite(value)) {
        return String(value);
    }

    return undefined;
}

function meta(name: string): string | undefined {
    if (typeof document === 'undefined') {
        return undefined;
    }

    return document.querySelector<HTMLMetaElement>(`meta[name="${name}"]`)?.content || undefined;
}

const key = meta('reverb-key') ?? envString(import.meta.env.VITE_REVERB_APP_KEY) ?? envString(import.meta.env.VITE_PUSHER_APP_KEY) ?? envString(window.__SOKETI__?.key);
const host = meta('reverb-host') ?? envString(import.meta.env.VITE_REVERB_HOST) ?? envString(import.meta.env.VITE_PUSHER_HOST) ?? envString(window.__SOKETI__?.host);
const port = Number(meta('reverb-port') ?? envString(import.meta.env.VITE_REVERB_PORT) ?? envString(import.meta.env.VITE_PUSHER_PORT) ?? envString(window.__SOKETI__?.port) ?? 443);
const scheme = meta('reverb-scheme') ?? envString(import.meta.env.VITE_REVERB_SCHEME) ?? envString(import.meta.env.VITE_PUSHER_SCHEME) ?? envString(window.__SOKETI__?.scheme) ?? 'https';
const cluster = envString(import.meta.env.VITE_PUSHER_APP_CLUSTER) ?? envString(window.__SOKETI__?.cluster) ?? 'mt1';

window.Pusher = Pusher;

if (key) {
    window.Echo = new Echo({
        broadcaster: 'reverb',
        key,
        cluster,
        wsHost: host,
        wsPort: port,
        wssPort: port,
        forceTLS: scheme === 'https',
        enabledTransports: ['ws', 'wss'],
        disableStats: true,
    });
}
