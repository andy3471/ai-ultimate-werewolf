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
    modelLabel(props.player.provider, props.player.model),
);
</script>

<template>
    <button
        type="button"
        class="group flex w-28 cursor-pointer flex-col items-center rounded-lg text-center transition duration-300 hover:-translate-y-1 focus:outline-none focus-visible:ring-2 focus-visible:ring-amber-200/60"
        :class="alive ? '' : 'opacity-45'"
        :title="`${player.name} — ${player.personality}`"
        :aria-pressed="selected ?? false"
        @click="emit('select', player.id)"
    >
        <div class="relative">
            <span
                v-if="active && alive"
                class="speaker-ping pointer-events-none absolute -inset-2 rounded-full border border-amber-200/50"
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
                        ? 'outline-2 outline-offset-4 outline-amber-100/60'
                        : '',
                    active && alive
                        ? 'border-amber-200 bg-[#30261a] text-amber-50 ring-2 ring-amber-200/40 ring-offset-2 ring-offset-[#12110f]'
                        : alive
                          ? 'border-amber-100/25 bg-[#1d1a15] text-stone-100'
                          : 'border-stone-100/10 bg-[#11100e] text-stone-500',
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
                    class="absolute -top-1 -right-1 h-2.5 w-2.5 rotate-45 border border-amber-200/60 bg-amber-200"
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
                        'absolute -right-1 -bottom-1 flex h-7 w-7 items-center justify-center rounded-full border border-amber-100/25 text-[11px] font-bold ring-2 ring-[#12110f]',
                        roleInfo.bg,
                        roleInfo.teamColor,
                    ]"
                >
                    {{ roleInfo.mark }}
                </span>
            </RoleTooltip>
        </div>

        <span
            :class="[
                'mt-2 max-w-full truncate rounded-sm border px-2 py-0.5 text-xs font-semibold',
                active && alive
                    ? 'speaker-name border-amber-300/60 text-amber-50'
                    : addressed && alive
                      ? 'border-sky-200/30 bg-[#101716] text-sky-50'
                      : 'border-amber-100/10 bg-[#0e0d0b] text-stone-100',
            ]"
        >
            {{ player.name }}
        </span>
        <span
            :class="[
                'mt-1 max-w-full truncate text-[10px] font-medium opacity-75',
                alive ? providerColor(player.provider) : 'text-stone-600',
            ]"
            :title="model"
        >
            {{ model }}
        </span>
    </button>
</template>

<style scoped>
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
