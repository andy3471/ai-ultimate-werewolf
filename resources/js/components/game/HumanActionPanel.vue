<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { computed, onUnmounted, ref, watch } from 'vue';
import { phaseLabel } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData, GameEventData, PlayerData } from '@/types';

const props = defineProps<{
    game: GameData;
    disabled?: boolean;
    voiceEnabled?: boolean;
    selectedTargetId?: string | null;
}>();

const emit = defineEmits<{
    targets: [playerIds: string[]];
}>();

const page = usePage();
const busy = ref(false);
const localError = ref('');
const recording = ref(false);
const voiceBusy = ref(false);
const message = ref('');

const me = computed<PlayerData | null>(() => {
    if (!props.game.viewer_player_id) {
        return null;
    }
    return (
        props.game.players.find(
            (player) => player.id === props.game.viewer_player_id,
        ) ?? null
    );
});
const actionError = computed(() => {
    const errors = page.props.errors as Record<string, string> | undefined;
    return localError.value || errors?.voice || errors?.action || null;
});
const canRecord = computed(
    () =>
        !!props.voiceEnabled &&
        !props.disabled &&
        props.game.phase === 'day_discussion' &&
        !!me.value?.is_alive &&
        typeof navigator !== 'undefined' &&
        !!navigator.mediaDevices?.getUserMedia &&
        typeof MediaRecorder !== 'undefined',
);

const alivePlayers = computed(() =>
    props.game.players.filter((player) => player.is_alive),
);
const otherAlivePlayers = computed(() =>
    alivePlayers.value.filter((player) => player.id !== me.value?.id),
);

const dayVotingSession = computed<GameEventData[]>(() => {
    if (props.game.phase !== 'day_voting') {
        return [];
    }
    const roundEvents = props.game.events.filter(
        (event) =>
            event.round === props.game.round && event.phase === 'day_voting',
    );
    let sessionStart = 0;
    for (let i = roundEvents.length - 1; i >= 0; i--) {
        if (roundEvents[i]?.type === 'nomination_block') {
            sessionStart = i + 1;
            break;
        }
    }
    return roundEvents.slice(sessionStart);
});

const nominationResult = computed(
    () =>
        [...dayVotingSession.value]
            .reverse()
            .find(
                (event) =>
                    event.type === 'nomination_result' &&
                    Boolean(event.target_player_id),
            ) ?? null,
);
const accused = computed(() => {
    if (!nominationResult.value?.target_player_id) {
        return null;
    }
    return (
        props.game.players.find(
            (player) => player.id === nominationResult.value?.target_player_id,
        ) ?? null
    );
});
const hasSecond = computed(() =>
    dayVotingSession.value.some((event) => event.type === 'nomination_second'),
);
const isNominator = computed(() => {
    const nominator = nominationResult.value?.data?.nominator_id;
    return typeof nominator === 'string' && nominator === me.value?.id;
});
const defenseCount = computed(
    () =>
        dayVotingSession.value.filter(
            (event) => event.type === 'defense_speech',
        ).length,
);
const myVote = computed(() =>
    dayVotingSession.value.some(
        (event) => event.type === 'vote' && event.actor_player_id === me.value?.id,
    ),
);

const currentEventsForMe = computed(() =>
    props.game.events.filter(
        (event) =>
            event.round === props.game.round &&
            event.phase === props.game.phase &&
            event.actor_player_id === me.value?.id,
    ),
);

const nightActionType = computed(() => {
    if (!me.value || !me.value.is_alive || props.game.phase !== 'night') {
        return null;
    }
    switch (me.value.role) {
        case 'werewolf':
            return props.game.round > 1 ? 'werewolf_kill' : null;
        case 'seer':
            return 'seer_investigate';
        case 'bodyguard':
            return 'bodyguard_protect';
        default:
            return null;
    }
});
const nightActionSubmitted = computed(
    () =>
        !!nightActionType.value &&
        currentEventsForMe.value.some(
            (event) => event.type === nightActionType.value,
        ),
);
const nightTargets = computed(() => {
    if (me.value?.role === 'bodyguard') {
        return alivePlayers.value;
    }
    if (me.value?.role === 'werewolf') {
        return otherAlivePlayers.value.filter(
            (player) => player.role !== 'werewolf',
        );
    }
    return otherAlivePlayers.value;
});

const canDyingSpeech = computed(() => {
    if (!me.value || me.value.is_alive) {
        return false;
    }
    if (!['dawn', 'day_voting'].includes(props.game.phase)) {
        return false;
    }
    return !currentEventsForMe.value.some(
        (event) => event.type === 'dying_speech',
    );
});
const canHunterShot = computed(() => {
    if (!me.value || me.value.is_alive || me.value.role !== 'hunter') {
        return false;
    }
    if (!['dawn', 'day_voting'].includes(props.game.phase)) {
        return false;
    }
    return !currentEventsForMe.value.some(
        (event) => event.type === 'hunter_shot',
    );
});

const nightPrompt = computed(() => {
    if (selectedTarget.value) {
        return `Target: ${selectedTarget.value.name}?`;
    }
    if (me.value?.role === 'seer') {
        return 'Click a seat to investigate.';
    }
    if (me.value?.role === 'bodyguard') {
        return 'Click a seat to protect.';
    }
    return 'Click a seat to choose your target.';
});

const selectableTargets = computed<string[]>(() => {
    if (!me.value) {
        return [];
    }
    if (!me.value.is_alive) {
        return canHunterShot.value
            ? otherAlivePlayers.value.map((player) => player.id)
            : [];
    }
    if (
        props.game.phase === 'night' &&
        nightActionType.value &&
        !nightActionSubmitted.value
    ) {
        return nightTargets.value.map((player) => player.id);
    }
    if (
        props.game.phase === 'day_voting' &&
        !nominationResult.value &&
        otherAlivePlayers.value.length > 0
    ) {
        return otherAlivePlayers.value.map((player) => player.id);
    }
    return [];
});

watch(
    selectableTargets,
    (ids) => emit('targets', ids),
    { immediate: true },
);

const selectedTarget = computed(() => {
    if (!props.selectedTargetId) {
        return null;
    }
    return (
        props.game.players.find(
            (player) => player.id === props.selectedTargetId,
        ) ?? null
    );
});

let mediaRecorder: MediaRecorder | null = null;
let mediaStream: MediaStream | null = null;
let audioChunks: Blob[] = [];

function stopTracks() {
    mediaStream?.getTracks().forEach((track) => track.stop());
    mediaStream = null;
}

function preferredMimeType(): string | undefined {
    if (typeof MediaRecorder === 'undefined') {
        return undefined;
    }
    const options = [
        'audio/webm;codecs=opus',
        'audio/webm',
        'audio/ogg;codecs=opus',
        'audio/mp4',
    ];
    return options.find((type) => MediaRecorder.isTypeSupported(type));
}

async function startRecording() {
    if (
        !canRecord.value ||
        recording.value ||
        voiceBusy.value ||
        props.disabled
    ) {
        return;
    }
    localError.value = '';
    window.dispatchEvent(new Event('werewolf:barge-in'));
    try {
        mediaStream = await navigator.mediaDevices.getUserMedia({
            audio: true,
        });
        const mimeType = preferredMimeType();
        mediaRecorder = new MediaRecorder(
            mediaStream,
            mimeType ? { mimeType } : undefined,
        );
        audioChunks = [];
        mediaRecorder.ondataavailable = (event) => {
            if (event.data.size > 0) {
                audioChunks.push(event.data);
            }
        };
        mediaRecorder.onstop = () => {
            const type = mediaRecorder?.mimeType || 'audio/webm';
            const blob = new Blob(audioChunks, { type });
            mediaRecorder = null;
            stopTracks();
            if (blob.size > 0) {
                uploadVoice(blob);
            }
        };
        mediaRecorder.start();
        recording.value = true;
    } catch {
        stopTracks();
        recording.value = false;
        localError.value =
            'Microphone unavailable. Check browser permission and try again.';
    }
}

function stopRecording() {
    if (!recording.value) {
        return;
    }
    recording.value = false;
    if (mediaRecorder && mediaRecorder.state !== 'inactive') {
        mediaRecorder.stop();
    }
}

function uploadVoice(blob: Blob) {
    const form = new FormData();
    const extension = blob.type.includes('ogg')
        ? 'ogg'
        : blob.type.includes('mp4')
          ? 'm4a'
          : 'webm';
    form.append('audio', blob, `speech.${extension}`);
    voiceBusy.value = true;
    router.post(routes.games.voice(props.game.id), form, {
        forceFormData: true,
        preserveScroll: true,
        onFinish: () => {
            voiceBusy.value = false;
        },
    });
}

onUnmounted(() => {
    stopRecording();
    stopTracks();
});

function post(payload: Record<string, string | boolean | undefined>) {
    if (busy.value || props.disabled) {
        return;
    }
    localError.value = '';
    busy.value = true;
    message.value = '';
    router.post(routes.games.action(props.game.id), payload, {
        preserveScroll: true,
        onFinish: () => {
            busy.value = false;
        },
    });
}

function speak() {
    post({ type: 'discussion', message: message.value });
}
function nominate() {
    if (!props.selectedTargetId) {
        return;
    }
    post({ type: 'nomination', target_id: props.selectedTargetId });
}
function secondNomination() {
    post({ type: 'second' });
}
function declineSecond() {
    post({ type: 'second', skip: true });
}
function giveDefense() {
    post({ type: 'defense', message: message.value });
}
function vote(value: 'yes' | 'no') {
    post({ type: 'vote', vote: value });
}
function submitNightAction() {
    if (!props.selectedTargetId) {
        return;
    }
    post({ type: 'night_action', target_id: props.selectedTargetId });
}
function giveDyingSpeech() {
    post({ type: 'dying_speech', message: message.value });
}
function hunterShot() {
    if (!props.selectedTargetId) {
        return;
    }
    post({ type: 'hunter_shot', target_id: props.selectedTargetId });
}
</script>

<template>
    <section
        v-if="me"
        class="pointer-events-auto mx-auto w-full max-w-[17rem] rounded-xl border border-amber-100/15 bg-[#11100e]/95 px-2.5 py-2 text-center shadow-[0_10px_30px_rgba(0,0,0,0.45)]"
        aria-label="Your actions"
    >
        <div
            class="mb-1.5 flex items-center justify-between gap-2 text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
        >
            <span>{{ phaseLabel(game.phase) }}</span>
            <span v-if="game.round > 0">Round {{ game.round }}</span>
        </div>

        <p
            v-if="actionError"
            class="mb-1.5 rounded border border-red-400/25 bg-red-950/20 px-2 py-1 text-[11px] text-red-200"
            role="alert"
        >
            {{ actionError }}
        </p>

        <p v-if="disabled" class="text-[11px] text-stone-500">
            Replay is open — exit replay to play.
        </p>

        <div v-else class="space-y-1.5">
            <template v-if="!me.is_alive">
                <p
                    v-if="!canDyingSpeech && !canHunterShot"
                    class="text-[11px] text-stone-400"
                >
                    You are out.
                </p>
                <template v-if="canDyingSpeech">
                    <p class="text-[11px] text-stone-400">
                        You are out — leave last words.
                    </p>
                    <div class="flex gap-1.5">
                        <input
                            v-model="message"
                            type="text"
                            maxlength="1000"
                            placeholder="Last words..."
                            class="min-w-0 flex-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-1.5 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                            @keyup.enter="giveDyingSpeech"
                        />
                        <button
                            type="button"
                            class="btn-brand-solid shrink-0 px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy || !message.trim()"
                            @click="giveDyingSpeech"
                        >
                            Send
                        </button>
                    </div>
                </template>
                <template v-if="canHunterShot">
                    <p class="text-[11px] font-medium text-stone-300">
                        {{
                            selectedTarget
                                ? `Shoot ${selectedTarget.name}?`
                                : 'Click a seat to shoot.'
                        }}
                    </p>
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                        :disabled="busy || !selectedTargetId"
                        @click="hunterShot"
                    >
                        Take the shot
                    </button>
                </template>
            </template>

            <template v-else-if="game.phase === 'night'">
                <template v-if="nightActionType && !nightActionSubmitted">
                    <p class="text-[11px] font-medium text-stone-200">
                        {{ nightPrompt }}
                    </p>
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                        :disabled="busy || !selectedTargetId"
                        @click="submitNightAction"
                    >
                        Submit night action
                    </button>
                </template>
                <p v-else class="text-[11px] text-stone-400">
                    {{
                        nightActionSubmitted
                            ? 'Night action submitted.'
                            : 'No night action — waiting for dawn.'
                    }}
                </p>
            </template>

            <template v-else-if="game.phase === 'day_discussion'">
                <div class="flex items-center gap-1.5">
                    <input
                        v-model="message"
                        type="text"
                        maxlength="1000"
                        placeholder="Say something..."
                        class="min-w-0 flex-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-1.5 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                        @keyup.enter="speak"
                    />
                    <button
                        v-if="canRecord"
                        type="button"
                        class="shrink-0 touch-none rounded-md border px-2 py-1.5 text-[10px] font-semibold transition select-none disabled:opacity-50"
                        :class="
                            recording
                                ? 'border-rose-300/60 bg-rose-400/15 text-rose-100'
                                : 'border-sky-300/35 bg-sky-400/10 text-sky-100 hover:bg-sky-400/20'
                        "
                        :disabled="busy || voiceBusy"
                        @pointerdown.prevent="startRecording"
                        @pointerup.prevent="stopRecording"
                        @pointerleave="stopRecording"
                        @pointercancel="stopRecording"
                    >
                        {{
                            voiceBusy
                                ? '…'
                                : recording
                                  ? 'Release'
                                  : 'Hold to talk'
                        }}
                    </button>
                </div>
                <div class="flex gap-1.5">
                    <button
                        type="button"
                        class="btn-brand-solid flex-1 justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                        :disabled="busy || !message.trim()"
                        @click="speak"
                    >
                        Speak
                    </button>
                    <button
                        type="button"
                        class="shrink-0 rounded-md border border-amber-100/15 bg-black/30 px-2.5 py-1.5 text-[11px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                        :disabled="busy"
                        @click="post({ type: 'discussion', pass: true })"
                    >
                        Pass
                    </button>
                </div>
            </template>

            <template v-else-if="game.phase === 'day_voting'">
                <template v-if="!nominationResult">
                    <p class="text-[11px] font-medium text-stone-200">
                        {{
                            selectedTarget
                                ? `Nominate ${selectedTarget.name}?`
                                : 'Click a seat to nominate.'
                        }}
                    </p>
                    <div class="flex gap-1.5">
                        <button
                            type="button"
                            class="btn-brand-solid flex-1 justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy || !selectedTargetId"
                            @click="nominate"
                        >
                            Nominate
                        </button>
                        <button
                            type="button"
                            class="shrink-0 rounded-md border border-amber-100/15 bg-black/30 px-2.5 py-1.5 text-[11px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                            :disabled="busy"
                            @click="post({ type: 'nomination', skip: true })"
                        >
                            Skip
                        </button>
                    </div>
                </template>

                <template v-else-if="!hasSecond">
                    <p class="text-[11px] text-stone-400">
                        {{
                            isNominator
                                ? `Waiting for someone to second ${accused?.name}.`
                                : `${accused?.name} has been nominated.`
                        }}
                    </p>
                    <div v-if="!isNominator" class="flex gap-1.5">
                        <button
                            type="button"
                            class="btn-brand-solid flex-1 justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy"
                            @click="secondNomination"
                        >
                            Second
                        </button>
                        <button
                            type="button"
                            class="shrink-0 rounded-md border border-amber-100/15 bg-black/30 px-2.5 py-1.5 text-[11px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                            :disabled="busy"
                            @click="declineSecond"
                        >
                            Decline
                        </button>
                    </div>
                </template>

                <template v-else-if="defenseCount < 2">
                    <p class="text-[11px] font-medium text-stone-200">
                        {{ accused?.name }} is on trial.
                    </p>
                    <div class="flex gap-1.5">
                        <input
                            v-model="message"
                            type="text"
                            maxlength="1000"
                            placeholder="Defense..."
                            class="min-w-0 flex-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-1.5 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                            @keyup.enter="giveDefense"
                        />
                        <button
                            type="button"
                            class="btn-brand-solid shrink-0 px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy || !message.trim()"
                            @click="giveDefense"
                        >
                            Defend
                        </button>
                    </div>
                </template>

                <template v-else-if="!myVote">
                    <p class="text-[11px] font-medium text-stone-200">
                        Vote on {{ accused?.name }}.
                    </p>
                    <div class="flex gap-1.5">
                        <button
                            type="button"
                            class="flex-1 rounded-md border border-emerald-300/40 bg-emerald-400/10 px-2 py-1.5 text-[11px] font-semibold text-emerald-100 transition hover:bg-emerald-400/20 disabled:opacity-50"
                            :disabled="busy"
                            @click="vote('yes')"
                        >
                            YES
                        </button>
                        <button
                            type="button"
                            class="flex-1 rounded-md border border-rose-300/40 bg-rose-400/10 px-2 py-1.5 text-[11px] font-semibold text-rose-100 transition hover:bg-rose-400/20 disabled:opacity-50"
                            :disabled="busy"
                            @click="vote('no')"
                        >
                            NO
                        </button>
                    </div>
                </template>

                <p v-else class="text-[11px] text-stone-400">
                    Vote submitted.
                </p>
            </template>

            <p v-else class="text-[11px] text-stone-400">
                Waiting for the next action.
            </p>
        </div>
    </section>
</template>
