<script setup lang="ts">
import { computed } from 'vue';

type VoteTally = {
    yes: number;
    no: number;
    required: number;
    waiting: number;
};

const props = defineProps<{
    label: string;
    nomineeName: string;
    nominatorName?: string | null;
    tally?: VoteTally | null;
}>();

const hasVotes = computed(
    () => !!props.tally && props.tally.yes + props.tally.no > 0,
);
const yesProgress = computed(() => {
    if (!props.tally || props.tally.required <= 0) {
        return 0;
    }
    return Math.min(
        100,
        Math.round((props.tally.yes / props.tally.required) * 100),
    );
});
</script>

<template>
    <div
        class="rounded-lg border border-orange-300/25 bg-[#1a1210]/95 px-3 py-1.5 text-center shadow-[0_10px_30px_rgba(0,0,0,0.35)] backdrop-blur-sm"
    >
        <div
            class="flex flex-wrap items-center justify-center gap-x-1.5 gap-y-0.5"
        >
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-3 w-3 text-orange-200/90"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
            >
                <path d="M12 3v18M5 7h14M7 7l-3 6a3 3 0 0 0 6 0L7 7Zm10 0-3 6a3 3 0 0 0 6 0l-3-6ZM8 21h8" />
            </svg>
            <span
                class="text-[9px] font-semibold tracking-[0.14em] text-orange-200/90 uppercase"
            >
                {{ label }}
            </span>
            <span class="text-xs font-semibold text-orange-50">
                {{ nomineeName }}
            </span>
            <span
                v-if="nominatorName"
                class="text-[9px] text-stone-400"
            >
                · by {{ nominatorName }}
            </span>
        </div>

        <template v-if="hasVotes && tally">
            <div
                class="mt-1 flex flex-wrap items-center justify-center gap-x-2 gap-y-0.5 text-[10px] font-semibold"
            >
                <span class="text-emerald-200">✓ YES {{ tally.yes }}</span>
                <span class="text-rose-200">✕ NO {{ tally.no }}</span>
                <span v-if="tally.waiting > 0" class="text-stone-400">
                    {{ tally.waiting }} to vote
                </span>
                <span class="font-normal text-stone-400">
                    · {{ tally.required }} needed
                </span>
            </div>
            <div class="mt-1 h-1 overflow-hidden rounded-full bg-black/45">
                <div
                    class="h-full rounded-full bg-emerald-400/80 transition-all duration-500"
                    :style="{ width: `${yesProgress}%` }"
                />
            </div>
        </template>
    </div>
</template>
