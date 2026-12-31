<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import RulesContent from '@/components/RulesContent.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { routes } from '@/routes';
import type { SettingData } from '@/types';

const props = defineProps<{
    settings: SettingData[];
}>();

const page = usePage();
const authed = computed(() => Boolean(page.props.auth?.user));
</script>

<template>
    <GameLayout>
        <Head title="Rules" />

        <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6 lg:px-8">
            <header class="mb-10 border-b border-white/10 pb-8">
                <h1 class="page-title">Rules</h1>
                <p class="mt-3 max-w-2xl text-base text-mist">
                    {{ props.settings[0]?.name ?? 'Social deduction' }} — a village,
                    hidden monsters, effects and one Keeper. You know every role in the
                    Setting; you never know which ones are actually in play.
                </p>
                <div class="mt-6">
                    <Link v-if="authed" :href="routes.games.create" class="btn-brand-solid">
                        Create a lobby
                    </Link>
                    <Link v-else :href="routes.login" class="btn-brand-solid">
                        Sign in to play
                    </Link>
                </div>
            </header>

            <RulesContent :settings="props.settings" embedded />
        </div>
    </GameLayout>
</template>
