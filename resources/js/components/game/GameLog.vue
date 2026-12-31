<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import { isVisibleLogEvent, phaseLabel } from '@/lib/game';
import type { GameEventData } from '@/types';
import GameLogEntry from './GameLogEntry.vue';

interface PlayerMap {
    [id: string]: { name: string; provider: string; model: string };
}

const props = withDefaults(
    defineProps<{
        events: GameEventData[];
        players: PlayerMap;
        emptyTitle?: string;
        emptyDescription?: string;
        showThoughtsToggle?: boolean;
    }>(),
    {
        emptyTitle: 'Waiting for the game to begin',
        emptyDescription:
            'Talk, votes, thoughts and night actions will appear here.',
        showThoughtsToggle: true,
    },
);

const logContainer = ref<HTMLElement | null>(null);
const showAllThoughts = ref(false);

const visibleEvents = computed(() =>
    props.events.filter((event) => isVisibleLogEvent(event)),
);

watch(
    () => visibleEvents.value.length,
    async () => {
        await nextTick();
        if (logContainer.value) {
            logContainer.value.scrollTop = logContainer.value.scrollHeight;
        }
    },
);

function groupEvents(events: GameEventData[]) {
    const groups: {
        round: number;
        phase: string;
        label: string;
        events: GameEventData[];
    }[] = [];
    let currentKey = '';

    for (const event of events) {
        const key = `${event.round}-${event.phase}`;
        if (key !== currentKey) {
            currentKey = key;
            groups.push({
                round: event.round,
                phase: event.phase,
                label: phaseLabel(event.phase),
                events: [],
            });
        }
        groups[groups.length - 1]?.events.push(event);
    }

    return groups;
}
</script>

<template>
    <section
        class="flex min-h-[30rem] flex-col overflow-hidden rounded-xl border border-amber-100/15 bg-[#11100e]"
        aria-label="Game log"
    >
        <div
            class="flex items-center justify-between gap-3 border-b border-amber-100/10 px-4 py-3"
        >
            <div class="flex items-baseline gap-2">
                <h2 class="text-sm font-semibold text-slate-200">Game log</h2>
                <span
                    v-if="visibleEvents.length > 0"
                    class="text-[11px] text-slate-500"
                    >{{ visibleEvents.length }} entries</span
                >
            </div>
            <button
                v-if="visibleEvents.length > 0 && showThoughtsToggle"
                type="button"
                class="rounded-md border px-2.5 py-1 text-[11px] font-medium transition"
                :class="
                    showAllThoughts
                        ? 'border-amber-100/20 bg-amber-100/10 text-stone-50'
                        : 'border-amber-100/10 bg-black/30 text-stone-400 hover:text-stone-100'
                "
                @click="showAllThoughts = !showAllThoughts"
            >
                {{ showAllThoughts ? 'Hide thoughts' : 'Show all thoughts' }}
            </button>
        </div>

        <div
            ref="logContainer"
            class="min-h-0 flex-1 overflow-y-auto p-3"
        >
            <div
                v-if="visibleEvents.length === 0"
                class="flex min-h-[22rem] flex-col items-center justify-center px-6 text-center"
            >
                <div
                    class="flex h-10 w-10 items-center justify-center rounded-full border border-white/10 bg-dark-tertiary text-slate-500"
                >
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-4 w-4"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        aria-hidden="true"
                    >
                        <path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            d="M8 10h8M8 14h5m-1 7a9 9 0 1 1 4-1.5L19 21l-1-2"
                        />
                    </svg>
                </div>
                <p class="mt-3 text-sm font-medium text-stone-300">
                    {{ emptyTitle }}
                </p>
                <p class="mt-1 max-w-xs text-xs text-stone-500">
                    {{ emptyDescription }}
                </p>
            </div>

            <template v-else>
                <template
                    v-for="group in groupEvents(visibleEvents)"
                    :key="`${group.round}-${group.phase}`"
                >
                    <div
                        class="-mx-3 flex items-center gap-2 border-y border-amber-100/5 bg-[#11100e] px-3 py-2"
                    >
                        <span
                            class="text-[10px] font-medium tracking-[0.16em] text-slate-500 uppercase"
                            >{{ group.label }}</span
                        >
                        <span
                            v-if="group.round > 0"
                            class="text-[10px] text-slate-600"
                            >Round {{ group.round }}</span
                        >
                    </div>
                    <div class="space-y-1.5 py-2">
                        <GameLogEntry
                            v-for="event in group.events"
                            :key="event.id"
                            :event="event"
                            :players="players"
                            :force-show-thinking="showAllThoughts"
                        />
                    </div>
                </template>
            </template>
        </div>
    </section>
</template>
