<script setup lang="ts">
import SiteFooter from '@/components/SiteFooter.vue';
import SiteHeader from '@/components/SiteHeader.vue';

const props = withDefaults(
    defineProps<{
        hideFooter?: boolean;
    }>(),
    { hideFooter: false },
);
</script>

<template>
    <div
        class="relative flex min-h-screen flex-col bg-dark-primary text-gray-100"
    >
        <a href="#main" class="skip-link">Skip to content</a>

        <SiteHeader />

        <main id="main" class="relative z-10" tabindex="-1">
            <slot />
        </main>

        <SiteFooter v-if="!props.hideFooter" />
    </div>
</template>
