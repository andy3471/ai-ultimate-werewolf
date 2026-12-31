<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import BrandMark from '@/components/BrandMark.vue';
import GameCard from '@/components/game/GameCard.vue';
import SiteFooter from '@/components/SiteFooter.vue';
import SiteHeader from '@/components/SiteHeader.vue';
import { routes } from '@/routes';
import type { GameData, SettingData } from '@/types';

const props = withDefaults(
    defineProps<{
        liveGames?: GameData[];
        recentGames?: GameData[];
        joinableGames?: GameData[];
        settings?: SettingData[];
    }>(),
    {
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

const roleGroups = computed(() => {
    const roles = featuredSetting.value?.roles ?? [];
    return [
        {
            key: 'pack',
            label: 'Pack',
            intro: 'They kill at night and lie by day.',
            tone: 'text-red-300',
            line: 'border-red-300/25',
            roles: roles.filter((role) => role.team === 'pack'),
        },
        {
            key: 'village',
            label: 'Village',
            intro: 'Hints, protection and one very loud gun.',
            tone: 'text-sky-300',
            line: 'border-sky-300/25',
            roles: roles.filter(
                (role) =>
                    role.team === 'village' && role.category !== 'misled',
            ),
        },
        {
            key: 'misled',
            label: 'Misled',
            intro: 'Village-aligned, but the night bends what they know.',
            tone: 'text-indigo-300',
            line: 'border-indigo-300/25',
            roles: roles.filter(
                (role) =>
                    role.team === 'village' && role.category === 'misled',
            ),
        },
    ].filter((group) => group.roles.length > 0);
});
</script>

<template>
    <Head title="A camp night of social deduction">
        <meta
            head-key="description"
            name="description"
            content="Werewolves & Other Monsters — a browser social deduction game for friends, one Keeper and a hidden cast."
        />
    </Head>

    <div class="relative flex min-h-screen flex-col bg-dark-primary text-gray-100">
        <a href="#main" class="skip-link">Skip to content</a>

        <SiteHeader />

        <main id="main" class="relative z-10 flex flex-1 flex-col" tabindex="-1">
            <section class="mx-auto grid w-full max-w-6xl gap-10 px-4 pt-12 pb-14 sm:px-6 lg:grid-cols-[1.1fr_0.9fr] lg:items-center lg:px-8 lg:pt-16">
                <div>
                    <p class="select-none">
                        <BrandMark size="hero" />
                    </p>
                    <h1 class="landing-line mt-6 max-w-2xl font-display text-5xl leading-[0.92] font-bold tracking-tight text-white uppercase sm:text-6xl lg:text-7xl">
                        Trust no one.<br />
                        <span class="text-accent-cyan">Charge everyone.</span>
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
                    </div>
                    <p class="landing-line mt-6 text-xs text-gray-500" style="animation-delay: 180ms">
                        5–10 players · one Keeper · private tables and shared watch links
                    </p>
                </div>

                <figure class="relative mx-auto aspect-[2/3] w-full max-w-sm overflow-hidden rounded-lg border border-white/15 bg-[#120f0c] shadow-[0_24px_70px_rgba(0,0,0,0.55)]">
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
            </section>

            <section class="border-t border-white/10">
                <div class="mx-auto grid w-full max-w-6xl gap-8 px-4 py-12 sm:px-6 lg:grid-cols-2 lg:px-8">
                    <div class="border-l-2 border-accent-cyan pl-5">
                        <h2 class="font-marker text-3xl leading-tight text-accent-cyan sm:text-4xl">
                            No boring roles.
                        </h2>
                        <p class="mt-3 max-w-md text-sm leading-relaxed text-gray-300">
                            Every role does something strange. No plain Villagers, no duplicate roles and no filler seats — just hunters, brewers, seers, venomfangs and a cast that keeps lying to itself.
                        </p>
                    </div>
                    <div class="border-l-2 border-accent-pink pl-5">
                        <h2 class="font-marker text-3xl leading-tight text-accent-pink sm:text-4xl">
                            No player elimination.
                        </h2>
                        <p class="mt-3 max-w-md text-sm leading-relaxed text-gray-300">
                            Dying does not kick you out of the conversation. Dead players keep talking all game and hold one Final Vote token to spend on any charge.
                        </p>
                    </div>
                </div>
            </section>

            <section class="border-y border-white/10 bg-dark-secondary/20">
                <div class="mx-auto grid w-full max-w-6xl gap-8 px-4 py-12 sm:grid-cols-3 sm:px-6 lg:px-8">
                    <div>
                        <p class="font-marker text-lg text-accent-cyan">01 · Night</p>
                        <p class="mt-2 text-sm leading-relaxed text-gray-400">
                            Roles wake one by one through the Keeper. The Pack only learns each other on Night 1; from Night 2 they choose a victim. Everyone else gets a hint, a save, or a very bad drink.
                        </p>
                    </div>
                    <div>
                        <p class="font-marker text-lg text-accent-cyan">02 · Day</p>
                        <p class="mt-2 text-sm leading-relaxed text-gray-400">
                            No turns, no timers. Living and dead players talk freely. Each living player gets one charge; a majority banishes.
                        </p>
                    </div>
                    <div>
                        <p class="font-marker text-lg text-accent-cyan">03 · Dusk</p>
                        <p class="mt-2 text-sm leading-relaxed text-gray-400">
                            A banishment ends the day. Dead players keep one Final Vote for the whole game. The Pack wins when no Village-aligned players remain.
                        </p>
                    </div>
                </div>
            </section>

            <section v-if="featuredSetting" class="mx-auto w-full max-w-6xl px-4 py-16 sm:px-6 lg:px-8">
                <div class="grid gap-10 lg:grid-cols-[0.8fr_1.2fr]">
                    <div>
                        <p class="font-marker text-2xl text-accent-pink">The Setting</p>
                        <h2 class="mt-2 text-3xl font-semibold tracking-tight text-white">
                            {{ featuredSetting.name }}
                            <span class="text-gray-400">— {{ featuredSetting.monster }}</span>
                        </h2>
                        <p class="mt-3 text-sm leading-relaxed text-gray-400">
                            {{ featuredSetting.summary }}
                        </p>
                        <p class="mt-4 text-sm leading-relaxed text-gray-500">
                            {{ featuredSetting.min_players }}–{{ featuredSetting.max_players }} players. Every role is listed below; each can appear at most once. Only the Keeper knows which cast is in play.
                        </p>
                        <Link :href="routes.rules" class="mt-5 inline-flex text-sm font-medium text-accent-cyan underline decoration-accent-cyan/30 underline-offset-4 hover:text-white">
                            Full rules &amp; role list →
                        </Link>
                    </div>

                    <div class="space-y-8">
                        <div v-for="group in roleGroups" :key="group.key">
                            <div class="flex items-baseline justify-between gap-3 border-b pb-2" :class="group.line">
                                <h3 :class="['text-base font-semibold', group.tone]">{{ group.label }}</h3>
                                <p class="text-xs text-gray-500">{{ group.intro }}</p>
                            </div>
                            <ul class="divide-y divide-white/5">
                                <li v-for="role in group.roles" :key="role.id" class="grid gap-1 py-2.5 sm:grid-cols-[8.5rem_1fr] sm:gap-4">
                                    <span class="text-sm font-medium text-gray-100">{{ role.name }}</span>
                                    <span class="text-xs leading-relaxed text-gray-400">{{ role.summary }}</span>
                                </li>
                            </ul>
                        </div>
                    </div>
                </div>
            </section>

            <section v-if="hasGames" class="mx-auto w-full max-w-6xl px-4 pb-14 sm:px-6 lg:px-8">
                <div v-if="joinableGames.length > 0">
                    <h2 class="mb-3 text-lg font-semibold text-white">Open tables</h2>
                    <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                        <li v-for="game in joinableGames" :key="game.id">
                            <GameCard :game="game" />
                        </li>
                    </ul>
                </div>
                <div v-if="liveGames.length > 0" :class="joinableGames.length > 0 ? 'mt-8' : ''">
                    <h2 class="mb-3 text-lg font-semibold text-white">Watch live</h2>
                    <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                        <li v-for="game in liveGames" :key="game.id">
                            <GameCard :game="game" />
                        </li>
                    </ul>
                </div>
                <div v-if="recentGames.length > 0" class="mt-8">
                    <div class="mb-3 flex items-baseline justify-between gap-3">
                        <h2 class="text-lg font-semibold text-white">Public replays</h2>
                        <Link :href="routes.games.index" class="text-xs text-gray-400 hover:text-accent-cyan">All tables</Link>
                    </div>
                    <ul class="grid gap-2.5 md:grid-cols-2" role="list">
                        <li v-for="game in recentGames" :key="game.id">
                            <GameCard :game="game" />
                        </li>
                    </ul>
                </div>
            </section>

            <section class="mt-auto border-t border-white/10">
                <div class="mx-auto flex w-full max-w-6xl flex-col items-start justify-between gap-6 px-4 py-14 sm:flex-row sm:items-center sm:px-6 lg:px-8">
                    <div>
                        <p class="font-marker text-3xl text-white">Grab a table. Hide the cast.</p>
                        <p class="mt-2 max-w-lg text-sm leading-relaxed text-gray-400">
                            Start accusing. Claim a seat or the Keeper role, share the lobby link, and let the night do the rest.
                        </p>
                    </div>
                    <div class="flex shrink-0 flex-wrap items-center gap-3">
                        <Link v-if="authed" :href="routes.games.create" class="btn-brand-solid">
                            Start a lobby
                        </Link>
                        <Link v-else :href="routes.login" class="btn-brand-solid">
                            Sign in to play
                        </Link>
                        <Link :href="routes.rules" class="btn-brand-ghost">
                            Read the rules
                        </Link>
                    </div>
                </div>
            </section>
        </main>

        <SiteFooter />
    </div>
</template>
