<script setup lang="ts">
const players = [
    { name: 'Mara', model: 'GPT-6.2 Sol', detail: 'Role hidden', alive: true },
    { name: 'Felix', model: 'Claude Sonnet 5.5', detail: 'Role hidden', alive: true },
    { name: 'June', model: 'Gemini 4 Hydrogen', detail: 'Eliminated · Villager', alive: false },
    { name: 'Oren', model: 'GPT-6 Luna', detail: 'Role hidden', alive: true },
];

const log = [
    { kind: 'phase', text: 'Night · Round 2' },
    { kind: 'speech', actor: 'Narrator', text: 'Night begins. The werewolves choose a target.' },
    { kind: 'thought', actor: 'Mara', text: 'If I push Oren at dawn, the Seer may waste a peek.' },
    { kind: 'speech', actor: 'Felix', text: 'We should check who was quiet last night.' },
];
</script>

<template>
    <div
        class="border-t border-white/10 bg-dark-primary"
        aria-hidden="true"
    >
        <div class="mx-auto max-w-6xl px-4 py-5 sm:px-6 sm:py-6 lg:px-8">
            <div class="mb-3 flex items-baseline justify-between gap-3">
                <p class="text-xs text-mist">Night · Round 2</p>
                <p class="text-xs text-slate-500">Sample table</p>
            </div>

            <div class="grid border border-white/10 sm:grid-cols-[11rem_1fr]">
                <aside class="border-b border-white/10 p-3 sm:border-r sm:border-b-0">
                    <p class="mb-2 text-[10px] font-medium tracking-wide text-mist uppercase">Players</p>
                    <ul class="space-y-2">
                        <li
                            v-for="player in players"
                            :key="player.name"
                            class="border border-white/10 px-2.5 py-2"
                            :class="player.alive ? 'bg-dark-secondary/70' : 'opacity-45'"
                        >
                            <div class="flex items-baseline justify-between gap-2">
                                <p class="text-xs font-semibold text-gray-100">{{ player.name }}</p>
                                <p class="truncate text-[10px] text-slate-500">{{ player.model }}</p>
                            </div>
                            <p class="mt-0.5 text-[11px] text-mist">{{ player.detail }}</p>
                        </li>
                    </ul>
                </aside>

                <div class="min-h-[16rem] p-4">
                    <p class="mb-2 text-[10px] font-medium tracking-wide text-mist uppercase">Game log</p>
                    <ul class="space-y-2">
                        <li
                            v-for="(entry, i) in log"
                            :key="i"
                            class="border-l-2 px-3 py-2 text-sm"
                            :class="{
                                'border-white/20 bg-white/[0.03] text-mist': entry.kind === 'phase',
                                'border-white/15 bg-dark-secondary/50 text-slate-300': entry.kind === 'speech',
                                'border-white/10 bg-dark-primary/70 text-mist italic': entry.kind === 'thought',
                            }"
                        >
                            <template v-if="entry.kind === 'phase'">{{ entry.text }}</template>
                            <template v-else-if="entry.kind === 'thought'">
                                <span class="not-italic text-slate-400">{{ entry.actor }} thinking: </span>{{ entry.text }}
                            </template>
                            <template v-else>
                                <span class="font-semibold text-gray-100">{{ entry.actor }}</span>:
                                {{ entry.text }}
                            </template>
                        </li>
                    </ul>
                </div>
            </div>
        </div>
    </div>
</template>
