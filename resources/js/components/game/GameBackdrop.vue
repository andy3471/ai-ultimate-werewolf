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
    lobby: '#1c1914',
    night: '#11151c',
    dawn: '#211a13',
    day_discussion: '#161f1d',
    day_voting: '#211614',
    dusk: '#1f1914',
    game_over: '#1b1914',
};

const backgroundColor = computed(
    () => phaseColors[props.phase] ?? '#181612',
);
</script>

<template>
    <div
        class="pointer-events-none absolute inset-0"
        :style="{ backgroundColor }"
        aria-hidden="true"
    />
</template>
