<script setup lang="ts">
import { computed } from 'vue';
import { phaseMeta } from '@/lib/game';

const props = defineProps<{
    phase: string;
    round: number;
    description: string;
    narration?: string | null;
}>();

const phaseDisplay = computed(() => phaseMeta(props.phase));
const period = computed(() => {
    if (props.phase === 'night') {
        return 'Night';
    }
    if (
        ['dawn', 'day_discussion', 'day_voting', 'dusk'].includes(props.phase)
    ) {
        return 'Day';
    }
    return '';
});
</script>

<template>
    <div
        :class="[
            'relative overflow-hidden border border-white/10 bg-gradient-to-br px-5 py-4',
            phaseDisplay.bg,
        ]"
    >
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div class="flex min-w-0 items-start gap-3.5">
                <span
                    class="flex h-11 w-11 shrink-0 items-center justify-center rounded-md border border-white/15 bg-dark-primary/50 text-[11px] font-semibold tracking-wide text-slate-200"
                >
                    {{ phaseDisplay.mark }}
                </span>
                <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                        <h2
                            class="text-xl font-semibold tracking-tight text-gray-100"
                        >
                            {{ phaseDisplay.label }}
                        </h2>
                        <span
                            v-if="period"
                            class="text-[10px] font-medium tracking-[0.16em] text-slate-400 uppercase"
                            >{{ period }}</span
                        >
                    </div>
                    <p
                        v-if="narration"
                        class="mt-1 max-w-3xl text-sm leading-relaxed text-slate-200 italic"
                    >
                        {{ narration }}
                    </p>
                    <p
                        v-else
                        class="mt-1 max-w-3xl text-sm leading-relaxed text-slate-400"
                    >
                        {{ description }}
                    </p>
                </div>
            </div>
            <div v-if="round > 0" class="shrink-0 text-right">
                <div
                    class="text-[10px] font-medium tracking-[0.16em] text-slate-500 uppercase"
                >
                    Round
                </div>
                <div
                    class="text-3xl leading-none font-semibold tracking-tight text-gray-100 tabular-nums"
                >
                    {{ round }}
                </div>
            </div>
        </div>
    </div>
</template>
