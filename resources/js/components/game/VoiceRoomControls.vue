<script setup lang="ts">
import type { Room } from 'livekit-client';
import { onUnmounted, ref } from 'vue';
import { routes } from '@/routes';

const props = defineProps<{
    gameId: string;
}>();

const connecting = ref(false);
const connected = ref(false);
const micEnabled = ref(false);
const canPublish = ref(false);
const error = ref('');
const audioHost = ref<HTMLDivElement | null>(null);

let room: Room | null = null;

function csrfToken(): string {
    return (
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')
            ?.content ?? ''
    );
}

async function connect() {
    if (connecting.value || connected.value) {
        return;
    }
    connecting.value = true;
    error.value = '';
    try {
        const response = await fetch(routes.games.voiceToken(props.gameId), {
            method: 'POST',
            credentials: 'same-origin',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': csrfToken(),
            },
            body: '{}',
        });
        const data = (await response.json().catch(() => null)) as
            | {
                  url?: string;
                  token?: string;
                  can_publish?: boolean;
                  errors?: Record<string, string[]>;
                  message?: string;
              }
            | null;
        if (!response.ok || !data?.url || !data?.token) {
            error.value =
                data?.errors?.voice?.[0] ??
                data?.message ??
                'Could not join the voice room.';
            return;
        }

        const { Room, RoomEvent, Track } = await import('livekit-client');
        const voiceRoom = new Room({
            adaptiveStream: true,
            dynacast: true,
        });
        room = voiceRoom;
        voiceRoom.on(RoomEvent.TrackSubscribed, (track) => {
            if (track.kind === Track.Kind.Audio && audioHost.value) {
                const element = track.attach();
                element.dataset.voiceRemote = 'true';
                audioHost.value.appendChild(element);
            }
        });
        voiceRoom.on(RoomEvent.TrackUnsubscribed, (track) => {
            track.detach().forEach((element) => element.remove());
        });
        voiceRoom.on(RoomEvent.ActiveSpeakersChanged, (speakers) => {
            if (speakers.length === 0) {
                return;
            }
            window.dispatchEvent(new Event('werewolf:barge-in'));
            if (speakers.some((speaker) => speaker.isLocal)) {
                void voiceRoom.localParticipant.publishData(
                    new TextEncoder().encode('barge-in'),
                    { reliable: false },
                );
            }
        });
        voiceRoom.on(RoomEvent.DataReceived, (payload) => {
            if (new TextDecoder().decode(payload) === 'barge-in') {
                window.dispatchEvent(new Event('werewolf:barge-in'));
            }
        });
        await voiceRoom.connect(data.url, data.token);
        connected.value = true;
        canPublish.value = Boolean(data.can_publish);
        if (canPublish.value) {
            await voiceRoom.localParticipant.setMicrophoneEnabled(true);
            micEnabled.value = true;
        }
    } catch {
        error.value = 'Could not connect to the voice room.';
        await disconnect();
    } finally {
        connecting.value = false;
    }
}

async function disconnect() {
    if (room) {
        room.removeAllListeners();
        await room.disconnect();
        room = null;
    }
    connected.value = false;
    micEnabled.value = false;
    canPublish.value = false;
    if (audioHost.value) {
        audioHost.value.innerHTML = '';
    }
}

async function toggleMic() {
    if (!room || !canPublish.value) {
        return;
    }
    try {
        const next = !micEnabled.value;
        await room.localParticipant.setMicrophoneEnabled(next);
        micEnabled.value = next;
    } catch {
        error.value = 'Could not change microphone state.';
    }
}

onUnmounted(() => {
    void disconnect();
});
</script>

<template>
    <section
        class="shrink-0 rounded-xl border border-amber-100/15 bg-[#11100e] px-3 py-2.5"
        aria-label="Voice room"
    >
        <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
                <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="
                        connected ? 'bg-emerald-400' : 'bg-stone-600'
                    "
                />
                <span class="text-xs font-medium text-stone-200">
                    Voice room
                </span>
            </div>
            <div class="flex items-center gap-1.5">
                <button
                    v-if="connected"
                    type="button"
                    class="rounded-md border px-2 py-1 text-[11px] font-medium transition disabled:opacity-40"
                    :class="
                        micEnabled
                            ? 'border-emerald-300/40 bg-emerald-400/10 text-emerald-100'
                            : 'border-amber-100/15 text-stone-300 hover:bg-black/30'
                    "
                    :disabled="!canPublish"
                    @click="toggleMic"
                >
                    {{
                        canPublish
                            ? micEnabled
                                ? 'Mic on'
                                : 'Mic off'
                            : 'Listen only'
                    }}
                </button>
                <button
                    v-if="!connected"
                    type="button"
                    class="rounded-md border border-sky-300/30 bg-sky-400/10 px-2.5 py-1 text-[11px] font-medium text-sky-100 transition hover:bg-sky-400/20 disabled:opacity-50"
                    :disabled="connecting"
                    @click="connect"
                >
                    {{ connecting ? 'Joining…' : 'Join voice' }}
                </button>
                <button
                    v-else
                    type="button"
                    class="rounded-md border border-amber-100/15 px-2 py-1 text-[11px] font-medium text-stone-400 transition hover:text-stone-100"
                    @click="disconnect"
                >
                    Leave
                </button>
            </div>
        </div>
        <p v-if="error" class="mt-1.5 text-[11px] text-red-200" role="alert">
            {{ error }}
        </p>
        <div ref="audioHost" class="hidden" aria-hidden="true" />
    </section>
</template>
