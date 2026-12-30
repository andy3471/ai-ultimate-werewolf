<script setup lang="ts">
import { computed } from 'vue';

type Quota = {
    limit: number;
    used: number;
    remaining: number;
    resets_at: string;
};

const props = defineProps<{
    quota: Quota;
}>();

const visible = computed(() => props.quota.limit > 0);
const exhausted = computed(() => props.quota.remaining <= 0);
const resetsOn = computed(() =>
    new Date(props.quota.resets_at).toLocaleDateString('en-GB', {
        day: 'numeric',
        month: 'short',
        timeZone: 'UTC',
    }),
);
</script>

<template>
    <div
        v-if="visible"
        :class="[
            'inline-flex flex-wrap items-center gap-x-2 gap-y-1 rounded-full border px-3 py-1.5 text-xs',
            exhausted
                ? 'border-accent-yellow/30 bg-accent-yellow/5 text-accent-yellow'
                : 'border-white/10 bg-white/[0.03] text-slate-400',
        ]"
        :title="`Monthly game quota resets on ${resetsOn}`"
    >
        <span class="font-medium text-slate-200">
            {{ quota.remaining }} of {{ quota.limit }}
        </span>
        <span>games left</span>
        <span class="text-slate-600">·</span>
        <span>resets {{ resetsOn }}</span>
    </div>
</template>
