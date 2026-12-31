<script setup lang="ts">
import { computed } from 'vue';
import { modelLabel, providerColor, roleMeta } from '@/lib/game';
import type { PlayerData } from '@/types';
import RoleTooltip from './RoleTooltip.vue';

const props = defineProps<{
    player: PlayerData;
    active?: boolean;
    addressed?: boolean;
    selected?: boolean;
    nominee?: boolean;
    nomineeLabel?: string | null;
    statusLabel?: string | null;
    statusTone?: 'open' | 'claimed' | 'ready' | null;
    vote?: 'yes' | 'no' | null;
    targetable?: boolean;
    targeted?: boolean;
    votePending?: boolean;
    own?: boolean;
}>();

const emit = defineEmits<{
    select: [playerId: string];
}>();

const initial = computed(() => props.player.name.charAt(0).toUpperCase());
const alive = computed(() => props.player.is_alive);
const roleInfo = computed(() =>
    props.player.role ? roleMeta(props.player.role) : null,
);
const model = computed(() =>
    props.player.controller === 'human'
        ? 'Human'
        : modelLabel(props.player.provider, props.player.model),
);
const statusToneClass = computed(() => {
    switch (props.statusTone) {
        case 'open':
            return 'border-accent-cyan/50 bg-[#2a1f12] text-accent-cyan';
        case 'ready':
            return 'border-emerald-300/50 bg-[#10261d] text-emerald-100';
        default:
            return 'border-sky-300/40 bg-[#121a24] text-sky-100';
    }
});
const tokenTone = computed(() => {
    if (!alive.value) {
        return 'border-gray-100/10 bg-[#11100e] text-gray-500';
    }
    if (props.vote === 'yes') {
        return 'border-emerald-300 bg-[#12231c] text-emerald-50 ring-2 ring-emerald-400/35 ring-offset-2 ring-offset-[#12110f]';
    }
    if (props.vote === 'no') {
        return 'border-rose-300 bg-[#2a1420] text-rose-50 ring-2 ring-rose-400/35 ring-offset-2 ring-offset-[#12110f]';
    }
    if (props.active) {
        return 'border-accent-cyan bg-[#30261a] text-white ring-2 ring-accent-cyan/40 ring-offset-2 ring-offset-[#12110f]';
    }
    if (props.nominee) {
        return 'border-orange-300 bg-[#2b1b13] text-orange-50 ring-2 ring-orange-300/50 ring-offset-2 ring-offset-[#12110f]';
    }
    return 'border-white/25 bg-[#1a1712] text-gray-100';
});
</script>

<template>
    <button
        type="button"
        class="group flex w-28 cursor-pointer flex-col items-center rounded-lg text-center transition duration-300 hover:-translate-y-1 focus:outline-none focus-visible:ring-2 focus-visible:ring-accent-cyan/60"
        :class="alive ? '' : 'opacity-45'"
        :title="`${player.name} — ${player.personality}`"
        :aria-pressed="selected ?? false"
        @click="emit('select', player.id)"
    >
        <div class="relative">
            <span
                v-if="nominee && alive"
                class="absolute -top-7 left-1/2 z-10 -translate-x-1/2 rounded-full border border-orange-300/50 bg-[#2a1a12] px-2 py-0.5 text-[9px] font-bold tracking-[0.12em] whitespace-nowrap text-orange-100 uppercase shadow-[0_4px_12px_rgba(0,0,0,0.4)]"
            >
                {{ nomineeLabel || 'On trial' }}
            </span>
            <span
                v-else-if="statusLabel && alive"
                :class="[
                    'absolute -top-7 left-1/2 z-10 -translate-x-1/2 rounded-full border px-2 py-0.5 text-[9px] font-bold tracking-[0.12em] whitespace-nowrap uppercase shadow-[0_4px_12px_rgba(0,0,0,0.4)]',
                    statusToneClass,
                ]"
            >
                {{ statusLabel }}
            </span>
            <span
                v-if="active && alive"
                class="speaker-ping pointer-events-none absolute -inset-2 rounded-full border border-accent-cyan/50"
                aria-hidden="true"
            />
            <div
                :class="[
                    'relative flex h-16 w-16 items-center justify-center rounded-full border-2 transition duration-300',
                    active && alive ? 'speaker-token' : '',
                    addressed && alive
                        ? 'ring-2 ring-sky-200/40 ring-offset-2 ring-offset-[#12110f]'
                        : '',
                    selected
                        ? 'outline-2 outline-offset-4 outline-white/60'
                        : '',
                    votePending && alive
                        ? 'outline-2 outline-offset-4 outline-dashed outline-amber-300/80'
                        : '',
                    targeted
                        ? 'outline-2 outline-offset-4 outline-emerald-300'
                        : targetable && alive
                          ? 'outline-1 outline-offset-4 outline-dashed outline-emerald-300/50'
                          : '',
                    own ? 'ring-2 ring-sky-300/55 ring-offset-2 ring-offset-[#12110f]' : '',
                    tokenTone,
                ]"
            >
                <span class="text-xl font-semibold tracking-tight">
                    {{ initial }}
                </span>
                <span
                    v-if="!alive"
                    class="absolute inset-0 flex items-center justify-center rounded-full bg-[#0b0a09] text-[10px] font-bold tracking-[0.18em] text-red-200/70 uppercase"
                >
                    Out
                </span>
                <span
                    v-if="active && alive"
                    class="absolute -top-1 -right-1 h-2.5 w-2.5 rotate-45 border border-accent-cyan/60 bg-accent-cyan"
                    aria-label="Speaking"
                />
                <span
                    v-if="addressed && alive"
                    class="absolute -top-1.5 -left-1.5 flex h-5 w-5 items-center justify-center rounded-full border border-sky-200/50 bg-[#15201f] text-[11px] font-semibold text-sky-100"
                    aria-label="Addressed by the current speaker"
                    title="Currently being addressed"
                >
                    →
                </span>
            </div>

            <RoleTooltip v-if="roleInfo" :role="roleInfo.label">
                <span
                    :class="[
                        'absolute -right-1 -bottom-1 flex h-7 w-7 items-center justify-center rounded-full border border-white/25 text-[11px] font-bold ring-2 ring-[#12110f]',
                        roleInfo.bg,
                        roleInfo.teamColor,
                    ]"
                >
                    {{ roleInfo.mark }}
                </span>
            </RoleTooltip>
            <span
                v-if="vote && alive"
                :class="[
                    'vote-badge absolute -top-2 -left-2 z-20 inline-flex items-center gap-0.5 rounded-full border px-1.5 py-0.5 text-[9px] font-bold tracking-wide uppercase shadow-[0_4px_10px_rgba(0,0,0,0.45)]',
                    vote === 'yes'
                        ? 'border-emerald-300/60 bg-[#10261d] text-emerald-100'
                        : 'border-rose-300/60 bg-[#2a1420] text-rose-100',
                ]"
                :aria-label="
                    vote === 'yes'
                        ? 'Voted YES to eliminate'
                        : 'Voted NO to spare'
                "
            >
                <span aria-hidden="true">{{ vote === 'yes' ? '✓' : '✕' }}</span>
                {{ vote === 'yes' ? 'Yes' : 'No' }}
            </span>
        </div>

        <span
            :class="[
                'mt-2 max-w-full truncate rounded-sm border px-2 py-0.5 text-xs font-semibold',
                active && alive
                    ? 'speaker-name border-accent-cyan/60 text-white'
                    : addressed && alive
                      ? 'border-sky-200/30 bg-[#101716] text-sky-50'
                      : 'border-white/10 bg-[#0e0d0b] text-gray-100',
            ]"
        >
            {{ player.name }}
        </span>
        <span
            :class="[
                'mt-1 max-w-full truncate text-[10px] font-medium opacity-75',
                alive
                    ? player.controller === 'human'
                        ? 'text-gray-400'
                        : providerColor(player.provider)
                    : 'text-gray-600',
            ]"
            :title="model"
        >
            {{ model }}
        </span>
        <span
            v-if="player.effects && player.effects.length > 0"
            class="mt-1 flex max-w-full flex-wrap justify-center gap-1"
        >
            <span
                v-for="effect in player.effects"
                :key="effect.kind"
                class="rounded-sm border px-1 py-0.5 text-[8px] font-semibold tracking-wide uppercase"
                :class="
                    effect.kind === 'poisoned'
                        ? 'border-lime-300/35 bg-lime-950/40 text-lime-100'
                        : 'border-accent-cyan/35 bg-cyan-950/40 text-accent-cyan'
                "
            >
                {{ effect.kind }}
            </span>
        </span>
    </button>
</template>

<style scoped>
.vote-badge {
    animation: vote-pop 260ms ease-out;
}

@keyframes vote-pop {
    0% {
        transform: scale(0.75);
        opacity: 0;
    }
    100% {
        transform: scale(1);
        opacity: 1;
    }
}

.speaker-ping {
    animation: speaker-ping 1.8s cubic-bezier(0, 0, 0.2, 1) infinite;
}

.speaker-token {
    animation: speaker-token 1.8s ease-in-out infinite;
}

.speaker-name {
    animation: speaker-name 1.8s ease-in-out infinite;
}

@keyframes speaker-ping {
    0% {
        transform: scale(0.92);
        opacity: 0.7;
    }
    70%,
    100% {
        transform: scale(1.18);
        opacity: 0;
    }
}

@keyframes speaker-token {
    0%,
    100% {
        box-shadow: 0 0 0 2px rgba(214, 178, 112, 0.14);
    }
    50% {
        box-shadow: 0 0 0 5px rgba(214, 178, 112, 0.28);
    }
}

@keyframes speaker-name {
    0%,
    100% {
        background-color: #2b2215;
    }
    50% {
        background-color: #3a2d18;
    }
}
</style>
