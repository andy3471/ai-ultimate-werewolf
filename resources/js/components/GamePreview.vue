<script setup lang="ts">
const seats = [
    { name: 'Mara', role: 'Seer', mark: 'S', tone: 'border-sky-300/35 bg-sky-950/35 text-sky-200', effect: 'Drunk', alive: true },
    { name: 'Felix', role: 'Werewolf', mark: 'W', tone: 'border-red-300/35 bg-red-950/35 text-red-200', effect: '', alive: true },
    { name: 'June', role: 'Amnesiac', mark: 'A', tone: 'border-indigo-300/35 bg-indigo-950/35 text-indigo-200', effect: '', alive: true },
    { name: 'Oren', role: 'Bodyguard', mark: 'B', tone: 'border-sky-300/35 bg-sky-950/35 text-sky-200', effect: '', alive: false },
    { name: 'Pia', role: 'Brewer', mark: 'Br', tone: 'border-sky-300/35 bg-sky-950/35 text-sky-200', effect: '', alive: true },
];

const log = [
    { kind: 'phase', text: 'Day 1 — discussion' },
    { kind: 'speech', actor: 'Mara', text: 'A shadow hangs over Felix — or I may be reading it wrong.' },
    { kind: 'speech', actor: 'Felix', text: 'Convenient. Mara has been steering the table since dawn.' },
    { kind: 'event', label: 'Charge', text: 'Mara charged Felix. 3 yes votes needed to banish.' },
    { kind: 'event', label: 'Vote', text: 'June voted yes · Pia voted yes · Oren voted no.' },
];
</script>

<template>
    <div class="border-t border-white/10 bg-[#0d0c0b]" aria-hidden="true">
        <div class="mx-auto max-w-6xl px-4 py-10 sm:px-6 lg:px-8">
            <div class="mb-4 flex flex-wrap items-baseline justify-between gap-3">
                <div>
                    <p class="text-[10px] font-medium tracking-[0.18em] text-accent-cyan uppercase">Sample table</p>
                    <h2 class="mt-1 text-2xl font-semibold tracking-tight text-white">Inside a night at the table</h2>
                    <p class="mt-1 text-sm text-gray-400">Howl Night — the Keeper sees roles and effects; everyone else sees the story.</p>
                </div>
                <p class="rounded-full border border-accent-cyan/15 bg-accent-cyan/5 px-2.5 py-1 text-[10px] text-accent-cyan/70">
                    Illustrative table state
                </p>
            </div>

            <div class="overflow-hidden rounded-2xl border border-white/15 bg-[#11100e]">
                <div class="grid lg:grid-cols-[1fr_20rem]">
                    <div class="border-b border-white/10 p-5 sm:p-6 lg:border-r lg:border-b-0">
                        <div class="flex flex-wrap items-center justify-between gap-3">
                            <div class="flex items-center gap-3">
                                <span class="flex h-11 w-11 items-center justify-center rounded-full border border-accent-cyan/30 bg-[#1b1711] text-sm font-semibold text-accent-cyan shadow-[0_0_0_4px_#11100e,0_0_0_5px_rgba(214,178,112,0.18)]">
                                    K
                                </span>
                                <div>
                                    <p class="text-xs font-semibold text-gray-100">Keeper · Day 1</p>
                                    <p class="text-[10px] text-gray-500">Charge open · 3 yes votes needed</p>
                                </div>
                            </div>
                            <span class="rounded-full border border-white/15 bg-black/25 px-2.5 py-1 text-[10px] text-gray-400">
                                Keeper-only view
                            </span>
                        </div>

                        <div class="mt-5 grid gap-2.5 sm:grid-cols-2">
                            <div
                                v-for="seat in seats"
                                :key="seat.name"
                                class="flex items-center justify-between gap-3 rounded-xl border px-3 py-2.5"
                                :class="
                                    seat.alive
                                        ? 'border-white/10 bg-[#17140f]'
                                        : 'border-white/5 bg-black/20 opacity-50'
                                "
                            >
                                <div class="flex min-w-0 items-center gap-2.5">
                                    <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-white/20 bg-[#211c15] text-xs font-semibold text-gray-100">
                                        {{ seat.name.charAt(0) }}
                                    </span>
                                    <div class="min-w-0">
                                        <p class="truncate text-xs font-semibold text-gray-100">{{ seat.name }}</p>
                                        <p class="truncate text-[10px] text-gray-500">
                                            {{ seat.alive ? seat.role : `${seat.role} · out` }}
                                        </p>
                                    </div>
                                </div>
                                <div class="flex shrink-0 flex-col items-end gap-1">
                                    <span
                                        :class="[
                                            'rounded-md border px-1.5 py-0.5 text-[9px] font-bold tracking-wide uppercase',
                                            seat.tone,
                                        ]"
                                    >
                                        {{ seat.mark }}
                                    </span>
                                    <span
                                        v-if="seat.effect"
                                        class="rounded-sm border border-accent-cyan/35 bg-cyan-950/40 px-1.5 py-0.5 text-[8px] font-semibold tracking-wide text-accent-cyan uppercase"
                                    >
                                        {{ seat.effect }}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <p class="mt-4 text-[11px] leading-relaxed text-gray-500">
                            Effects such as <span class="text-accent-cyan/80">Drunk</span> and
                            <span class="text-lime-100/80">Poisoned</span> make abilities fail and can feed false
                            hints. Role and effect markers are only shown to the Keeper.
                        </p>
                    </div>

                    <aside class="bg-black/20 p-4 sm:p-5">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-gray-500 uppercase">Table log</p>
                        <ul class="mt-3 space-y-2">
                            <li
                                v-for="(entry, i) in log"
                                :key="i"
                                class="rounded-lg border px-2.5 py-2 text-xs leading-relaxed"
                                :class="{
                                    'border-accent-cyan/20 bg-accent-cyan/5 text-accent-cyan/80': entry.kind === 'phase',
                                    'border-white/10 bg-[#12110f] text-gray-300': entry.kind === 'speech',
                                    'border-orange-300/20 bg-orange-400/5 text-orange-100/85': entry.kind === 'event',
                                }"
                            >
                                <template v-if="entry.kind === 'phase'">{{ entry.text }}</template>
                                <template v-else-if="entry.kind === 'speech'">
                                    <span class="font-semibold text-gray-100">{{ entry.actor }}</span>
                                    <span class="text-gray-500"> · </span>{{ entry.text }}
                                </template>
                                <template v-else>
                                    <span class="mr-1 rounded border border-orange-300/25 px-1 py-0.5 text-[9px] font-medium tracking-wide uppercase">{{ entry.label }}</span>
                                    {{ entry.text }}
                                </template>
                            </li>
                        </ul>
                    </aside>
                </div>
            </div>
        </div>
    </div>
</template>
