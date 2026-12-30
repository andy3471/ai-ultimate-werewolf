<script setup lang="ts">
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import GameLog from '@/components/game/GameLog.vue';
import PhaseIndicator from '@/components/game/PhaseIndicator.vue';
import PlayerCard from '@/components/game/PlayerCard.vue';
import RoleTooltip from '@/components/game/RoleTooltip.vue';
import { useAudioQueue } from '@/composables/useAudioQueue';
import { useGameChannel } from '@/composables/useGameChannel';
import GameLayout from '@/layouts/GameLayout.vue';
import { phaseDescription as defaultPhaseDescription } from '@/lib/game';
import { roleMeta } from '@/lib/game';
import { winnerDisplay } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData, PlayerData } from '@/types';

const props = defineProps<{
    game: GameData;
    canStart: boolean;
    canEnd: boolean;
}>();

const starting = ref(false);
const ending = ref(false);
const showAllRoles = ref(false);

const {
    enqueue: enqueueAudio,
    toggleMute,
    unlock: unlockAudio,
    muted,
} = useAudioQueue();

onMounted(() => {
    function handleFirstClick() {
        unlockAudio();
        document.removeEventListener('click', handleFirstClick);
    }
    document.addEventListener('click', handleFirstClick);
});

let heartbeatTimer: number | undefined;
let presenceActive = false;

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

function markPresence() {
    if (document.visibilityState === 'hidden') {
        return;
    }
    presenceActive = true;
    fetch(routes.games.presence(props.game.id), {
        method: 'POST',
        headers: presenceHeaders(),
        keepalive: true,
    }).catch(() => {});
}

function clearPresence() {
    if (!presenceActive) {
        return;
    }
    presenceActive = false;
    fetch(routes.games.presence(props.game.id), {
        method: 'DELETE',
        headers: presenceHeaders(),
        keepalive: true,
    }).catch(() => {});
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
    heartbeatTimer = window.setInterval(markPresence, 10000);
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

const {
    currentPhase,
    currentRound,
    phaseDescription,
    narration: liveNarration,
    events: liveEvents,
    eliminatedPlayerIds,
    revealedRoles,
    winner: liveWinner,
    winnerMessage,
    ended: liveEnded,
} = useGameChannel(props.game.id, {
    onEvent(event) {
        if (event.audio_url) {
            enqueueAudio(event.audio_url);
        }
    },
    onPhaseChanged(data) {
        if (data.narration_audio_url) {
            enqueueAudio(data.narration_audio_url);
        }
    },
});

const phase = computed(() => currentPhase.value || props.game.phase);
const round = computed(() => currentRound.value || props.game.round);
const description = computed(
    () => phaseDescription.value || defaultPhaseDescription(phase.value),
);
const winner = computed(() => liveWinner.value || props.game.winner);
const winnerBanner = computed(() =>
    winner.value ? winnerDisplay(winner.value) : null,
);

const allEvents = computed(() => {
    const initial = props.game.events || [];
    const live = liveEvents.value || [];

    const seen = new Set(initial.map((e) => e.id));
    const merged = [...initial];
    for (const event of live) {
        if (!seen.has(event.id)) {
            merged.push(event);
            seen.add(event.id);
        }
    }

    return merged;
});

const playerMap = computed(() => {
    const map: Record<
        string,
        { name: string; provider: string; model: string }
    > = {};
    for (const player of props.game.players) {
        map[player.id] = {
            name: player.name,
            provider: player.provider,
            model: player.model,
        };
    }
    return map;
});

const isPending = computed(
    () => props.game.status === 'pending' && !currentPhase.value,
);
const showStartButton = computed(() => isPending.value && props.canStart);
const isEnded = computed(
    () => liveEnded.value || props.game.status === 'ended',
);
const isLive = computed(
    () =>
        props.game.status === 'running' ||
        (!!currentPhase.value &&
            currentPhase.value !== 'lobby' &&
            currentPhase.value !== 'game_over'),
);
const isFinished = computed(
    () =>
        props.game.status === 'finished' ||
        props.game.status === 'ended' ||
        phase.value === 'game_over' ||
        !!winner.value ||
        liveEnded.value,
);
const isAbandoned = computed(
    () => props.game.status === 'failed' && !isFinished.value,
);
const showEndButton = computed(
    () =>
        props.canEnd &&
        !isPending.value &&
        !isFinished.value &&
        !isAbandoned.value,
);

const statusMeta = computed(() => {
    if (isPending.value) {
        return {
            label: 'Lobby',
            pill: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            dot: 'bg-amber-300',
        };
    }
    if (isEnded.value && !winner.value) {
        return {
            label: 'Ended',
            pill: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            dot: 'bg-amber-300',
        };
    }
    if (isFinished.value) {
        return {
            label: 'Complete',
            pill: 'border-white/10 bg-white/[0.04] text-slate-400',
            dot: 'bg-slate-500',
        };
    }
    if (isAbandoned.value) {
        return {
            label: 'Abandoned',
            pill: 'border-red-400/20 bg-red-400/10 text-red-300',
            dot: 'bg-red-400',
        };
    }
    return {
        label: 'Live',
        pill: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
        dot: 'bg-emerald-400',
    };
});

const aliveCount = computed(
    () =>
        props.game.players.filter(
            (player) =>
                player.is_alive && !eliminatedPlayerIds.value.has(player.id),
        ).length,
);

const ROLE_ORDER = [
    'werewolf',
    'seer',
    'bodyguard',
    'hunter',
    'tanner',
    'villager',
];

const roleEntries = computed(() => {
    const distribution = props.game.role_distribution ?? {};

    return Object.entries(distribution)
        .map(([role, count]) => {
            const meta = roleMeta(role);
            return {
                role,
                count,
                label:
                    meta?.label ?? role.charAt(0).toUpperCase() + role.slice(1),
                mark: meta?.mark ?? '?',
                bg: meta?.bg ?? 'bg-dark-tertiary',
            };
        })
        .sort((a, b) => {
            const ai = ROLE_ORDER.indexOf(a.role);
            const bi = ROLE_ORDER.indexOf(b.role);
            return (ai === -1 ? 99 : ai) - (bi === -1 ? 99 : bi);
        });
});

function formatDate(dateStr: string) {
    return new Date(dateStr).toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

function startGame() {
    starting.value = true;
    markPresence();
    router.post(
        routes.games.start(props.game.id),
        {},
        {
            preserveScroll: true,
            onFinish: () => {
                pollUntilStarted();
            },
        },
    );
}

function endGame() {
    if (
        !window.confirm(
            'End this game now? It cannot be resumed and any running phase will stop.',
        )
    ) {
        return;
    }
    ending.value = true;
    router.post(
        routes.games.end(props.game.id),
        {},
        {
            preserveScroll: true,
            onFinish: () => {
                ending.value = false;
            },
        },
    );
}

function pollUntilStarted(attempts = 0) {
    if (attempts > 15 || currentPhase.value) {
        if (!currentPhase.value && attempts > 15) {
            starting.value = false;
        }
        return;
    }

    setTimeout(async () => {
        try {
            const res = await fetch(routes.games.state(props.game.id));
            const data = (await res.json()) as GameData;
            if (data.status !== 'pending') {
                router.reload();
                return;
            }
        } catch {
            // ignore fetch errors
        }
        pollUntilStarted(attempts + 1);
    }, 1000);
}

function displayPlayer(player: PlayerData) {
    if (
        !showAllRoles.value &&
        player.is_alive &&
        !eliminatedPlayerIds.value.has(player.id)
    ) {
        return { ...player, role: null };
    }
    return player;
}
</script>

<template>
    <GameLayout>
        <Head :title="`Game ${game.reference}`" />

        <div class="mx-auto max-w-6xl px-4 py-8 sm:px-6 lg:px-8">
            <header class="mb-5">
                <Link :href="routes.games.index" class="text-sm link-quiet">
                    ← All games
                </Link>

                <div
                    class="mt-3 flex flex-wrap items-start justify-between gap-4"
                >
                    <div class="min-w-0">
                        <div class="flex flex-wrap items-center gap-2.5">
                            <h1 class="page-title text-2xl sm:text-3xl">
                                Game {{ game.reference }}
                            </h1>
                            <span
                                :class="[
                                    'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium',
                                    statusMeta.pill,
                                ]"
                            >
                                <span
                                    :class="[
                                        'h-1.5 w-1.5 rounded-full',
                                        statusMeta.dot,
                                        isLive && !isFinished
                                            ? 'animate-pulse'
                                            : '',
                                    ]"
                                />
                                {{ statusMeta.label }}
                            </span>
                        </div>
                        <div
                            class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-400"
                        >
                            <span>{{ game.players.length }} players</span>
                            <span v-if="!isPending" class="text-slate-600"
                                >·</span
                            >
                            <span v-if="!isPending"
                                >{{ aliveCount }} alive</span
                            >
                            <span v-if="round > 0" class="text-slate-600"
                                >·</span
                            >
                            <span v-if="round > 0">Round {{ round }}</span>
                            <span class="text-slate-600">·</span>
                            <span class="text-slate-500">{{
                                formatDate(game.created_at)
                            }}</span>
                        </div>
                    </div>

                    <div class="flex shrink-0 items-center gap-2">
                        <button
                            v-if="showEndButton"
                            type="button"
                            class="inline-flex items-center gap-2 rounded-md border border-red-400/25 bg-red-950/20 px-3 py-2 text-sm font-medium text-red-200 transition hover:bg-red-950/40 disabled:cursor-not-allowed disabled:opacity-60"
                            :disabled="ending"
                            @click="endGame"
                        >
                            {{ ending ? 'Ending…' : 'End game' }}
                        </button>
                        <button
                            type="button"
                            class="inline-flex shrink-0 items-center gap-2 rounded-md border px-3 py-2 text-sm font-medium transition"
                            :class="
                                muted
                                    ? 'border-white/10 bg-dark-tertiary text-slate-500 hover:text-slate-300'
                                    : 'border-white/20 bg-white/5 text-gray-100 hover:bg-white/10'
                            "
                            :title="muted ? 'Unmute voices' : 'Mute voices'"
                            @click="toggleMute"
                        >
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                class="h-4 w-4"
                                viewBox="0 0 20 20"
                                fill="currentColor"
                                aria-hidden="true"
                            >
                                <path
                                    v-if="!muted"
                                    fill-rule="evenodd"
                                    d="M9.383 3.076A1 1 0 0110 4v12a1 1 0 01-1.707.707L4.586 13H2a1 1 0 01-1-1V8a1 1 0 011-1h2.586l3.707-3.707a1 1 0 011.09-.217zM14.657 2.929a1 1 0 011.414 0A9.972 9.972 0 0119 10a9.972 9.972 0 01-2.929 7.071 1 1 0 01-1.414-1.414A7.971 7.971 0 0017 10c0-2.21-.894-4.208-2.343-5.657a1 1 0 010-1.414zm-2.829 2.828a1 1 0 011.415 0A5.983 5.983 0 0115 10a5.984 5.984 0 01-1.757 4.243 1 1 0 01-1.415-1.415A3.984 3.984 0 0013 10a3.983 3.983 0 00-1.172-2.828 1 1 0 010-1.415z"
                                    clip-rule="evenodd"
                                />
                                <path
                                    v-else
                                    fill-rule="evenodd"
                                    d="M9.383 3.076A1 1 0 0110 4v12a1 1 0 01-1.707.707L4.586 13H2a1 1 0 01-1-1V8a1 1 0 011-1h2.586l3.707-3.707a1 1 0 011.09-.217zM12.707 7.293a1 1 0 010 1.414L11.414 10l1.293 1.293a1 1 0 01-1.414 1.414L10 11.414l-1.293 1.293a1 1 0 01-1.414-1.414L8.586 10 7.293 8.707a1 1 0 011.414-1.414L10 8.586l1.293-1.293a1 1 0 011.414 0z"
                                    clip-rule="evenodd"
                                />
                            </svg>
                            {{ muted ? 'Muted' : 'Voices on' }}
                        </button>
                    </div>
                </div>
            </header>

            <PhaseIndicator
                v-if="!isPending"
                :phase="phase"
                :round="round"
                :description="description"
                :narration="liveNarration"
            />

            <div
                v-if="isFinished && winnerBanner"
                :class="[
                    'mt-4 flex items-center gap-4 border border-white/10 px-5 py-5',
                    winnerBanner.color,
                ]"
            >
                <span
                    class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full border border-white/15 bg-dark-primary/40 text-lg font-semibold text-gray-100"
                    aria-hidden="true"
                >
                    {{ winnerBanner.icon }}
                </span>
                <div class="min-w-0">
                    <p
                        class="text-[10px] font-medium tracking-[0.16em] text-slate-400 uppercase"
                    >
                        Result
                    </p>
                    <h2
                        class="mt-0.5 text-2xl font-semibold tracking-tight text-gray-100"
                    >
                        {{ winnerBanner.label }}
                    </h2>
                    <p v-if="winnerMessage" class="mt-1 text-sm text-slate-300">
                        {{ winnerMessage }}
                    </p>
                </div>
            </div>

            <div
                v-if="roleEntries.length > 0 && !isPending"
                class="mt-3 flex flex-wrap items-center gap-2 border border-white/10 bg-dark-secondary/30 px-4 py-2.5"
            >
                <span
                    class="mr-1 text-[10px] font-medium tracking-[0.16em] text-slate-500 uppercase"
                    >Roles in play</span
                >
                <RoleTooltip
                    v-for="entry in roleEntries"
                    :key="entry.role"
                    :role="entry.role"
                >
                    <span
                        :class="[
                            'inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 text-xs font-medium text-gray-100 ring-1 ring-white/10',
                            entry.bg,
                        ]"
                    >
                        <span
                            class="text-[10px] font-semibold text-slate-400"
                            aria-hidden="true"
                            >{{ entry.mark }}</span
                        >
                        <span>{{ entry.count }}× {{ entry.label }}</span>
                    </span>
                </RoleTooltip>
            </div>

            <section
                v-if="isPending"
                class="mt-5 border border-white/10 bg-dark-secondary/40 px-5 py-5"
            >
                <div
                    class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between"
                >
                    <div class="flex items-start gap-3.5">
                        <span
                            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-amber-400/20 bg-amber-400/10 text-amber-200"
                        >
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                class="h-4 w-4"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                stroke-width="1.7"
                                aria-hidden="true"
                            >
                                <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    d="M12 6v6l4 2m5-2a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z"
                                />
                            </svg>
                        </span>
                        <div class="min-w-0">
                            <p
                                class="text-[10px] font-medium tracking-[0.16em] text-slate-500 uppercase"
                            >
                                Lobby
                            </p>
                            <h2
                                class="mt-0.5 text-lg font-semibold text-gray-100"
                            >
                                {{
                                    showStartButton
                                        ? 'Ready when you are'
                                        : 'Waiting for the host'
                                }}
                            </h2>
                            <p class="mt-1 max-w-lg text-sm text-slate-400">
                                {{
                                    showStartButton
                                        ? `${game.players.length} players ready. Roles are assigned at random.`
                                        : 'The host will start the game shortly.'
                                }}
                            </p>
                        </div>
                    </div>

                    <button
                        v-if="showStartButton"
                        type="button"
                        class="btn-brand-solid shrink-0 disabled:cursor-not-allowed disabled:border-slate-600 disabled:bg-slate-700 disabled:text-slate-400"
                        :disabled="starting"
                        @click="startGame"
                    >
                        <span
                            v-if="starting"
                            class="inline-flex items-center gap-2"
                        >
                            <svg
                                class="h-4 w-4 animate-spin"
                                xmlns="http://www.w3.org/2000/svg"
                                fill="none"
                                viewBox="0 0 24 24"
                                aria-hidden="true"
                            >
                                <circle
                                    class="opacity-25"
                                    cx="12"
                                    cy="12"
                                    r="10"
                                    stroke="currentColor"
                                    stroke-width="4"
                                />
                                <path
                                    class="opacity-75"
                                    fill="currentColor"
                                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                                />
                            </svg>
                            Starting…
                        </span>
                        <span v-else>Start game</span>
                    </button>
                </div>
            </section>

            <section
                v-if="isEnded && !winnerBanner"
                class="mt-5 border border-amber-400/20 bg-amber-400/10 px-5 py-4"
            >
                <h2 class="text-base font-semibold text-amber-200">
                    This game was ended by the host
                </h2>
                <p class="mt-1 text-sm text-amber-200/70">
                    It stopped before a winner was decided. The log below is
                    preserved.
                </p>
            </section>

            <section
                v-if="isAbandoned"
                class="mt-5 border border-red-400/20 bg-red-950/15 px-5 py-4"
            >
                <h2 class="text-base font-semibold text-red-200">
                    This game was abandoned
                </h2>
                <p class="mt-1 text-sm text-red-200/70">
                    It stopped before a winner was decided. The log below is
                    preserved.
                </p>
            </section>

            <div
                class="mt-6 grid gap-5 lg:grid-cols-[minmax(0,17rem)_minmax(0,1fr)] lg:items-start"
            >
                <aside class="min-w-0 space-y-2.5 lg:sticky lg:top-6">
                    <div class="flex items-center justify-between gap-3 px-0.5">
                        <div class="flex items-baseline gap-2">
                            <h2 class="text-sm font-semibold text-slate-300">
                                Players
                            </h2>
                            <span class="text-[11px] text-slate-500"
                                >{{ aliveCount }}/{{
                                    game.players.length
                                }}
                                alive</span
                            >
                        </div>
                        <button
                            v-if="!isPending"
                            type="button"
                            class="rounded-md px-2 py-1 text-xs font-medium transition"
                            :class="
                                showAllRoles
                                    ? 'bg-white/10 text-white'
                                    : 'bg-dark-tertiary text-slate-400 hover:text-slate-200'
                            "
                            @click="showAllRoles = !showAllRoles"
                        >
                            {{ showAllRoles ? 'Hide roles' : 'Reveal roles' }}
                        </button>
                    </div>
                    <div class="space-y-2">
                        <PlayerCard
                            v-for="player in game.players"
                            :key="player.id"
                            :player="displayPlayer(player)"
                            :is-eliminated="eliminatedPlayerIds.has(player.id)"
                            :revealed-role="
                                revealedRoles.get(player.id) ?? null
                            "
                        />
                    </div>
                </aside>

                <div class="min-w-0">
                    <GameLog :events="allEvents" :players="playerMap" />
                </div>
            </div>
        </div>
    </GameLayout>
</template>
