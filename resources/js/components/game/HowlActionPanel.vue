<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { computed, onUnmounted, ref, watch } from 'vue';
import VoiceRoomControls from '@/components/game/VoiceRoomControls.vue';
import { roleMeta } from '@/lib/game';
import { routes } from '@/routes';
import type { HowlState } from '@/types';

const props = defineProps<{
    gameId: string;
    state: HowlState;
    viewerPlayerId?: string | null;
    isKeeper?: boolean;
    readonlyKeeper?: boolean;
    revealInfo?: boolean;
    selectedTargetId?: string | null;
    voiceEnabled?: boolean;
    keeperMode?: string;
    tableAudioMuted?: boolean;
}>();

const emit = defineEmits<{
    targets: [playerIds: string[]];
    updateState: [state: HowlState];
    clearTarget: [];
    toggleTableAudio: [];
}>();

const page = usePage();
const busy = ref(false);
const localError = ref('');
const message = ref('');
const defenseText = ref('');
const dayMode = ref<'discussion' | 'marksman'>('discussion');
const keeperTalk = ref('');
const keeperChargeStep = ref<'accuser' | 'accused' | null>(null);
const keeperAccuserId = ref('');
const recording = ref(false);
const voiceBusy = ref(false);

const me = computed(
    () =>
        props.state.players.find(
            (player) => player.id === props.viewerPlayerId,
        ) ?? null,
);
const living = computed(() =>
    props.state.players.filter((player) => player.alive),
);
const selectedTarget = computed(
    () =>
        props.state.players.find(
            (player) => player.id === props.selectedTargetId,
        ) ?? null,
);
const promptActor = computed(() =>
    props.state.players.find(
        (player) => player.id === props.state.current_prompt?.player_id,
    ),
);
const promptIsAI = computed(() => promptActor.value?.controller === 'ai');
const pendingHunterActor = computed(() =>
    props.state.players.find(
        (player) => player.id === props.state.pending_hunter_id,
    ),
);
const pendingHunterIsAI = computed(
    () => pendingHunterActor.value?.controller === 'ai',
);
const charge = computed(() => props.state.active_charge ?? null);
const myVote = computed(() => {
    if (!charge.value || !props.viewerPlayerId) {
        return null;
    }
    return charge.value.votes?.[props.viewerPlayerId] ?? null;
});
const requiredVotes = computed(
    () => Math.floor(living.value.length / 2) + 1,
);
const latestResult = computed(() => {
    const results = props.state.my_results ?? [];
    return results.length > 0 ? results[results.length - 1] : null;
});
const resultTargetName = computed(() => {
    if (!latestResult.value?.target_id) {
        return '';
    }
    return (
        props.state.players.find(
            (player) => player.id === latestResult.value?.target_id,
        )?.name ?? ''
    );
});
const allResults = computed(() =>
    [...(props.state.my_results ?? [])].reverse(),
);
const livingNeighbourNames = computed(() => {
    if (!me.value) {
        return [] as string[];
    }
    const sorted = [...props.state.players].sort(
        (a, b) => (a.order ?? 0) - (b.order ?? 0),
    );
    const index = sorted.findIndex((player) => player.id === me.value?.id);
    if (index < 0 || sorted.length < 3) {
        return [] as string[];
    }
    const names: string[] = [];
    for (let offset = 1; offset < sorted.length; offset++) {
        const candidate = sorted[(index - offset + sorted.length) % sorted.length];
        if (candidate.alive) {
            names.push(candidate.name);
            break;
        }
    }
    for (let offset = 1; offset < sorted.length; offset++) {
        const candidate = sorted[(index + offset) % sorted.length];
        if (candidate.alive && !names.includes(candidate.name)) {
            names.push(candidate.name);
            break;
        }
    }
    return names;
});
const latestDefense = computed(() => {
    if (!charge.value) {
        return null;
    }
    const events = props.state.events ?? [];
    for (let i = events.length - 1; i >= 0; i--) {
        const event = events[i];
        if (event.type === 'defense' && event.message) {
            return event.message;
        }
    }
    return null;
});
const amIAccused = computed(
    () =>
        !!charge.value &&
        !!me.value &&
        charge.value.accused_id === me.value.id,
);
const canDefend = computed(
    () => !!charge.value && !charge.value.defended && amIAccused.value,
);

const actionError = computed(() => {
    const errors = page.props.errors as Record<string, string> | undefined;
    return localError.value || errors?.action || errors?.voice || null;
});

const canRecord = computed(
    () =>
        !!props.voiceEnabled &&
        !!me.value &&
        (props.state.phase === 'day' || props.state.phase === 'dusk') &&
        typeof navigator !== 'undefined' &&
        !!navigator.mediaDevices?.getUserMedia &&
        typeof MediaRecorder !== 'undefined',
);
const canSpeak = computed(
    () =>
        !!me.value &&
        (props.state.phase === 'day' || props.state.phase === 'dusk'),
);
const canEndDay = computed(
    () =>
        !props.isKeeper &&
        props.keeperMode === 'ai' &&
        !!me.value &&
        me.value.alive &&
        props.state.phase === 'day' &&
        !charge.value &&
        !props.state.pending_hunter &&
        !props.state.pending_hunter_id,
);
const canPlayerCharge = computed(
    () =>
        !props.isKeeper &&
        !!me.value &&
        props.state.phase === 'day' &&
        !charge.value &&
        !props.state.banishment_used_today &&
        me.value.alive &&
        (me.value.charges_used_today ?? 0) === 0,
);
const chargeAccuserId = computed(() => charge.value?.accuser_id ?? '');
const chargeAccusedId = computed(() => charge.value?.accused_id ?? '');
const chargeAccuserName = computed(
    () =>
        props.state.players.find((player) => player.id === chargeAccuserId.value)
            ?.name ?? 'Someone',
);
const chargeAccusedName = computed(
    () =>
        props.state.players.find((player) => player.id === chargeAccusedId.value)
            ?.name ?? 'Someone',
);
const canPlayerVote = computed(
    () =>
        !props.isKeeper &&
        !!me.value &&
        !!charge.value &&
        !!charge.value.defended &&
        !myVote.value &&
        (me.value.alive || !me.value.final_vote_used),
);
const canMarksmanShot = computed(
    () =>
        !props.isKeeper &&
        !!me.value &&
        props.state.phase === 'day' &&
        me.value.role === 'marksman' &&
        !me.value.marksman_used &&
        me.value.alive &&
        !props.state.pending_hunter_id &&
        !props.state.pending_hunter,
);
const canKeeperCharge = computed(
    () =>
        props.isKeeper &&
        props.state.phase === 'day' &&
        !charge.value &&
        !props.state.pending_hunter &&
        !props.state.pending_hunter_id,
);
const eligibleVoters = computed(() => {
    if (!charge.value) {
        return [];
    }
    return props.state.players.filter((player) => {
        if (charge.value?.votes?.[player.id]) {
            return false;
        }
        return player.alive || !player.final_vote_used;
    });
});

const targetableIds = computed<string[]>(() => {
    if (props.isKeeper) {
        if (props.state.phase === 'day' && charge.value) {
            return eligibleVoters.value.map((player) => player.id);
        }
        if (props.state.phase === 'day' && keeperChargeStep.value) {
            return living.value
                .filter((player) =>
                    keeperChargeStep.value === 'accused'
                        ? player.id !== keeperAccuserId.value
                        : true,
                )
                .map((player) => player.id);
        }
        return [];
    }
    if (
        props.state.phase === 'night' &&
        props.state.my_prompt &&
        me.value
    ) {
        return props.state.my_prompt.target_ids ?? [];
    }
    if (
        props.state.pending_hunter_id &&
        props.state.pending_hunter_id === props.viewerPlayerId
    ) {
        return living.value
            .filter((player) => player.id !== props.viewerPlayerId)
            .map((player) => player.id);
    }
    if (
        props.state.phase === 'day' &&
        !charge.value &&
        me.value &&
        !props.state.pending_hunter &&
        !props.state.pending_hunter_id &&
        dayMode.value === 'marksman' &&
        canMarksmanShot.value
    ) {
        return living.value
            .filter((player) => player.id !== me.value?.id)
            .map((player) => player.id);
    }
    return [];
});

watch(
    targetableIds,
    (ids) => emit('targets', ids),
    { immediate: true },
);
watch(
    () => props.state.active_charge,
    (active) => {
        if (active) {
            keeperChargeStep.value = null;
            keeperAccuserId.value = '';
            dayMode.value = 'discussion';
            emit('clearTarget');
        } else if (props.state.phase === 'day') {
            defenseText.value = '';
        }
    },
);
watch(
    () => props.state.phase,
    () => {
        keeperChargeStep.value = null;
        keeperAccuserId.value = '';
        dayMode.value = 'discussion';
        defenseText.value = '';
        emit('clearTarget');
    },
);
watch(
    () => props.state.current_prompt?.player_id,
    () => {
        // target list changes are emitted by targetableIds watcher
    },
);

function displayRole(role?: string): string {
    if (!role) {
        return 'Unknown';
    }
    return (
        roleMeta(role)?.label ??
        role.replaceAll('_', ' ').replace(/\b\w/g, (char) => char.toUpperCase())
    );
}

function phaseText(phase: string): string {
    switch (phase) {
        case 'night':
            return 'Night';
        case 'dawn':
            return 'Dawn';
        case 'day':
            return 'Day';
        case 'dusk':
            return 'Dusk';
        case 'game_over':
            return 'Game over';
        default:
            return phase.replaceAll('_', ' ');
    }
}

function winnerText(winner?: string): string {
    if (winner === 'pack') {
        return 'The Pack wins';
    }
    if (winner === 'village') {
        return 'The Village wins';
    }
    return winner ? `${winner} wins` : '';
}

function csrfToken(): string {
    return (
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')
            ?.content ?? ''
    );
}

async function keeperAction(payload: Record<string, unknown>): Promise<boolean> {
    if (busy.value || props.readonlyKeeper) {
        return false;
    }
    busy.value = true;
    localError.value = '';
    try {
        const response = await fetch(
            `/api/games/${props.gameId}/keeper/actions`,
            {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-CSRF-TOKEN': csrfToken(),
                },
                body: JSON.stringify(payload),
            },
        );
        const data = await response.json().catch(() => null);
        if (!response.ok) {
            localError.value =
                data?.errors?.keeper?.[0] ??
                data?.errors?.vote?.[0] ??
                data?.errors?.type?.[0] ??
                'Keeper action failed.';
            return false;
        }
        if (data?.state) {
            emit('updateState', data.state as HowlState);
        }
        emit('clearTarget');
        if (payload.type === 'keeper_say') {
            keeperTalk.value = '';
        }
        return true;
    } catch {
        localError.value = 'Keeper action failed.';
        return false;
    } finally {
        busy.value = false;
    }
}

function playerAction(
    payload: Record<string, string | boolean | undefined>,
    onSuccess?: () => void,
) {
    if (busy.value) {
        return;
    }
    busy.value = true;
    localError.value = '';
    const isSpeech = payload.type === 'discussion' || payload.type === 'speak';
    router.post(routes.games.action(props.gameId), payload, {
        preserveScroll: true,
        onSuccess: () => {
            emit('clearTarget');
            if (isSpeech) {
                message.value = '';
            }
            onSuccess?.();
        },
        onFinish: () => {
            busy.value = false;
        },
    });
}

function submitNightAction() {
    if (!selectedTarget.value || !props.state.my_prompt) {
        return;
    }
    playerAction({
        type: 'night_action',
        target_id: selectedTarget.value.id,
    });
}
function skipNightAction() {
    playerAction({ type: 'night_action', skip: true });
}
function submitHunterShot() {
    if (!selectedTarget.value) {
        return;
    }
    playerAction({
        type: 'hunter_shot',
        target_id: selectedTarget.value.id,
    });
}
function speak() {
    if (!message.value.trim()) {
        return;
    }
    playerAction({ type: 'discussion', message: message.value });
}
function endDay() {
    dayMode.value = 'discussion';
    playerAction({ type: 'end_day' });
}
function startMarksmanMode() {
    if (!canMarksmanShot.value) {
        return;
    }
    dayMode.value = dayMode.value === 'marksman' ? 'discussion' : 'marksman';
    emit('clearTarget');
}
function cancelDayMode() {
    dayMode.value = 'discussion';
    emit('clearTarget');
}
function defend() {
    if (!defenseText.value.trim()) {
        return;
    }
    playerAction(
        { type: 'defend', message: defenseText.value },
        () => {
            defenseText.value = '';
        },
    );
}
function skipDefense() {
    playerAction({ type: 'skip_defense' });
}
function castVote(vote: 'yes' | 'no') {
    playerAction({ type: 'cast_vote', vote });
}
function submitMarksmanShot() {
    if (!selectedTarget.value) {
        return;
    }
    playerAction(
        {
            type: 'marksman_shot',
            target_id: selectedTarget.value.id,
        },
        () => {
            dayMode.value = 'discussion';
        },
    );
}




function keeperCastVote(vote: 'yes' | 'no') {
    if (!selectedTarget.value) {
        return;
    }
    void keeperAction({
        type: 'cast_vote',
        voter_id: selectedTarget.value.id,
        vote,
    });
}
function startKeeperCharge() {
    keeperChargeStep.value = 'accuser';
    keeperAccuserId.value = '';
    emit('clearTarget');
}
function keeperNextChargeStep() {
    if (!selectedTarget.value || !selectedTarget.value.alive) {
        return;
    }
    keeperAccuserId.value = selectedTarget.value.id;
    keeperChargeStep.value = 'accused';
    emit('clearTarget');
}
async function keeperOpenChargeFromStep() {
    if (!selectedTarget.value || !keeperAccuserId.value) {
        return;
    }
    const ok = await keeperAction({
        type: 'open_charge',
        accuser_id: keeperAccuserId.value,
        accused_id: selectedTarget.value.id,
    });
    if (ok) {
        keeperChargeStep.value = null;
        keeperAccuserId.value = '';
    }
}
function cancelKeeperCharge() {
    keeperChargeStep.value = null;
    keeperAccuserId.value = '';
    emit('clearTarget');
}
function keeperSay() {
    if (!keeperTalk.value.trim()) {
        return;
    }
    void keeperAction({ type: 'keeper_say', text: keeperTalk.value });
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
    if (!canRecord.value || recording.value || voiceBusy.value || busy.value) {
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
    router.post(routes.games.voice(props.gameId), form, {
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

const keeperWakeLog = computed(() => {
    if (props.readonlyKeeper && props.revealInfo === false) {
        return [];
    }
    const events = (props.state.keeper_events ?? [])
        .filter(
            (event) =>
                event.night === props.state.night &&
                (event.type === 'keeper_action' ||
                    event.type === 'keeper_effect') &&
                event.message,
        )
        .slice(-3);
    return events.map((event) => {
        let message = event.message ?? '';
        if (event.type === 'keeper_action' && event.actor_id) {
            const result = (props.state.my_results ?? []).find(
                (entry) =>
                    entry.player_id === event.actor_id &&
                    entry.night === event.night,
            );
            if (result?.label && !message.includes(result.label)) {
                message = `${message} Result: ${result.label}${result.false ? ' (false result)' : ''}.`;
            }
        }
        return { sequence: event.sequence, message };
    });
});

const keeperAccuserName = computed(
    () =>
        props.state.players.find(
            (player) => player.id === keeperAccuserId.value,
        )?.name ?? '',
);
</script>

<template>
    <section
        class="pointer-events-auto mx-auto w-full max-w-3xl rounded-xl border border-white/15 bg-[#11100e]/95 px-3 py-2.5 text-center shadow-[0_10px_30px_rgba(0,0,0,0.45)]"
        aria-label="Your actions"
    >
        <div
            class="mb-1.5 flex items-center justify-between gap-2 text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase"
        >
            <span>
                {{ isKeeper ? 'Keeper' : readonlyKeeper ? 'Keeper (read-only)' : 'Your table' }} · {{ phaseText(state.phase) }}
            </span>
            <span class="inline-flex items-center gap-1.5">
                <span>Night {{ state.night }} · Day {{ state.day }}</span>
                <button
                    v-if="tableAudioMuted !== undefined"
                    type="button"
                    class="rounded border border-white/10 bg-black/30 px-1 py-0.5 text-[9px] leading-none text-gray-300 hover:text-white"
                    :title="tableAudioMuted ? 'Unmute table narration' : 'Mute table narration'"
                    :aria-label="tableAudioMuted ? 'Unmute table narration' : 'Mute table narration'"
                    @click="emit('toggleTableAudio')"
                >
                    {{ tableAudioMuted ? 'Muted' : 'Audio' }}
                </button>
            </span>
        </div>

        <p
            v-if="actionError"
            class="mb-1.5 rounded border border-red-400/25 bg-red-950/20 px-2 py-1 text-[11px] text-red-200"
            role="alert"
        >
            {{ actionError }}
        </p>

        <div v-if="me && !isKeeper" class="mb-1.5 flex flex-wrap items-center justify-center gap-1.5 text-[10px]">
            <span class="rounded-sm border border-white/15 bg-black/30 px-1.5 py-0.5 font-medium text-gray-200">
                You are {{ displayRole(me.role) }}
            </span>
            <span v-if="!me.alive" class="text-red-200/80">
                Out<template v-if="state.status !== 'finished'">
                    · {{ me.final_vote_used ? 'Final Vote spent' : 'Final Vote ready' }}
                </template>
            </span>
        </div>

        <div
            v-if="!isKeeper && !readonlyKeeper && allResults.length"
            class="mb-2 rounded-lg border border-sky-300/30 bg-sky-950/35 px-2.5 py-2 text-left text-sky-50"
        >
            <p class="text-[9px] font-semibold tracking-[0.16em] text-sky-200/80 uppercase">
                Your private result
            </p>
            <div
                v-for="(result, index) in allResults"
                :key="`${result.night}-${result.kind}-${index}`"
                :class="index === 0 ? 'mt-1' : 'mt-1 border-t border-sky-300/10 pt-1'"
            >
                <p class="text-[11px] font-semibold text-sky-50">
                    Night {{ result.night }}: {{ result.label }}
                </p>
                <p
                    v-if="index === 0 && resultTargetName"
                    class="text-[10px] text-sky-200/75"
                >
                    Target: {{ resultTargetName }}
                </p>
                <p
                    v-else-if="
                        index === 0 &&
                        result.kind === 'seer' &&
                        !result.target_id &&
                        livingNeighbourNames.length
                    "
                    class="text-[10px] text-sky-200/75"
                >
                    Living neighbours: {{ livingNeighbourNames.join(' and ') }}
                </p>
            </div>
        </div>

        <!-- Keeper controls -->
        <template v-if="isKeeper || readonlyKeeper">
            <p
                v-if="readonlyKeeper"
                class="mb-2 rounded-md border border-white/10 bg-black/25 px-2 py-1 text-[10px] text-gray-400"
            >
                Read-only Keeper view — you are spectating.
            </p>
            <fieldset
                :disabled="readonlyKeeper"
                class="m-0 min-w-0 border-0 p-0 [&_button:disabled]:cursor-default [&_button:disabled]:opacity-60"
            >
            <div
                v-if="keeperWakeLog.length"
                class="mb-2 rounded-lg border border-white/10 bg-black/25 px-2.5 py-2 text-left text-[10px] text-gray-300"
            >
                <p class="text-[9px] font-semibold tracking-[0.16em] text-gray-500 uppercase">
                    Keeper wake log · Night {{ state.night }}
                </p>
                <p
                    v-for="entry in keeperWakeLog"
                    :key="entry.sequence"
                    class="mt-0.5 text-gray-200"
                >
                    {{ entry.message }}
                </p>
            </div>
            <template v-if="state.phase === 'night'">
                <p
                    v-if="readonlyKeeper && revealInfo === false"
                    class="text-[11px] text-gray-400"
                >
                    Night actions are private. Reveal roles & info to watch the Keeper wakes and selections.
                </p>
                <template v-else-if="state.current_prompt">
                    <p class="text-[9px] font-medium tracking-[0.14em] text-gray-500 uppercase">
                        Wake {{ (state.night_prompt_index ?? 0) + 1 }} of {{ state.night_prompts?.length ?? 1 }}
                    </p>
                    <p class="text-[11px] font-medium text-gray-100">
                        {{ state.current_prompt.player_name }} wakes as
                        {{ displayRole(state.current_prompt.role) }}
                    </p>
                    <template v-if="promptIsAI">
                        <p class="mt-1 text-[10px] text-gray-400">
                            The seat chooses its own target. Wake them and watch.
                        </p>
                        <button
                            type="button"
                            class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'resolve_ai_prompt' })"
                        >
                            Wake {{ state.current_prompt.player_name }}
                        </button>
                    </template>
                    <p v-else class="mt-1.5 text-[10px] text-accent-cyan">
                        Waiting for {{ state.current_prompt.player_name }} to submit their action…
                    </p>
                </template>
                <button
                    v-else-if="!(readonlyKeeper && revealInfo === false)"
                    type="button"
                    class="btn-brand-solid w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                    :disabled="busy"
                    @click="keeperAction({ type: 'resolve_night' })"
                >
                    Resolve night
                </button>
            </template>

            <template v-else-if="state.phase === 'dawn'">
                <template v-if="state.pending_hunter_id">
                    <p class="text-[11px] font-medium text-gray-200">
                        Dying shot pending —
                        {{ pendingHunterActor?.name }}
                    </p>
                    <template v-if="pendingHunterIsAI">
                        <p class="mt-1 text-[10px] text-gray-400">
                            The seat chooses its own target. Let the shot play out.
                        </p>
                        <button
                            type="button"
                            class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'resolve_ai_hunter' })"
                        >
                            Continue dying shot
                        </button>
                    </template>
                    <p v-else class="mt-1.5 text-[10px] text-accent-cyan">
                        Waiting for {{ pendingHunterActor?.name }} to shoot…
                    </p>
                </template>
                <button
                    v-else
                    type="button"
                    class="btn-brand-solid w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                    :disabled="busy"
                    @click="keeperAction({ type: 'start_day' })"
                >
                    Start day
                </button>
            </template>

            <template v-else-if="state.phase === 'day'">
                <template v-if="state.pending_hunter_id">
                    <p class="text-[11px] font-medium text-gray-200">
                        Dying shot pending —
                        {{ pendingHunterActor?.name }}
                    </p>
                    <template v-if="pendingHunterIsAI">
                        <p class="mt-1 text-[10px] text-gray-400">
                            The seat chooses its own target. Let the shot play out.
                        </p>
                        <button
                            type="button"
                            class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'resolve_ai_hunter' })"
                        >
                            Continue dying shot
                        </button>
                    </template>
                    <p v-else class="mt-1.5 text-[10px] text-accent-cyan">
                        Waiting for {{ pendingHunterActor?.name }} to shoot…
                    </p>
                </template>

                <template v-else-if="charge">
                    <p class="text-[11px] font-medium text-gray-100">
                        {{ state.players.find((p) => p.id === charge?.accuser_id)?.name }}
                        charged
                        {{ state.players.find((p) => p.id === charge?.accused_id)?.name }}
                    </p>
                    <template v-if="!charge.defended">
                        <p class="mt-0.5 text-[10px] text-amber-100/80">
                            Waiting for {{ chargeAccusedName }} to defend themselves.
                        </p>
                        <button
                            type="button"
                            class="mt-1.5 w-full rounded-md border border-white/20 bg-black/30 px-2 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50 disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'skip_defense', player_id: charge.accused_id })"
                        >
                            Skip defense
                        </button>
                    </template>
                    <template v-else>
                    <blockquote
                        v-if="latestDefense"
                        class="mb-1.5 line-clamp-3 rounded border-l-2 border-amber-300/50 bg-black/20 px-2 py-1.5 text-left text-[10px] text-gray-300 italic"
                    >
                        “{{ latestDefense }}”
                    </blockquote>
                    <p class="mt-0.5 text-[10px] text-gray-400">
                        {{ Object.keys(charge.votes ?? {}).length }} vote(s) ·
                        {{ requiredVotes }} needed to banish
                    </p>
                    <div class="mt-1.5 rounded-lg border border-white/10 bg-black/20 px-2 py-1.5 text-left text-[10px] text-gray-300">
                        <div
                            v-for="player in state.players"
                            :key="player.id"
                            class="flex items-center justify-between gap-2 py-0.5"
                        >
                            <span :class="player.alive ? '' : 'text-gray-500'">
                                {{ player.name }}{{ player.alive ? '' : ' (out)' }}
                            </span>
                            <span
                                v-if="charge?.votes?.[player.id]"
                                :class="
                                    charge.votes[player.id].yes
                                        ? 'font-semibold text-emerald-300'
                                        : 'font-semibold text-rose-300'
                                "
                            >
                                {{ charge.votes[player.id].yes ? 'YES' : 'NO' }}
                                <template v-if="charge.votes[player.id].token_spent">
                                    · final
                                </template>
                            </span>
                            <span v-else class="text-gray-600">—</span>
                        </div>
                    </div>
                    <p class="mt-1.5 text-[10px] text-gray-300">
                        {{
                            selectedTarget
                                ? `Vote as ${selectedTarget.name}?`
                                : 'Click a voter seat, then cast their vote.'
                        }}
                    </p>
                    <div class="mt-1.5 grid grid-cols-2 gap-1">
                        <button
                            type="button"
                            class="rounded-md border border-emerald-300/40 bg-emerald-400/10 px-2 py-1 text-[10px] font-semibold text-emerald-100 hover:bg-emerald-400/20 disabled:opacity-50"
                            :disabled="busy || !selectedTarget"
                            @click="keeperCastVote('yes')"
                        >
                            YES
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-rose-300/40 bg-rose-400/10 px-2 py-1 text-[10px] font-semibold text-rose-100 hover:bg-rose-400/20 disabled:opacity-50"
                            :disabled="busy || !selectedTarget"
                            @click="keeperCastVote('no')"
                        >
                            NO
                        </button>
                    </div>
                    <button
                        type="button"
                        class="mt-1.5 w-full rounded-md border border-white/20 bg-black/30 px-2 py-1 text-[10px] font-medium text-gray-200 hover:bg-black/50 disabled:opacity-50"
                        :disabled="busy"
                        @click="keeperAction({ type: 'resolve_charge' })"
                    >
                        Resolve charge
                    </button>
                    </template>
                </template>

                <template v-else-if="!canKeeperCharge">
                    <p class="text-[10px] text-gray-500">
                        Resolve the pending shot before charges.
                    </p>
                </template>

                <template v-else-if="keeperChargeStep === 'accuser'">
                    <p class="text-[11px] font-medium text-gray-200">
                        {{
                            selectedTarget && selectedTarget.alive
                                ? `Accuser: ${selectedTarget.name}?`
                                : 'Click a living seat to choose the accuser.'
                        }}
                    </p>
                    <div class="mt-1.5 flex justify-center gap-1.5">
                        <button
                            type="button"
                            class="btn-brand-solid px-2.5 py-1 text-[10px] disabled:opacity-50"
                            :disabled="busy || !selectedTarget || !selectedTarget.alive"
                            @click="keeperNextChargeStep"
                        >
                            Next
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] text-gray-300 hover:bg-black/50"
                            @click="cancelKeeperCharge"
                        >
                            Cancel
                        </button>
                    </div>
                </template>

                <template v-else-if="keeperChargeStep === 'accused'">
                    <p class="text-[11px] font-medium text-gray-200">
                        {{ keeperAccuserName }} charges
                        {{
                            selectedTarget
                                ? selectedTarget.name
                                : 'someone — click a living seat.'
                        }}
                    </p>
                    <div class="mt-1.5 flex justify-center gap-1.5">
                        <button
                            type="button"
                            class="btn-brand-solid px-2.5 py-1 text-[10px] disabled:opacity-50"
                            :disabled="
                                busy ||
                                !selectedTarget ||
                                !selectedTarget.alive ||
                                selectedTarget.id === keeperAccuserId
                            "
                            @click="keeperOpenChargeFromStep"
                        >
                            Open charge
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] text-gray-300 hover:bg-black/50"
                            @click="cancelKeeperCharge"
                        >
                            Cancel
                        </button>
                    </div>
                </template>

                <template v-else>
                    <div class="flex justify-center gap-1.5">
                        <button
                            type="button"
                            class="rounded-md border border-sky-300/30 bg-sky-400/10 px-2.5 py-1 text-[10px] font-medium text-sky-100 hover:bg-sky-400/20 disabled:opacity-50"
                            :disabled="busy || !living.length"
                            @click="startKeeperCharge"
                        >
                            Charge someone
                        </button>
                        <button
                            type="button"
                            class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50 disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'end_day' })"
                        >
                            End day
                        </button>
                    </div>
                </template>
            </template>

            <template v-else-if="state.phase === 'dusk'">
                <template v-if="state.pending_hunter_id">
                    <p class="text-[11px] font-medium text-gray-200">
                        Dying shot pending —
                        {{ pendingHunterActor?.name }}
                    </p>
                    <template v-if="pendingHunterIsAI">
                        <p class="mt-1 text-[10px] text-gray-400">
                            The seat chooses its own target. Let the shot play out.
                        </p>
                        <button
                            type="button"
                            class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                            :disabled="busy"
                            @click="keeperAction({ type: 'resolve_ai_hunter' })"
                        >
                            Continue dying shot
                        </button>
                    </template>
                    <p v-else class="mt-1.5 text-[10px] text-accent-cyan">
                        Waiting for {{ pendingHunterActor?.name }} to shoot…
                    </p>
                </template>
                <button
                    v-else
                    type="button"
                    class="btn-brand-solid w-full justify-center px-2.5 py-1.5 text-[11px] disabled:opacity-50"
                    :disabled="busy"
                    @click="keeperAction({ type: 'end_day' })"
                >
                    End day → next night
                </button>
            </template>

            <template v-else>
                <p class="text-[11px] text-gray-400">
                    Game over<span v-if="state.winner"> · {{ winnerText(state.winner) }}</span>
                </p>
            </template>

            <div
                v-if="state.status !== 'finished'"
                class="mt-2 flex gap-1.5 border-t border-white/10 pt-2"
            >
                <input
                    v-model="keeperTalk"
                    type="text"
                    maxlength="1000"
                    placeholder="Keeper announcement..."
                    class="min-w-0 flex-1 rounded-md border border-white/15 bg-[#0f0e0c] px-2 py-1 text-[11px] text-gray-100 placeholder:text-gray-600 focus:border-accent-cyan/50 focus:outline-none"
                    @keyup.enter="keeperSay"
                />
                <button
                    type="button"
                    class="btn-brand-solid shrink-0 px-2.5 py-1 text-[10px] disabled:opacity-50"
                    :disabled="busy || !keeperTalk.trim()"
                    @click="keeperSay"
                >
                    Say
                </button>
            </div>
            </fieldset>
        </template>

        <!-- Player controls -->
        <template v-else-if="me">
            <template v-if="state.phase === 'night'">
                <template v-if="state.my_prompt">
                    <p class="text-[11px] font-medium text-gray-100">
                        {{ state.my_prompt.prompt }}
                    </p>
                    <p
                        v-if="(state.my_prompt.target_ids ?? []).length > 0"
                        class="mt-1 text-[10px] text-gray-300"
                    >
                        {{
                            selectedTarget
                                ? `Target: ${selectedTarget.name}?`
                                : 'Click a seat to choose.'
                        }}
                    </p>
                    <p
                        v-else
                        class="mt-1 text-[10px] text-gray-400"
                    >
                        No target to choose — continue when ready.
                    </p>
                    <div class="mt-1.5 flex justify-center gap-1.5">
                        <button
                            v-if="(state.my_prompt.target_ids ?? []).length > 0"
                            type="button"
                            class="btn-brand-solid px-2.5 py-1 text-[10px] disabled:opacity-50"
                            :disabled="busy || !selectedTarget"
                            @click="submitNightAction"
                        >
                            Confirm night action
                        </button>
                        <button
                            v-if="state.my_prompt.can_skip"
                            type="button"
                            :class="
                                (state.my_prompt.target_ids ?? []).length > 0
                                    ? 'rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50 disabled:opacity-50'
                                    : 'btn-brand-solid px-2.5 py-1 text-[10px] disabled:opacity-50'
                            "
                            :disabled="busy"
                            @click="skipNightAction"
                        >
                            {{
                                (state.my_prompt.target_ids ?? []).length > 0
                                    ? 'Skip'
                                    : 'Continue'
                            }}
                        </button>
                    </div>
                </template>
                <p v-else class="text-[11px] text-gray-400">
                    {{ keeperMode === 'ai' ? 'The table is taking its turn…' : 'Night falls — waiting for your wake or dawn.' }}
                </p>
            </template>

            <template v-else-if="state.phase === 'dawn' || state.phase === 'dusk'">
                <template v-if="state.pending_hunter_id === viewerPlayerId">
                    <p class="text-[11px] font-medium text-gray-100">
                        You have a dying shot. Choose a living target.
                    </p>
                    <p class="mt-1 text-[10px] text-gray-300">
                        {{
                            selectedTarget
                                ? `Shoot ${selectedTarget.name}?`
                                : 'Click a seat to choose.'
                        }}
                    </p>
                    <button
                        type="button"
                        class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[10px] disabled:opacity-50"
                        :disabled="busy || !selectedTarget"
                        @click="submitHunterShot"
                    >
                        Take the shot
                    </button>
                </template>
                <p v-else-if="state.pending_hunter" class="text-[11px] text-gray-400">
                    A dying shot is being resolved.
                </p>
                <p v-else class="text-[11px] text-gray-400">
                    Waiting for the next phase.
                </p>
            </template>

            <template v-else-if="state.phase === 'day'">
                <template v-if="state.pending_hunter_id === viewerPlayerId">
                    <p class="text-[11px] font-medium text-gray-100">
                        You have a dying shot. Choose a living target.
                    </p>
                    <p class="mt-1 text-[10px] text-gray-300">
                        {{
                            selectedTarget
                                ? `Shoot ${selectedTarget.name}?`
                                : 'Click a seat to choose.'
                        }}
                    </p>
                    <button
                        type="button"
                        class="btn-brand-solid mt-1.5 w-full justify-center px-2.5 py-1.5 text-[10px] disabled:opacity-50"
                        :disabled="busy || !selectedTarget"
                        @click="submitHunterShot"
                    >
                        Take the shot
                    </button>
                </template>
                <template v-else-if="state.pending_hunter_id">
                    <p class="text-[11px] text-gray-400">
                        A dying shot is being resolved.
                    </p>
                </template>
                <template v-else-if="charge">
                    <p class="text-[11px] font-medium text-gray-100">
                        {{ chargeAccuserName }} charged {{ chargeAccusedName }}
                    </p>

                    <template v-if="!charge.defended">
                        <div
                            v-if="canDefend"
                            class="mt-1.5 rounded-lg border border-amber-300/25 bg-amber-950/20 p-2 text-left"
                        >
                            <p class="text-[11px] font-medium text-amber-100">
                                You have been charged. Make your defense before the vote.
                            </p>
                            <input
                                v-model="defenseText"
                                type="text"
                                maxlength="1000"
                                placeholder="Your defense..."
                                class="mt-1.5 w-full rounded-md border border-white/15 bg-[#0f0e0c] px-2 py-1 text-[11px] text-gray-100 placeholder:text-gray-600 focus:border-accent-cyan/50 focus:outline-none"
                                @keyup.enter="defend"
                            />
                            <div class="mt-1.5 flex gap-1.5">
                                <button
                                    type="button"
                                    class="btn-brand-solid flex-1 justify-center px-2.5 py-1 text-[10px] disabled:opacity-50"
                                    :disabled="busy || !defenseText.trim()"
                                    @click="defend"
                                >
                                    Give defense
                                </button>
                                <button
                                    type="button"
                                    class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50 disabled:opacity-50"
                                    :disabled="busy"
                                    @click="skipDefense"
                                >
                                    Pass
                                </button>
                            </div>
                        </div>
                        <p v-else class="mt-1.5 text-[10px] text-amber-100/80">
                            Waiting for {{ chargeAccusedName }} to defend themselves…
                        </p>
                    </template>

                    <template v-else>
                        <blockquote
                            v-if="latestDefense"
                            class="mt-1.5 line-clamp-3 rounded border-l-2 border-amber-300/50 bg-black/20 px-2 py-1.5 text-left text-[10px] text-gray-300 italic"
                        >
                            “{{ latestDefense }}”
                        </blockquote>
                        <p class="mt-1 text-[10px] text-gray-400">
                            {{ Object.keys(charge.votes ?? {}).length }} vote(s) ·
                            {{ requiredVotes }} yes needed
                        </p>
                        <template v-if="myVote">
                            <p
                                class="mt-1.5 text-[10px] font-medium"
                                :class="
                                    myVote.yes
                                        ? 'text-emerald-200'
                                        : 'text-rose-200'
                                "
                            >
                                You voted {{ myVote.yes ? 'YES' : 'NO' }}.
                                <template v-if="myVote.token_spent">
                                    Final Vote spent.
                                </template>
                            </p>
                        </template>
                        <div
                            v-else-if="canPlayerVote"
                            class="mt-1.5 flex flex-wrap items-center justify-center gap-1.5"
                        >
                            <p class="text-[10px] text-gray-300">
                                Vote on {{ chargeAccusedName }}:
                                <template v-if="!me.alive"> Final Vote ·</template>
                            </p>
                            <button
                                type="button"
                                class="rounded-md border border-emerald-300/40 bg-emerald-400/10 px-3 py-1 text-[10px] font-semibold text-emerald-100 hover:bg-emerald-400/20 disabled:opacity-50"
                                :disabled="busy"
                                @click="castVote('yes')"
                            >
                                YES
                            </button>
                            <button
                                type="button"
                                class="rounded-md border border-rose-300/40 bg-rose-400/10 px-3 py-1 text-[10px] font-semibold text-rose-100 hover:bg-rose-400/20 disabled:opacity-50"
                                :disabled="busy"
                                @click="castVote('no')"
                            >
                                NO
                            </button>
                        </div>
                        <p
                            v-else-if="!me.alive"
                            class="mt-1.5 text-[10px] text-gray-500"
                        >
                            You are out and have already spent your Final Vote.
                        </p>
                    </template>
                </template>

                <template v-else>
                    <div class="rounded-lg border border-white/10 bg-black/20 p-2 text-left">
                        <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
                            <p class="text-[10px] font-semibold tracking-[0.14em] text-accent-gold uppercase">
                                Day discussion
                            </p>
                            <p class="text-[10px] text-gray-400">
                                Talk it out — no timer, no turn order. Charge from a seat when ready.
                            </p>
                        </div>
                    </div>

                    <div class="mt-1.5 flex flex-wrap justify-center gap-1.5">
                        <button
                            v-if="canMarksmanShot"
                            type="button"
                            class="rounded-md border px-2.5 py-1 text-[10px] font-medium transition disabled:opacity-50"
                            :class="
                                dayMode === 'marksman'
                                    ? 'border-amber-300/40 bg-amber-400/15 text-amber-100'
                                    : 'border-white/15 bg-black/30 text-gray-300 hover:bg-black/50'
                            "
                            :disabled="busy"
                            @click="startMarksmanMode"
                        >
                            {{ dayMode === 'marksman' ? 'Cancel shot' : 'Marksman shot' }}
                        </button>
                        <button
                            v-if="canEndDay"
                            type="button"
                            class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50 disabled:opacity-50"
                            :disabled="busy"
                            @click="endDay"
                        >
                            End day → night
                        </button>
                    </div>

                    <div
                        v-if="dayMode === 'marksman' && canMarksmanShot"
                        class="mt-1.5 rounded-lg border border-amber-300/25 bg-amber-950/20 p-2"
                    >
                        <p class="text-[11px] font-medium text-amber-100">
                            {{
                                selectedTarget
                                    ? `Take the Marksman shot at ${selectedTarget.name}?`
                                    : 'Pick a living seat to aim your once-per-game shot.'
                            }}
                        </p>
                        <div class="mt-1.5 flex justify-center gap-1.5">
                            <button
                                type="button"
                                class="btn-brand-solid px-3 py-1 text-[10px] disabled:opacity-50"
                                :disabled="busy || !selectedTarget"
                                @click="submitMarksmanShot"
                            >
                                Take shot
                            </button>
                            <button
                                type="button"
                                class="rounded-md border border-white/15 bg-black/30 px-2.5 py-1 text-[10px] font-medium text-gray-300 hover:bg-black/50"
                                @click="cancelDayMode"
                            >
                                Cancel
                            </button>
                        </div>
                    </div>

                    <p v-if="!me.alive" class="mt-1.5 text-[10px] text-gray-500">
                        You are out — keep talking, and save your Final Vote for a charge.
                    </p>
                    <p
                        v-else-if="state.banishment_used_today"
                        class="mt-1.5 text-[10px] text-gray-500"
                    >
                        Someone was banished today.
                    </p>
                    <p
                        v-else-if="!canPlayerCharge && !canMarksmanShot"
                        class="mt-1.5 text-[10px] text-gray-500"
                    >
                        You have already used your charge today.
                    </p>
                </template>
            </template>

            <template v-else>
                <p class="text-[11px] text-gray-400">
                    Game over<span v-if="state.winner"> · {{ winnerText(state.winner) }}</span>
                </p>
            </template>

            <div
                v-if="canSpeak"
                class="mt-2 border-t border-white/10 pt-2"
            >
                <div class="flex flex-wrap items-center gap-1.5">
                    <input
                        v-model="message"
                        type="text"
                        maxlength="1000"
                        placeholder="Say something to the table..."
                        class="min-w-[12rem] flex-1 rounded-md border border-white/15 bg-[#0f0e0c] px-2 py-1 text-[11px] text-gray-100 placeholder:text-gray-600 focus:border-accent-cyan/50 focus:outline-none"
                        @keyup.enter="speak"
                    />
                    <button
                        v-if="canRecord"
                        type="button"
                        class="shrink-0 touch-none rounded-md border px-2 py-1 text-[9px] font-semibold transition select-none disabled:opacity-50"
                        :class="
                            recording
                                ? 'border-rose-300/60 bg-rose-400/15 text-rose-100'
                                : 'border-sky-300/35 bg-sky-400/10 text-sky-100 hover:bg-sky-400/20'
                        "
                        :disabled="busy || voiceBusy"
                        title="Hold to record and send as text"
                        @pointerdown.prevent="startRecording"
                        @pointerup.prevent="stopRecording"
                        @pointerleave="stopRecording"
                        @pointercancel="stopRecording"
                    >
                        {{ voiceBusy ? '…' : recording ? 'Release' : 'Hold to dictate' }}
                    </button>
                    <button
                        type="button"
                        class="btn-brand-solid shrink-0 px-3 py-1 text-[10px] disabled:opacity-50"
                        :disabled="busy || !message.trim()"
                        @click="speak"
                    >
                        Send
                    </button>
                    <VoiceRoomControls
                        v-if="voiceEnabled"
                        :game-id="gameId"
                    />
                </div>
                <p v-if="voiceEnabled" class="mt-1 text-[9px] text-gray-500">
                    Dictation sends a voice note as text. Live voice is the real-time room.
                </p>
            </div>




        </template>

        <template v-else>
            <template v-if="charge">
                <p class="text-[11px] font-medium text-gray-100">
                    {{ chargeAccuserName }} charged {{ chargeAccusedName }}
                </p>
                <template v-if="!charge.defended">
                    <p class="mt-1 text-[10px] text-amber-100/80">
                        Waiting for {{ chargeAccusedName }} to defend themselves…
                    </p>
                </template>
                <template v-else>
                    <blockquote
                        v-if="latestDefense"
                        class="mt-1.5 line-clamp-3 rounded border-l-2 border-amber-300/50 bg-black/20 px-2 py-1.5 text-left text-[10px] text-gray-300 italic"
                    >
                        “{{ latestDefense }}”
                    </blockquote>
                    <p class="mt-1 text-[10px] text-gray-400">
                        {{ Object.keys(charge.votes ?? {}).length }} vote(s) ·
                        {{ requiredVotes }} needed to banish
                    </p>
                    <div
                        class="mt-1.5 rounded-lg border border-white/10 bg-black/20 px-2 py-1.5 text-left text-[10px] text-gray-300"
                    >
                        <div
                            v-for="player in state.players"
                            :key="player.id"
                            class="flex items-center justify-between gap-2 py-0.5"
                        >
                            <span :class="player.alive ? '' : 'text-gray-500'">
                                {{ player.name }}{{ player.alive ? '' : ' (out)' }}
                            </span>
                            <span
                                v-if="charge.votes?.[player.id]"
                                :class="
                                    charge.votes[player.id].yes
                                        ? 'font-semibold text-emerald-300'
                                        : 'font-semibold text-rose-300'
                                "
                            >
                                {{ charge.votes[player.id].yes ? 'YES' : 'NO' }}
                                <template v-if="charge.votes[player.id].token_spent">
                                    · final
                                </template>
                            </span>
                            <span v-else class="text-gray-600">—</span>
                        </div>
                    </div>
                </template>
            </template>
            <p v-else class="text-[11px] text-gray-400">
                {{
                    state.status === 'finished'
                        ? `Game over${state.winner ? ` · ${winnerText(state.winner)}` : ''}`
                        : 'Spectating — the table is playing.'
                }}
            </p>
        </template>
    </section>
</template>
