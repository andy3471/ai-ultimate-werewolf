<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import BrandMark from '@/components/BrandMark.vue';
import GameCard from '@/components/game/GameCard.vue';
import GamePreview from '@/components/GamePreview.vue';
import SiteFooter from '@/components/SiteFooter.vue';
import { modelLabel, providerColor } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData } from '@/types';

type TeamStat = {
    team: string;
    wins: number;
    win_rate: number;
};

type ModelStat = {
    provider: string;
    model: string;
    games: number;
    wins: number;
    win_rate: number;
};

type HomeStats = {
    completed_games: number;
    live_games: number;
    total_players: number;
    team_wins: TeamStat[];
    top_models: ModelStat[];
};

const props = withDefaults(
    defineProps<{
        canRegister?: boolean;
        stats?: HomeStats;
        liveGames?: GameData[];
        recentGames?: GameData[];
        joinableGames?: GameData[];
    }>(),
    {
        canRegister: true,
        stats: () => ({
            completed_games: 0,
            live_games: 0,
            total_players: 0,
            team_wins: [],
            top_models: [],
        }),
        liveGames: () => [],
        recentGames: () => [],
        joinableGames: () => [],
    },
);

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));
const hasGames = computed(
    () =>
        props.joinableGames.length > 0 ||
        props.liveGames.length > 0 ||
        props.recentGames.length > 0,
);

const teamStyles: Record<
    string,
    { label: string; bar: string; text: string }
> = {
    village: {
        label: 'Village',
        bar: 'bg-blue-400/80',
        text: 'text-blue-300',
    },
    werewolves: {
        label: 'Werewolves',
        bar: 'bg-red-400/80',
        text: 'text-red-300',
    },
    neutral: {
        label: 'Tanner',
        bar: 'bg-amber-400/80',
        text: 'text-amber-300',
    },
};

function teamDisplay(team: string) {
    return (
        teamStyles[team] ?? {
            label: team,
            bar: 'bg-slate-400/80',
            text: 'text-slate-300',
        }
    );
}

function formatRate(rate: number): string {
    return `${Number.isInteger(rate) ? rate.toFixed(0) : rate.toFixed(1)}%`;
}

function modelName(stat: ModelStat): string {
    return modelLabel(stat.provider, stat.model);
}
</script>

<template>
    <Head title="">
        <meta
            head-key="description"
            name="description"
            content="Werewolves & Other Monsters — social deduction with friends, with optional AI players and optional AI Keeper."
        />
    </Head>

    <div
        class="relative flex min-h-screen flex-col bg-dark-primary text-gray-100"
    >
        <a href="#main" class="skip-link">Skip to content</a>

        <header class="relative z-20 border-b border-white/10 bg-dark-primary">
            <div
                class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 sm:px-6 lg:px-8"
            >
                <BrandMark size="md" />
                <nav
                    class="flex items-center gap-1 text-sm"
                    aria-label="Primary"
                >
                    <Link
                        :href="routes.games.index"
                        class="rounded-md px-3 py-2 text-mist transition hover:text-moon"
                    >
                        Open tables
                    </Link>
                    <Link
                        :href="routes.rules"
                        class="rounded-md px-3 py-2 text-mist transition hover:text-moon"
                    >
                        Rules
                    </Link>
                    <template v-if="authed">
                        <Link
                            :href="routes.games.create"
                            class="ml-1 btn-brand-solid px-3 py-1.5"
                        >
                            Start a lobby
                        </Link>
                    </template>
                    <template v-else>
                        <Link
                            :href="routes.login"
                            class="rounded-md px-3 py-2 text-mist transition hover:text-moon"
                        >
                            Log in
                        </Link>
                        <Link
                            v-if="canRegister"
                            :href="routes.register"
                            class="ml-1 btn-brand-solid px-3 py-1.5"
                        >
                            Register
                        </Link>
                    </template>
                </nav>
            </div>
        </header>

        <main
            id="main"
            class="relative z-10 flex flex-1 flex-col"
            tabindex="-1"
        >
            <section class="relative flex flex-1 flex-col">
                <div
                    class="landing-intro mx-auto w-full max-w-6xl px-4 pt-10 pb-8 sm:px-6 sm:pt-14 lg:px-8 lg:pt-16"
                >
                    <p class="select-none">
                        <BrandMark size="hero" />
                    </p>
                    <h1
                        class="landing-line mt-5 max-w-2xl text-xl font-semibold tracking-tight text-white sm:text-2xl lg:text-[1.75rem] lg:leading-snug"
                    >
                        Get a table together. Find the monsters.
                    </h1>
                    <p
                        class="landing-line mt-3 max-w-xl text-sm leading-relaxed text-slate-400 sm:text-base"
                        style="animation-delay: 80ms"
                    >
                        Social deduction with friends. Add AI players or an AI
                        Keeper when you need them, or just bring the group.
                    </p>
                    <div
                        class="landing-line mt-7 flex flex-wrap items-center gap-3"
                        style="animation-delay: 140ms"
                    >
                        <Link
                            v-if="authed"
                            :href="routes.games.create"
                            class="btn-brand-solid"
                        >
                            Start a lobby
                        </Link>
                        <Link v-else :href="routes.login" class="btn-brand-solid">
                            Sign in to play
                        </Link>
                        <Link :href="routes.rules" class="btn-brand-ghost">
                            Rules
                        </Link>
                    </div>
                </div>

                <div
                    class="landing-line mx-auto w-full max-w-6xl px-4 pb-10 sm:px-6 lg:px-8"
                    style="animation-delay: 180ms"
                >
                    <div class="grid gap-3 sm:grid-cols-3">
                        <div
                            class="border border-white/10 bg-dark-secondary/35 px-4 py-3.5"
                        >
                            <p
                                class="text-[10px] font-medium tracking-[0.14em] text-slate-500 uppercase"
                            >
                                Completed games
                            </p>
                            <p class="mt-1 text-2xl font-semibold text-white">
                                {{ stats.completed_games }}
                            </p>
                        </div>
                        <div
                            class="border border-white/10 bg-dark-secondary/35 px-4 py-3.5"
                        >
                            <p
                                class="text-[10px] font-medium tracking-[0.14em] text-slate-500 uppercase"
                            >
                                Live tables
                            </p>
                            <p class="mt-1 text-2xl font-semibold text-emerald-300">
                                {{ stats.live_games }}
                            </p>
                        </div>
                        <div
                            class="border border-white/10 bg-dark-secondary/35 px-4 py-3.5"
                        >
                            <p
                                class="text-[10px] font-medium tracking-[0.14em] text-slate-500 uppercase"
                            >
                                Seats filled
                            </p>
                            <p class="mt-1 text-2xl font-semibold text-white">
                                {{ stats.total_players }}
                            </p>
                        </div>
                    </div>

                    <div class="mt-3 grid gap-3 lg:grid-cols-2">
                        <div
                            class="border border-white/10 bg-dark-secondary/35 px-4 py-4"
                        >
                            <h2
                                class="text-xs font-semibold tracking-wide text-slate-300 uppercase"
                            >
                                Wins by team
                            </h2>
                            <div class="mt-4 space-y-3">
                                <div
                                    v-for="team in stats.team_wins"
                                    :key="team.team"
                                >
                                    <div
                                        class="flex items-baseline justify-between gap-3 text-xs"
                                    >
                                        <span
                                            :class="
                                                teamDisplay(team.team).text
                                            "
                                        >
                                            {{ teamDisplay(team.team).label }}
                                        </span>
                                        <span class="text-slate-400">
                                            {{ team.wins }}
                                            {{ team.wins === 1 ? 'win' : 'wins' }}
                                            ·
                                            {{ formatRate(team.win_rate) }}
                                        </span>
                                    </div>
                                    <div
                                        class="mt-1.5 h-1.5 overflow-hidden bg-white/5"
                                    >
                                        <div
                                            class="h-full transition-all"
                                            :class="
                                                teamDisplay(team.team).bar
                                            "
                                            :style="{
                                                width: `${Math.min(100, team.win_rate)}%`,
                                            }"
                                        />
                                    </div>
                                </div>
                                <p
                                    v-if="stats.team_wins.length === 0"
                                    class="text-xs text-slate-500"
                                >
                                    No completed games yet.
                                </p>
                            </div>
                        </div>

                        <div
                            class="border border-white/10 bg-dark-secondary/35 px-4 py-4"
                        >
                            <h2
                                class="text-xs font-semibold tracking-wide text-slate-300 uppercase"
                            >
                                AI leaderboard
                            </h2>
                            <ol
                                v-if="stats.top_models.length > 0"
                                class="mt-3 space-y-2"
                            >
                                <li
                                    v-for="(model, index) in stats.top_models"
                                    :key="`${model.provider}:${model.model}`"
                                    class="flex items-center justify-between gap-3 text-xs"
                                >
                                    <div class="flex min-w-0 items-center gap-2">
                                        <span
                                            class="w-4 shrink-0 text-[10px] text-slate-600"
                                            >{{ index + 1 }}</span
                                        >
                                        <span
                                            :class="[
                                                'truncate font-medium',
                                                providerColor(model.provider),
                                            ]"
                                        >
                                            {{ modelName(model) }}
                                        </span>
                                    </div>
                                    <span class="shrink-0 text-slate-400">
                                        {{ model.wins }}/{{ model.games }}
                                        ·
                                        {{ formatRate(model.win_rate) }}
                                    </span>
                                </li>
                            </ol>
                            <p v-else class="mt-3 text-xs text-slate-500">
                                Finish a game to start the leaderboard.
                            </p>
                        </div>
                    </div>
                </div>

                <div
                    v-if="hasGames"
                    class="mx-auto w-full max-w-6xl px-4 pb-12 sm:px-6 lg:px-8"
                >
                    <div v-if="joinableGames.length > 0">
                        <div
                            class="mb-3 flex items-center justify-between gap-3"
                        >
                            <h2
                                class="text-sm font-semibold tracking-wide text-slate-300 uppercase"
                            >
                                Open tables
                            </h2>
                            <span
                                class="inline-flex items-center gap-1.5 text-xs text-amber-200/90"
                            >
                                <span
                                    class="h-1.5 w-1.5 rounded-full bg-amber-300"
                                />
                                {{ joinableGames.length }} open
                            </span>
                        </div>
                        <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                            <li v-for="game in joinableGames" :key="game.id">
                                <GameCard :game="game" />
                            </li>
                        </ul>
                    </div>

                    <div
                        v-if="liveGames.length > 0"
                        :class="joinableGames.length > 0 ? 'mt-9' : ''"
                    >
                        <div
                            class="mb-3 flex items-center justify-between gap-3"
                        >
                            <h2
                                class="text-sm font-semibold tracking-wide text-slate-300 uppercase"
                            >
                                Watch live
                            </h2>
                            <span
                                class="inline-flex items-center gap-1.5 text-xs text-emerald-300/90"
                            >
                                <span
                                    class="h-1.5 w-1.5 rounded-full bg-emerald-400"
                                />
                                {{ liveGames.length }} running
                            </span>
                        </div>
                        <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                            <li v-for="game in liveGames" :key="game.id">
                                <GameCard :game="game" />
                            </li>
                        </ul>
                    </div>

                    <div v-if="recentGames.length > 0" class="mt-9">
                        <div
                            class="mb-3 flex items-center justify-between gap-3"
                        >
                            <h2
                                class="text-sm font-semibold tracking-wide text-slate-300 uppercase"
                            >
                                Public replays
                            </h2>
                            <Link
                                :href="routes.games.index"
                                class="link-quiet text-xs"
                            >
                                All games
                            </Link>
                        </div>
                        <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                            <li v-for="game in recentGames" :key="game.id">
                                <GameCard :game="game" />
                            </li>
                        </ul>
                    </div>
                </div>

                <div v-else class="landing-plane mt-auto w-full">
                    <GamePreview />
                </div>
            </section>
        </main>

        <SiteFooter />
    </div>
</template>
