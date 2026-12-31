<script setup lang="ts">
const seats = [
    { name: 'Mara', role: 'Seer', mark: 'S', tone: 'border-sky-300/30 bg-sky-950/30 text-sky-200', alive: true },
    { name: 'Felix', role: 'Werewolf', mark: 'W', tone: 'border-red-300/30 bg-red-950/30 text-red-200', alive: true },
    { name: 'June', role: 'Amnesiac', mark: 'A', tone: 'border-indigo-300/30 bg-indigo-950/30 text-indigo-200', alive: true },
    { name: 'Oren', role: 'Bodyguard', mark: 'B', tone: 'border-sky-300/30 bg-sky-950/30 text-sky-200', alive: false },
    { name: 'Pia', role: 'Hunter', mark: 'H', tone: 'border-sky-300/30 bg-sky-950/30 text-sky-200', alive: true },
];

const log = [
    { kind: 'phase', text: 'Day 1 — discussion' },
    { kind: 'speech', actor: 'Mara', text: 'I looked into Felix last night. My read says Pack.' },
    { kind: 'speech', actor: 'Felix', text: 'That is convenient. Mara has been steering the table since dawn.' },
    { kind: 'event', label: 'Charge', text: 'Mara charged Felix. 3 yes needed to banish.' },
];
</script>

<template>
    <div class="border-t border-amber-100/10 bg-[#0c0b0a]" aria-hidden="true">
        <div class="mx-auto max-w-6xl px-4 py-8 sm:px-6 lg:px-8">
            <div class="mb-4 flex flex-wrap items-baseline justify-between gap-3">
                <div>
                    <p class="text-[10px] font-medium tracking-[0.18em] text-amber-200/70 uppercase">Sample table</p>
                    <p class="mt-1 text-sm text-stone-300">Howl Night — Keeper view of the hidden cast</p>
                </div>
                <p class="text-xs text-stone-500">Watermarked placeholder icons · hatch marks show role family</p>
            </div>

            <div class="overflow-hidden rounded-2xl border border-amber-100/15 bg-[#11100e]">
                <div class="grid sm:grid-cols-[1fr_19rem]">
                    <div class="relative min-h-[17rem] p-5">
                        <div class="absolute top-1/2 left-1/2 flex h-28 w-28 -translate-x-1/2 -translate-y-1/2 flex-col items-center justify-center rounded-full border border-amber-100/20 bg-[#17140f] text-center shadow-[0_0_0_5px_#11100e,0_0_0_6px_rgba(214,178,112,0.2)]">
                            <span class="text-[9px] tracking-[0.2em] text-stone-500 uppercase">Keeper</span>
                            <span class="mt-1 text-xs font-medium text-stone-200">Day 1 · Charge</span>
                        </div>
                        <ul class="relative flex min-h-[15rem] flex-wrap items-center justify-center gap-x-8 gap-y-5">
                            <li v-for="seat in seats" :key="seat.name" class="flex w-24 flex-col items-center text-center" :class="seat.alive ? '' : 'opacity-40'">
                                <div class="relative flex h-12 w-12 items-center justify-center rounded-full border-2 border-amber-100/20 bg-[#1d1a15] text-base font-semibold text-stone-100">
                                    {{ seat.name.charAt(0) }}
                                    <span :class="['absolute -right-1 -bottom-1 flex h-5 w-5 items-center justify-center rounded-full border text-[9px] font-bold ring-2 ring-[#11100e]', seat.tone]">
                                        {{ seat.mark }}
                                    </span>
                                </div>
                                <span class="mt-1.5 text-xs font-medium text-stone-100">{{ seat.name }}</span>
                                <span class="text-[9px] text-stone-500">{{ seat.role }}</span>
                            </li>
                        </ul>
                    </div>

                    <aside class="border-t border-amber-100/10 bg-black/20 p-4 sm:border-t-0 sm:border-l">
                        <p class="text-[10px] font-medium tracking-[0.16em] text-stone-500 uppercase">Table log</p>
                        <ul class="mt-3 space-y-2">
                            <li
                                v-for="(entry, i) in log"
                                :key="i"
                                class="rounded-lg border px-2.5 py-2 text-xs leading-relaxed"
                                :class="{
                                    'border-amber-200/20 bg-amber-200/5 text-amber-100/80': entry.kind === 'phase',
                                    'border-amber-100/10 bg-[#17140f] text-stone-300': entry.kind === 'speech',
                                    'border-orange-300/20 bg-orange-400/5 text-orange-100/85': entry.kind === 'event',
                                }"
                            >
                                <template v-if="entry.kind === 'phase'">{{ entry.text }}</template>
                                <template v-else-if="entry.kind === 'speech'">
                                    <span class="font-semibold text-stone-100">{{ entry.actor }}</span>
                                    <span class="text-stone-500"> · </span>{{ entry.text }}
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
