<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import BrandMark from '@/components/BrandMark.vue';
import GameCard from '@/components/game/GameCard.vue';
import GamePreview from '@/components/GamePreview.vue';
import SiteFooter from '@/components/SiteFooter.vue';
import { roleMeta } from '@/lib/game';
import { routes } from '@/routes';
import type { GameData, SettingData } from '@/types';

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
        settings?: SettingData[];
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
        settings: () => [],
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
const featuredSetting = computed(() => props.settings[0] ?? null);


const teamStyles: Record<
    string,
    { label: string; bar: string; text: string }
> = {
    village: {
        label: 'Village',
        bar: 'bg-sky-400/80',
        text: 'text-sky-300',
    },
    werewolves: {
        label: 'Pack',
        bar: 'bg-red-400/80',
        text: 'text-red-300',
    },
    neutral: {
        label: 'Neutral',
        bar: 'bg-accent-cyan/80',
        text: 'text-accent-cyan',
    },
};

function teamDisplay(team: string) {
    return (
        teamStyles[team] ?? {
            label: team,
            bar: 'bg-gray-400/80',
            text: 'text-gray-300',
        }
    );
}

function formatRate(rate: number): string {
    return `${Number.isInteger(rate) ? rate.toFixed(0) : rate.toFixed(1)}%`;
}


function roleTone(role: SettingData['roles'][number]): string {
    if (role.team === 'pack') {
        return 'border-red-300/20 bg-red-950/25';
    }
    if (role.category === 'misled') {
        return 'border-indigo-300/25 bg-indigo-950/30';
    }
    return 'border-sky-300/15 bg-sky-950/20';
}

function roleTeamLabel(role: SettingData['roles'][number]): string {
    if (role.category === 'misled') {
        return 'Misled · Village';
    }
    return role.team === 'pack' ? 'Pack' : 'Village';
}
</script>

<template>
    <Head title="Social deduction with friends and monsters">
        <meta
            head-key="description"
            name="description"
            content="Werewolves & Other Monsters — scripted social deduction with friends, a hidden cast chosen by the Keeper, and optional AI fill."
        />
    </Head>

    <div class="relative flex min-h-screen flex-col overflow-hidden bg-dark-primary text-gray-100">
        <a href="#main" class="skip-link">Skip to content</a>

        <header class="relative z-20 border-b border-white/10 bg-dark-primary/90 backdrop-blur">
            <div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6 lg:px-8">
                <Link :href="routes.home" class="shrink-0" aria-label="Werewolves & Other Monsters home">
                    <BrandMark size="md" />
                </Link>
                <nav class="flex items-center gap-1 text-sm" aria-label="Primary">
                    <Link :href="routes.games.index" class="rounded-md px-3 py-2 text-mist transition hover:text-moon">
                        Open tables
                    </Link>
                    <Link :href="routes.rules" class="rounded-md px-3 py-2 text-mist transition hover:text-moon">
                        Rules
                    </Link>
                    <template v-if="authed">
                        <Link :href="routes.games.create" class="ml-1 btn-brand-solid px-3 py-1.5">
                            Start a lobby
                        </Link>
                    </template>
                    <template v-else>
                        <Link :href="routes.login" class="rounded-md px-3 py-2 text-mist transition hover:text-moon">
                            Log in
                        </Link>
                        <Link v-if="canRegister" :href="routes.register" class="ml-1 btn-brand-solid px-3 py-1.5">
                            Register
                        </Link>
                    </template>
                </nav>
            </div>
        </header>

        <main id="main" class="relative z-10 flex flex-1 flex-col" tabindex="-1">
            <section class="relative">
                <div class="landing-intro mx-auto grid w-full max-w-6xl gap-10 px-4 pt-12 pb-12 sm:px-6 lg:grid-cols-[1.08fr_0.92fr] lg:items-center lg:px-8 lg:pt-16">
                    <div>
                        <p class="select-none">
                            <BrandMark size="hero" />
                        </p>
                        <h1 class="landing-line mt-6 max-w-2xl text-3xl leading-[1.05] font-semibold tracking-tight text-white sm:text-4xl lg:text-5xl">
                            Trust no one.<br /><span class="text-accent-cyan">Charge everyone.</span>
                        </h1>
                        <p class="landing-line mt-4 max-w-xl text-sm leading-relaxed text-gray-400 sm:text-base" style="animation-delay: 80ms">
                            A browser table for 5–10 friends, one Keeper and a hidden cast. Talk it out, make your charge, and hope the Drunk Seer isn't you.
                        </p>
                        <div class="landing-line mt-7 flex flex-wrap items-center gap-3" style="animation-delay: 140ms">
                            <Link v-if="authed" :href="routes.games.create" class="btn-brand-solid">
                                Start a lobby
                            </Link>
                            <Link v-else :href="routes.login" class="btn-brand-solid">
                                Sign in to play
                            </Link>
                            <Link :href="routes.rules" class="btn-brand-ghost">
                                Read the rules
                            </Link>
                            <Link :href="routes.games.index" class="text-sm text-mist underline-offset-4 transition hover:text-moon hover:underline">
                                Browse open tables
                            </Link>
                        </div>
                        <dl class="landing-line mt-8 grid max-w-xl grid-cols-3 gap-2 border-t border-white/10 pt-4 text-left" style="animation-delay: 180ms">
                            <div>
                                <dt class="text-[10px] tracking-[0.14em] text-gray-500 uppercase">Setting 01</dt>
                                <dd class="mt-1 text-sm font-medium text-gray-200">Howl Night</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] tracking-[0.14em] text-gray-500 uppercase">Table</dt>
                                <dd class="mt-1 text-sm font-medium text-gray-200">5–10 players</dd>
                            </div>
                            <div>
                                <dt class="text-[10px] tracking-[0.14em] text-gray-500 uppercase">Play</dt>
                                <dd class="mt-1 text-sm font-medium text-gray-200">With friends</dd>
                            </div>
                        </dl>
                    </div>

                    <div class="landing-line relative mx-auto w-full max-w-sm" style="animation-delay: 100ms">
                        <figure class="relative aspect-[2/3] overflow-hidden rounded-lg border border-white/15 bg-[#120f0c] shadow-[0_24px_70px_rgba(0,0,0,0.55)]">
                            <div class="absolute inset-0 bg-[radial-gradient(circle_at_50%_30%,rgba(214,178,112,0.16),transparent_44%),linear-gradient(180deg,#18120d_0%,#0d0b09_58%,#070605_100%)]" aria-hidden="true" />
                            <div class="absolute top-[17%] left-1/2 h-36 w-36 -translate-x-1/2 rounded-full border border-white/25 bg-[radial-gradient(circle_at_38%_34%,#ead9b5,#b8935d_66%,#7e6039)] opacity-85 shadow-[inset_-12px_-10px_0_rgba(41,27,15,0.3)]" aria-hidden="true" />
                            <div class="absolute inset-x-0 top-[31%] h-40 bg-[#090806]" style="clip-path: polygon(0 100%, 0 58%, 7% 38%, 13% 58%, 19% 22%, 26% 58%, 33% 44%, 39% 66%, 47% 34%, 54% 62%, 62% 26%, 70% 60%, 78% 40%, 86% 64%, 93% 32%, 100% 58%, 100% 100%);" aria-hidden="true" />
                            <div class="absolute inset-x-0 top-[44%] h-24 bg-[#0a0907]/95" aria-hidden="true" />
                            <div class="absolute inset-x-0 bottom-0 p-7 text-left">
                                <p class="text-[10px] font-semibold tracking-[0.32em] text-accent-cyan uppercase">Setting 01 · Werewolves</p>
                                <p class="mt-3 font-marker text-6xl leading-[0.85] tracking-tight text-white sm:text-7xl">
                                    HOWL<br />NIGHT
                                </p>
                                <div class="mt-4 flex items-center gap-3">
                                    <span class="h-px flex-1 bg-white/15" />
                                    <span class="text-[9px] tracking-[0.28em] text-gray-300 uppercase">Werewolves &amp; Other Monsters</span>
                                    <span class="h-px flex-1 bg-white/15" />
                                </div>
                                <p class="mt-5 max-w-[15rem] text-sm leading-relaxed text-gray-300/90">
                                    A long night. A quiet village. A very bad time to trust Felix.
                                </p>
                            </div>
                        </figure>
                    </div>
                </div>
            </section>

            <section class="mx-auto w-full max-w-6xl px-4 py-12 sm:px-6 lg:px-8">
                <div class="grid gap-px overflow-hidden rounded-lg border border-white/10 bg-white/10 sm:grid-cols-2 lg:grid-cols-4">
                    <article class="bg-[#11100e] p-5">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-accent-cyan/70 uppercase">Seats</p>
                        <h2 class="mt-1.5 text-base font-semibold text-gray-100">Claim a seat or the Keeper</h2>
                        <p class="mt-1.5 text-xs leading-relaxed text-gray-400">
                            Create a lobby, share the link, and let friends take the exact seats they want.
                        </p>
                    </article>
                    <article class="bg-[#11100e] p-5">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-sky-200/70 uppercase">Hidden cast</p>
                        <h2 class="mt-1.5 text-base font-semibold text-gray-100">Keeper chooses the roster</h2>
                        <p class="mt-1.5 text-xs leading-relaxed text-gray-400">
                            Every role in a Setting is public. Only the Keeper builds the legal cast and sees who holds which role.
                        </p>
                    </article>
                    <article class="bg-[#11100e] p-5">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-indigo-200/70 uppercase">Table talk</p>
                        <h2 class="mt-1.5 text-base font-semibold text-gray-100">Speak freely, charge, vote</h2>
                        <p class="mt-1.5 text-xs leading-relaxed text-gray-400">
                            Text or push-to-talk, one charge each per day, dead players keep one Final Vote, and Keeper effects like Drunk keep information uncertain.
                        </p>
                    </article>
                    <article class="bg-[#11100e] p-5">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-emerald-200/70 uppercase">Your table, your audience</p>
                        <h2 class="mt-1.5 text-base font-semibold text-gray-100">Private by default</h2>
                        <p class="mt-1.5 text-xs leading-relaxed text-gray-400">
                            Private lobbies stay unlisted. Invite players with a join link or share a revocable watch link when you want an audience.
                        </p>
                    </article>
                </div>
            </section>

            <section v-if="featuredSetting" class="mx-auto w-full max-w-6xl px-4 pb-14 sm:px-6 lg:px-8">
                <div class="overflow-hidden rounded-2xl border border-white/15 bg-[#11100e]/90">
                    <div class="grid gap-0 lg:grid-cols-[0.85fr_1.15fr]">
                        <div class="border-b border-white/10 p-6 lg:border-r lg:border-b-0 sm:p-8">
                            <p class="text-[10px] font-medium tracking-[0.18em] text-accent-cyan uppercase">Setting 01 · The Script</p>
                            <h2 class="mt-2 text-3xl font-semibold tracking-tight text-white">
                                {{ featuredSetting.name }}
                                <span class="text-gray-400">— {{ featuredSetting.monster }}</span>
                            </h2>
                            <p class="mt-3 text-sm leading-relaxed text-gray-400">
                                {{ featuredSetting.summary }}
                            </p>
                            <div class="mt-5 space-y-3 text-xs text-gray-300">
                                <div class="flex gap-3">
                                    <span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-white/15 bg-black/30 text-[10px] text-accent-cyan">1</span>
                                    <p><strong class="text-gray-100">Night wakes in order.</strong> Roles act privately through the Keeper. Dawn reveals only who died — or that nobody did.</p>
                                </div>
                                <div class="flex gap-3">
                                    <span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-white/15 bg-black/30 text-[10px] text-accent-cyan">2</span>
                                    <p><strong class="text-gray-100">Day is free discussion.</strong> Living and dead players keep talking. One charge per living player; dead players keep one Final Vote.</p>
                                </div>
                                <div class="flex gap-3">
                                    <span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-white/15 bg-black/30 text-[10px] text-accent-cyan">3</span>
                                    <p><strong class="text-gray-100">Strict majority banishes.</strong> A successful charge ends the day. The Pack wins when only two players remain.</p>
                                </div>
                            </div>
                            <Link :href="routes.rules" class="mt-5 inline-flex text-xs font-medium text-accent-cyan underline decoration-accent-cyan/30 underline-offset-4 hover:text-white">
                                Full rules &amp; role list →
                            </Link>
                        </div>
                        <div class="p-6 sm:p-8">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <p class="text-[10px] font-medium tracking-[0.16em] text-gray-500 uppercase">
                                        All roles in this Setting · {{ featuredSetting.min_players }}–{{ featuredSetting.max_players }} players
                                    </p>
                                    <p class="mt-1 text-xs text-gray-500">
                                        Each role appears at most once. Only the Keeper knows which cast is in play.
                                    </p>
                                </div>
                                <span class="rounded-full border border-accent-cyan/20 bg-accent-cyan/5 px-2 py-1 text-[10px] text-accent-cyan/75">
                                    No duplicate roles
                                </span>
                            </div>
                            <div class="mt-5 grid gap-2 sm:grid-cols-2">
                                <article
                                    v-for="role in featuredSetting.roles"
                                    :key="role.id"
                                    class="flex gap-3 rounded-lg border p-3"
                                    :class="roleTone(role)"
                                >
                                    <span
                                        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-white/10 bg-black/30 text-[10px] font-bold tracking-wide text-gray-200"
                                        aria-hidden="true"
                                    >
                                        {{ roleMeta(role.id)?.mark ?? role.name.charAt(0) }}
                                    </span>
                                    <div class="min-w-0">
                                        <div class="flex flex-wrap items-center gap-1.5">
                                            <h3 class="text-sm font-semibold text-gray-100">{{ role.name }}</h3>
                                            <span
                                                class="rounded border px-1.5 py-0.5 text-[9px] font-medium tracking-wide uppercase"
                                                :class="
                                                    role.team === 'pack'
                                                        ? 'border-red-300/30 text-red-200'
                                                        : role.category === 'misled'
                                                          ? 'border-indigo-300/35 text-indigo-200'
                                                          : 'border-sky-300/30 text-sky-200'
                                                "
                                            >
                                                {{ roleTeamLabel(role) }}
                                            </span>
                                        </div>
                                        <p class="mt-1 text-[11px] leading-relaxed text-gray-400">{{ role.summary }}</p>
                                    </div>
                                </article>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            <section v-if="hasGames" class="mx-auto w-full max-w-6xl px-4 pb-14 sm:px-6 lg:px-8">
                <div v-if="joinableGames.length > 0">
                    <div class="mb-3 flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold tracking-wide text-gray-300 uppercase">Open tables</h2>
                        <span class="inline-flex items-center gap-1.5 text-xs text-accent-cyan/90">
                            <span class="h-1.5 w-1.5 rounded-full bg-accent-cyan" />
                            {{ joinableGames.length }} open
                        </span>
                    </div>
                    <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                        <li v-for="game in joinableGames" :key="game.id">
                            <GameCard :game="game" />
                        </li>
                    </ul>
                </div>
                <div v-if="liveGames.length > 0" :class="joinableGames.length > 0 ? 'mt-9' : ''">
                    <div class="mb-3 flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold tracking-wide text-gray-300 uppercase">Watch live</h2>
                        <span class="inline-flex items-center gap-1.5 text-xs text-emerald-300/90">
                            <span class="h-1.5 w-1.5 rounded-full bg-emerald-400" />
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
                    <div class="mb-3 flex items-center justify-between gap-3">
                        <h2 class="text-sm font-semibold tracking-wide text-gray-300 uppercase">Public replays</h2>
                        <Link :href="routes.games.index" class="link-quiet text-xs">All games</Link>
                    </div>
                    <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                        <li v-for="game in recentGames" :key="game.id">
                            <GameCard :game="game" />
                        </li>
                    </ul>
                </div>
            </section>

            <section v-else class="landing-plane mt-auto w-full">
                <GamePreview />
            </section>

            <section
                v-if="stats.completed_games > 0 || stats.live_games > 0"
                class="mx-auto w-full max-w-6xl px-4 pb-14 sm:px-6 lg:px-8"
            >
                <div class="grid gap-3 sm:grid-cols-3">
                    <div class="rounded-xl border border-white/10 bg-[#11100e]/70 px-4 py-3.5">
                        <p class="text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase">Completed games</p>
                        <p class="mt-1 text-2xl font-semibold text-white">{{ stats.completed_games }}</p>
                    </div>
                    <div class="rounded-xl border border-white/10 bg-[#11100e]/70 px-4 py-3.5">
                        <p class="text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase">Live tables</p>
                        <p class="mt-1 text-2xl font-semibold text-emerald-300">{{ stats.live_games }}</p>
                    </div>
                    <div class="rounded-xl border border-white/10 bg-[#11100e]/70 px-4 py-3.5">
                        <p class="text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase">Seats filled</p>
                        <p class="mt-1 text-2xl font-semibold text-white">{{ stats.total_players }}</p>
                    </div>
                </div>
                <div class="mt-3">
                    <div class="rounded-xl border border-white/10 bg-[#11100e]/70 px-4 py-4">
                        <h2 class="text-xs font-semibold tracking-wide text-gray-300 uppercase">Wins by team</h2>
                        <div class="mt-4 space-y-3">
                            <div v-for="team in stats.team_wins" :key="team.team">
                                <div class="flex items-baseline justify-between gap-3 text-xs">
                                    <span :class="teamDisplay(team.team).text">{{ teamDisplay(team.team).label }}</span>
                                    <span class="text-gray-400">{{ team.wins }} {{ team.wins === 1 ? 'win' : 'wins' }} · {{ formatRate(team.win_rate) }}</span>
                                </div>
                                <div class="mt-1.5 h-1.5 overflow-hidden bg-accent-cyan/10">
                                    <div class="h-full transition-all" :class="teamDisplay(team.team).bar" :style="{ width: `${Math.min(100, team.win_rate)}%` }" />
                                </div>
                            </div>
                            <p v-if="stats.team_wins.length === 0" class="text-xs text-gray-500">No completed games yet.</p>
                        </div>
                    </div>
                </div>
            </section>
        </main>

        <SiteFooter />
    </div>
</template>
