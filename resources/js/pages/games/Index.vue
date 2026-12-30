<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import GameQuota from '@/components/game/GameQuota.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { winnerDisplay } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData, GameTeam } from '@/types';

type Quota = {
    limit: number;
    used: number;
    remaining: number;
    resets_at: string;
};

const props = defineProps<{
    games: GameData[];
    quota: Quota;
}>();

const liveCount = computed(
    () => props.games.filter((game) => game.status === 'running').length,
);

function statusMeta(status: string) {
    switch (status) {
        case 'pending':
            return {
                label: 'Lobby',
                pill: 'border-amber-400/20 bg-amber-400/10 text-amber-200',
                dot: 'bg-amber-300',
            };
        case 'running':
            return {
                label: 'Live',
                pill: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
                dot: 'bg-emerald-400',
            };
        case 'finished':
            return {
                label: 'Finished',
                pill: 'border-white/10 bg-white/[0.04] text-slate-400',
                dot: 'bg-slate-500',
            };
        case 'failed':
            return {
                label: 'Abandoned',
                pill: 'border-red-400/20 bg-red-400/10 text-red-300',
                dot: 'bg-red-400',
            };
        default:
            return {
                label: status,
                pill: 'border-white/10 bg-white/[0.04] text-slate-400',
                dot: 'bg-slate-500',
            };
    }
}

function statusAccent(status: string): string {
    switch (status) {
        case 'running':
            return 'before:bg-emerald-400/70';
        case 'pending':
            return 'before:bg-amber-400/60';
        case 'failed':
            return 'before:bg-red-400/60';
        default:
            return 'before:bg-white/10';
    }
}

function winnerLabel(winner: GameTeam | string | null) {
    const display = winnerDisplay(winner);

    return display ? display.shortLabel : '';
}

function winnerTone(winner: GameTeam | string | null) {
    if (winner === 'village') {
        return 'text-sky-300';
    }
    if (winner === 'neutral') {
        return 'text-yellow-300';
    }
    return 'text-red-300';
}

function formatDate(dateStr: string) {
    return new Date(dateStr).toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

function avatarTone(name: string): string {
    const tones = [
        'border-sky-400/20 bg-sky-400/10 text-sky-200',
        'border-emerald-400/20 bg-emerald-400/10 text-emerald-200',
        'border-amber-400/20 bg-amber-400/10 text-amber-200',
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
    <GameLayout>
        <Head title="Games" />

        <div class="mx-auto max-w-5xl px-4 py-10 sm:px-6 lg:px-8">
            <div
                class="mb-8 flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between"
            >
                <div>
                    <p
                        class="text-[11px] font-medium tracking-[0.18em] text-slate-500 uppercase"
                    >
                        Tables
                    </p>
                    <h1 class="mt-1.5 page-title">Games</h1>
                    <p class="mt-2 max-w-xl text-sm text-slate-400">
                        Lobbies, live tables and completed matches.
                        <Link :href="routes.rules" class="ml-1 link-quiet"
                            >How it works</Link
                        >
                    </p>
                </div>
                <div
                    class="flex shrink-0 flex-col items-start gap-2 sm:items-end"
                >
                    <GameQuota :quota="quota" />
                    <Link :href="routes.games.create" class="btn-brand-solid">
                        New game
                    </Link>
                </div>
            </div>

            <div
                v-if="games.length === 0"
                class="relative overflow-hidden border border-dashed border-white/15 bg-dark-secondary/25 px-6 py-16 text-center"
            >
                <div
                    class="mx-auto flex h-12 w-12 items-center justify-center rounded-full border border-white/10 bg-dark-tertiary text-slate-400"
                >
                    <svg
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-5 w-5"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        aria-hidden="true"
                    >
                        <path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            d="M12 3c4.97 0 9 4.03 9 9a9 9 0 0 1-18 0c0-4.97 4.03-9 9-9Z"
                        />
                        <path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            d="M15.5 9.5 9 15.5M9.5 9.5l5 5"
                        />
                    </svg>
                </div>
                <h2 class="mt-4 text-lg font-semibold text-gray-100">
                    No tables yet
                </h2>
                <p class="mx-auto mt-2 max-w-md text-sm text-slate-400">
                    Set up a lobby, choose the players, then watch the night
                    begin.
                </p>
                <Link :href="routes.games.create" class="mt-6 btn-brand-solid">
                    Create your first game
                </Link>
            </div>

            <template v-else>
                <div
                    class="mb-3 flex items-center justify-between gap-3 text-xs text-slate-500"
                >
                    <span
                        >{{ games.length }}
                        {{ games.length === 1 ? 'table' : 'tables' }}</span
                    >
                    <span
                        v-if="liveCount > 0"
                        class="inline-flex items-center gap-1.5 text-emerald-300/90"
                    >
                        <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                        {{ liveCount }} live
                    </span>
                </div>

                <ul class="grid gap-2.5" role="list">
                    <li v-for="game in games" :key="game.id">
                        <Link
                            :href="routes.games.show(game.id)"
                            :class="[
                                'group relative flex flex-col gap-4 overflow-hidden border border-white/10 bg-dark-secondary/45 py-4 pr-4 pl-5 transition duration-200',
                                'hover:border-white/20 hover:bg-dark-secondary/75',
                                'before:absolute before:inset-y-0 before:left-0 before:w-[2px]',
                                statusAccent(game.status),
                            ]"
                        >
                            <div class="flex items-start justify-between gap-4">
                                <div class="flex min-w-0 items-start gap-3">
                                    <div class="min-w-0">
                                        <div
                                            class="flex flex-wrap items-center gap-2"
                                        >
                                            <span
                                                class="font-semibold tracking-tight text-gray-100"
                                            >
                                                Table {{ game.reference }}
                                            </span>
                                            <span
                                                :class="[
                                                    'inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[11px] font-medium',
                                                    statusMeta(game.status)
                                                        .pill,
                                                ]"
                                            >
                                                <span
                                                    :class="[
                                                        'h-1.5 w-1.5 rounded-full',
                                                        statusMeta(game.status)
                                                            .dot,
                                                    ]"
                                                />
                                                {{
                                                    statusMeta(game.status)
                                                        .label
                                                }}
                                            </span>
                                        </div>
                                        <div
                                            class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-400"
                                        >
                                            <span
                                                >{{
                                                    game.players.length
                                                }}
                                                players</span
                                            >
                                            <span v-if="game.round > 0"
                                                >Round {{ game.round }}</span
                                            >
                                            <span>{{
                                                formatDate(game.created_at)
                                            }}</span>
                                            <span
                                                v-if="game.winner"
                                                :class="[
                                                    'font-medium',
                                                    winnerTone(game.winner),
                                                ]"
                                            >
                                                {{ winnerLabel(game.winner) }}
                                            </span>
                                        </div>
                                    </div>
                                </div>

                                <span
                                    class="mt-0.5 hidden shrink-0 items-center gap-1 text-xs font-medium text-slate-500 transition group-hover:text-slate-200 sm:inline-flex"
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

                            <div
                                class="flex items-center justify-between gap-3"
                            >
                                <div class="flex items-center">
                                    <div class="flex -space-x-2">
                                        <span
                                            v-for="player in game.players.slice(
                                                0,
                                                6,
                                            )"
                                            :key="player.id"
                                            :title="player.name"
                                            :class="[
                                                'flex h-6 w-6 items-center justify-center rounded-full border text-[10px] font-semibold',
                                                avatarTone(player.name),
                                                !player.is_alive
                                                    ? 'opacity-35'
                                                    : '',
                                            ]"
                                            >{{
                                                player.name
                                                    .charAt(0)
                                                    .toUpperCase()
                                            }}</span
                                        >
                                    </div>
                                    <span
                                        v-if="game.players.length > 6"
                                        class="ml-2 text-[11px] text-slate-500"
                                    >
                                        +{{ game.players.length - 6 }}
                                    </span>
                                    <span
                                        class="ml-3 truncate text-xs text-slate-500"
                                    >
                                        {{
                                            game.players
                                                .slice(0, 3)
                                                .map((p) => p.name)
                                                .join(' · ')
                                        }}<template
                                            v-if="game.players.length > 3"
                                        >
                                            · …</template
                                        >
                                    </span>
                                </div>
                                <span
                                    class="shrink-0 text-xs text-slate-500 sm:hidden"
                                    >Open →</span
                                >
                            </div>
                        </Link>
                    </li>
                </ul>
            </template>
        </div>
    </GameLayout>
</template>
