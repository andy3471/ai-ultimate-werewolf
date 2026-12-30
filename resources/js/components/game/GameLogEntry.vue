<script setup lang="ts">
import { computed } from 'vue';
import { useAudioQueue } from '@/composables/useAudioQueue';
import { modelLabel, providerColor } from '@/lib/game';
import type { GameEventData } from '@/types';
import ThoughtBubble from './ThoughtBubble.vue';

const { playOne } = useAudioQueue();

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

const typeMeta = computed(() => {
    const configs: Record<
        string,
        { label: string; chip: string; bar: string; surface: string }
    > = {
        werewolf_kill: {
            label: 'Kill',
            chip: 'border-red-400/20 bg-red-400/10 text-red-300',
            bar: 'border-red-400/50',
            surface: 'bg-red-950/10',
        },
        seer_investigate: {
            label: 'Seer',
            chip: 'border-sky-400/20 bg-sky-400/10 text-sky-300',
            bar: 'border-sky-400/50',
            surface: 'bg-sky-950/10',
        },
        bodyguard_protect: {
            label: 'Guard',
            chip: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
            bar: 'border-emerald-400/50',
            surface: 'bg-emerald-950/10',
        },
        discussion: {
            label: 'Talk',
            chip: 'border-white/10 bg-white/[0.04] text-slate-300',
            bar: 'border-white/15',
            surface: 'bg-dark-secondary/35',
        },
        dying_speech: {
            label: 'Last words',
            chip: 'border-red-400/20 bg-red-400/10 text-red-200',
            bar: 'border-red-400/40',
            surface: 'bg-red-950/15',
        },
        nomination: {
            label: 'Nominate',
            chip: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            bar: 'border-amber-400/40',
            surface: 'bg-dark-secondary/35',
        },
        nomination_result: {
            label: 'Trial',
            chip: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            bar: 'border-amber-400/40',
            surface: 'bg-dark-secondary/35',
        },
        nomination_second: {
            label: 'Second',
            chip: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            bar: 'border-amber-400/40',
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
            chip: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            bar: 'border-amber-400/40',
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
            chip: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
            bar: 'border-amber-400/50',
            surface: 'bg-amber-950/10',
        },
        no_death: {
            label: 'Safe night',
            chip: 'border-white/10 bg-white/[0.04] text-slate-300',
            bar: 'border-white/15',
            surface: 'bg-dark-secondary/35',
        },
        vote_tally: {
            label: 'Tally',
            chip: 'border-white/10 bg-white/[0.04] text-slate-300',
            bar: 'border-white/15',
            surface: 'bg-dark-secondary/35',
        },
        vote_tie: {
            label: 'Tie',
            chip: 'border-white/10 bg-white/[0.04] text-slate-300',
            bar: 'border-white/15',
            surface: 'bg-dark-secondary/35',
        },
        no_elimination: {
            label: 'Spared',
            chip: 'border-white/10 bg-white/[0.04] text-slate-300',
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
    return (
        configs[props.event.type] ?? {
            label: props.event.type,
            chip: 'border-white/10 bg-white/[0.04] text-slate-400',
            bar: 'border-white/15',
            surface: 'bg-dark-secondary/35',
        }
    );
});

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
    ['discussion', 'dying_speech', 'defense_speech'].includes(props.event.type),
);
</script>

<template>
    <article
        v-if="event.type === 'narration'"
        class="relative border-l-2 border-white/15 bg-white/[0.025] px-3 py-2.5"
    >
        <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
                <div
                    class="text-[10px] font-medium tracking-[0.14em] text-slate-500 uppercase"
                >
                    Narrator
                </div>
                <p class="mt-1 text-sm leading-relaxed text-slate-300 italic">
                    {{ displayText }}
                </p>
            </div>
            <button
                v-if="event.audio_url"
                type="button"
                class="mt-0.5 shrink-0 rounded-md p-1 text-slate-500 transition hover:bg-white/5 hover:text-white"
                title="Play audio"
                @click="playOne(event.audio_url!)"
            >
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-4 w-4"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                    aria-hidden="true"
                >
                    <path
                        fill-rule="evenodd"
                        d="M9.383 3.076A1 1 0 0110 4v12a1 1 0 01-1.707.707L4.586 13H2a1 1 0 01-1-1V8a1 1 0 011-1h2.586l3.707-3.707a1 1 0 011.09-.217zM14.657 2.929a1 1 0 011.414 0A9.972 9.972 0 0119 10a9.972 9.972 0 01-2.929 7.071 1 1 0 01-1.414-1.414A7.971 7.971 0 0017 10c0-2.21-.894-4.208-2.343-5.657a1 1 0 010-1.414zm-2.829 2.828a1 1 0 011.415 0A5.983 5.983 0 0115 10a5.984 5.984 0 01-1.757 4.243 1 1 0 01-1.415-1.415A3.984 3.984 0 0013 10a3.983 3.983 0 00-1.172-2.828 1 1 0 010-1.415z"
                        clip-rule="evenodd"
                    />
                </svg>
                <span class="sr-only">Play audio</span>
            </button>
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
                                : 'text-slate-500',
                        ]"
                        >{{ actorModel }}</span
                    >
                    <span
                        v-if="addressedName && event.type === 'discussion'"
                        class="text-xs text-slate-400"
                    >
                        → {{ addressedName }}
                    </span>
                    <span v-if="actorName && isSpeech" class="text-slate-500"
                        >:</span
                    >
                    <span class="text-slate-300">{{ displayText }}</span>
                </div>

                <ThoughtBubble
                    v-if="event.thinking"
                    :thinking="event.thinking"
                    :player-name="actorName ?? undefined"
                    :force-expanded="forceShowThinking"
                />
            </div>
            <button
                v-if="event.audio_url"
                type="button"
                class="mt-0.5 shrink-0 rounded-md p-1 text-slate-500 transition hover:bg-white/5 hover:text-white"
                title="Play audio"
                @click="playOne(event.audio_url!)"
            >
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-4 w-4"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                    aria-hidden="true"
                >
                    <path
                        fill-rule="evenodd"
                        d="M9.383 3.076A1 1 0 0110 4v12a1 1 0 01-1.707.707L4.586 13H2a1 1 0 01-1-1V8a1 1 0 011-1h2.586l3.707-3.707a1 1 0 011.09-.217zM14.657 2.929a1 1 0 011.414 0A9.972 9.972 0 0119 10a9.972 9.972 0 01-2.929 7.071 1 1 0 01-1.414-1.414A7.971 7.971 0 0017 10c0-2.21-.894-4.208-2.343-5.657a1 1 0 010-1.414zm-2.829 2.828a1 1 0 011.415 0A5.983 5.983 0 0115 10a5.984 5.984 0 01-1.757 4.243 1 1 0 01-1.415-1.415A3.984 3.984 0 0013 10a3.983 3.983 0 00-1.172-2.828 1 1 0 010-1.415z"
                        clip-rule="evenodd"
                    />
                </svg>
                <span class="sr-only">Play audio</span>
            </button>
        </div>
    </article>
</template>
