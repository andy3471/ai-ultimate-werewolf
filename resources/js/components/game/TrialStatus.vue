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
        class="rounded-xl border border-orange-300/25 bg-[#1a1210]/95 px-3 py-1.5 text-center shadow-[0_10px_30px_rgba(0,0,0,0.35)] backdrop-blur-sm"
    >
        <div class="flex items-center justify-center gap-1.5">
            <svg
                xmlns="http://www.w3.org/2000/svg"
                class="h-3.5 w-3.5 text-orange-200/90"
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
                class="text-[10px] font-semibold tracking-[0.16em] text-orange-200/90 uppercase"
            >
                {{ label }}
            </span>
        </div>
        <p class="text-sm font-semibold text-orange-50">
            {{ nomineeName }}
            <span
                v-if="nominatorName"
                class="text-[10px] font-normal text-stone-400"
            >
                · by {{ nominatorName }}
            </span>
        </p>

        <template v-if="hasVotes && tally">
            <div
                class="mt-1 flex flex-wrap items-center justify-center gap-1.5 text-[10px] font-semibold"
            >
                <span
                    class="inline-flex items-center rounded-full border border-emerald-300/40 bg-emerald-400/10 px-2 py-0.5 text-emerald-100"
                >
                    YES {{ tally.yes }}
                </span>
                <span
                    class="inline-flex items-center rounded-full border border-rose-300/40 bg-rose-400/10 px-2 py-0.5 text-rose-100"
                >
                    NO {{ tally.no }}
                </span>
                <span v-if="tally.waiting > 0" class="text-stone-400">
                    {{ tally.waiting }} to vote
                </span>
            </div>
            <div class="mt-1 h-1 overflow-hidden rounded-full bg-black/45">
                <div
                    class="h-full rounded-full bg-emerald-400/80 transition-all duration-500"
                    :style="{ width: `${yesProgress}%` }"
                />
            </div>
            <p class="mt-0.5 text-[9px] text-stone-400">
                {{ tally.required }} YES needed to eliminate
            </p>
        </template>
    </div>
</template>
