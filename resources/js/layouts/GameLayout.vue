<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import BrandMark from '@/components/BrandMark.vue';
import RulesSheet from '@/components/RulesSheet.vue';
import SiteFooter from '@/components/SiteFooter.vue';
import { useCurrentUrl } from '@/composables/useCurrentUrl';
import { routes } from '@/routes';
import type { SettingData } from '@/types';

const props = withDefaults(
    defineProps<{
        hideFooter?: boolean;
    }>(),
    { hideFooter: false },
);
const page = usePage();
const auth = computed(() => page.props.auth);
const { isCurrentUrl } = useCurrentUrl();
const rulesOpen = ref(false);
const sharedSettings = computed(
    () => (page.props.settings as SettingData[] | undefined) ?? [],
);

const navLinkClass = (href: string) =>
    [
        'rounded-md px-3 py-2 text-sm font-medium transition-colors',
        isCurrentUrl(href) ? 'text-moon' : 'text-mist hover:text-moon',
    ].join(' ');
</script>

<template>
    <div
        class="relative flex min-h-screen flex-col bg-dark-primary text-gray-100"
    >
        <a href="#main" class="skip-link">Skip to content</a>

        <header class="relative z-20 border-b border-white/10 bg-dark-primary">
            <div
                class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6 lg:px-8"
            >
                <Link :href="routes.home" class="shrink-0">
                    <BrandMark size="md" />
                </Link>

                <nav class="flex items-center gap-1" aria-label="Primary">
                    <Link
                        :href="routes.games.index"
                        :class="navLinkClass(routes.games.index)"
                    >
                        Open tables
                    </Link>
                    <button
                        type="button"
                        :class="[navLinkClass(routes.rules), 'cursor-pointer']"
                        @click="rulesOpen = true"
                    >
                        Rules
                    </button>
                    <Link
                        v-if="auth.user"
                        :href="routes.games.create"
                        class="ml-2 btn-brand-solid hidden px-3 py-1.5 sm:inline-flex"
                    >
                        New game
                    </Link>
                    <Link
                        v-else
                        :href="routes.login"
                        class="ml-2 btn-brand hidden px-3 py-1.5 sm:inline-flex"
                    >
                        Log in
                    </Link>
                </nav>
            </div>
        </header>

        <main id="main" class="relative z-10" tabindex="-1">
            <slot />
        </main>

        <SiteFooter v-if="!props.hideFooter" />

        <RulesSheet
            :open="rulesOpen"
            :settings="sharedSettings"
            @close="rulesOpen = false"
        />
    </div>
</template>
