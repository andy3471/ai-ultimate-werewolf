<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { routes } from '@/routes';
import type { SettingData } from '@/types';

const props = defineProps<{
    settings: SettingData[];
}>();

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));

const rules = [
    {
        title: 'Night',
        body: 'The Keeper wakes roles in Setting order. The Pack chooses a victim; information and protective roles act privately. At dawn the Keeper announces only who died (or that nobody died). Roles stay hidden.',
    },
    {
        title: 'Free discussion',
        body: 'Living and dead players keep talking throughout the day. There is no speaker order and no forced turn — accuse, defend, interrupt, and share information freely.',
    },
    {
        title: 'Charges and votes',
        body: 'Each living player may make one charge per day against another living player. A charge opens a short defense and then a vote. A strict majority of living players (more than half) is needed to banish.',
    },
    {
        title: 'One banishment per day',
        body: 'A successful charge ends the day and the banished player dies. Failed charges leave the day open for other charges. The table may end the day without a banishment.',
    },
    {
        title: 'Dead players',
        body: 'Death is not the end of your voice: dead players can still speak and strategize. Each dead player has one Final Vote token for the whole game, spendable on any single vote.',
    },
    {
        title: 'Keeper rulings',
        body: 'The Keeper (human or AI) resolves legal ambiguity from explicit options. Some abilities can be misled or blocked; the Keeper gives plausible results without inventing rules outside the Setting.',
    },
];
</script>

<template>
    <GameLayout>
        <Head title="Rules" />

        <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6 lg:px-8">
            <header class="mb-12 border-b border-white/10 pb-10">
                <h1 class="page-title">Rules</h1>
                <p class="mt-3 max-w-2xl text-base text-mist">
                    {{ settings[0]?.name ?? 'Social deduction' }} — a village,
                    hidden monsters, and one Keeper. You know every role in the
                    Setting; you never know which ones are actually in play.
                </p>
                <div class="mt-6">
                    <Link v-if="authed" :href="routes.games.create" class="btn-brand-solid">
                        Create a lobby
                    </Link>
                    <Link v-else :href="routes.login" class="btn-brand-solid">
                        Sign in to play
                    </Link>
                </div>
            </header>

            <section class="mb-14">
                <h2 class="section-title">How a game runs</h2>
                <div class="mt-4 grid gap-4 sm:grid-cols-2">
                    <div
                        v-for="rule in rules"
                        :key="rule.title"
                        class="border border-white/10 bg-dark-secondary/25 p-4"
                    >
                        <h3 class="text-sm font-semibold text-white">{{ rule.title }}</h3>
                        <p class="mt-1.5 text-sm leading-relaxed text-slate-300">
                            {{ rule.body }}
                        </p>
                    </div>
                </div>
            </section>

            <section v-for="setting in props.settings" :key="setting.id" class="mb-14">
                <div class="border-b border-white/10 pb-3">
                    <p class="text-[11px] font-medium tracking-[0.16em] text-amber-200/80 uppercase">
                        Setting
                    </p>
                    <h2 class="mt-1 text-2xl font-semibold text-white">
                        {{ setting.name }} — {{ setting.monster }}
                    </h2>
                    <p class="mt-1.5 max-w-2xl text-sm text-slate-400">{{ setting.summary }}</p>
                    <p class="mt-2 text-xs text-slate-500">
                        {{ setting.min_players }}–{{ setting.max_players }} players. These are all roles in the Setting; only the Keeper knows which are in play.
                    </p>
                </div>
                <div class="mt-4 grid gap-3 sm:grid-cols-2">
                    <article
                        v-for="role in setting.roles"
                        :key="role.id"
                        class="p-4"
                        :class="
                            role.team === 'pack'
                                ? 'border border-red-300/20 bg-red-950/20'
                                : role.category === 'misled'
                                  ? 'border border-indigo-300/25 bg-indigo-950/25'
                                  : 'border border-sky-300/15 bg-sky-950/15'
                        "
                    >
                        <div class="flex items-center justify-between gap-2">
                            <div class="flex items-center gap-2.5">
                                <img
                                    :src="`/art/placeholders/roles/${role.id}.svg`"
                                    :alt="`${role.name} placeholder icon`"
                                    class="h-8 w-8 rounded-full border border-white/10 bg-black/25"
                                />
                                <h3 class="text-sm font-semibold text-white">{{ role.name }}</h3>
                            </div>
                            <span
                                class="rounded border px-1.5 py-0.5 text-[10px] font-medium uppercase"
                                :class="
                                    role.team === 'pack'
                                        ? 'border-red-300/30 text-red-200'
                                        : role.category === 'misled'
                                          ? 'border-indigo-300/35 text-indigo-200'
                                          : 'border-sky-300/30 text-sky-200'
                                "
                            >
                                {{
                                    role.category === 'misled'
                                        ? 'Misled · Village'
                                        : role.team === 'pack'
                                          ? 'Pack'
                                          : 'Village'
                                }}
                            </span>
                        </div>
                        <p class="mt-2 text-sm leading-relaxed text-slate-300">{{ role.summary }}</p>
                        <p class="mt-1.5 text-[10px] text-slate-500/80">AI placeholder icon · replace before launch</p>
                    </article>
                </div>
            </section>
        </div>
    </GameLayout>
</template>
