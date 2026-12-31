<script setup lang="ts">
withDefaults(
    defineProps<{
        size?: 'sm' | 'md' | 'lg' | 'hero';
        showWordmark?: boolean;
    }>(),
    {
        size: 'md',
        showWordmark: true,
    },
);

const wordClass = {
    sm: 'text-base',
    md: 'text-lg',
    lg: 'text-2xl',
    hero: 'text-5xl sm:text-6xl lg:text-7xl',
} as const;

const subClass = {
    sm: 'text-[7px] tracking-[0.16em]',
    md: 'text-[8px] tracking-[0.18em]',
    lg: 'text-[10px] tracking-[0.22em]',
    hero: 'text-xs tracking-[0.28em] sm:text-sm lg:text-base',
} as const;
</script>

<template>
    <span
        v-if="showWordmark"
        class="brand-logo marker-wiggle inline-flex flex-col items-start leading-[0.92] select-none"
        :class="wordClass[size]"
    >
        <span>Werewolves</span>
        <span
            class="mt-1.5 font-display font-semibold tracking-[0.22em] text-accent-cyan/85 uppercase"
            :class="subClass[size]"
        >
            &amp; Other Monsters
        </span>
    </span>
    <span v-else class="sr-only">Werewolves &amp; Other Monsters</span>
</template>
