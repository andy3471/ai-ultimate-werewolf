<script setup lang="ts">
import { roleMeta } from '@/lib/game';
import type { SettingData } from '@/types';

const props = withDefaults(
    defineProps<{
        settings: SettingData[];
        embedded?: boolean;
    }>(),
    { embedded: false },
);

const rules = [
    {
        title: 'Night',
        body: 'The Keeper wakes roles in Setting order. On Night 1 the Pack wakes only to recognise each other — no kill. From Night 2 the Pack chooses a victim; information and protective roles act privately. At dawn only deaths (or no deaths) are announced. Roles stay hidden until game over.',
    },
    {
        title: 'Free discussion',
        body: 'Living and dead players keep talking throughout the day. There is no speaker order and no forced turn — accuse, defend, interrupt, and share hints freely.',
    },
    {
        title: 'Charges and votes',
        body: 'Each living player may make one charge per day, and each player can be charged at most once per day. The accused gets one defense before voting, and the table can keep talking throughout the charge. Then a strict majority of living players (more than half) is needed to banish. Failed charges leave the day open, but that player cannot be charged again that day.',
    },
    {
        title: 'One banishment per day',
        body: 'A successful charge ends the day and the banished player dies. Once someone is banished, the day ends. The table may also end the day without a banishment.',
    },
    {
        title: 'Dead players',
        body: 'Death is not the end of your voice: dead players can still speak and strategize. Each dead player has one Final Vote token for the whole game, spendable on any single vote.',
    },
    {
        title: 'Effects — Drunk & Poisoned',
        body: 'Drunk and Poisoned make a player\'s ability fail and can feed plausible false hints. The Brewer makes someone Drunk; the Venomfang poisons someone. Only the Keeper sees who carries an effect; the affected player usually does not know.',
    },
    {
        title: 'Ambiguous hints',
        body: 'Information roles give small hints, not hard role checks. Seer only learns whether at least one living neighbour carries a Pack shadow — never which one or how many. Tracker can get an unclear trail. Medium only learns whether a dead player had a night action. Outcast registers as Pack.',
    },
    {
        title: 'Keeper rulings',
        body: 'The Keeper (human or AI) resolves legal ambiguity from explicit options. Some abilities can be misled or blocked; the Keeper gives plausible results without inventing rules outside the Setting.',
    },
];
</script>

<template>
    <div>
        <header v-if="!props.embedded" class="mb-12 border-b border-white/10 pb-10">
            <h1 class="page-title">Rules</h1>
            <p class="mt-3 max-w-2xl text-base text-mist">
                {{ props.settings[0]?.name ?? 'Social deduction' }} — a village,
                hidden monsters, effects and one Keeper. You know every role in the
                Setting; you never know which ones are actually in play.
            </p>
        </header>

        <section class="mb-12">
            <h2 class="section-title">How a game runs</h2>
            <div class="mt-4 grid gap-4 sm:grid-cols-2">
                <div
                    v-for="rule in rules"
                    :key="rule.title"
                    class="border border-white/10 bg-[#14110d]/60 p-4"
                >
                    <h3 class="text-sm font-semibold text-gray-50">{{ rule.title }}</h3>
                    <p class="mt-1.5 text-sm leading-relaxed text-gray-300">
                        {{ rule.body }}
                    </p>
                </div>
            </div>
        </section>

        <section v-for="setting in props.settings" :key="setting.id" class="mb-2">
            <div class="border-b border-white/10 pb-3">
                <p class="text-[11px] font-medium tracking-[0.16em] text-accent-cyan/80 uppercase">
                    Setting
                </p>
                <h2 class="mt-1 text-2xl font-semibold text-gray-50">
                    {{ setting.name }} — {{ setting.monster }}
                </h2>
                <p class="mt-1.5 max-w-2xl text-sm text-gray-400">{{ setting.summary }}</p>
                <p class="mt-2 text-xs text-gray-500">
                    {{ setting.min_players }}–{{ setting.max_players }} players. These are all roles in the Setting; only the Keeper knows which are in play. No role has more than one copy.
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
                            <span class="flex h-8 w-8 items-center justify-center rounded-full border border-white/10 bg-black/25 text-[9px] font-bold tracking-wide text-gray-200" aria-hidden="true">
                                {{ roleMeta(role.id)?.mark ?? role.name.charAt(0) }}
                            </span>
                            <h3 class="text-sm font-semibold text-gray-50">{{ role.name }}</h3>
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
                    <p class="mt-2 text-sm leading-relaxed text-gray-300">{{ role.summary }}</p>
                    <p class="mt-1.5 text-xs leading-relaxed text-gray-400">{{ role.ability }}</p>
                </article>
            </div>
        </section>
    </div>
</template>
