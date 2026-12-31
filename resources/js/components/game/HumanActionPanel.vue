<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { computed, onUnmounted, ref } from 'vue';
import { roleMeta } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData, GameEventData, PlayerData } from '@/types';

const props = defineProps<{
    game: GameData;
    disabled?: boolean;
    voiceEnabled?: boolean;
}>();

const page = usePage();
const busy = ref(false);
const localError = ref('');
const recording = ref(false);
const voiceBusy = ref(false);
const message = ref('');
const targetId = ref('');
const voteReason = ref('');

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
const myRole = computed(() => (me.value?.role ? roleMeta(me.value.role) : null));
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

function post(payload: Record<string, string | boolean | undefined>) {
    if (busy.value || props.disabled) {
        return;
    }
    localError.value = '';
    busy.value = true;
    targetId.value = '';
    voteReason.value = '';
    message.value = '';
    router.post(routes.games.action(props.game.id), payload, {
        preserveScroll: true,
        onFinish: () => {
            busy.value = false;
        },
    });
}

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

function speak() {
    post({
        type: 'discussion',
        message: message.value,
    });
}

function nominate() {
    post({ type: 'nomination', target_id: targetId.value, message: message.value });
}

function secondNomination() {
    post({ type: 'second', message: message.value });
}

function declineSecond() {
    post({ type: 'second', skip: true });
}

function giveDefense() {
    post({ type: 'defense', message: message.value });
}

function vote(value: 'yes' | 'no') {
    post({ type: 'vote', vote: value, message: voteReason.value });
}

function submitNightAction() {
    post({ type: 'night_action', target_id: targetId.value });
}

function giveDyingSpeech() {
    post({ type: 'dying_speech', message: message.value });
}

function hunterShot() {
    post({ type: 'hunter_shot', target_id: targetId.value });
}
</script>

<template>
    <section
        v-if="me"
        class="shrink-0 rounded-xl border border-amber-100/15 bg-[#11100e] p-3"
        aria-label="Your actions"
    >
        <div class="flex items-center justify-between gap-2">
            <div>
                <p
                    class="text-[10px] font-medium tracking-[0.16em] text-stone-500 uppercase"
                >
                    You are
                </p>
                <p class="mt-0.5 text-sm font-semibold text-stone-100">
                    {{ me.name }}
                </p>
            </div>
            <span
                v-if="myRole"
                :class="[
                    'inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-[11px] font-medium ring-1 ring-amber-100/10',
                    myRole.bg,
                    myRole.teamColor,
                ]"
            >
                {{ myRole.mark }} · {{ myRole.label }}
            </span>
        </div>

        <p
            v-if="actionError"
            class="mt-2 rounded border border-red-400/25 bg-red-950/20 px-2 py-1.5 text-xs text-red-200"
            role="alert"
        >
            {{ actionError }}
        </p>

        <p
            v-if="disabled"
            class="mt-2 text-xs text-stone-500"
        >
            Replay is open — exit replay to play.
        </p>

        <div v-else class="mt-3 space-y-2.5">
            <template v-if="!me.is_alive">
                <p class="text-xs text-stone-400">
                    You are out. You can watch the rest of the game.
                </p>
                <template v-if="canDyingSpeech">
                    <textarea
                        v-model="message"
                        rows="2"
                        maxlength="1000"
                        placeholder="Last words to the village..."
                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-sm text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                    />
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center text-xs disabled:opacity-50"
                        :disabled="busy || !message.trim()"
                        @click="giveDyingSpeech"
                    >
                        Give last words
                    </button>
                </template>
                <template v-if="canHunterShot">
                    <p class="text-xs font-medium text-stone-300">
                        Hunter's revenge — shoot someone.
                    </p>
                    <div class="grid grid-cols-2 gap-1.5">
                        <button
                            v-for="player in otherAlivePlayers"
                            :key="player.id"
                            type="button"
                            class="rounded-md border px-2.5 py-1.5 text-left text-xs font-medium transition"
                            :class="
                                targetId === player.id
                                    ? 'border-amber-200/60 bg-amber-200/15 text-amber-50'
                                    : 'border-amber-100/15 bg-[#0f0e0c] text-stone-300 hover:border-amber-100/30 hover:text-stone-100'
                            "
                            @click="targetId = player.id"
                        >
                            {{ player.name }}
                        </button>
                    </div>
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center text-xs disabled:opacity-50"
                        :disabled="busy || !targetId"
                        @click="hunterShot"
                    >
                        Take the shot
                    </button>
                </template>
            </template>

            <template v-else-if="game.phase === 'night'">
                <template v-if="nightActionType && !nightActionSubmitted">
                    <p class="text-xs text-stone-300">
                        Choose your night target.
                    </p>
                    <div class="grid grid-cols-2 gap-1.5">
                        <button
                            v-for="player in nightTargets"
                            :key="player.id"
                            type="button"
                            class="rounded-md border px-2.5 py-1.5 text-left text-xs font-medium transition"
                            :class="
                                targetId === player.id
                                    ? 'border-amber-200/60 bg-amber-200/15 text-amber-50'
                                    : 'border-amber-100/15 bg-[#0f0e0c] text-stone-300 hover:border-amber-100/30 hover:text-stone-100'
                            "
                            @click="targetId = player.id"
                        >
                            {{ player.name }}
                        </button>
                    </div>
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center text-xs disabled:opacity-50"
                        :disabled="busy || !targetId"
                        @click="submitNightAction"
                    >
                        Submit night action
                    </button>
                </template>
                <p v-else class="text-xs text-stone-400">
                    {{
                        nightActionSubmitted
                            ? 'Night action submitted. Waiting for the night to resolve.'
                            : 'You have no night action. Waiting for dawn.'
                    }}
                </p>
            </template>

            <template v-else-if="game.phase === 'day_discussion'">
                <button
                    v-if="canRecord"
                    type="button"
                    class="w-full touch-none rounded-md border px-3 py-1.5 text-xs font-semibold transition select-none disabled:opacity-50"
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
                            ? 'Transcribing…'
                            : recording
                              ? 'Release to send voice'
                              : 'Hold to talk'
                    }}
                </button>
                <textarea
                    v-model="message"
                    rows="3"
                    maxlength="1000"
                    placeholder="Say something to the village..."
                    class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-sm text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                />
                <div class="flex gap-2">
                    <button
                        type="button"
                        class="btn-brand-solid flex-1 justify-center text-xs disabled:opacity-50"
                        :disabled="busy || !message.trim()"
                        @click="speak"
                    >
                        Speak
                    </button>
                    <button
                        type="button"
                        class="rounded-md border border-amber-100/15 px-3 py-1.5 text-xs font-medium text-stone-300 transition hover:bg-black/30 disabled:opacity-50"
                        :disabled="busy"
                        @click="post({ type: 'discussion', pass: true })"
                    >
                        Pass
                    </button>
                </div>
            </template>

            <template v-else-if="game.phase === 'day_voting'">
                <template v-if="!nominationResult">
                    <p class="text-xs text-stone-300">
                        Nominations are open — nominate someone for trial.
                    </p>
                    <div class="grid grid-cols-2 gap-1.5">
                        <button
                            v-for="player in otherAlivePlayers"
                            :key="player.id"
                            type="button"
                            class="rounded-md border px-2.5 py-1.5 text-left text-xs font-medium transition"
                            :class="
                                targetId === player.id
                                    ? 'border-amber-200/60 bg-amber-200/15 text-amber-50'
                                    : 'border-amber-100/15 bg-[#0f0e0c] text-stone-300 hover:border-amber-100/30 hover:text-stone-100'
                            "
                            @click="targetId = player.id"
                        >
                            {{ player.name }}
                        </button>
                    </div>
                    <input
                        v-model="message"
                        type="text"
                        maxlength="300"
                        placeholder="Reason (optional)"
                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                    />
                    <div class="flex gap-2">
                        <button
                            type="button"
                            class="btn-brand-solid flex-1 justify-center text-xs disabled:opacity-50"
                            :disabled="busy || !targetId"
                            @click="nominate"
                        >
                            Nominate
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-amber-100/15 px-3 py-1.5 text-xs font-medium text-stone-300 transition hover:bg-black/30 disabled:opacity-50"
                            :disabled="busy"
                            @click="post({ type: 'nomination', skip: true })"
                        >
                            Skip
                        </button>
                    </div>
                </template>

                <template v-else-if="!hasSecond">
                    <p v-if="isNominator" class="text-xs text-stone-400">
                        You nominated {{ accused?.name }}. Waiting for someone
                        else to second the nomination.
                    </p>
                    <template v-else>
                    <p class="text-xs text-stone-300">
                        {{ accused?.name }} is nominated for trial. Second it?
                    </p>
                    <input
                        v-model="message"
                        type="text"
                        maxlength="300"
                        placeholder="Reason (optional)"
                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                    />
                    <div class="flex gap-2">
                        <button
                            type="button"
                            class="btn-brand-solid flex-1 justify-center text-xs disabled:opacity-50"
                            :disabled="busy"
                            @click="secondNomination"
                        >
                            Second
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-amber-100/15 px-3 py-1.5 text-xs font-medium text-stone-300 transition hover:bg-black/30 disabled:opacity-50"
                            :disabled="busy"
                            @click="declineSecond"
                        >
                            Decline
                        </button>
                    </div>
                    </template>
                </template>

                <template v-else-if="defenseCount < 2">
                    <p class="text-xs text-stone-300">
                        {{ accused?.name }} is on trial. Defense / response:
                    </p>
                    <textarea
                        v-model="message"
                        rows="3"
                        maxlength="1000"
                        placeholder="Give your defense..."
                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-sm text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                    />
                    <button
                        type="button"
                        class="btn-brand-solid w-full justify-center text-xs disabled:opacity-50"
                        :disabled="busy || !message.trim()"
                        @click="giveDefense"
                    >
                        Submit defense
                    </button>
                </template>

                <template v-else-if="!myVote">
                    <p class="text-xs text-stone-300">
                        Vote on {{ accused?.name }}'s fate.
                    </p>
                    <input
                        v-model="voteReason"
                        type="text"
                        maxlength="300"
                        placeholder="Reason (optional)"
                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-xs text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                    />
                    <div class="flex gap-2">
                        <button
                            type="button"
                            class="flex-1 rounded-md border border-emerald-300/40 bg-emerald-400/10 px-3 py-1.5 text-xs font-semibold text-emerald-100 transition hover:bg-emerald-400/20 disabled:opacity-50"
                            :disabled="busy"
                            @click="vote('yes')"
                        >
                            YES — eliminate
                        </button>
                        <button
                            type="button"
                            class="flex-1 rounded-md border border-rose-300/40 bg-rose-400/10 px-3 py-1.5 text-xs font-semibold text-rose-100 transition hover:bg-rose-400/20 disabled:opacity-50"
                            :disabled="busy"
                            @click="vote('no')"
                        >
                            NO — spare
                        </button>
                    </div>
                </template>

                <p v-else class="text-xs text-stone-400">
                    Vote submitted. Waiting for the rest of the village.
                </p>
            </template>

            <template v-else-if="game.phase === 'dusk'">
                <p class="text-xs text-stone-400">
                    The village is resolving the day.
                </p>
            </template>
        </div>
    </section>
</template>
