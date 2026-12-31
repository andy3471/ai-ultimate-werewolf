<script setup lang="ts">
import { computed } from 'vue';

const props = withDefaults(
    defineProps<{
        phase?: string;
    }>(),
    {
        phase: 'night',
    },
);

const phaseColors: Record<string, string> = {
    lobby: '#14110d',
    night: '#100f13',
    dawn: '#1d1710',
    day_discussion: '#12130f',
    day_voting: '#1b1411',
    dusk: '#19140f',
    game_over: '#14110d',
};

const backgroundColor = computed(
    () => phaseColors[props.phase] ?? '#1a1712',
);
</script>

<template>
    <div
        class="pointer-events-none absolute inset-0"
        :style="{ backgroundColor }"
        aria-hidden="true"
    />
</template>
