<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { phaseMeta } from '@/lib/game';
import type { PlayerData } from '@/types';
import SeatToken from './SeatToken.vue';
import TrialStatus from './TrialStatus.vue';

type TableAction = {
    id: string;
    actorId: string;
    targetId: string;
    kind: string;
    label: string;
};

type TableSpeech = {
    actorId: string;
    message: string;
    addressedName?: string | null;
    label?: string | null;
};

type TableVote = 'yes' | 'no';

type VoteTally = {
    yes: number;
    no: number;
    required: number;
    waiting: number;
};

const props = defineProps<{
    players: PlayerData[];
    phase: string;
    round: number;
    description: string;
    narration?: string | null;
    activePlayerId?: string | null;
    narratorActive?: boolean;
    addressedPlayerId?: string | null;
    selectedPlayerId?: string | null;
    nomineeId?: string | null;
    nomineeLabel?: string | null;
    nomineeName?: string | null;
    nominatorName?: string | null;
    votes?: Record<string, TableVote>;
    voteTally?: VoteTally | null;
    targetableIds?: string[];
    selectedTargetId?: string | null;
    headline?: string;
    actions?: TableAction[];
    speech?: TableSpeech | null;
    centerActionActive?: boolean;
    myPlayerId?: string | null;
    pendingLobby?: boolean;
    keeperName?: string | null;
    keeperIsAI?: boolean;
    keeperSpeaking?: boolean;
    chargeableIds?: string[];
    votingMode?: boolean;
    votableIds?: string[];
    pendingVoterIds?: string[];
    votingBusy?: boolean;
    withBottomBar?: boolean;
}>();

const emit = defineEmits<{
    select: [playerId: string];
    leaveSeat: [playerId: string];
    charge: [playerId: string];
    vote: [playerId: string, vote: 'yes' | 'no'];
}>();

const isDesktop = ref(
    typeof window === 'undefined'
        ? true
        : window.matchMedia('(min-width: 768px)').matches,
);
let desktopQuery: MediaQueryList | null = null;
function syncDesktop(event?: MediaQueryListEvent) {
    isDesktop.value = event ? event.matches : Boolean(desktopQuery?.matches);
}
onMounted(() => {
    desktopQuery = window.matchMedia('(min-width: 768px)');
    syncDesktop();
    desktopQuery.addEventListener('change', syncDesktop);
});
onUnmounted(() => {
    desktopQuery?.removeEventListener('change', syncDesktop);
});

const phaseDisplay = computed(() => phaseMeta(props.phase));
const displayLabel = computed(
    () => props.headline ?? phaseDisplay.value.label,
);
const period = computed(() => {
    if (props.phase === 'night') {
        return 'Night';
    }
    if (
        ['dawn', 'day_discussion', 'day_voting', 'dusk'].includes(props.phase)
    ) {
        return 'Day';
    }
    return '';
});
const isNight = computed(() => props.phase === 'night');
const isDawn = computed(() => props.phase === 'dawn' || props.phase === 'dusk');
const isLobby = computed(() => props.phase === 'lobby');
const isGameOver = computed(() => props.phase === 'game_over');
const centerSpeaking = computed(() =>
    props.keeperName ? Boolean(props.keeperSpeaking) : props.narratorActive,
);

const ACTION_STYLES: Record<
    string,
    { line: string; badge: string; mark: string }
> = {
    werewolf_kill: {
        line: 'bg-red-400/60',
        badge: 'border-red-400/40 bg-[#261211] text-red-100',
        mark: 'W',
    },
    seer_investigate: {
        line: 'bg-blue-400/60',
        badge: 'border-blue-400/40 bg-[#111827] text-blue-100',
        mark: 'S',
    },
    bodyguard_protect: {
        line: 'bg-blue-400/60',
        badge: 'border-blue-400/40 bg-[#111827] text-blue-100',
        mark: 'B',
    },
    venomfang: {
        line: 'bg-lime-400/60',
        badge: 'border-lime-400/40 bg-[#14210f] text-lime-100',
        mark: 'V',
    },
    brewer: {
        line: 'bg-amber-400/60',
        badge: 'border-amber-400/40 bg-[#261c0f] text-amber-100',
        mark: 'Br',
    },
};


function lobbyStatus(
    player: PlayerData,
): { label: string; tone: 'open' | 'claimed' | 'ready' } | null {
    if (!props.pendingLobby || props.phase !== 'lobby' || player.controller !== 'human') {
        return null;
    }
    if (!player.user_id) {
        return { label: 'Open seat', tone: 'open' };
    }
    if (player.ready_at) {
        return { label: 'Ready', tone: 'ready' };
    }
    if (player.id === props.myPlayerId) {
        return null;
    }
    return { label: 'Claimed', tone: 'claimed' };
}

const positionedPlayers = computed(() => {
    const total = props.players.length;
    if (total === 0) {
        return [];
    }

    return props.players.map((player, index) => {
        const angle = -Math.PI / 2 + (2 * Math.PI * index) / total;
        return {
            player,
            left: 50 + 38 * Math.cos(angle),
            top: 50 + 38 * Math.sin(angle),
        };
    });
});

const speechSeat = computed(() => {
    if (!props.speech) {
        return null;
    }
    return (
        positionedPlayers.value.find(
            (seat) => seat.player.id === props.speech?.actorId,
        ) ?? null
    );
});

const actionLinks = computed(() => {
    const byId = new Map(
        positionedPlayers.value.map((seat) => [seat.player.id, seat]),
    );
    return (props.actions ?? []).flatMap((action) => {
        const actor = byId.get(action.actorId);
        const target = byId.get(action.targetId);
        if (!actor || !target) {
            return [];
        }
        const dx = target.left - actor.left;
        const dy = target.top - actor.top;
        return [
            {
                action,
                style: ACTION_STYLES[action.kind] ?? {
                    line: 'bg-accent-cyan/50',
                    badge: 'border-accent-cyan/30 bg-[#1d1810] text-accent-cyan',
                    mark: '?',
                },
                left: actor.left,
                top: actor.top,
                length: Math.hypot(dx, dy),
                angle: Math.atan2(dy, dx),
                labelLeft: actor.left + dx * 0.72,
                labelTop: actor.top + dy * 0.72,
            },
        ];
    });
});
</script>

<template>
    <div class="relative min-h-[calc(100vh-4rem)] w-full md:h-[calc(100vh-4rem)]">
        <div class="relative hidden h-full w-full md:block">
            <div
                :class="[
                    'table-orbit absolute left-1/2 -translate-x-1/2 -translate-y-1/2',
                    withBottomBar
                        ? 'top-[41%] h-[min(54vh,28rem)] w-[min(54vh,28rem)]'
                        : 'top-[56%] h-[min(78vh,40rem)] w-[min(78vh,40rem)]',
                ]"
            >
                <div
                    class="pointer-events-none absolute inset-[12%] rounded-full border border-white/10"
                />
                <div
                    class="pointer-events-none absolute inset-[21%] rounded-full border border-dashed border-white/[0.07]"
                />
                <div
                    class="pointer-events-none absolute inset-[28%] rounded-full border border-white/[0.06]"
                />

                <div
                    v-for="link in actionLinks"
                    :key="link.action.id"
                    class="pointer-events-none absolute inset-0"
                >
                    <div
                        class="absolute z-[5] h-0.5 origin-left"
                        :class="link.style.line"
                        :style="{
                            left: `${link.left}%`,
                            top: `${link.top}%`,
                            width: `${link.length}%`,
                            transform: `rotate(${link.angle}rad)`,
                        }"
                    />
                    <span
                        class="absolute z-[25] -translate-x-1/2 -translate-y-1/2 rounded-sm border px-1.5 py-0.5 text-[10px] font-semibold whitespace-nowrap"
                        :class="link.style.badge"
                        :style="{
                            left: `${link.labelLeft}%`,
                            top: `${link.labelTop}%`,
                        }"
                    >
                        <span class="mr-1 text-[9px] opacity-70">{{
                            link.style.mark
                        }}</span
                        >{{ link.action.label }}
                    </span>
                </div>

                <div
                    v-if="speech && speechSeat"
                    :class="[
                        'absolute z-[35] w-64 -translate-x-1/2',
                        speechSeat.top < 36
                            ? 'translate-y-[5.5rem]'
                            : '-translate-y-[calc(100%+2.75rem)]',
                    ]"
                    :style="{
                        left: `${speechSeat.left}%`,
                        top: `${speechSeat.top}%`,
                    }"
                >
                    <div
                        class="relative rounded-lg border border-white/20 bg-[#1a1712] px-3 py-2 text-left shadow-[0_10px_30px_rgba(0,0,0,0.45)]"
                    >
                        <div
                            v-if="speech.label || speech.addressedName"
                            class="mb-1 flex flex-wrap items-center gap-1.5"
                        >
                            <span
                                v-if="speech.label"
                                class="rounded-sm border border-white/15 bg-black/30 px-1.5 py-0.5 text-[9px] font-semibold tracking-wide text-accent-cyan/80 uppercase"
                            >
                                {{ speech.label }}
                            </span>
                            <span
                                v-if="speech.addressedName"
                                class="inline-flex items-center gap-1 rounded-sm border border-sky-200/25 bg-[#121a19] px-1.5 py-0.5 text-[10px] font-medium text-sky-100/85"
                            >
                                <span aria-hidden="true">→</span> to
                                {{ speech.addressedName }}
                            </span>
                        </div>
                        <p class="text-sm leading-relaxed text-gray-100">
                            {{ speech.message }}
                        </p>
                        <span
                            v-if="speechSeat.top >= 36"
                            class="absolute -bottom-1.5 left-1/2 h-3 w-3 -translate-x-1/2 rotate-45 border-r border-b border-white/20 bg-[#1a1712]"
                            aria-hidden="true"
                        />
                        <span
                            v-else
                            class="absolute -top-1.5 left-1/2 h-3 w-3 -translate-x-1/2 rotate-45 border-t border-l border-white/20 bg-[#1a1712]"
                            aria-hidden="true"
                        />
                    </div>
                </div>

                <div
                    v-if="centerActionActive"
                    class="pointer-events-none absolute inset-0 z-30 flex items-center justify-center px-4"
                >
                    <slot v-if="isDesktop" name="center-action" />
                </div>

                <div
                    v-if="!centerActionActive"
                    class="absolute top-1/2 left-1/2 z-10 h-44 w-44 -translate-x-1/2 -translate-y-1/2"
                >
                    <span
                        v-if="centerSpeaking"
                        class="narrator-ping pointer-events-none absolute -inset-2 rounded-full border border-accent-cyan/50"
                        aria-hidden="true"
                    />
                    <div
                        :class="[
                            'phase-seal relative flex h-full w-full flex-col items-center justify-center rounded-full border px-3 text-center',
                            centerSpeaking ? 'narrator-active' : '',
                            phaseDisplay.bg,
                        ]"
                        :aria-label="
                            centerSpeaking
                                ? keeperName
                                    ? `${keeperName} is speaking`
                                    : 'Narrator speaking'
                                : undefined
                        "
                    >
                        <template v-if="keeperName">
                            <span class="text-[9px] font-medium tracking-[0.2em] text-gray-400 uppercase">
                                {{ keeperIsAI ? 'AI Keeper' : 'Keeper' }}
                            </span>
                            <span class="mt-0.5 line-clamp-2 text-base leading-tight font-semibold tracking-tight text-gray-100">
                                {{ keeperName }}
                            </span>
                            <span class="mt-1.5 max-w-full truncate rounded-sm border border-white/15 bg-black/35 px-2 py-0.5 text-[10px] font-medium text-gray-300">
                                {{ period ? `${period} · ` : '' }}{{ displayLabel }}
                            </span>
                            <span v-if="round > 0" class="mt-1 text-[10px] text-gray-400">
                                Round {{ round }}
                            </span>
                        </template>
                        <template v-else>
                            <svg
                                v-if="isNight"
                                xmlns="http://www.w3.org/2000/svg"
                                class="mb-2 h-8 w-8 text-accent-cyan/75"
                                viewBox="0 0 24 24"
                                fill="currentColor"
                                aria-hidden="true"
                            >
                                <path
                                    d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z"
                                />
                            </svg>
                            <svg
                                v-else-if="isLobby"
                                xmlns="http://www.w3.org/2000/svg"
                                class="mb-2 h-8 w-8 text-accent-cyan/80"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="1.7"
                                aria-hidden="true"
                            >
                                <circle cx="12" cy="12" r="9" />
                                <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    d="M12 7v5l3.5 2"
                                />
                            </svg>
                            <svg
                                v-else-if="isGameOver"
                                xmlns="http://www.w3.org/2000/svg"
                                class="mb-2 h-8 w-8 text-accent-cyan/80"
                                viewBox="0 0 24 24"
                                fill="currentColor"
                                aria-hidden="true"
                            >
                                <path
                                    d="M7 4h10v2h3a1 1 0 0 1 1 1c0 2.8-1.8 5.1-4.3 5.8A5 5 0 0 1 13 15.9V18h3v2H8v-2h3v-2.1a5 5 0 0 1-3.7-3.1C4.8 12.1 3 9.8 3 7a1 1 0 0 1 1-1h3V4Zm0 4H5.1c.4 1.3 1.4 2.4 2.7 2.9A6.5 6.5 0 0 1 7 8Zm10 2.9c1.3-.5 2.3-1.6 2.7-2.9H17c-.1 1-.3 2-.7 2.9Z"
                                />
                            </svg>
                            <svg
                                v-else-if="isDawn"
                                xmlns="http://www.w3.org/2000/svg"
                                class="mb-2 h-8 w-8 text-accent-cyan/80"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="1.7"
                                aria-hidden="true"
                            >
                                <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    d="M3 18h18M7 18a5 5 0 0 1 10 0M12 4v2m6.4.6-1.4 1.4M4 6.6l1.4 1.4M2 14h2m16 0h2"
                                />
                            </svg>
                            <svg
                                v-else
                                xmlns="http://www.w3.org/2000/svg"
                                class="mb-2 h-8 w-8 text-gray-200/80"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="1.7"
                                aria-hidden="true"
                            >
                                <circle cx="12" cy="12" r="4" />
                                <path
                                    stroke-linecap="round"
                                    d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M2 12h2m16 0h2M4.9 19.1l1.4-1.4m11.4-11.4 1.4-1.4"
                                />
                            </svg>

                            <span
                                v-if="period"
                                class="text-[10px] font-medium tracking-[0.24em] text-gray-400 uppercase"
                            >
                                {{ period }}
                            </span>
                            <span
                                class="mt-0.5 text-xl font-semibold tracking-tight text-gray-100"
                            >
                                {{ displayLabel }}
                            </span>
                            <span
                                v-if="round > 0"
                                class="mt-1 rounded-sm border border-white/15 bg-black/35 px-2.5 py-0.5 text-[11px] font-medium text-gray-300"
                            >
                                Round {{ round }}
                            </span>
                        </template>
                    </div>
                </div>

                <div
                    v-if="!centerActionActive"
                    :class="[
                        'absolute left-1/2 z-10 w-72 -translate-x-1/2 text-center',
                        withBottomBar
                            ? 'top-[calc(41%+5.5rem)]'
                            : 'top-[calc(50%+5.75rem)]',
                    ]"
                >
                    <TrialStatus
                        v-if="nomineeId && nomineeName"
                        :label="nomineeLabel || 'On trial'"
                        :nominee-name="nomineeName"
                        :nominator-name="nominatorName"
                        :tally="voteTally"
                    />
                    <template v-else>
                        <p
                            v-if="narration"
                            class="mx-auto max-w-[17rem] font-serif text-sm leading-relaxed text-gray-200/90 italic"
                        >
                            {{ narration }}
                        </p>
                        <p
                            v-else
                            class="mx-auto max-w-[17rem] text-xs leading-relaxed text-gray-400"
                        >
                            {{ description }}
                        </p>
                    </template>

                    <div v-if="isDesktop" class="mt-3 empty:hidden">
                        <slot name="center-action" />
                    </div>
                </div>

                <div
                    v-for="seat in positionedPlayers"
                    :key="seat.player.id"
                    class="absolute z-20 -translate-x-1/2 -translate-y-8"
                    :style="{
                        left: `${seat.left}%`,
                        top: `${seat.top}%`,
                    }"
                >
                    <button
                        v-if="pendingLobby && myPlayerId === seat.player.id"
                        type="button"
                        class="absolute top-1/2 -right-9 z-30 -translate-y-1/2 rounded-full border border-red-300/35 bg-[#2a1220] px-2 py-0.5 text-[9px] font-semibold tracking-wide text-red-100 uppercase shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-red-950/70"
                        @click.stop="emit('leaveSeat', seat.player.id)"
                    >
                        Leave
                    </button>
                    <SeatToken
                        :player="seat.player"
                        :own="myPlayerId === seat.player.id"
                        :active="seat.player.id === activePlayerId"
                        :addressed="seat.player.id === addressedPlayerId"
                        :selected="seat.player.id === selectedPlayerId"
                        :nominee="seat.player.id === nomineeId"
                        :nominee-label="nomineeLabel"
                        :status-label="lobbyStatus(seat.player)?.label ?? null"
                        :status-tone="lobbyStatus(seat.player)?.tone ?? null"
                        :vote="votes?.[seat.player.id] ?? null"
                        :targetable="targetableIds?.includes(seat.player.id) ?? false"
                        :targeted="selectedTargetId === seat.player.id"
                        :vote-pending="votingMode && (pendingVoterIds?.includes(seat.player.id) ?? false)"
                        @select="emit('select', $event)"
                    />
                    <div
                        v-if="votingMode && votableIds?.includes(seat.player.id)"
                        class="absolute top-0 -right-16 z-40 flex flex-col gap-1"
                    >
                        <button
                            type="button"
                            class="flex h-8 w-8 items-center justify-center rounded-full border border-emerald-300/60 bg-emerald-500/20 text-emerald-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-emerald-400/35 disabled:opacity-50"
                            :disabled="votingBusy"
                            :aria-label="`Vote yes as ${seat.player.name}`"
                            :title="`Vote YES as ${seat.player.name}`"
                            @click.stop="emit('vote', seat.player.id, 'yes')"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                                <path stroke-linecap="round" stroke-linejoin="round" d="m5 12.5 4.5 4.5L19 7.5" />
                            </svg>
                        </button>
                        <button
                            type="button"
                            class="flex h-8 w-8 items-center justify-center rounded-full border border-rose-300/60 bg-rose-500/20 text-rose-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-rose-400/35 disabled:opacity-50"
                            :disabled="votingBusy"
                            :aria-label="`Vote no as ${seat.player.name}`"
                            :title="`Vote NO as ${seat.player.name}`"
                            @click.stop="emit('vote', seat.player.id, 'no')"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M6 6l12 12M18 6 6 18" />
                            </svg>
                        </button>
                    </div>
                    <button
                        v-if="chargeableIds?.includes(seat.player.id)"
                        type="button"
                        class="absolute -top-1 -right-6 z-30 flex h-7 w-7 items-center justify-center rounded-full border border-amber-300/50 bg-[#2a1a12] text-amber-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-[#3a2415] hover:text-white"
                        :aria-label="`Charge ${seat.player.name}`"
                        :title="`Charge ${seat.player.name}`"
                        @click.stop="emit('charge', seat.player.id)"
                    >
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            class="h-3.5 w-3.5"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.8"
                            aria-hidden="true"
                        >
                            <path d="m14 4 6 6-2 2-6-6 2-2Z" />
                            <path d="m11 7 6 6" />
                            <path d="m4 20 8-8" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>

        <div
            :class="[
                'relative flex min-h-[calc(100vh-4rem)] flex-col justify-center px-4 pt-36 md:hidden',
                withBottomBar ? 'pb-72' : 'pb-32',
            ]"
        >
            <div class="mx-auto flex max-w-lg items-center gap-4 text-left">
                <div
                    :class="[
                        'phase-seal flex h-20 w-20 shrink-0 flex-col items-center justify-center rounded-full border',
                        phaseDisplay.bg,
                    ]"
                >
                    <span
                        class="text-[8px] font-medium tracking-[0.18em] text-gray-400 uppercase"
                        >{{ period }}</span
                    >
                    <span class="text-xs font-semibold text-gray-100">
                        {{ displayLabel }}
                    </span>
                </div>
                <div class="min-w-0">
                    <p v-if="round > 0" class="text-xs text-gray-400">
                        Round {{ round }}
                    </p>
                    <p
                        v-if="narration"
                        class="mt-1 font-serif text-xs leading-relaxed text-gray-200/90 italic"
                    >
                        {{ narration }}
                    </p>
                    <p v-else class="mt-1 text-xs text-gray-400">
                        {{ description }}
                    </p>
                </div>
            </div>

            <div v-if="!isDesktop" class="mt-4 empty:hidden text-center">
                <slot name="center-action" />
            </div>

            <TrialStatus
                v-if="nomineeId && nomineeName"
                :label="nomineeLabel || 'On trial'"
                :nominee-name="nomineeName"
                :nominator-name="nominatorName"
                :tally="voteTally"
                class="mx-auto mt-4 w-full max-w-sm"
            />

            <div
                v-if="speech"
                class="mx-auto mt-5 w-full max-w-sm rounded-lg border border-white/20 bg-[#1a1712] px-3 py-2 text-left"
            >
                <div
                    v-if="speech.label || speech.addressedName"
                    class="mb-1 flex flex-wrap items-center gap-1.5"
                >
                    <span
                        v-if="speech.label"
                        class="rounded-sm border border-white/15 bg-black/30 px-1.5 py-0.5 text-[9px] font-semibold tracking-wide text-accent-cyan/80 uppercase"
                    >
                        {{ speech.label }}
                    </span>
                    <span
                        v-if="speech.addressedName"
                        class="inline-flex items-center gap-1 rounded-sm border border-sky-200/25 bg-[#121a19] px-1.5 py-0.5 text-[10px] font-medium text-sky-100/85"
                    >
                        <span aria-hidden="true">→</span> to
                        {{ speech.addressedName }}
                    </span>
                </div>
                <p class="text-sm leading-relaxed text-gray-100">
                    {{ speech.message }}
                </p>
            </div>

            <div
                class="mx-auto mt-7 grid w-full max-w-xl grid-cols-2 gap-x-3 gap-y-6 sm:grid-cols-3"
            >
                <div
                    v-for="player in players"
                    :key="player.id"
                    class="relative flex justify-center"
                >
                    <button
                        v-if="pendingLobby && myPlayerId === player.id"
                        type="button"
                        class="absolute top-1/2 -right-1 z-30 -translate-y-1/2 rounded-full border border-red-300/35 bg-[#2a1220] px-2 py-0.5 text-[9px] font-semibold tracking-wide text-red-100 uppercase shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-red-950/70"
                        @click.stop="emit('leaveSeat', player.id)"
                    >
                        Leave
                    </button>
                    <SeatToken
                        :player="player"
                        :own="myPlayerId === player.id"
                        :active="player.id === activePlayerId"
                        :addressed="player.id === addressedPlayerId"
                        :selected="player.id === selectedPlayerId"
                        :nominee="player.id === nomineeId"
                        :nominee-label="nomineeLabel"
                        :status-label="lobbyStatus(player)?.label ?? null"
                        :status-tone="lobbyStatus(player)?.tone ?? null"
                        :vote="votes?.[player.id] ?? null"
                        :targetable="targetableIds?.includes(player.id) ?? false"
                        :targeted="selectedTargetId === player.id"
                        :vote-pending="votingMode && (pendingVoterIds?.includes(player.id) ?? false)"
                        @select="emit('select', $event)"
                    />
                    <div
                        v-if="votingMode && votableIds?.includes(player.id)"
                        class="absolute top-8 right-0 z-40 flex gap-1"
                    >
                        <button
                            type="button"
                            class="flex h-8 w-8 items-center justify-center rounded-full border border-emerald-300/60 bg-emerald-500/20 text-emerald-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-emerald-400/35 disabled:opacity-50"
                            :disabled="votingBusy"
                            :aria-label="`Vote yes as ${player.name}`"
                            :title="`Vote YES as ${player.name}`"
                            @click.stop="emit('vote', player.id, 'yes')"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                                <path stroke-linecap="round" stroke-linejoin="round" d="m5 12.5 4.5 4.5L19 7.5" />
                            </svg>
                        </button>
                        <button
                            type="button"
                            class="flex h-8 w-8 items-center justify-center rounded-full border border-rose-300/60 bg-rose-500/20 text-rose-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-rose-400/35 disabled:opacity-50"
                            :disabled="votingBusy"
                            :aria-label="`Vote no as ${player.name}`"
                            :title="`Vote NO as ${player.name}`"
                            @click.stop="emit('vote', player.id, 'no')"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
                                <path stroke-linecap="round" stroke-linejoin="round" d="M6 6l12 12M18 6 6 18" />
                            </svg>
                        </button>
                    </div>
                    <button
                        v-if="chargeableIds?.includes(player.id)"
                        type="button"
                        class="absolute top-0 right-0 z-30 flex h-7 w-7 items-center justify-center rounded-full border border-amber-300/50 bg-[#2a1a12] text-amber-100 shadow-[0_4px_12px_rgba(0,0,0,0.45)] transition hover:bg-[#3a2415] hover:text-white"
                        :aria-label="`Charge ${player.name}`"
                        :title="`Charge ${player.name}`"
                        @click.stop="emit('charge', player.id)"
                    >
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            class="h-3.5 w-3.5"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="1.8"
                            aria-hidden="true"
                        >
                            <path d="m14 4 6 6-2 2-6-6 2-2Z" />
                            <path d="m11 7 6 6" />
                            <path d="m4 20 8-8" />
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.phase-seal {
    border-color: rgba(214, 178, 112, 0.40);
    box-shadow:
        0 0 0 6px #12110f,
        0 0 0 7px rgba(214, 178, 112, 0.22);
}

.narrator-active {
    background-color: #2f2517;
    border-color: rgba(252, 211, 77, 0.85);
    animation: narrator-pulse 1.8s ease-in-out infinite;
}

.narrator-ping {
    animation: narrator-ping 1.8s cubic-bezier(0, 0, 0.2, 1) infinite;
}

@keyframes narrator-pulse {
    0%,
    100% {
        box-shadow:
            0 0 0 6px #12110f,
            0 0 0 7px rgba(214, 178, 112, 0.22);
    }
    50% {
        box-shadow:
            0 0 0 6px #12110f,
            0 0 0 10px rgba(214, 178, 112, 0.42);
    }
}

@keyframes narrator-ping {
    0% {
        transform: scale(0.94);
        opacity: 0.75;
    }
    70%,
    100% {
        transform: scale(1.16);
        opacity: 0;
    }
}
</style>
