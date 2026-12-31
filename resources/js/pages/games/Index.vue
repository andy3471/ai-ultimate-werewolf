<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import GameCard from '@/components/game/GameCard.vue';
import GameQuota from '@/components/game/GameQuota.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { routes } from '@/routes';
import type { GameData } from '@/types';

type Quota = {
    limit: number;
    used: number;
    remaining: number;
    resets_at: string;
};

const props = defineProps<{
    games: GameData[];
    filter: 'public' | 'mine';
    quota?: Quota | null;
}>();

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));
const liveCount = computed(
    () => props.games.filter((game) => game.status === 'running').length,
);
const publicHref = routes.games.index;
const mineHref = `${routes.games.index}?filter=mine`;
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
                        Open public lobbies, shared live tables and public
                        replays. Private games stay unlisted and are joined by
                        share link.
                        <Link :href="routes.rules" class="ml-1 link-quiet"
                            >How it works</Link
                        >
                    </p>
                </div>
                <div
                    class="flex shrink-0 flex-col items-start gap-2 sm:items-end"
                >
                    <GameQuota v-if="quota" :quota="quota" />
                    <Link
                        v-if="authed"
                        :href="routes.games.create"
                        class="btn-brand-solid"
                    >
                        Start a lobby
                    </Link>
                    <Link v-else :href="routes.login" class="btn-brand-solid">
                        Log in to play
                    </Link>
                </div>
            </div>

            <div class="mb-5 flex items-center gap-1 border-b border-white/10">
                <Link
                    :href="publicHref"
                    class="border-b-2 px-3 py-2 text-sm font-medium transition"
                    :class="
                        filter === 'public'
                            ? 'border-amber-200/80 text-white'
                            : 'border-transparent text-slate-400 hover:text-slate-200'
                    "
                >
                    Public games
                </Link>
                <Link
                    v-if="authed"
                    :href="mineHref"
                    class="border-b-2 px-3 py-2 text-sm font-medium transition"
                    :class="
                        filter === 'mine'
                            ? 'border-amber-200/80 text-white'
                            : 'border-transparent text-slate-400 hover:text-slate-200'
                    "
                >
                    My games
                </Link>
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
                    {{
                        filter === 'mine'
                            ? "You haven't created any games yet"
                            : 'No tables yet'
                    }}
                </h2>
                <p class="mx-auto mt-2 max-w-md text-sm text-slate-400">
                    Start a lobby, share the link with friends, and let the
                    night begin.
                </p>
                <Link
                    v-if="authed"
                    :href="routes.games.create"
                    class="mt-6 btn-brand-solid"
                >
                    Create your first game
                </Link>
                <Link v-else :href="routes.login" class="mt-6 btn-brand-solid">
                    Log in to create one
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
                        <GameCard :game="game" />
                    </li>
                </ul>
            </template>
        </div>
    </GameLayout>
</template>
