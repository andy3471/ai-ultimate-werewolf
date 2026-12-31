<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import {
    formatDateTime,
    gameListStatusMeta,
    winnerDisplay,
} from '@/lib/game';
import { routes } from '@/routes';
import type { GameData } from '@/types';

const props = defineProps<{
    game: GameData;
}>();

const statusMeta = computed(() => gameListStatusMeta(props.game.status));
const winner = computed(() => winnerDisplay(props.game.winner));
const openHumanSeats = computed(
    () =>
        props.game.players.filter(
            (player) => player.controller === 'human' && !player.user_id,
        ).length,
);

function statusAccent(status: string): string {
    switch (status) {
        case 'running':
            return 'before:bg-emerald-400/70';
        case 'pending':
            return 'before:bg-accent-cyan/60';
        case 'failed':
            return 'before:bg-red-400/60';
        default:
            return 'before:bg-accent-cyan/10';
    }
}

function avatarTone(name: string): string {
    const tones = [
        'border-sky-400/20 bg-sky-400/10 text-sky-200',
        'border-emerald-400/20 bg-emerald-400/10 text-emerald-200',
        'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        'border-rose-400/20 bg-rose-400/10 text-rose-200',
        'border-violet-400/20 bg-violet-400/10 text-violet-200',
    ];
    let hash = 0;
    for (let i = 0; i < name.length; i++) {
        hash = (hash + name.charCodeAt(i)) % tones.length;
    }
    return tones[hash];
}
</script>

<template>
    <Link
        :href="routes.games.show(game.id)"
        :class="[
            'group relative flex flex-col gap-4 overflow-hidden border border-white/10 bg-dark-secondary/45 py-4 pr-4 pl-5 transition duration-200',
            'hover:border-white/25 hover:bg-dark-secondary/75',
            'before:absolute before:inset-y-0 before:left-0 before:w-[2px]',
            statusAccent(game.status),
        ]"
    >
        <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                    <span class="font-semibold tracking-tight text-gray-100">
                        {{ game.name }}
                    </span>
                    <span
                        :class="[
                            'inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[11px] font-medium',
                            statusMeta.pill,
                        ]"
                    >
                        <span
                            :class="[
                                'h-1.5 w-1.5 rounded-full',
                                statusMeta.dot,
                            ]"
                        />
                        {{ statusMeta.label }}
                    </span>
                </div>
                <div
                    class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-400"
                >
                    <span>{{ game.players.length }} players</span>
                    <span
                        v-if="openHumanSeats > 0"
                        class="font-medium text-accent-cyan"
                    >
                        {{ openHumanSeats }} open
                        {{ openHumanSeats === 1 ? 'seat' : 'seats' }}
                    </span>
                    <span v-if="game.round > 0">Round {{ game.round }}</span>
                    <span>{{ formatDateTime(game.created_at) }}</span>
                    <span
                        v-if="winner"
                        :class="['font-medium', winner.textColor]"
                    >
                        {{ winner.shortLabel }}
                    </span>
                </div>
            </div>

            <span
                class="mt-0.5 hidden shrink-0 items-center gap-1 text-xs font-medium text-gray-500 transition group-hover:text-gray-200 sm:inline-flex"
            >
                Open
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5"
                    viewBox="0 0 20 20"
                    fill="currentColor"
                    aria-hidden="true"
                >
                    <path
                        fill-rule="evenodd"
                        d="M7.21 14.77a.75.75 0 0 1 .02-1.06L11.168 10 7.23 6.29a.75.75 0 1 1 1.04-1.08l4.5 4.25a.75.75 0 0 1 0 1.08l-4.5 4.25a.75.75 0 0 1-1.06-.02Z"
                        clip-rule="evenodd"
                    />
                </svg>
            </span>
        </div>

        <div class="flex items-center justify-between gap-3">
            <div class="flex items-center">
                <div class="flex -space-x-2">
                    <span
                        v-for="player in game.players.slice(0, 6)"
                        :key="player.id"
                        :title="player.name"
                        :class="[
                            'flex h-6 w-6 items-center justify-center rounded-full border text-[10px] font-semibold',
                            avatarTone(player.name),
                            !player.is_alive ? 'opacity-35' : '',
                        ]"
                    >
                        {{ player.name.charAt(0).toUpperCase() }}
                    </span>
                </div>
                <span
                    v-if="game.players.length > 6"
                    class="ml-2 text-[11px] text-gray-500"
                >
                    +{{ game.players.length - 6 }}
                </span>
                <span class="ml-3 truncate text-xs text-gray-500">
                    {{
                        game.players
                            .slice(0, 3)
                            .map((p) => p.name)
                            .join(' · ')
                    }}<template v-if="game.players.length > 3">
                        · …</template
                    >
                </span>
            </div>
            <span class="shrink-0 text-xs text-gray-500 sm:hidden">
                Open →
            </span>
        </div>
    </Link>
</template>
