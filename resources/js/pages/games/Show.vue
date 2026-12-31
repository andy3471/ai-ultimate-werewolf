<script setup lang="ts">
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import GameBackdrop from '@/components/game/GameBackdrop.vue';
import GameLog from '@/components/game/GameLog.vue';
import GameTable from '@/components/game/GameTable.vue';
import HumanActionPanel from '@/components/game/HumanActionPanel.vue';
import RoleTooltip from '@/components/game/RoleTooltip.vue';
import VoiceRoomControls from '@/components/game/VoiceRoomControls.vue';
import { useAudioQueue } from '@/composables/useAudioQueue';
import { useGameChannel } from '@/composables/useGameChannel';
import { usePresence } from '@/composables/usePresence';
import GameLayout from '@/layouts/GameLayout.vue';
import {
    formatDateTime,
    gameStatusMeta,
    modelLabel,
    phaseDescription as defaultPhaseDescription,
    providerColor,
    isVisibleLogEvent,
    roleEntries as buildRoleEntries,
    roleMeta,
    winnerDisplay,
} from '@/lib/game';
import { routes } from '@/routes';
import type {
    GameData,
    GameEventData,
    GameRole,
    GameTeam,
    PlayerData,
    SettingData,
} from '@/types';

type HowlPlayer = {
    id: string;
    name: string;
    role: string;
    perceived_role?: string;
    alive: boolean;
    final_vote_used: boolean;
};

type HowlEvent = {
    sequence: number;
    type: string;
    message?: string;
    actor_id?: string;
    target_id?: string;
};

type HowlPrompt = {
    player_id: string;
    player_name: string;
    role: string;
    prompt: string;
    can_skip: boolean;
    target_ids: string[];
};

type HowlState = {
    phase: string;
    night: number;
    day: number;
    status: string;
    winner?: string;
    players: HowlPlayer[];
    events: HowlEvent[];
    active_charge?: {
        sequence: number;
        accuser_id: string;
        accused_id: string;
        votes: Record<string, { Yes: boolean; Kind: string; TokenSpent: boolean }>;
    } | null;
    pending_hunter_id?: string;
    night_prompts?: HowlPrompt[];
    night_prompt_index?: number;
};

type ShareLink = {
    id: string;
    scope: 'join' | 'watch';
    created_at: string;
};

const props = withDefaults(
    defineProps<{
        game: GameData;
        canStart: boolean;
        canEnd: boolean;
        canManage?: boolean;
        canJoin?: boolean;
        shareLinks?: ShareLink[];
        setting?: SettingData | null;
        keeperName?: string;
        keeperSetupRoles?: string[];
        recommendedRoleCounts?: Record<string, number> | null;
        howlState?: HowlState | null;
        voiceEnabled?: boolean;
    }>(),
    {
        canManage: false,
        canJoin: true,
        shareLinks: () => [],
        setting: null,
        keeperName: '',
        keeperSetupRoles: () => [],
        recommendedRoleCounts: null,
        howlState: null,
    },
);

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));
const currentUserId = computed(() => {
    const user = page.props.auth?.user as { id?: string } | undefined;
    return user?.id ? String(user.id) : '';
});

const starting = ref(false);
const ending = ref(false);
const settingOpen = ref(false);
const rightPanel = ref<'chat' | 'voice' | 'share' | 'keeper' | null>(null);
const keeperState = ref<HowlState | null>(props.howlState ?? null);
const keeperError = ref('');
const keeperBusy = ref(false);
const keeperTalk = ref('');
const keeperAccuserId = ref('');
const keeperAccusedId = ref('');
const keeperVoterId = ref('');
const keeperShotId = ref('');
const isHowlKeeper = computed(
    () =>
        !!keeperState.value &&
        !!currentUserId.value &&
        currentGame.value.keeper_user_id === currentUserId.value,
);
const howlPrompt = computed<HowlPrompt | null>(() => {
    const state = keeperState.value;
    if (!state || state.phase !== 'night') return null;
    const prompts = state.night_prompts ?? [];
    const index = state.night_prompt_index ?? 0;
    return prompts[index] ?? null;
});
const howlLiving = computed(() =>
    (keeperState.value?.players ?? []).filter((player) => player.alive),
);
const howlPlayersById = computed(() => {
    const map: Record<string, HowlPlayer> = {};
    for (const player of keeperState.value?.players ?? []) map[player.id] = player;
    return map;
});
const recentHowlEvents = computed(() =>
    [...(keeperState.value?.events ?? [])].reverse().slice(0, 40),
);
function roleLabel(role: string): string {
    return role.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}
async function keeperAction(payload: Record<string, unknown>) {
    if (keeperBusy.value) return;
    keeperBusy.value = true;
    keeperError.value = '';
    try {
        const response = await fetch(
            `/api/games/${currentGame.value.id}/keeper/actions`,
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
            keeperError.value =
                data?.errors?.keeper?.[0] ??
                data?.errors?.vote?.[0] ??
                data?.errors?.type?.[0] ??
                'Keeper action failed.';
            return;
        }
        if (data?.state) keeperState.value = data.state as HowlState;
        if (payload.type === 'keeper_say' && keeperTalk.value.trim()) {
            keeperTalk.value = '';
        }
    } catch {
        keeperError.value = 'Keeper action failed.';
    } finally {
        keeperBusy.value = false;
    }
}
const selectedRoles = ref<string[]>([...(props.keeperSetupRoles ?? [])]);
const castError = ref('');
const shareBusy = ref(false);
const shareError = ref('');
const generatedShareUrl = ref('');
const activeShareLinks = ref<ShareLink[]>([...(props.shareLinks ?? [])]);
const showAllRoles = ref(false);
const selectedPlayerId = ref<string | null>(null);
const actionTargetIds = ref<string[]>([]);
const actionTargetId = ref<string | null>(null);
const replayActive = ref(false);
const replayIndex = ref(0);
const replayPlaying = ref(false);

const polledGame = ref<GameData | null>(null);
const currentGame = computed<GameData>(() =>
    polledGame.value ? { ...props.game, ...polledGame.value } : props.game,
);
let statePollTimer: number | undefined;

watch(
    () => props.game,
    () => {
        polledGame.value = null;
    },
);

async function pollGameState() {
    if (seatBusy.value || starting.value || keeperBusy.value) {
        return;
    }
    try {
        const response = await fetch(routes.games.state(props.game.id), {
            headers: { Accept: 'application/json' },
        });
        if (!response.ok) {
            return;
        }
        const data = (await response.json()) as GameData;
        polledGame.value = data;
        for (const event of data.events ?? []) {
            enqueueEventAudio(event);
        }
        if (currentPhase.value !== data.phase) {
            currentPhase.value = data.phase;
            phaseDescription.value = '';
        }
        currentRound.value = data.round;
    } catch {
        // Polling is the fallback when Reverb is unavailable.
    }
}

const {
    enqueue: enqueueAudio,
    toggleMute,
    unlock: unlockAudio,
    clearQueue: clearAudioQueue,
    interrupt: interruptAudio,
    muted,
    isPlaying: audioPlaying,
    playingUrl,
} = useAudioQueue();

const seenAudioUrls = new Set<string>();
for (const event of props.game.events ?? []) {
    if (event.audio_url) {
        seenAudioUrls.add(event.audio_url);
    }
}

function enqueueAudioOnce(url: string | null | undefined) {
    if (!url || seenAudioUrls.has(url)) {
        return;
    }
    seenAudioUrls.add(url);
    enqueueAudio(url);
}

function enqueueEventAudio(event: GameEventData) {
    if (event.audio_url) {
        enqueueAudioOnce(event.audio_url);
    }
}

onMounted(() => {
    function handleFirstClick() {
        unlockAudio();
        document.removeEventListener('click', handleFirstClick);
    }
    document.addEventListener('click', handleFirstClick);

    function handleBargeIn() {
        interruptAudio();
    }
    window.addEventListener('werewolf:barge-in', handleBargeIn);
    onUnmounted(() =>
        window.removeEventListener('werewolf:barge-in', handleBargeIn),
    );

    if (
        window.location.search.includes('starting=1') &&
        props.game.status === 'pending'
    ) {
        starting.value = true;
        pollUntilStarted();
    }
});

const { markPresence } = usePresence(props.game.id);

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
    narrating: liveNarrating,
} = useGameChannel(props.game.id, {
    onEvent(event) {
        enqueueEventAudio(event);
    },
    onPhaseChanged(data) {
        enqueueAudioOnce(data.narration_audio_url);
    },
});

onMounted(() => {
    pollGameState();
    statePollTimer = window.setInterval(pollGameState, 2500);
});

onUnmounted(() => {
    if (statePollTimer) {
        window.clearInterval(statePollTimer);
    }
    stopReplayPlayback();
});

const allEvents = computed(() => {
    const initial = currentGame.value.events || [];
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

const visibleEvents = computed(() =>
    allEvents.value.filter((event) => isVisibleLogEvent(event)),
);
const replayEvents = computed(() => visibleEvents.value);
const replayPrefixEvents = computed(() =>
    replayActive.value
        ? replayEvents.value.slice(0, replayIndex.value + 1)
        : null,
);
const replayCurrentEvent = computed(() =>
    replayActive.value ? (replayEvents.value[replayIndex.value] ?? null) : null,
);

const displayedLiveEvent = computed<GameEventData | null>(() => {
    const events = visibleEvents.value;
    const latest = events[events.length - 1] ?? null;
    if (!latest) {
        return null;
    }
    if (!muted.value && audioPlaying.value && playingUrl.value) {
        for (let i = events.length - 1; i >= 0; i--) {
            const event = events[i];
            if (event?.audio_url === playingUrl.value) {
                return event;
            }
        }
    }
    return latest;
});

const displayedEvent = computed<GameEventData | null>(() =>
    replayActive.value ? replayCurrentEvent.value : displayedLiveEvent.value,
);

const phase = computed(() => {
    if (replayActive.value) {
        return replayCurrentEvent.value?.phase || currentGame.value.phase;
    }
    return currentPhase.value || currentGame.value.phase;
});
const round = computed(() => {
    if (replayActive.value) {
        return replayCurrentEvent.value?.round || currentGame.value.round;
    }
    return currentRound.value || currentGame.value.round;
});
const description = computed(() =>
    replayActive.value
        ? defaultPhaseDescription(phase.value)
        : phaseDescription.value || defaultPhaseDescription(phase.value),
);
const winner = computed(() => {
    if (replayActive.value) {
        for (const event of replayPrefixEvents.value ?? []) {
            if (
                event.type === 'game_end' &&
                typeof event.data?.winner === 'string'
            ) {
                return event.data.winner as GameTeam;
            }
        }
        return null;
    }
    return liveWinner.value || currentGame.value.winner;
});
const winnerBanner = computed(() =>
    winner.value ? winnerDisplay(winner.value) : null,
);
const tableNarration = computed(() => {
    if (replayActive.value) {
        return replayCurrentEvent.value?.type === 'narration'
            ? (replayCurrentEvent.value.message ?? null)
            : null;
    }
    if (displayedLiveEvent.value?.type === 'narration') {
        return displayedLiveEvent.value.message ?? liveNarration.value;
    }
    return liveNarration.value;
});
const logEvents = computed(
    () => replayPrefixEvents.value ?? allEvents.value,
);
const effectiveLogEvents = computed<GameEventData[]>(() => {
    if (!isHowlKeeper.value || !keeperState.value) {
        return logEvents.value;
    }
    return keeperState.value.events.map((event) => ({
        id: `howl-${event.sequence}`,
        round: keeperState.value?.night ?? 0,
        phase: keeperState.value?.phase ?? 'night',
        type: event.type,
        actor_player_id: event.actor_id ?? null,
        target_player_id: event.target_id ?? null,
        message: event.message ?? '',
        thinking: null,
        public_reasoning: null,
        is_public: true,
        created_at: '',
        audio_url: null,
        data: null,
    }));
});

const playerMap = computed(() => {
    const map: Record<
        string,
        { name: string; provider: string; model: string }
    > = {};
    for (const player of currentGame.value.players) {
        map[player.id] = {
            name: player.name,
            provider: player.provider,
            model: player.model,
        };
    }
    return map;
});

const isPending = computed(() => currentGame.value.status === 'pending');
const showStartButton = computed(
    () => isPending.value && props.canStart && humansReadyToStart.value,
);
const isEnded = computed(
    () => liveEnded.value || currentGame.value.status === 'ended',
);
const isLive = computed(
    () =>
        currentGame.value.status === 'running' ||
        (!!currentPhase.value &&
            currentPhase.value !== 'lobby' &&
            currentPhase.value !== 'game_over'),
);
const showHumanActions = computed(
    () =>
        isLive.value &&
        !!currentGame.value.viewer_player_id &&
        !replayActive.value,
);
const isFinished = computed(
    () =>
        currentGame.value.status === 'finished' ||
        currentGame.value.status === 'ended' ||
        phase.value === 'game_over' ||
        !!winner.value ||
        liveEnded.value,
);
const isAbandoned = computed(
    () => currentGame.value.status === 'failed' && !isFinished.value,
);
const showEndButton = computed(
    () =>
        props.canEnd &&
        !isPending.value &&
        !isFinished.value &&
        !isAbandoned.value,
);

const hasHumanSeats = computed(() =>
    seatPlayers.value.some((player) => player.controller === 'human'),
);
const mySeat = computed(() => {
    if (!currentUserId.value) {
        return null;
    }
    return (
        seatPlayers.value.find(
            (player) =>
                player.controller === 'human' &&
                player.user_id === currentUserId.value,
        ) ?? null
    );
});
const openHumanSeats = computed(
    () =>
        seatPlayers.value.filter(
            (player) => player.controller === 'human' && !player.user_id,
        ).length,
);
const humanSeats = computed(() =>
    seatPlayers.value.filter((player) => player.controller === 'human'),
);
const allHumansClaimed = computed(
    () => !hasHumanSeats.value || humanSeats.value.every((player) => !!player.user_id),
);
const allHumansReady = computed(
    () => !hasHumanSeats.value || humanSeats.value.every((player) => !!player.ready_at),
);
const claimedHumansReady = computed(() =>
    humanSeats.value.filter((player) => !!player.user_id).every((player) => !!player.ready_at),
);
const humansReadyToStart = computed(() => {
    if (currentGame.value.auto_fill_ai) {
        return claimedHumansReady.value;
    }
    return !hasHumanSeats.value || (allHumansClaimed.value && allHumansReady.value);
});
const keeperClaimedByMe = computed(
    () =>
        !!currentUserId.value &&
        currentGame.value.keeper_user_id === currentUserId.value,
);
const keeperClaimed = computed(() => !!currentGame.value.keeper_user_id);
const canClaimKeeper = computed(
    () =>
        authed.value &&
        isPending.value &&
        !keeperClaimed.value &&
        !mySeat.value,
);
const lastOpenSeat = computed(() =>
    [...seatPlayers.value]
        .reverse()
        .find((player) => player.controller === 'human' && !player.user_id) ?? null,
);
const settingRoleGroups = computed(() => {
    const roles = props.setting?.roles ?? [];
    const groups = [
        {
            key: 'pack',
            label: 'Pack',
            chip: 'border-red-300/25 bg-red-950/25 text-red-100 hover:border-red-300/50',
            selected: 'border-red-300/70 bg-red-500/20 text-red-50',
            header: 'text-red-200/80',
        },
        {
            key: 'villager',
            label: 'Village',
            chip: 'border-sky-300/20 bg-sky-950/20 text-sky-100 hover:border-sky-300/45',
            selected: 'border-sky-300/70 bg-sky-400/20 text-sky-50',
            header: 'text-sky-200/80',
        },
        {
            key: 'misled',
            label: 'Misled',
            chip: 'border-indigo-300/25 bg-indigo-950/25 text-indigo-100 hover:border-indigo-300/50',
            selected: 'border-indigo-300/70 bg-indigo-400/20 text-indigo-50',
            header: 'text-indigo-200/80',
        },
    ];
    return groups
        .map((group) => ({
            ...group,
            roles: roles.filter((role) =>
                group.key === 'pack'
                    ? role.team === 'pack'
                    : group.key === 'misled'
                      ? role.category === 'misled'
                      : role.team === 'village' && role.category !== 'misled',
            ),
        }))
        .filter((group) => group.roles.length > 0);
});
const watchOnly = computed(
    () =>
        authed.value &&
        !props.canJoin &&
        !mySeat.value &&
        openHumanSeats.value > 0,
);
const seatError = computed(() => {
    const errors = page.props.errors as Record<string, string> | undefined;
    return errors?.seat ?? errors?.players ?? errors?.seats ?? errors?.setup ?? null;
});
const seatBusy = ref(false);

function joinSeat(seatId?: string) {
    if (seatBusy.value) {
        return;
    }
    seatBusy.value = true;
    router.post(
        routes.games.join(props.game.id),
        seatId ? { seat_id: seatId } : {},
        {
            preserveScroll: true,
            onFinish: () => {
                seatBusy.value = false;
            },
        },
    );
}

function claimKeeper() {
    if (seatBusy.value) return;
    seatBusy.value = true;
    router.post(`/games/${currentGame.value.id}/keeper/claim`, {}, {
        preserveScroll: true,
        onFinish: () => { seatBusy.value = false; },
    });
}

function leaveKeeper() {
    if (seatBusy.value) return;
    seatBusy.value = true;
    router.delete(`/games/${currentGame.value.id}/keeper/claim`, {
        preserveScroll: true,
        onFinish: () => { seatBusy.value = false; },
    });
}

function addSeat() {
    if (seatBusy.value) return;
    seatBusy.value = true;
    router.post(`/games/${currentGame.value.id}/seats`, {}, {
        preserveScroll: true,
        onFinish: () => { seatBusy.value = false; },
    });
}

function removeSeat(seatId: string) {
    if (seatBusy.value) return;
    seatBusy.value = true;
    router.delete(`/games/${currentGame.value.id}/seats/${seatId}`, {
        preserveScroll: true,
        onFinish: () => { seatBusy.value = false; },
    });
}

function toggleCastRole(roleId: string) {
    if (!isPending.value) return;
    if (selectedRoles.value.includes(roleId)) {
        selectedRoles.value = selectedRoles.value.filter((id) => id !== roleId);
        return;
    }
    if (selectedRoles.value.length >= currentGame.value.players.length) return;
    selectedRoles.value = [...selectedRoles.value, roleId];
}

function toggleReady() {
    if (!mySeat.value || seatBusy.value) {
        return;
    }
    seatBusy.value = true;
    router.post(
        routes.games.ready(props.game.id),
        { ready: !mySeat.value.ready_at },
        {
            preserveScroll: true,
            onFinish: () => {
                seatBusy.value = false;
            },
        },
    );
}

function leaveSeat() {
    if (!mySeat.value || seatBusy.value) {
        return;
    }
    seatBusy.value = true;
    router.delete(routes.games.leave(props.game.id), {
        preserveScroll: true,
        onFinish: () => {
            seatBusy.value = false;
        },
    });
}

const statusMeta = computed(() => {
    if (replayActive.value) {
        return {
            label: 'Replay',
            pill: 'border-amber-300/30 bg-amber-300/10 text-amber-100',
            dot: 'bg-amber-300',
        };
    }
    return gameStatusMeta({
        isPending: isPending.value,
        isEnded: isEnded.value,
        hasWinner: !!winner.value,
        isFinished: isFinished.value,
        isAbandoned: isAbandoned.value,
    });
});

const statusNotice = computed(() => {
    if (replayActive.value) {
        return null;
    }
    if (isEnded.value && !winnerBanner.value) {
        return {
            title: 'This game was ended by the host',
            surface: 'border-amber-400/20 bg-amber-400/10',
            titleClass: 'text-amber-200',
            textClass: 'text-amber-200/70',
        };
    }
    if (isAbandoned.value) {
        return {
            title: 'This game was abandoned',
            surface: 'border-red-400/20 bg-red-950/15',
            titleClass: 'text-red-200',
            textClass: 'text-red-200/70',
        };
    }
    return null;
});

const seatPlayers = computed<PlayerData[]>(() => {
    if (replayActive.value) {
        const eliminated = new Set<string>();
        for (const event of replayPrefixEvents.value ?? []) {
            if (['death', 'elimination', 'hunter_shot'].includes(event.type)) {
                if (event.target_player_id) {
                    eliminated.add(event.target_player_id);
                }
            }
        }
        return currentGame.value.players.map((player) => {
            const isDead = eliminated.has(player.id);
            return {
                ...player,
                is_alive: !isDead,
                role: showAllRoles.value || isDead ? player.role : null,
            };
        });
    }
    if (isHowlKeeper.value && keeperState.value) {
        return currentGame.value.players.map((player) => {
            const howl = keeperState.value?.players.find(
                (entry) => entry.id === player.id,
            );
            return {
                ...player,
                is_alive: howl?.alive ?? player.is_alive,
                role: (howl?.role ?? player.role) as GameRole | null,
            };
        });
    }
    return currentGame.value.players.map((player) => {
        const eliminated =
            !player.is_alive || eliminatedPlayerIds.value.has(player.id);
        const revealed = revealedRoles.value.get(player.id) ?? null;
        const isOwn = player.id === currentGame.value.viewer_player_id;
        const visibleRole =
            isOwn || showAllRoles.value || eliminated || revealed
                ? (revealed ?? player.role)
                : null;

        return {
            ...player,
            is_alive: !eliminated,
            role: visibleRole as GameRole | null,
        };
    });
});

const aliveCount = computed(
    () => seatPlayers.value.filter((player) => player.is_alive).length,
);

type TableVote = 'yes' | 'no';

type TrialState = {
    nomineeId: string;
    nomineeName: string | null;
    nomineeLabel: string;
    nominatorName: string | null;
    votes: Record<string, TableVote>;
    tally: {
        yes: number;
        no: number;
        required: number;
        waiting: number;
    };
};

const trialState = computed<TrialState | null>(() => {
    if (phase.value !== 'day_voting') {
        return null;
    }

    const source = replayActive.value
        ? (replayPrefixEvents.value ?? [])
        : allEvents.value;
    const roundEvents = source.filter(
        (event) =>
            event.round === round.value && event.phase === 'day_voting',
    );

    let sessionStart = 0;
    for (let i = roundEvents.length - 1; i >= 0; i--) {
        if (roundEvents[i]?.type === 'nomination_block') {
            sessionStart = i + 1;
            break;
        }
    }
    const session = roundEvents.slice(sessionStart);

    const nominationResult = [...session]
        .reverse()
        .find(
            (event) =>
                event.type === 'nomination_result' &&
                Boolean(event.target_player_id),
        );
    const latestNomination = [...session]
        .reverse()
        .find(
            (event) =>
                event.type === 'nomination' &&
                Boolean(event.target_player_id),
        );
    const nomineeEvent = nominationResult ?? latestNomination;
    if (!nomineeEvent?.target_player_id) {
        return null;
    }

    const nomineeId = nomineeEvent.target_player_id;
    const hasSecond = session.some(
        (event) =>
            event.type === 'nomination_second' &&
            event.target_player_id === nomineeId,
    );

    const votes: Record<string, TableVote> = {};
    for (const event of session) {
        if (event.type !== 'vote' || !event.actor_player_id) {
            continue;
        }
        const rawVote = event.data?.vote;
        const vote: TableVote =
            rawVote === 'yes' || rawVote === 'no'
                ? rawVote
                : event.target_player_id === nomineeId
                  ? 'yes'
                  : 'no';
        votes[event.actor_player_id] = vote;
    }

    let yes = 0;
    let no = 0;
    for (const vote of Object.values(votes)) {
        if (vote === 'yes') {
            yes++;
        } else {
            no++;
        }
    }

    const nominatorId =
        nominationResult &&
        typeof nominationResult.data?.nominator_id === 'string'
            ? nominationResult.data.nominator_id
            : latestNomination?.actor_player_id;

    return {
        nomineeId,
        nomineeName: playerMap.value[nomineeId]?.name ?? null,
        nomineeLabel: nominationResult
            ? hasSecond
                ? 'On trial'
                : 'Awaiting second'
            : 'Nominated',
        nominatorName:
            nominatorId && playerMap.value[nominatorId]
                ? playerMap.value[nominatorId].name
                : null,
        votes,
        tally: {
            yes,
            no,
            required: Math.floor(aliveCount.value / 2) + 1,
            waiting: Math.max(0, aliveCount.value - Object.keys(votes).length),
        },
    };
});

const activePlayerId = computed(() => {
    const event = displayedEvent.value;
    if (!event || event.type === 'narration') {
        return null;
    }
    return event.actor_player_id;
});

const narratorActive = computed(() => {
    if (replayActive.value) {
        return replayCurrentEvent.value?.type === 'narration';
    }
    if (!isLive.value || isFinished.value) {
        return false;
    }
    if (displayedEvent.value) {
        return displayedEvent.value.type === 'narration';
    }
    return liveNarrating.value;
});

const addressedPlayerId = computed(() => {
    const event = displayedEvent.value;
    if (!event || event.type !== 'discussion') {
        return null;
    }
    const addressed = event.data?.addressed_player_id;
    if (typeof addressed === 'string' && addressed) {
        return addressed;
    }
    return event.target_player_id ?? null;
});

const roleEntries = computed(() =>
    buildRoleEntries(currentGame.value.role_distribution),
);

const NIGHT_ACTION_LABELS: Record<string, string> = {
    werewolf_kill: 'attacks',
    seer_investigate: 'investigates',
    bodyguard_protect: 'protects',
};

const tableActions = computed(() => {
    if (phase.value !== 'night' && phase.value !== 'dawn') {
        return [];
    }
    const source = replayActive.value
        ? (replayPrefixEvents.value ?? [])
        : allEvents.value;
    return source
        .filter(
            (event) =>
                event.round === round.value &&
                event.phase === 'night' &&
                event.type in NIGHT_ACTION_LABELS &&
                event.actor_player_id &&
                event.target_player_id,
        )
        .map((event) => ({
            id: event.id,
            actorId: event.actor_player_id as string,
            targetId: event.target_player_id as string,
            kind: event.type,
            label: NIGHT_ACTION_LABELS[event.type] ?? event.type,
        }));
});

function speechFromEvent(event: GameEventData | null) {
    if (
        !event ||
        !['discussion', 'defense_speech', 'dying_speech'].includes(event.type) ||
        !event.actor_player_id ||
        !event.message
    ) {
        return null;
    }
    const addressedRaw = event.data?.addressed_player_id;
    const addressedId =
        typeof addressedRaw === 'string'
            ? addressedRaw
            : event.type === 'discussion'
              ? event.target_player_id
              : null;
    const addressedName =
        addressedId && playerMap.value[addressedId]
            ? playerMap.value[addressedId].name
            : null;
    return {
        actorId: event.actor_player_id,
        message: event.message,
        addressedName,
        label:
            event.type === 'defense_speech'
                ? 'Defense'
                : event.type === 'dying_speech'
                  ? 'Last words'
                  : null,
    };
}

const latestSpeech = computed(() => {
    if (replayActive.value) {
        return speechFromEvent(replayCurrentEvent.value);
    }
    if (!isLive.value || isFinished.value) {
        return null;
    }
    return speechFromEvent(displayedEvent.value);
});

const selectedPlayer = computed(
    () =>
        seatPlayers.value.find(
            (player) => player.id === selectedPlayerId.value,
        ) ?? null,
);

const selectedPlayerRole = computed(() => {
    if (!selectedPlayer.value?.role) {
        return null;
    }
    return roleMeta(selectedPlayer.value.role);
});

function toggleSelectedPlayer(playerId: string) {
    selectedPlayerId.value =
        selectedPlayerId.value === playerId ? null : playerId;
}

function setActionTargets(playerIds: string[]) {
    actionTargetIds.value = playerIds;
    if (actionTargetId.value && !playerIds.includes(actionTargetId.value)) {
        actionTargetId.value = null;
    }
}

function handleSeatSelect(playerId: string) {
    if (isPending.value) {
        const player = seatPlayers.value.find((p) => p.id === playerId);
        if (
            player &&
            player.controller === 'human' &&
            !player.user_id &&
            authed.value &&
            props.canJoin &&
            !mySeat.value &&
            !keeperClaimedByMe.value
        ) {
            joinSeat(playerId);
            return;
        }
        toggleSelectedPlayer(playerId);
        return;
    }
    if (replayActive.value || !isLive.value) {
        toggleSelectedPlayer(playerId);
        return;
    }
    if (actionTargetIds.value.includes(playerId)) {
        actionTargetId.value = playerId;
        selectedPlayerId.value = null;
        return;
    }
    toggleSelectedPlayer(playerId);
}

let replayTimer: number | undefined;
let replayAudio: HTMLAudioElement | null = null;
let replayRun = 0;

function readingMs(event: GameEventData | null): number {
    const words = (event?.message ?? '')
        .split(/\s+/)
        .filter(Boolean).length;
    return Math.max(1500, Math.min(7000, 700 + words * 220));
}

function stopReplayPlayback() {
    replayRun++;
    if (replayTimer) {
        window.clearTimeout(replayTimer);
        replayTimer = undefined;
    }
    if (replayAudio) {
        replayAudio.onended = null;
        replayAudio.onerror = null;
        replayAudio.pause();
        replayAudio = null;
    }
}

function advanceReplay() {
    if (!replayPlaying.value) {
        return;
    }
    if (replayIndex.value >= replayEvents.value.length - 1) {
        replayPlaying.value = false;
        return;
    }
    replayIndex.value++;
    scheduleReplayStep();
}

function scheduleReplayStep() {
    stopReplayPlayback();
    if (!replayPlaying.value) {
        return;
    }
    const runId = replayRun;
    const event = replayEvents.value[replayIndex.value] ?? null;
    const schedule = (ms: number) => {
        replayTimer = window.setTimeout(() => {
            if (runId === replayRun) {
                advanceReplay();
            }
        }, ms);
    };
    if (event?.audio_url && !muted.value) {
        const audio = new Audio(event.audio_url);
        replayAudio = audio;
        audio.onloadedmetadata = () => {
            if (
                runId === replayRun &&
                Number.isFinite(audio.duration) &&
                audio.duration > 0
            ) {
                schedule(audio.duration * 1000 + 2000);
            }
        };
        audio.onended = () => {
            if (runId === replayRun) {
                schedule(250);
            }
        };
        audio.onerror = () => {
            if (runId === replayRun) {
                schedule(readingMs(event));
            }
        };
        audio.play().catch(() => {
            if (runId === replayRun) {
                schedule(readingMs(event));
            }
        });
    } else {
        schedule(readingMs(event));
    }
}

function startReplay() {
    clearAudioQueue();
    replayActive.value = true;
    replayIndex.value = 0;
    replayPlaying.value = true;
    scheduleReplayStep();
}

function toggleReplayPlay() {
    replayPlaying.value = !replayPlaying.value;
    if (replayPlaying.value) {
        scheduleReplayStep();
    } else {
        stopReplayPlayback();
    }
}

function restartReplay() {
    replayIndex.value = 0;
    replayPlaying.value = true;
    scheduleReplayStep();
}

function seekReplay(index: number) {
    replayIndex.value = Math.max(
        0,
        Math.min(index, replayEvents.value.length - 1),
    );
    if (replayPlaying.value) {
        scheduleReplayStep();
    } else {
        stopReplayPlayback();
    }
}

function onReplaySeek(event: Event) {
    seekReplay(Number((event.target as HTMLInputElement).value));
}

function exitReplay() {
    replayActive.value = false;
    replayPlaying.value = false;
    stopReplayPlayback();
    clearAudioQueue();
}

const logEmptyTitle = computed(() => {
    if (isPending.value) {
        return 'Waiting for the game to begin';
    }
    if (isFinished.value || isEnded.value || isAbandoned.value) {
        return 'No events were recorded';
    }
    return 'The village is quiet';
});

const logEmptyDescription = computed(() => {
    if (isPending.value) {
        return 'Talk, votes, thoughts and night actions will appear here.';
    }
    if (isFinished.value || isEnded.value || isAbandoned.value) {
        return 'This game has no log entries to replay.';
    }
    return 'The next speech, vote or night action will appear here.';
});

async function startGame() {
    if (starting.value) return;
    starting.value = true;
    markPresence();
    castError.value = '';
    const currentIsKeeper =
        !!currentUserId.value &&
        currentGame.value.keeper_user_id === currentUserId.value;
    if (currentGame.value.setting_id === 'starter-werewolves' && currentIsKeeper) {
        castError.value = '';
        try {
            const response = await fetch(`/api/games/${currentGame.value.id}/keeper/setup`, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-CSRF-TOKEN': csrfToken(),
                },
                body: JSON.stringify({ roles: selectedRoles.value }),
            });
            if (!response.ok) {
                const data = await response.json().catch(() => null);
                castError.value = data?.errors?.roles?.[0] ?? 'Choose a legal cast before starting.';
                starting.value = false;
                return;
            }
        } catch {
            castError.value = 'Could not save the cast before starting.';
            starting.value = false;
            return;
        }
    }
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

function csrfToken(): string {
    return (
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')
            ?.content ?? ''
    );
}

async function createShareLink(scope: 'join' | 'watch') {
    if (shareBusy.value) {
        return;
    }
    shareBusy.value = true;
    shareError.value = '';
    try {
        const response = await fetch(routes.games.shareLinks(currentGame.value.id), {
            method: 'POST',
            headers: {
                Accept: 'application/json',
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': csrfToken(),
            },
            body: JSON.stringify({ scope }),
        });
        if (!response.ok) {
            throw new Error('share link failed');
        }
        const data = (await response.json()) as {
            id: string;
            scope: 'join' | 'watch';
            url: string;
        };
        generatedShareUrl.value = data.url;
        activeShareLinks.value.unshift({
            id: data.id,
            scope: data.scope,
            created_at: new Date().toISOString(),
        });
        await navigator.clipboard?.writeText(data.url).catch(() => {});
    } catch {
        shareError.value = 'Could not create a share link. Try again.';
    } finally {
        shareBusy.value = false;
    }
}

async function revokeShareLink(linkId: string) {
    if (shareBusy.value) {
        return;
    }
    shareBusy.value = true;
    shareError.value = '';
    try {
        const response = await fetch(
            routes.games.shareLink(currentGame.value.id, linkId),
            {
                method: 'DELETE',
                headers: {
                    Accept: 'application/json',
                    'X-CSRF-TOKEN': csrfToken(),
                },
            },
        );
        if (!response.ok) {
            throw new Error('revoke failed');
        }
        activeShareLinks.value = activeShareLinks.value.filter(
            (link) => link.id !== linkId,
        );
    } catch {
        shareError.value = 'Could not revoke that link. Try again.';
    } finally {
        shareBusy.value = false;
    }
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
</script>

<template>
    <GameLayout hide-footer>
        <Head :title="currentGame.name" />

        <div
            class="game-canvas relative isolate min-h-[calc(100vh-4rem)] overflow-hidden text-stone-100"
        >
            <GameBackdrop :phase="phase" />
            <div class="relative z-10 min-h-[calc(100vh-4rem)]">
                <div class="relative min-h-[calc(100vh-4rem)]">
                    <header class="absolute inset-x-0 top-0 z-30 p-4 sm:p-6">
                        <div
                            class="flex flex-wrap items-start justify-between gap-4"
                        >
                            <div class="min-w-0">
                                <Link
                                    :href="routes.games.index"
                                    class="text-xs text-stone-300/60 transition hover:text-stone-100"
                                >
                                    ← All games
                                </Link>
                                <div
                                    class="mt-1.5 flex flex-wrap items-center gap-2.5"
                                >
                                    <h1
                                        class="text-2xl font-semibold tracking-tight text-stone-50 drop-shadow-[0_2px_8px_rgba(0,0,0,0.7)] sm:text-3xl"
                                    >
                                        {{ currentGame.name }}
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
                                    class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-stone-300/65"
                                >
                                    <span
                                        >{{ currentGame.players.length }} players</span
                                    >
                                    <span
                                        v-if="!isPending"
                                        class="text-stone-500"
                                        >·</span
                                    >
                                    <span v-if="!isPending"
                                        >{{ aliveCount }} alive</span
                                    >
                                    <span v-if="round > 0" class="text-stone-500"
                                        >·</span
                                    >
                                    <span v-if="round > 0"
                                        >Round {{ round }}</span
                                    >
                                    <span class="text-stone-500">·</span>
                                    <span
                                        class="text-stone-400/70"
                                        title="Anyone can watch live or view the replay without logging in"
                                        >Public table</span
                                    >
                                    <span class="hidden text-stone-500 sm:inline"
                                        >·</span
                                    >
                                    <span class="hidden text-stone-400/60 sm:inline">{{
                                        formatDateTime(currentGame.created_at)
                                    }}</span>
                                </div>
                            </div>

                            <div class="flex shrink-0 items-center gap-2">
                                <button
                                    v-if="showStartButton"
                                    type="button"
                                    class="btn-brand-solid disabled:cursor-not-allowed disabled:border-slate-600 disabled:bg-slate-700 disabled:text-slate-400"
                                    :disabled="starting"
                                    @click="startGame"
                                >
                                    {{ starting ? 'Starting…' : 'Start game' }}
                                </button>
                                <button
                                    v-if="!replayActive && !isLive && visibleEvents.length > 0"
                                    type="button"
                                    class="inline-flex items-center gap-2 rounded-md border border-amber-200/40 bg-amber-100/10 px-3 py-2 text-sm font-medium text-amber-50 transition hover:bg-amber-100/15"
                                    @click="startReplay"
                                >
                                    ▶ Watch replay
                                </button>
                                <Link
                                    v-if="authed && !isPending && !replayActive"
                                    :href="`${routes.games.create}?from=${currentGame.id}`"
                                    class="inline-flex items-center gap-2 rounded-md border border-amber-100/20 bg-black/35 px-3 py-2 text-sm font-medium text-stone-100 transition hover:bg-black/55"
                                >
                                    Rematch
                                </Link>
                                <button
                                    v-if="showEndButton"
                                    type="button"
                                    class="inline-flex items-center gap-2 rounded-md border border-red-300/25 bg-black/35 px-3 py-2 text-sm font-medium text-red-100/90 transition hover:border-red-300/40 hover:bg-red-950/40 disabled:cursor-not-allowed disabled:opacity-60"
                                    :disabled="ending"
                                    @click="endGame"
                                >
                                    {{ ending ? 'Ending…' : 'End game' }}
                                </button>
</div>
                        </div>
                    </header>

                    <div
                        class="pointer-events-none absolute inset-x-0 top-24 z-30 flex flex-col items-center gap-3 px-4 sm:top-28"
                    >
                        <div
                            v-if="isFinished && winnerBanner"
                            :class="[
                                'pointer-events-auto flex max-w-lg items-center gap-4 rounded-xl border border-amber-100/20 bg-[#14120f] px-5 py-4',
                            ]"
                        >
                            <span
                                class="flex h-11 w-11 shrink-0 items-center justify-center rounded-full border border-amber-100/20 bg-black/40 text-lg font-semibold text-amber-100"
                                aria-hidden="true"
                            >
                                {{ winnerBanner.icon }}
                            </span>
                            <div class="min-w-0">
                                <p
                                    class="text-[10px] font-medium tracking-[0.18em] text-stone-400 uppercase"
                                >
                                    Result
                                </p>
                                <h2
                                    class="mt-0.5 text-xl font-semibold tracking-tight text-stone-50"
                                >
                                    {{ winnerBanner.label }}
                                </h2>
                                <p
                                    v-if="winnerMessage"
                                    class="mt-1 text-sm text-stone-300/80"
                                >
                                    {{ winnerMessage }}
                                </p>
                            </div>
                        </div>

                        <section
                            v-if="statusNotice"
                            :class="[
                                'pointer-events-auto max-w-lg rounded-xl border bg-[#14120f] px-5 py-4',
                                statusNotice.surface,
                            ]"
                        >
                            <h2
                                :class="[
                                    'text-base font-semibold',
                                    statusNotice.titleClass,
                                ]"
                            >
                                {{ statusNotice.title }}
                            </h2>
                            <p
                                :class="[
                                    'mt-1 text-sm',
                                    statusNotice.textClass,
                                ]"
                            >
                                It stopped before a winner was decided. The
                                log is preserved.
                            </p>
                        </section>
                    </div>

                    <GameTable
                        :players="seatPlayers"
                        :phase="phase"
                        :round="round"
                        :description="description"
                        :narration="tableNarration"
                        :active-player-id="activePlayerId"
                        :narrator-active="narratorActive"
                        :addressed-player-id="addressedPlayerId"
                        :selected-player-id="selectedPlayerId"
                        :nominee-id="trialState?.nomineeId ?? null"
                        :nominee-label="trialState?.nomineeLabel ?? null"
                        :nominee-name="trialState?.nomineeName ?? null"
                        :nominator-name="trialState?.nominatorName ?? null"
                        :votes="trialState?.votes ?? {}"
                        :vote-tally="trialState?.tally ?? null"
                        :actions="tableActions"
                        :speech="latestSpeech"
                        :targetable-ids="actionTargetIds"
                        :selected-target-id="actionTargetId"
                        :center-action-active="isPending || showHumanActions || (isHowlKeeper && !!keeperState)"
                        :my-player-id="mySeat?.id ?? null"
                        :pending-lobby="isPending"
                        @select="handleSeatSelect"
                        @leave-seat="leaveSeat"
                    >
                        <template #center-action>
                            <div
                                v-if="isPending && hasHumanSeats"
                                class="flex w-full flex-col items-center gap-2 md:pointer-events-none md:relative md:block md:h-full"
                            >
                                <div
                                    class="pointer-events-auto md:absolute md:top-1/2 md:left-1/2 md:-translate-x-1/2 md:-translate-y-1/2"
                                >
                                <div
                                    class="mx-auto flex h-60 w-60 flex-col items-center justify-center overflow-hidden rounded-full border border-amber-100/25 bg-[#14120f] px-6 py-4 text-center shadow-[0_0_0_6px_#12110f,0_0_0_7px_rgba(214,178,112,0.22)]"
                                >
                                    <p class="text-[10px] font-medium tracking-[0.2em] text-stone-400 uppercase">
                                        Keeper
                                    </p>
                                    <p class="mt-1 text-[11px] leading-snug font-medium text-stone-200">
                                        {{ keeperClaimedByMe ? 'You are Keeper' : keeperClaimed ? `${keeperName || 'Human'} is Keeper` : 'Open seat · AI if unclaimed' }}
                                    </p>
                                    <div class="mt-1.5 flex justify-center gap-1.5">
                                        <button
                                            v-if="canClaimKeeper"
                                            type="button"
                                            class="rounded-md border border-amber-100/20 bg-black/35 px-2 py-1 text-[10px] font-medium text-stone-200 transition hover:bg-black/55 disabled:opacity-50"
                                            :disabled="seatBusy"
                                            @click="claimKeeper"
                                        >
                                            Claim Keeper
                                        </button>
                                        <button
                                            v-if="keeperClaimedByMe"
                                            type="button"
                                            class="rounded-md border border-amber-100/15 bg-black/30 px-2 py-1 text-[10px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                                            :disabled="seatBusy"
                                            @click="leaveKeeper"
                                        >
                                            Leave Keeper
                                        </button>
                                    </div>
                                    <button
                                        v-if="keeperClaimedByMe && setting && currentGame.setting_id === setting.id"
                                        type="button"
                                        class="mt-2 rounded-md border border-amber-200/35 bg-amber-200/10 px-2.5 py-1 text-[10px] font-medium text-amber-100 transition hover:bg-amber-200/20"
                                        @click="settingOpen = true"
                                    >
                                        Choose cast ({{ selectedRoles.length }}/{{ currentGame.players.length }})
                                    </button>
                                    <p v-if="castError" class="mt-1 text-[9px] text-red-200">{{ castError }}</p>
                                </div>
                                </div>
                                <div class="pointer-events-auto flex flex-col items-center gap-2 md:absolute md:top-[calc(50%+8rem)] md:left-1/2 md:w-[22rem] md:-translate-x-1/2">
                                <p
                                    v-if="seatError"
                                    class="max-w-[17rem] text-xs text-red-200/90"
                                    role="alert"
                                >
                                    {{ seatError }}
                                </p>

                                <template v-if="mySeat">
                                    <button
                                        type="button"
                                        class="rounded-md border px-3 py-1.5 text-xs font-medium transition disabled:opacity-60"
                                        :class="
                                            mySeat.ready_at
                                                ? 'border-amber-100/25 bg-black/35 text-stone-300 hover:bg-black/55'
                                                : 'btn-brand-solid'
                                        "
                                        :disabled="seatBusy"
                                        @click="toggleReady"
                                    >
                                        {{
                                            mySeat.ready_at
                                                ? 'Not ready'
                                                : 'Ready up'
                                        }}
                                    </button>
                                </template>
                                <Link
                                    v-if="!authed"
                                    :href="routes.login"
                                    class="text-xs font-medium text-sky-200 underline decoration-sky-200/40 underline-offset-2 hover:text-sky-100"
                                >
                                    Log in to join a seat
                                </Link>
                                <p
                                    v-else-if="watchOnly"
                                    class="max-w-[17rem] text-[10px] leading-relaxed text-stone-400"
                                >
                                    This is a watch-only link. Ask the host for a join link to claim a seat.
                                </p>
                                <p
                                    v-else-if="openHumanSeats === 0 && !mySeat"
                                    class="text-xs text-stone-400"
                                >
                                    All human seats are claimed.
                                </p>
                                <p
                                    v-if="props.canStart && !humansReadyToStart"
                                    class="max-w-[17rem] text-[10px] leading-relaxed text-stone-500"
                                >
                                    {{
                                        currentGame.auto_fill_ai
                                            ? 'Ready up when you have claimed a seat. Open seats become AI when you press Start.'
                                            : allHumansClaimed
                                              ? 'Waiting for all human players to ready up.'
                                              : 'Waiting for all human seats to be claimed.'
                                    }}
                                </p>
                                </div>
                            </div>
                            <template v-else-if="isHowlKeeper && keeperState">
                                <section class="mx-auto w-full max-w-[18rem] rounded-xl border border-amber-100/15 bg-[#11100e]/95 px-3 py-2 text-center shadow-[0_10px_30px_rgba(0,0,0,0.45)]">
                                    <div class="mb-1.5 flex items-center justify-between text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase">
                                        <span>Keeper · {{ keeperState.phase }}</span>
                                        <span>Night {{ keeperState.night }} · Day {{ keeperState.day }}</span>
                                    </div>
                                    <p v-if="keeperError" class="mb-1.5 rounded border border-red-400/25 bg-red-950/20 px-2 py-1 text-[11px] text-red-200">{{ keeperError }}</p>
                                    <template v-if="keeperState.phase === 'night'">
                                        <template v-if="howlPrompt">
                                            <p class="text-[11px] font-medium text-stone-200">{{ howlPrompt.player_name }} — {{ roleLabel(howlPrompt.role) }}</p>
                                            <p class="mt-0.5 text-[10px] text-stone-400">{{ howlPrompt.prompt }}</p>
                                            <div class="mt-1.5 grid grid-cols-2 gap-1">
                                                <button v-for="targetId in howlPrompt.target_ids" :key="targetId" type="button" class="rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1 text-[10px] text-stone-200 hover:border-amber-200/50 hover:text-white disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'night_action', player_id: howlPrompt.player_id, target_id: targetId })">{{ howlPlayersById[targetId]?.name ?? targetId }}</button>
                                                <button v-if="howlPrompt.can_skip" type="button" class="rounded-md border border-amber-100/15 bg-black/25 px-2 py-1 text-[10px] text-stone-300 hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'night_action', player_id: howlPrompt.player_id, skip: true })">Skip</button>
                                            </div>
                                        </template>
                                        <button v-else type="button" class="btn-brand-solid w-full justify-center px-2 py-1.5 text-[11px] disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'resolve_night' })">Resolve night</button>
                                    </template>
                                    <template v-else-if="keeperState.phase === 'dawn'">
                                        <template v-if="keeperState.pending_hunter_id">
                                            <p class="text-[11px] text-stone-300">Hunter shot pending — choose a living target.</p>
                                            <div class="mt-1.5 grid grid-cols-2 gap-1">
                                                <button v-for="player in howlLiving" :key="player.id" type="button" class="rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1 text-[10px] text-stone-200 hover:border-amber-200/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'hunter_shot', target_id: player.id })">{{ player.name }}</button>
                                            </div>
                                        </template>
                                        <button v-else type="button" class="btn-brand-solid w-full justify-center px-2 py-1.5 text-[11px] disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'start_day' })">Start day</button>
                                    </template>
                                    <template v-else-if="keeperState.phase === 'day' || keeperState.phase === 'dusk'">
                                        <div class="flex flex-col gap-1.5">
                                            <button v-if="keeperState.phase === 'day'" type="button" class="btn-brand-solid w-full justify-center px-2 py-1.5 text-[11px] disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'end_day' })">End day → next night</button>
                                            <button type="button" class="rounded-md border border-sky-300/30 bg-sky-400/10 px-2 py-1.5 text-[11px] font-medium text-sky-100 hover:bg-sky-400/20" @click="rightPanel = 'keeper'">Open Keeper panel for charges & votes</button>
                                        </div>
                                    </template>
                                    <template v-else>
                                        <p class="text-[11px] text-stone-400">Game over<span v-if="keeperState.winner"> · {{ keeperState.winner }} wins</span></p>
                                    </template>
                                </section>
                            </template>
                            <template v-else>
                                <button
                                    v-if="showStartButton"
                                    type="button"
                                    class="btn-brand-solid disabled:cursor-not-allowed disabled:border-slate-600 disabled:bg-slate-700 disabled:text-slate-400"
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
                                <p
                                    v-else-if="isPending"
                                    class="text-xs text-stone-400"
                                >
                                    Waiting for the host to start…
                                </p>
                            </template>
                            <HumanActionPanel
                                v-if="showHumanActions"
                                :game="currentGame"
                                :voice-enabled="voiceEnabled ?? false"
                                :selected-target-id="actionTargetId"
                                @targets="setActionTargets"
                            />
                        </template>
                    </GameTable>

                    <div
                        v-if="isPending && canManage && currentGame.auto_fill_ai"
                        class="absolute bottom-5 left-1/2 z-30 flex -translate-x-1/2 items-center gap-2 rounded-full border border-amber-100/15 bg-[#11100e]/95 px-2 py-1.5 shadow-[0_8px_24px_rgba(0,0,0,0.45)]"
                    >
                        <button
                            type="button"
                            class="rounded-full border border-amber-100/15 bg-black/30 px-3 py-1 text-[11px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                            :disabled="seatBusy || currentGame.players.length >= (setting?.max_players ?? 12)"
                            @click="addSeat"
                        >
                            + Open seat
                        </button>
                        <button
                            type="button"
                            class="rounded-full border border-amber-100/15 bg-black/30 px-3 py-1 text-[11px] font-medium text-stone-300 transition hover:bg-black/50 disabled:opacity-50"
                            :disabled="seatBusy || !lastOpenSeat || currentGame.players.length <= (setting?.min_players ?? 5)"
                            @click="lastOpenSeat && removeSeat(lastOpenSeat.id)"
                        >
                            − Remove open seat
                        </button>
                    </div>

                    <div
                        class="absolute inset-x-0 bottom-0 z-30 hidden flex-wrap items-end justify-between gap-3 p-4 sm:p-6 md:flex"
                    >
                        <div
                            v-if="roleEntries.length > 0 && !isPending"
                            class="flex max-w-[calc(100%-11rem)] flex-wrap items-center gap-1.5 rounded-xl border border-amber-100/15 bg-[#11100e] px-3 py-2"
                        >
                            <span
                                class="mr-1 text-[10px] font-medium tracking-[0.16em] text-stone-400 uppercase"
                                >Roles in play</span
                            >
                            <RoleTooltip
                                v-for="entry in roleEntries"
                                :key="entry.role"
                                :role="entry.role"
                            >
                                <span
                                    :class="[
                                        'inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-medium text-stone-100 ring-1 ring-amber-100/10',
                                        entry.bg,
                                    ]"
                                >
                                    <span
                                        class="text-[10px] font-semibold text-stone-300/70"
                                        aria-hidden="true"
                                        >{{ entry.mark }}</span
                                    >
                                    <span
                                        >{{ entry.count }}×
                                        {{ entry.label }}</span
                                    >
                                </span>
                            </RoleTooltip>
                        </div>
                        <button
                            v-if="!isPending && !isLive"
                            type="button"
                            class="ml-auto rounded-md border px-3 py-1.5 text-xs font-medium transition"
                            :class="
                                showAllRoles
                                    ? 'border-amber-100/30 bg-amber-100/10 text-stone-50'
                                    : 'border-amber-100/10 bg-black/35 text-stone-300/70 hover:text-stone-100'
                            "
                            @click="showAllRoles = !showAllRoles"
                        >
                            {{ showAllRoles ? 'Hide roles' : 'Reveal roles' }}
                        </button>
                    </div>

                    <div
                        class="relative z-30 flex flex-wrap items-center justify-between gap-3 px-4 pb-6 md:hidden"
                    >
                        <div
                            v-if="roleEntries.length > 0 && !isPending"
                            class="flex flex-wrap items-center gap-1.5"
                        >
                            <RoleTooltip
                                v-for="entry in roleEntries"
                                :key="entry.role"
                                :role="entry.role"
                            >
                                <span
                                    :class="[
                                        'inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-medium text-stone-100 ring-1 ring-amber-100/10',
                                        entry.bg,
                                    ]"
                                >
                                    <span
                                        class="text-[10px] font-semibold text-stone-300/70"
                                        aria-hidden="true"
                                        >{{ entry.mark }}</span
                                    >
                                    <span
                                        >{{ entry.count }}×
                                        {{ entry.label }}</span
                                    >
                                </span>
                            </RoleTooltip>
                        </div>
                        <button
                            v-if="!isPending && !isLive"
                            type="button"
                            class="ml-auto rounded-md border px-3 py-1.5 text-xs font-medium transition"
                            :class="
                                showAllRoles
                                    ? 'border-amber-100/30 bg-amber-100/10 text-stone-50'
                                    : 'border-amber-100/10 bg-black/35 text-stone-300/70 hover:text-stone-100'
                            "
                            @click="showAllRoles = !showAllRoles"
                        >
                            {{ showAllRoles ? 'Hide roles' : 'Reveal roles' }}
                        </button>
                    </div>

                    <div
                        v-if="selectedPlayer"
                        class="absolute bottom-20 left-1/2 z-40 w-[min(90%,22rem)] -translate-x-1/2 rounded-xl border border-amber-100/20 bg-[#14120f] p-4 shadow-[0_16px_40px_rgba(0,0,0,0.55)] sm:bottom-24"
                        role="dialog"
                        aria-label="Player details"
                    >
                        <div class="flex items-start justify-between gap-3">
                            <div class="flex items-center gap-3">
                                <span
                                    class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-amber-100/25 bg-[#1d1a15] text-sm font-semibold text-stone-100"
                                >
                                    {{
                                        selectedPlayer.name
                                            .charAt(0)
                                            .toUpperCase()
                                    }}
                                </span>
                                <div>
                                    <p class="text-sm font-semibold text-stone-50">
                                        {{ selectedPlayer.name }}
                                    </p>
                                    <p
                                        :class="[
                                            'text-[10px] font-medium opacity-80',
                                            providerColor(
                                                selectedPlayer.provider,
                                            ),
                                        ]"
                                    >
                                        {{
                                            modelLabel(
                                                selectedPlayer.provider,
                                                selectedPlayer.model,
                                            )
                                        }}
                                        ·
                                        {{
                                            selectedPlayer.is_alive
                                                ? 'Alive'
                                                : 'Eliminated'
                                        }}
                                    </p>
                                </div>
                            </div>
                            <button
                                type="button"
                                class="rounded px-1.5 py-0.5 text-xs text-stone-500 transition hover:text-stone-200"
                                aria-label="Close player details"
                                @click="selectedPlayerId = null"
                            >
                                ✕
                            </button>
                        </div>
                        <div
                            v-if="selectedPlayerRole"
                            class="mt-3 flex items-center gap-2 text-xs"
                        >
                            <span
                                :class="[
                                    'inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 font-medium ring-1 ring-amber-100/10',
                                    selectedPlayerRole.bg,
                                    selectedPlayerRole.teamColor,
                                ]"
                            >
                                {{ selectedPlayerRole.mark }} ·
                                {{ selectedPlayerRole.label }}
                            </span>
                            <span class="text-stone-500">{{
                                selectedPlayerRole.team
                            }}</span>
                        </div>
                        <p
                            v-else-if="!isPending"
                            class="mt-3 text-xs text-stone-500"
                        >
                            {{
                                isLive
                                    ? 'Role hidden.'
                                    : 'Role hidden — reveal roles to inspect.'
                            }}
                        </p>
                        <div class="mt-3 border-t border-amber-100/10 pt-3">
                            <p
                                class="text-[10px] font-medium tracking-[0.16em] text-stone-500 uppercase"
                            >
                                Personality
                            </p>
                            <p class="mt-1 text-xs leading-relaxed text-stone-300">
                                {{ selectedPlayer.personality }}
                            </p>
                        </div>
                    </div>
                </div>

            </div>

            <Teleport to="body">
            <button
                v-if="setting && !settingOpen"
                type="button"
                class="fixed top-1/2 left-0 z-30 -translate-y-1/2 rounded-r-lg border border-l-0 border-amber-100/20 bg-[#11100e]/95 px-2 py-4 text-[11px] font-medium tracking-wide text-stone-200 shadow-[0_8px_24px_rgba(0,0,0,0.45)] transition hover:bg-black/70 hover:text-white"
                aria-label="Open Setting"
                @click="settingOpen = true"
            >
                <span class="block rotate-180 [writing-mode:vertical-rl]">Setting</span>
            </button>
            <div
                v-if="settingOpen"
                class="fixed inset-0 z-40 bg-black/40"
                aria-hidden="true"
                @click="settingOpen = false"
            />
            <aside
                class="fixed inset-y-0 left-0 z-50 flex w-[min(92vw,24rem)] flex-col border-r border-amber-100/15 bg-[#11100e] shadow-[0_0_60px_rgba(0,0,0,0.55)] transition-transform duration-200"
                :class="settingOpen ? 'translate-x-0' : '-translate-x-full'"
                aria-label="Setting"
                :aria-hidden="!settingOpen"
            >
                <div class="flex items-center justify-between gap-3 border-b border-amber-100/10 px-4 py-3">
                    <div>
                        <p class="text-[10px] font-medium tracking-[0.16em] text-amber-200/75 uppercase">Setting</p>
                        <h2 class="mt-0.5 text-base font-semibold text-stone-100">
                            {{ setting?.name ?? 'Setting' }}
                            <span class="text-sm font-normal text-stone-400">— {{ setting?.monster }}</span>
                        </h2>
                    </div>
                    <button type="button" class="rounded px-1.5 py-0.5 text-xs text-stone-500 transition hover:text-stone-200" aria-label="Close setting" @click="settingOpen = false">✕</button>
                </div>
                <div v-if="setting" class="min-h-0 flex-1 overflow-y-auto p-4">
                    <p class="text-xs leading-relaxed text-stone-400">{{ setting.summary }}</p>
                    <p class="mt-2 text-[11px] text-stone-500">
                        {{ setting.min_players }}–{{ setting.max_players }} players. All roles in this Setting are listed here — only the Keeper knows which are in play.
                    </p>
                    <section
                        v-if="keeperClaimedByMe && isPending && currentGame.setting_id === setting.id"
                        class="mt-4 rounded-lg border border-amber-100/15 bg-black/25 p-3"
                    >
                        <p class="text-[10px] font-medium tracking-[0.14em] text-amber-200/75 uppercase">
                            Keeper setup · {{ selectedRoles.length }} / {{ currentGame.players.length }} chosen
                        </p>
                        <p v-if="recommendedRoleCounts" class="mt-1 text-[11px] text-stone-400">
                            Recommended for {{ currentGame.players.length }} players:
                            <span class="text-stone-200">{{ recommendedRoleCounts.pack ?? 0 }} Pack</span> ·
                            <span class="text-stone-200">{{ recommendedRoleCounts.villager ?? 0 }} Villager</span> ·
                            <span class="text-indigo-200">{{ recommendedRoleCounts.misled ?? 0 }} Misled</span>
                        </p>
                        <div class="mt-3 space-y-2.5">
                            <div
                                v-for="group in settingRoleGroups"
                                :key="group.key"
                            >
                                <p
                                    class="mb-1 text-[10px] font-semibold tracking-wide uppercase"
                                    :class="group.header"
                                >
                                    {{ group.label }}
                                    <span class="font-normal opacity-75">
                                        · recommended {{ recommendedRoleCounts?.[group.key] ?? 0 }} · selected {{ group.roles.filter((role) => selectedRoles.includes(role.id)).length }}
                                    </span>
                                </p>
                                <div class="flex flex-wrap gap-1">
                                    <button
                                        v-for="role in group.roles"
                                        :key="role.id"
                                        type="button"
                                        class="rounded border px-1.5 py-0.5 text-[10px] font-medium transition"
                                        :class="
                                            selectedRoles.includes(role.id)
                                                ? group.selected
                                                : group.chip
                                        "
                                        :title="role.summary"
                                        @click="toggleCastRole(role.id)"
                                    >
                                        {{ role.name }}
                                        <span v-if="selectedRoles.includes(role.id)">✓</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                        <p v-if="castError" class="mt-1.5 text-[10px] text-red-200">{{ castError }}</p>
                    </section>
                    <div class="mt-4 space-y-2">
                        <article v-for="role in setting.roles" :key="role.id" class="rounded-lg border px-3 py-2.5" :class="role.team === 'pack' ? 'border-red-300/20 bg-red-950/20' : role.category === 'misled' ? 'border-indigo-300/25 bg-indigo-950/25' : 'border-sky-300/15 bg-sky-950/15'">
                            <div class="flex items-center justify-between gap-2">
                                <h3 class="text-sm font-semibold text-stone-100">{{ role.name }}</h3>
                                <span class="rounded border px-1.5 py-0.5 text-[10px] font-medium uppercase" :class="role.team === 'pack' ? 'border-red-300/30 text-red-200' : role.category === 'misled' ? 'border-indigo-300/35 text-indigo-200' : 'border-sky-300/30 text-sky-200'">
                                    {{ role.category === 'misled' ? 'Misled · Village' : role.team === 'pack' ? 'Pack' : 'Village' }}
                                </span>
                            </div>
                            <p class="mt-1.5 text-xs leading-relaxed text-stone-400">{{ role.summary }}</p>
                        </article>
                    </div>
                </div>
            </aside>

            <div
                v-if="!rightPanel"
                class="fixed top-1/2 right-0 z-30 flex -translate-y-1/2 flex-col gap-1"
            >
                <button
                    type="button"
                    class="rounded-l-lg border border-r-0 border-amber-100/20 bg-[#11100e]/95 px-2 py-3 text-[11px] font-medium tracking-wide text-stone-200 shadow-[0_8px_24px_rgba(0,0,0,0.45)] transition hover:bg-black/70 hover:text-white"
                    aria-label="Open chat log"
                    @click="rightPanel = 'chat'"
                >
                    <span class="block [writing-mode:vertical-rl]">Chat log</span>
                </button>
                <button
                    type="button"
                    class="rounded-l-lg border border-r-0 border-amber-100/20 bg-[#11100e]/95 px-2 py-3 text-[11px] font-medium tracking-wide text-stone-200 shadow-[0_8px_24px_rgba(0,0,0,0.45)] transition hover:bg-black/70 hover:text-white"
                    aria-label="Open voice controls"
                    @click="rightPanel = 'voice'"
                >
                    <span class="block [writing-mode:vertical-rl]">Voice</span>
                </button>
                <button
                    v-if="canManage"
                    type="button"
                    class="rounded-l-lg border border-r-0 border-amber-100/20 bg-[#11100e]/95 px-2 py-3 text-[11px] font-medium tracking-wide text-stone-200 shadow-[0_8px_24px_rgba(0,0,0,0.45)] transition hover:bg-black/70 hover:text-white"
                    aria-label="Open sharing controls"
                    @click="rightPanel = 'share'"
                >
                    <span class="block [writing-mode:vertical-rl]">Share</span>
                </button>
                <button
                    v-if="isHowlKeeper && keeperState"
                    type="button"
                    class="rounded-l-lg border border-r-0 border-sky-300/30 bg-[#11100e]/95 px-2 py-3 text-[11px] font-medium tracking-wide text-sky-100 shadow-[0_8px_24px_rgba(0,0,0,0.45)] transition hover:bg-black/70 hover:text-white"
                    aria-label="Open Keeper panel"
                    @click="rightPanel = 'keeper'"
                >
                    <span class="block [writing-mode:vertical-rl]">Keeper</span>
                </button>
            </div>
            <div
                v-if="rightPanel"
                class="fixed inset-0 z-40 bg-black/40"
                aria-hidden="true"
                @click="rightPanel = null"
            />
            <aside
                class="fixed inset-y-0 right-0 z-50 flex w-[min(94vw,26rem)] flex-col gap-3 border-l border-amber-100/15 bg-[#11100e] p-3 shadow-[0_0_60px_rgba(0,0,0,0.55)] transition-transform duration-200"
                :class="rightPanel ? 'translate-x-0' : 'translate-x-full'"
                :aria-label="rightPanel === 'voice' ? 'Voice' : rightPanel === 'share' ? 'Sharing' : 'Chat log'"
                :aria-hidden="!rightPanel"
            >
                <div class="flex items-center justify-between gap-3 px-1 pt-1">
                    <h2 class="text-sm font-semibold text-stone-100">
                        {{ rightPanel === 'voice' ? 'Voice' : rightPanel === 'share' ? 'Sharing' : 'Chat log' }}
                    </h2>
                    <button type="button" class="rounded px-1.5 py-0.5 text-xs text-stone-500 transition hover:text-stone-200" aria-label="Close panel" @click="rightPanel = null">✕</button>
                </div>
                <template v-if="rightPanel === 'voice'">
                    <div class="flex items-center justify-between gap-2 rounded-lg border border-amber-100/10 bg-black/20 px-3 py-2">
                    <span class="text-[11px] text-stone-500">Table audio</span>
                    <button
                                    type="button"
                                    class="inline-flex shrink-0 items-center gap-2 rounded-md border px-3 py-2 text-sm font-medium transition"
                                    :class="
                                        muted
                                            ? 'border-amber-100/10 bg-black/35 text-stone-500 hover:text-stone-300'
                                            : 'border-amber-100/20 bg-black/35 text-stone-100 hover:bg-black/55'
                                    "
                                    :title="
                                        muted ? 'Unmute voices' : 'Mute voices'
                                    "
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

                    <VoiceRoomControls
                        v-if="(voiceEnabled ?? false) && isLive && authed"
                        :game-id="currentGame.id"
                    />
                    <p
                        v-if="!((voiceEnabled ?? false) && isLive && authed)"
                        class="px-1 text-[11px] leading-relaxed text-stone-500"
                    >
                        Voice room controls are available during a live game for signed-in players.
                    </p>
                </template>
                <template v-else-if="rightPanel === 'share'">
                    <section
                        v-if="canManage"
                        class="rounded-xl border border-amber-100/15 bg-[#11100e] px-4 py-3"
                        aria-label="Sharing"
                    >
                        <div class="flex items-center justify-between gap-2">
                            <div>
                                <h2 class="text-xs font-semibold text-stone-100">
                                    Sharing
                                </h2>
                                <p class="mt-0.5 text-[10px] text-stone-500">
                                    {{ game.visibility === 'private' ? 'Private' : 'Public' }} lobby ·
                                    {{ game.observation_mode === 'public' ? 'Public watch' : game.observation_mode === 'watch_link' ? 'Watch link only' : 'Players only' }}
                                </p>
                            </div>
                            <div class="flex gap-1.5">
                                <button
                                    type="button"
                                    class="rounded-md border border-amber-100/15 bg-black/30 px-2 py-1 text-[10px] font-medium text-stone-200 transition hover:bg-black/50 disabled:opacity-50"
                                    :disabled="shareBusy"
                                    @click="createShareLink('join')"
                                >
                                    Join link
                                </button>
                                <button
                                    type="button"
                                    class="rounded-md border border-amber-100/15 bg-black/30 px-2 py-1 text-[10px] font-medium text-stone-200 transition hover:bg-black/50 disabled:opacity-50"
                                    :disabled="shareBusy"
                                    @click="createShareLink('watch')"
                                >
                                    Watch link
                                </button>
                            </div>
                        </div>
                        <p
                            v-if="shareError"
                            class="mt-2 text-[11px] text-red-200"
                            role="alert"
                        >
                            {{ shareError }}
                        </p>
                        <div v-if="generatedShareUrl" class="mt-2">
                            <input
                                :value="generatedShareUrl"
                                readonly
                                class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1.5 text-[10px] text-stone-300"
                                aria-label="New share link"
                                @focus="($event.target as HTMLInputElement).select()"
                            />
                            <p class="mt-1 text-[10px] text-stone-500">
                                Copied to clipboard. Share links only work while active.
                            </p>
                        </div>
                        <ul
                            v-if="activeShareLinks.length > 0"
                            class="mt-2 space-y-1"
                            role="list"
                        >
                            <li
                                v-for="link in activeShareLinks"
                                :key="link.id"
                                class="flex items-center justify-between gap-2 text-[10px] text-stone-400"
                            >
                                <span class="capitalize">{{ link.scope }} link</span>
                                <button
                                    type="button"
                                    class="rounded border border-red-300/20 px-1.5 py-0.5 text-[10px] text-red-200/80 transition hover:bg-red-950/30 disabled:opacity-50"
                                    :disabled="shareBusy"
                                    @click="revokeShareLink(link.id)"
                                >
                                    Revoke
                                </button>
                            </li>
                        </ul>
                    </section>
                </template>
                <template v-else>
                    <div class="min-h-0 flex-1 overflow-hidden">
                        <GameLog
                            class="h-full"
                            :events="effectiveLogEvents"
                            :players="playerMap"
                            :empty-title="logEmptyTitle"
                            :empty-description="logEmptyDescription"
                            :show-thoughts-toggle="!isLive || isFinished"
                        />
                    </div>
                </template>
            </aside>
            <div
                v-if="isHowlKeeper && keeperState && rightPanel === 'keeper'"
                class="fixed inset-y-0 right-0 z-50 w-[min(96vw,38rem)] overflow-y-auto border-l border-amber-100/15 bg-[#0d0c0b] p-4 text-stone-100 shadow-[0_0_60px_rgba(0,0,0,0.55)]"
            >
                <div class="mx-auto max-w-6xl space-y-5">
                    <header class="flex flex-wrap items-center justify-between gap-3 border-b border-amber-100/10 pb-4">
                        <div>
                            <p class="text-[10px] font-medium tracking-[0.18em] text-amber-200/75 uppercase">Keeper console</p>
                            <h1 class="mt-1 text-2xl font-semibold">{{ currentGame.name }}</h1>
                            <p class="mt-1 text-sm text-stone-400">
                                {{ keeperState.phase }} · Night {{ keeperState.night }} · Day {{ keeperState.day }}
                                <span v-if="keeperState.winner"> · Winner: {{ keeperState.winner }}</span>
                            </p>
                        </div>
                        <button type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-2 text-xs font-medium text-stone-200 hover:bg-black/50" @click="rightPanel = null">
                            Close
                        </button>
                    </header>

                    <p v-if="keeperError" class="rounded border border-red-400/30 bg-red-950/25 px-3 py-2 text-sm text-red-100" role="alert">{{ keeperError }}</p>

                    <div class="grid gap-5 lg:grid-cols-[1.1fr_0.9fr]">
                        <div class="space-y-5">
                            <section class="rounded-xl border border-amber-100/15 bg-[#11100e] p-4">
                                <h2 class="text-sm font-semibold">Everyone's roles</h2>
                                <ul class="mt-3 space-y-2">
                                    <li v-for="player in keeperState.players" :key="player.id" class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-100/10 bg-black/20 px-3 py-2 text-sm">
                                        <span class="font-medium">{{ player.name }} <span v-if="!player.alive" class="text-xs text-stone-500">(dead)</span></span>
                                        <span class="text-xs" :class="player.role === 'werewolf' || player.role === 'alpha_wolf' ? 'text-red-200' : player.role === 'amnesiac' ? 'text-indigo-200' : 'text-sky-200'">
                                            {{ roleLabel(player.role) }}
                                            <template v-if="player.perceived_role"> · thinks {{ roleLabel(player.perceived_role) }}</template>
                                            <template v-if="player.final_vote_used"> · final vote spent</template>
                                        </span>
                                    </li>
                                </ul>
                            </section>

                            <section class="rounded-xl border border-amber-100/15 bg-[#11100e] p-4">
                                <h2 class="text-sm font-semibold">Awake queue</h2>
                                <div v-if="keeperState.phase === 'night' && howlPrompt" class="mt-3 space-y-3">
                                    <p class="rounded-lg border border-sky-300/20 bg-sky-950/20 px-3 py-2 text-sm">
                                        <strong>{{ howlPrompt.player_name }}</strong> — {{ roleLabel(howlPrompt.role) }}<br />
                                        <span class="text-stone-400">{{ howlPrompt.prompt }}</span>
                                    </p>
                                    <div class="flex flex-wrap gap-2">
                                        <button v-for="targetId in howlPrompt.target_ids" :key="targetId" type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'night_action', player_id: howlPrompt.player_id, target_id: targetId })">
                                            {{ howlPlayersById[targetId]?.name ?? targetId }}
                                        </button>
                                        <button v-if="howlPrompt.can_skip" type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'night_action', player_id: howlPrompt.player_id, skip: true })">
                                            Skip
                                        </button>
                                    </div>
                                </div>
                                <div v-else-if="keeperState.phase === 'night'" class="mt-3 flex flex-wrap gap-2">
                                    <button type="button" class="btn-brand-solid text-xs disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'resolve_night' })">Resolve night</button>
                                </div>
                                <div v-else-if="keeperState.phase === 'dawn'" class="mt-3 space-y-3">
                                    <div v-if="keeperState.pending_hunter_id" class="space-y-2">
                                        <p class="text-sm">Hunter shot pending — choose a living target:</p>
                                        <div class="flex flex-wrap gap-2">
                                            <button v-for="player in howlLiving" :key="player.id" type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'hunter_shot', target_id: player.id })">{{ player.name }}</button>
                                        </div>
                                    </div>
                                    <button v-else type="button" class="btn-brand-solid text-xs disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'start_day' })">Start day</button>
                                </div>
                                <div v-else-if="keeperState.phase === 'day' || keeperState.phase === 'dusk'" class="mt-3 flex flex-wrap gap-2">
                                    <button v-if="keeperState.phase === 'day'" type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'end_day' })">End day → next night</button>
                                </div>
                                <p v-else class="mt-3 text-sm text-stone-400">Game over.</p>
                            </section>

                            <section class="rounded-xl border border-amber-100/15 bg-[#11100e] p-4">
                                <h2 class="text-sm font-semibold">Day charges & votes</h2>
                                <div class="mt-3 grid gap-2 sm:grid-cols-2">
                                    <label class="text-xs text-stone-400">Accuser
                                        <select v-model="keeperAccuserId" class="mt-1 w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1.5 text-sm text-stone-100">
                                            <option value="">Choose…</option>
                                            <option v-for="player in howlLiving" :key="player.id" :value="player.id">{{ player.name }}</option>
                                        </select>
                                    </label>
                                    <label class="text-xs text-stone-400">Accused
                                        <select v-model="keeperAccusedId" class="mt-1 w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1.5 text-sm text-stone-100">
                                            <option value="">Choose…</option>
                                            <option v-for="player in howlLiving" :key="player.id" :value="player.id">{{ player.name }}</option>
                                        </select>
                                    </label>
                                </div>
                                <button type="button" class="mt-2 rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy || !keeperAccuserId || !keeperAccusedId" @click="keeperAction({ type: 'open_charge', accuser_id: keeperAccuserId, accused_id: keeperAccusedId })">Open charge</button>
                                <div v-if="keeperState.active_charge" class="mt-3 rounded-lg border border-amber-100/15 bg-black/20 p-3 text-sm">
                                    <p>
                                        <strong>{{ howlPlayersById[keeperState.active_charge.accuser_id]?.name }}</strong> charged
                                        <strong>{{ howlPlayersById[keeperState.active_charge.accused_id]?.name }}</strong>
                                        · {{ Object.keys(keeperState.active_charge.votes ?? {}).length }} vote(s) cast
                                    </p>
                                    <ul class="mt-2 space-y-1 text-xs text-stone-400">
                                        <li v-for="(vote, voterId) in keeperState.active_charge.votes" :key="voterId">
                                            {{ howlPlayersById[voterId]?.name ?? voterId }}: {{ vote.Yes ? 'YES' : 'NO' }}
                                        </li>
                                    </ul>
                                </div>
                                <div class="mt-3 grid gap-2 sm:grid-cols-2">
                                    <label class="text-xs text-stone-400">Voter
                                        <select v-model="keeperVoterId" class="mt-1 w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2 py-1.5 text-sm text-stone-100">
                                            <option value="">Choose…</option>
                                            <option v-for="player in keeperState.players" :key="player.id" :value="player.id">{{ player.name }}{{ player.alive ? '' : ' (dead)' }}</option>
                                        </select>
                                    </label>
                                    <div class="flex items-end gap-2">
                                        <button type="button" class="flex-1 rounded-md border border-emerald-300/35 bg-emerald-400/10 px-2 py-1.5 text-xs text-emerald-100 disabled:opacity-50" :disabled="keeperBusy || !keeperVoterId" @click="keeperAction({ type: 'cast_vote', voter_id: keeperVoterId, vote: 'yes' })">YES</button>
                                        <button type="button" class="flex-1 rounded-md border border-rose-300/35 bg-rose-400/10 px-2 py-1.5 text-xs text-rose-100 disabled:opacity-50" :disabled="keeperBusy || !keeperVoterId" @click="keeperAction({ type: 'cast_vote', voter_id: keeperVoterId, vote: 'no' })">NO</button>
                                    </div>
                                </div>
                                <div class="mt-2 flex flex-wrap gap-2">
                                    <button type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'resolve_charge' })">Resolve charge</button>
                                    <button v-if="keeperState.pending_hunter_id" type="button" class="rounded-md border border-amber-100/20 bg-black/30 px-3 py-1.5 text-xs hover:bg-black/50 disabled:opacity-50" :disabled="keeperBusy" @click="keeperAction({ type: 'hunter_shot', target_id: keeperShotId || howlLiving[0]?.id })">Resolve hunter shot ({{ howlPlayersById[keeperShotId]?.name ?? howlLiving[0]?.name }})</button>
                                </div>
                            </section>
                        </div>

                        <div class="space-y-5">
                            <section class="rounded-xl border border-amber-100/15 bg-[#11100e] p-4">
                                <h2 class="text-sm font-semibold">Keeper talk</h2>
                                <div class="mt-2 flex gap-2">
                                    <input v-model="keeperTalk" type="text" maxlength="1000" placeholder="Announce something to the table..." class="min-w-0 flex-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-sm text-stone-100 placeholder:text-stone-600" @keyup.enter="keeperTalk.trim() && keeperAction({ type: 'keeper_say', text: keeperTalk })" />
                                    <button type="button" class="btn-brand-solid shrink-0 px-3 py-2 text-xs disabled:opacity-50" :disabled="keeperBusy || !keeperTalk.trim()" @click="keeperAction({ type: 'keeper_say', text: keeperTalk })">Say</button>
                                </div>
                            </section>
                            <section class="rounded-xl border border-amber-100/15 bg-[#11100e] p-4">
                                <h2 class="text-sm font-semibold">Event log</h2>
                                <ul class="mt-3 max-h-[28rem] space-y-1.5 overflow-y-auto text-xs text-stone-300">
                                    <li v-for="event in recentHowlEvents" :key="event.sequence" class="rounded border border-amber-100/5 bg-black/20 px-2 py-1.5">
                                        <span class="mr-1 text-[10px] text-stone-500 uppercase">{{ event.type }}</span>
                                        {{ event.message }}
                                    </li>
                                    <li v-if="recentHowlEvents.length === 0" class="text-stone-500">No events yet.</li>
                                </ul>
                            </section>
                        </div>
                    </div>
                </div>
            </div>
            </Teleport>


            <div
                v-if="replayActive"
                class="fixed bottom-4 left-1/2 z-50 flex w-[min(94vw,44rem)] -translate-x-1/2 items-center gap-2 rounded-xl border border-amber-100/20 bg-[#11100e] px-3 py-2.5 shadow-[0_16px_40px_rgba(0,0,0,0.55)] sm:gap-3 sm:px-4"
            >
                <button
                    type="button"
                    class="rounded-md border border-amber-100/25 bg-black/30 px-3 py-1.5 text-xs font-medium text-stone-100 transition hover:bg-black/50"
                    @click="toggleReplayPlay"
                >
                    {{ replayPlaying ? 'Pause' : 'Play' }}
                </button>
                <button
                    type="button"
                    class="rounded-md border border-amber-100/15 px-2.5 py-1.5 text-xs font-medium text-stone-300 transition hover:text-stone-100"
                    @click="restartReplay"
                >
                    Restart
                </button>
                <input
                    type="range"
                    min="0"
                    :max="Math.max(0, replayEvents.length - 1)"
                    :value="replayIndex"
                    class="min-w-0 flex-1 accent-amber-300"
                    aria-label="Replay position"
                    @input="onReplaySeek"
                />
                <span
                    class="shrink-0 text-[11px] text-stone-400 tabular-nums"
                >
                    {{ replayIndex + 1 }} / {{ replayEvents.length }}
                </span>
                <button
                    type="button"
                    class="rounded-md border border-amber-100/15 px-2.5 py-1.5 text-xs font-medium text-stone-300 transition hover:text-stone-100"
                    @click="exitReplay"
                >
                    Exit
                </button>
            </div>
        </div>
    </GameLayout>
</template>

<style scoped>
.game-canvas {
    background-color: #181612;
}
</style>
