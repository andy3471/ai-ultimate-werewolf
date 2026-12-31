import { onMounted, onUnmounted } from 'vue';
import { routes } from '@/routes';

const HEARTBEAT_INTERVAL_MS = 10_000;

function csrfToken(): string {
    return (
        document
            .querySelector('meta[name="csrf-token"]')
            ?.getAttribute('content') ?? ''
    );
}

function presenceHeaders(): HeadersInit {
    return {
        Accept: 'application/json',
        'X-CSRF-TOKEN': csrfToken(),
    };
}

export function usePresence(gameId: string) {
    let heartbeatTimer: number | undefined;
    let active = false;

    function sendPresence(method: 'POST' | 'DELETE') {
        fetch(routes.games.presence(gameId), {
            method,
            headers: presenceHeaders(),
            keepalive: true,
        }).catch(() => {});
    }

    function markPresence() {
        if (document.visibilityState === 'hidden') {
            return;
        }
        active = true;
        sendPresence('POST');
    }

    function clearPresence() {
        if (!active) {
            return;
        }
        active = false;
        sendPresence('DELETE');
    }

    function handleVisibilityChange() {
        if (document.visibilityState === 'hidden') {
            clearPresence();
        } else {
            markPresence();
        }
    }

    onMounted(() => {
        markPresence();
        heartbeatTimer = window.setInterval(
            markPresence,
            HEARTBEAT_INTERVAL_MS,
        );
        document.addEventListener('visibilitychange', handleVisibilityChange);
        window.addEventListener('pagehide', clearPresence);
    });

    onUnmounted(() => {
        if (heartbeatTimer) {
            window.clearInterval(heartbeatTimer);
        }
        document.removeEventListener('visibilitychange', handleVisibilityChange);
        window.removeEventListener('pagehide', clearPresence);
        clearPresence();
    });

    return { markPresence };
}
