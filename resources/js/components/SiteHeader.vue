<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import BrandMark from '@/components/BrandMark.vue';
import RulesSheet from '@/components/RulesSheet.vue';
import { useCurrentUrl } from '@/composables/useCurrentUrl';
import { routes } from '@/routes';
import type { SettingData } from '@/types';

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));
const canRegister = computed(() => page.props.canRegister !== false);
const rulesOpen = ref(false);
const sharedSettings = computed(
    () => (page.props.settings as SettingData[] | undefined) ?? [],
);
const { isCurrentUrl } = useCurrentUrl();

function navLinkClass(href: string): string {
    return [
        'rounded-md px-3 py-2 text-sm font-medium transition-colors',
        isCurrentUrl(href)
            ? 'text-accent-cyan'
            : 'text-mist hover:text-moon',
    ].join(' ');
}
</script>

<template>
    <header class="relative z-20 border-b border-white/10 bg-dark-primary">
        <div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3 sm:px-6 lg:px-8">
            <Link :href="routes.home" class="shrink-0" aria-label="Werewolves & Other Monsters home">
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
                    v-if="authed"
                    :href="routes.games.create"
                    class="ml-2 btn-brand-solid px-3 py-1.5"
                >
                    Start a lobby
                </Link>
                <template v-else>
                    <Link :href="routes.login" :class="navLinkClass(routes.login)">
                        Log in
                    </Link>
                    <Link
                        v-if="canRegister"
                        :href="routes.register"
                        class="ml-1 btn-brand-solid px-3 py-1.5"
                    >
                        Register
                    </Link>
                </template>
            </nav>
        </div>

        <RulesSheet
            :open="rulesOpen"
            :settings="sharedSettings"
            @close="rulesOpen = false"
        />
    </header>
</template>
