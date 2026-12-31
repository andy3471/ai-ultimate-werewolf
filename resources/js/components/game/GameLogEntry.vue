<script setup lang="ts">
import { computed } from 'vue';
import { modelLabel, providerColor } from '@/lib/game';
import type { GameEventData } from '@/types';
import AudioPlayButton from './AudioPlayButton.vue';
import ThoughtBubble from './ThoughtBubble.vue';

interface PlayerMap {
    [id: string]: { name: string; provider: string; model: string };
}

const props = defineProps<{
    event: GameEventData;
    players: PlayerMap;
    forceShowThinking?: boolean;
}>();

const actor = computed(() => {
    if (!props.event.actor_player_id) {
        return null;
    }
    return props.players[props.event.actor_player_id] ?? null;
});

const actorName = computed(() => {
    if (!props.event.actor_player_id) {
        return null;
    }
    return actor.value?.name ?? `Player #${props.event.actor_player_id}`;
});

const actorModel = computed(() => {
    if (!actor.value) {
        return null;
    }
    return modelLabel(actor.value.provider, actor.value.model);
});

const actorInitial = computed(
    () => actorName.value?.charAt(0).toUpperCase() ?? '?',
);

const targetName = computed(() => {
    if (!props.event.target_player_id) {
        return null;
    }
    return (
        props.players[props.event.target_player_id]?.name ??
        `Player #${props.event.target_player_id}`
    );
});

const addressedName = computed(() => {
    const addressedId = props.event.data?.addressed_player_id;
    if (typeof addressedId !== 'string' && typeof addressedId !== 'number') {
        return null;
    }
    const key = String(addressedId);
    return props.players[key]?.name ?? null;
});

type EventTypeMeta = {
    label: string;
    chip: string;
    bar: string;
    surface: string;
};

const DEFAULT_EVENT_META: EventTypeMeta = {
    label: '',
    chip: 'border-white/10 bg-[#1a1712] text-gray-400',
    bar: 'border-white/15',
    surface: 'bg-[#12110f]',
};

const EVENT_TYPE_META: Record<string, EventTypeMeta> = {
    werewolf_kill: {
        label: 'Kill',
        chip: 'border-red-400/20 bg-red-400/10 text-red-300',
        bar: 'border-red-400/50',
        surface: 'bg-red-950/10',
    },
    seer_investigate: {
        label: 'Seer',
        chip: 'border-blue-400/20 bg-blue-400/10 text-blue-300',
        bar: 'border-blue-400/50',
        surface: 'bg-blue-950/10',
    },
    bodyguard_protect: {
        label: 'Guard',
        chip: 'border-blue-400/20 bg-blue-400/10 text-blue-300',
        bar: 'border-blue-400/50',
        surface: 'bg-blue-950/10',
    },
    discussion: {
        label: 'Talk',
        chip: 'border-white/10 bg-white/[0.04] text-gray-300',
        bar: 'border-white/15',
        surface: 'bg-dark-secondary/35',
    },
    night_started: {
        label: 'Night',
        chip: 'border-indigo-300/20 bg-indigo-400/10 text-indigo-200',
        bar: 'border-indigo-300/35',
        surface: 'bg-indigo-950/10',
    },
    day_started: {
        label: 'Day',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-cyan-950/10',
    },
    keeper_say: {
        label: 'Keeper',
        chip: 'border-accent-cyan/25 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/50',
        surface: 'bg-cyan-950/15',
    },
    charge_opened: {
        label: 'Charge',
        chip: 'border-orange-300/25 bg-orange-400/10 text-orange-200',
        bar: 'border-orange-300/45',
        surface: 'bg-orange-950/10',
    },
    vote_cast: {
        label: 'Vote',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-cyan-950/10',
    },
    charge_result: {
        label: 'Result',
        chip: 'border-orange-300/25 bg-orange-400/10 text-orange-200',
        bar: 'border-orange-300/45',
        surface: 'bg-orange-950/10',
    },
    banishment: {
        label: 'Banished',
        chip: 'border-red-400/20 bg-red-400/10 text-red-200',
        bar: 'border-red-400/50',
        surface: 'bg-red-950/15',
    },
    dying_shot: {
        label: 'Dying shot',
        chip: 'border-sky-400/20 bg-sky-400/10 text-sky-200',
        bar: 'border-sky-400/50',
        surface: 'bg-sky-950/10',
    },
    keeper_action: {
        label: 'Keeper',
        chip: 'border-accent-cyan/25 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/50',
        surface: 'bg-cyan-950/15',
    },
    keeper_effect: {
        label: 'Effect',
        chip: 'border-lime-300/25 bg-lime-400/10 text-lime-100',
        bar: 'border-lime-300/50',
        surface: 'bg-lime-950/15',
    },
    marksman_shot: {
        label: 'Shot',
        chip: 'border-sky-400/20 bg-sky-400/10 text-sky-200',
        bar: 'border-sky-400/50',
        surface: 'bg-sky-950/10',
    },
    wretch_curse: {
        label: 'Haze',
        chip: 'border-indigo-300/25 bg-indigo-400/10 text-indigo-200',
        bar: 'border-indigo-300/50',
        surface: 'bg-indigo-950/15',
    },
    saint_banished: {
        label: 'Saint',
        chip: 'border-red-400/25 bg-red-400/10 text-red-200',
        bar: 'border-red-400/55',
        surface: 'bg-red-950/20',
    },
    post_game: {
        label: 'Post-game',
        chip: 'border-amber-300/25 bg-amber-400/10 text-amber-100',
        bar: 'border-amber-300/45',
        surface: 'bg-amber-950/10',
    },
    dying_speech: {
        label: 'Last words',
        chip: 'border-red-400/20 bg-red-400/10 text-red-200',
        bar: 'border-red-400/40',
        surface: 'bg-red-950/15',
    },
    nomination: {
        label: 'Nominate',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-dark-secondary/35',
    },
    nomination_result: {
        label: 'Trial',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-dark-secondary/35',
    },
    nomination_second: {
        label: 'Second',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-dark-secondary/35',
    },
    defense_speech: {
        label: 'Defense',
        chip: 'border-yellow-400/20 bg-yellow-400/10 text-yellow-200',
        bar: 'border-yellow-400/40',
        surface: 'bg-dark-secondary/35',
    },
    vote: {
        label: 'Vote',
        chip: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        bar: 'border-accent-cyan/40',
        surface: 'bg-dark-secondary/35',
    },
    death: {
        label: 'Death',
        chip: 'border-red-400/20 bg-red-400/10 text-red-300',
        bar: 'border-red-400/50',
        surface: 'bg-red-950/15',
    },
    elimination: {
        label: 'Eliminated',
        chip: 'border-red-400/20 bg-red-400/10 text-red-300',
        bar: 'border-red-400/50',
        surface: 'bg-red-950/15',
    },
    bodyguard_save: {
        label: 'Saved',
        chip: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
        bar: 'border-emerald-400/50',
        surface: 'bg-emerald-950/10',
    },
    hunter_shot: {
        label: 'Hunter',
        chip: 'border-blue-400/20 bg-blue-400/10 text-blue-300',
        bar: 'border-blue-400/50',
        surface: 'bg-blue-950/10',
    },
    no_death: {
        label: 'Safe night',
        chip: 'border-white/10 bg-white/[0.04] text-gray-300',
        bar: 'border-white/15',
        surface: 'bg-dark-secondary/35',
    },
    vote_tally: {
        label: 'Tally',
        chip: 'border-white/10 bg-white/[0.04] text-gray-300',
        bar: 'border-white/15',
        surface: 'bg-dark-secondary/35',
    },
    vote_tie: {
        label: 'Tie',
        chip: 'border-white/10 bg-white/[0.04] text-gray-300',
        bar: 'border-white/15',
        surface: 'bg-dark-secondary/35',
    },
    no_elimination: {
        label: 'Spared',
        chip: 'border-white/10 bg-white/[0.04] text-gray-300',
        bar: 'border-white/15',
        surface: 'bg-dark-secondary/35',
    },
    game_end: {
        label: 'End',
        chip: 'border-white/15 bg-white/[0.06] text-gray-100',
        bar: 'border-white/25',
        surface: 'bg-white/[0.03]',
    },
    error: {
        label: 'Error',
        chip: 'border-red-400/25 bg-red-400/10 text-red-300',
        bar: 'border-red-400/60',
        surface: 'bg-red-950/20',
    },
};

const typeMeta = computed(
    () =>
        EVENT_TYPE_META[props.event.type] ?? {
            ...DEFAULT_EVENT_META,
            label: props.event.type,
        },
);

const displayText = computed(() => {
    const type = props.event.type;
    const msg = props.event.message;

    switch (type) {
        case 'nomination':
            return `nominated ${targetName.value} for trial${props.event.public_reasoning ? ` — “${props.event.public_reasoning}”` : ''}`;
        case 'nomination_second':
            return `seconded the nomination of ${targetName.value}${props.event.public_reasoning ? ` — “${props.event.public_reasoning}”` : ''}`;
        case 'vote': {
            const vote = props.event.data?.vote;
            const reason = props.event.public_reasoning
                ? ` — “${props.event.public_reasoning}”`
                : '';
            if (vote === 'yes') {
                return `voted to eliminate${reason}`;
            }
            if (vote === 'no') {
                return `voted to spare${reason}`;
            }
            return `voted to eliminate ${targetName.value}${reason}`;
        }
        case 'werewolf_kill':
            return `targeted ${targetName.value}`;
        case 'seer_investigate':
            return `investigated ${targetName.value}`;
        case 'bodyguard_protect':
            return `chose to protect ${targetName.value}`;
        case 'hunter_shot':
            return msg ?? `shot ${targetName.value} with their dying breath`;
        default:
            return msg ?? '';
    }
});

const isSpeech = computed(() =>
    ['discussion', 'dying_speech', 'defense_speech', 'post_game'].includes(props.event.type),
);
</script>

<template>
    <article
        v-if="event.type === 'narration'"
        class="relative border-l border-white/20 px-3 py-2"
    >
        <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
                <div
                    class="text-[10px] font-medium tracking-[0.16em] text-gray-500 uppercase"
                >
                    Narrator
                </div>
                <p
                    class="mt-1 font-serif text-sm leading-relaxed text-gray-300 italic"
                >
                    {{ displayText }}
                </p>
            </div>
            <AudioPlayButton :url="event.audio_url" />
        </div>
    </article>

    <article
        v-else-if="isSpeech"
        class="flex items-start gap-2.5 px-1 py-1.5"
    >
        <div
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-white/15 bg-[#1a1712] text-xs font-semibold text-gray-200"
            aria-hidden="true"
        >
            {{ actorInitial }}
        </div>
        <div class="min-w-0 flex-1">
            <div
                class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 px-0.5"
            >
                <span class="text-xs font-semibold text-gray-100">
                    {{ actorName ?? 'Unknown' }}
                </span>
                <span
                    v-if="actorModel"
                    :class="[
                        'text-[10px] font-medium opacity-75',
                        actor ? providerColor(actor.provider) : 'text-gray-500',
                    ]"
                >
                    {{ actorModel }}
                </span>
                <span
                    v-if="event.type !== 'discussion'"
                    class="text-[10px] font-medium tracking-wide text-gray-500 uppercase"
                >
                    {{ typeMeta.label }}
                </span>
            </div>

            <div
                class="relative mt-1 rounded-lg rounded-tl-none border border-white/10 bg-[#17140f] px-3 py-2"
            >
                <span
                    class="absolute top-2 -left-1.5 h-3 w-3 rotate-45 border-b border-l border-white/10 bg-[#17140f]"
                    aria-hidden="true"
                />
                <div
                    v-if="addressedName"
                    class="mb-1.5 inline-flex items-center gap-1 rounded-sm border border-sky-200/20 bg-[#121a19] px-1.5 py-0.5 text-[10px] font-medium text-sky-100/85"
                >
                    <span aria-hidden="true">→</span>
                    <span>to {{ addressedName }}</span>
                </div>
                <div class="flex items-start justify-between gap-2">
                    <p class="text-sm leading-relaxed text-gray-200">
                        {{ displayText }}
                    </p>
                    <AudioPlayButton :url="event.audio_url" />
                </div>
                <ThoughtBubble
                    v-if="event.thinking"
                    :thinking="event.thinking"
                    :player-name="actorName ?? undefined"
                    :force-expanded="forceShowThinking"
                />
            </div>
        </div>
    </article>

    <article
        v-else
        :class="[
            'relative border-l-2 px-3 py-2.5',
            typeMeta.bar,
            typeMeta.surface,
        ]"
    >
        <div class="flex items-start gap-2.5">
            <div class="min-w-0 flex-1">
                <div
                    class="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-sm leading-relaxed"
                >
                    <span
                        :class="[
                            'rounded border px-1.5 py-0.5 text-[10px] font-medium tracking-wide uppercase',
                            typeMeta.chip,
                        ]"
                    >
                        {{ typeMeta.label }}
                    </span>
                    <span
                        v-if="actorName"
                        class="font-semibold text-gray-100"
                        >{{ actorName }}</span
                    >
                    <span
                        v-if="actorModel"
                        :class="[
                            'rounded bg-white/[0.04] px-1.5 py-0.5 text-[10px] font-medium',
                            actor
                                ? providerColor(actor.provider)
                                : 'text-gray-500',
                        ]"
                        >{{ actorModel }}</span
                    >
                    <span class="text-gray-300">{{ displayText }}</span>
                </div>

                <ThoughtBubble
                    v-if="event.thinking"
                    :thinking="event.thinking"
                    :player-name="actorName ?? undefined"
                    :force-expanded="forceShowThinking"
                />
            </div>
            <AudioPlayButton :url="event.audio_url" />
        </div>
    </article>
</template>
