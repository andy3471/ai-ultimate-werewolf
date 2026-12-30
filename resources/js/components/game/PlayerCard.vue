<script setup lang="ts">
import { computed } from 'vue';
import { modelLabel, providerColor } from '@/lib/game';
import { roleMeta } from '@/lib/game';
import RoleTooltip from './RoleTooltip.vue';

const props = defineProps<{
    player: {
        id: string;
        name: string;
        provider: string;
        model: string;
        role: string | null;
        is_alive: boolean;
    };
    isEliminated?: boolean;
    revealedRole?: string | null;
}>();

const displayRole = computed(() => {
    if (props.revealedRole) {
        return props.revealedRole;
    }
    if (props.player.role) {
        return props.player.role;
    }
    return null;
});

const roleDisplay = computed(() => {
    if (!displayRole.value) {
        return null;
    }

    const meta = roleMeta(displayRole.value);
    if (meta) {
        return {
            mark: meta.mark,
            label: meta.label,
            color: meta.teamColor,
        };
    }

    return {
        mark: '?',
        label: displayRole.value,
        color: 'text-slate-400',
    };
});

const isAlive = computed(() => props.player.is_alive && !props.isEliminated);
</script>

<template>
    <div
        :class="[
            'relative border px-3 py-2.5 transition-all duration-300',
            isAlive
                ? 'border-white/10 bg-dark-secondary/65'
                : 'border-white/5 bg-dark-primary/40 opacity-50',
        ]"
    >
        <div class="flex items-center gap-3">
            <div
                :class="[
                    'relative flex h-9 w-9 shrink-0 items-center justify-center rounded-full border text-sm font-semibold',
                    isAlive
                        ? 'border-white/15 bg-dark-tertiary text-slate-200'
                        : 'border-white/5 bg-dark-primary text-slate-500',
                ]"
            >
                <span>{{ player.name.charAt(0).toUpperCase() }}</span>
                <span
                    v-if="isAlive"
                    class="absolute -right-0.5 -bottom-0.5 h-2.5 w-2.5 rounded-full border-2 border-dark-secondary bg-emerald-400"
                    aria-label="Alive"
                />
            </div>
            <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                    <span
                        class="truncate text-sm font-semibold text-gray-100"
                        >{{ player.name }}</span
                    >
                    <span
                        v-if="!isAlive"
                        class="shrink-0 text-[10px] font-medium tracking-wide text-red-400/80 uppercase"
                    >
                        Out
                    </span>
                </div>
                <div class="mt-0.5 flex items-center justify-between gap-2">
                    <RoleTooltip v-if="roleDisplay" :role="roleDisplay.label">
                        <div class="flex items-center gap-1.5">
                            <span
                                class="text-[10px] font-semibold text-slate-500"
                                aria-hidden="true"
                                >{{ roleDisplay.mark }}</span
                            >
                            <span
                                :class="[
                                    'text-xs font-medium',
                                    roleDisplay.color,
                                ]"
                                >{{ roleDisplay.label }}</span
                            >
                        </div>
                    </RoleTooltip>
                    <div v-else class="text-xs text-slate-500">Role hidden</div>
                    <span
                        :class="[
                            'truncate text-[10px] font-medium',
                            isAlive
                                ? providerColor(player.provider)
                                : 'text-slate-600',
                        ]"
                        :title="modelLabel(player.provider, player.model)"
                        >{{ modelLabel(player.provider, player.model) }}</span
                    >
                </div>
            </div>
        </div>
    </div>
</template>
