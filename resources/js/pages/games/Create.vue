<script setup lang="ts">
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import GameQuota from '@/components/game/GameQuota.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { routes } from '@/routes';
import type { SettingData } from '@/types';

type Quota = {
    limit: number;
    used: number;
    remaining: number;
    resets_at: string;
};

const props = defineProps<{
    quota: Quota;
    settings?: SettingData[];
}>();

const page = usePage();
const serverError = computed(() => {
    const errors = page.props.errors as Record<string, string> | undefined;
    return errors?.limit ?? errors?.players ?? errors?.setting_id ?? errors?.seats ?? null;
});
const hasQuota = computed(
    () => props.quota.limit <= 0 || props.quota.remaining > 0,
);

const availableSettings = computed<SettingData[]>(() =>
    props.settings && props.settings.length > 0
        ? props.settings
        : [],
);
const settingId = ref(
    availableSettings.value[0]?.id ?? 'starter-werewolves',
);
const selectedSetting = computed(
    () =>
        availableSettings.value.find((setting) => setting.id === settingId.value) ??
        availableSettings.value[0] ??
        null,
);
const playerCount = ref(7);
const visibility = ref<'private' | 'public'>('private');
const observationMode = ref<'participants' | 'watch_link' | 'public'>(
    'participants',
);
const submitting = ref(false);
const minPlayers = computed(() => selectedSetting.value?.min_players ?? 5);
const maxPlayers = computed(() => selectedSetting.value?.max_players ?? 10);
const countOptions = computed(() =>
    Array.from(
        { length: maxPlayers.value - minPlayers.value + 1 },
        (_, index) => minPlayers.value + index,
    ),
);
if (!countOptions.value.includes(playerCount.value)) {
    playerCount.value = minPlayers.value;
}

const canSubmit = computed(
    () => hasQuota.value && !!selectedSetting.value && !submitting.value,
);

function submit() {
    if (!canSubmit.value) {
        return;
    }
    submitting.value = true;
    const players = Array.from({ length: playerCount.value }, () => ({
        name: '',
        controller: 'human',
        provider: '',
        model: '',
        personality: '',
    }));
    router.post(
        routes.games.store,
        {
            players,
            start: false,
            setting_id: settingId.value,
            visibility: visibility.value,
            observation_mode: observationMode.value,
            keeper_mode: 'open',
        },
        {
            onFinish: () => {
                submitting.value = false;
            },
        },
    );
}
</script>

<template>
    <GameLayout>
        <Head title="Create lobby" />

        <div class="mx-auto max-w-3xl px-4 py-10 sm:px-6 lg:px-8">
            <Link
                :href="routes.games.index"
                class="text-xs text-gray-400 transition hover:text-gray-100"
            >
                ← Open tables
            </Link>

            <header class="mt-3">
                <p
                    class="text-[11px] font-medium tracking-[0.18em] text-accent-cyan/75 uppercase"
                >
                    New lobby
                </p>
                <h1 class="mt-1 page-title">Set the table</h1>
                <p class="mt-2 max-w-xl text-sm text-gray-400">
                    Pick a Setting and seat count. On the next screen you and
                    your friends can claim any player seat — or the Keeper seat.
                    As a bonus, any open seats can be filled with AI when you start.
                </p>
            </header>

            <div
                class="mt-8 flex flex-col gap-6 rounded-xl border border-white/15 bg-[#11100e] p-5"
            >
                <div class="flex items-center justify-between gap-3">
                    <h2 class="text-sm font-semibold text-gray-100">
                        Table details
                    </h2>
                    <GameQuota :quota="quota" />
                </div>

                <div
                    v-if="!hasQuota"
                    class="border border-accent-cyan/25 bg-[#1d1710] px-3 py-2.5 text-xs text-accent-cyan/90"
                    role="alert"
                >
                    You have used all {{ quota.limit }} games this month. Your
                    quota resets on
                    {{
                        new Date(quota.resets_at).toLocaleDateString('en-GB', {
                            day: 'numeric',
                            month: 'short',
                            timeZone: 'UTC',
                        })
                    }}.
                </div>
                <div
                    v-if="serverError"
                    class="border border-red-400/25 bg-[#1d1210] px-3 py-2.5 text-xs text-red-100/90"
                    role="alert"
                >
                    {{ serverError }}
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                    <label class="block">
                        <span
                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase"
                            >Setting</span
                        >
                        <select
                            v-model="settingId"
                            class="w-full rounded-md border border-white/15 bg-[#0f0e0c] px-3 py-2 text-sm text-gray-100 focus:border-accent-cyan/50 focus:outline-none"
                        >
                            <option
                                v-for="setting in availableSettings"
                                :key="setting.id"
                                :value="setting.id"
                            >
                                {{ setting.name }} — {{ setting.monster }}
                            </option>
                        </select>
                        <p
                            v-if="selectedSetting"
                            class="mt-1.5 text-[11px] leading-relaxed text-gray-500"
                        >
                            {{ selectedSetting.summary }}
                        </p>
                    </label>

                    <label class="block">
                        <span
                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase"
                            >Players (including AI fill)</span
                        >
                        <select
                            v-model.number="playerCount"
                            class="w-full rounded-md border border-white/15 bg-[#0f0e0c] px-3 py-2 text-sm text-gray-100 focus:border-accent-cyan/50 focus:outline-none"
                        >
                            <option
                                v-for="count in countOptions"
                                :key="count"
                                :value="count"
                            >
                                {{ count }} players
                            </option>
                        </select>
                        <p class="mt-1.5 text-[11px] text-gray-500">
                            You can add or remove empty seats in the lobby. Open seats can be filled with AI as a bonus if needed.
                        </p>
                    </label>
                </div>

                <div
                    v-if="selectedSetting"
                    class="rounded-lg border border-white/10 bg-black/20 p-3"
                >
                    <p
                        class="text-[10px] font-medium tracking-[0.16em] text-gray-500 uppercase"
                    >
                        All roles in {{ selectedSetting.name }}
                    </p>
                    <p class="mt-1 text-[11px] text-gray-500">
                        Everyone can see the full Setting roster — only the
                        Keeper knows which roles are actually in play.
                    </p>
                    <div class="mt-2 flex flex-wrap gap-1.5">
                        <span
                            v-for="role in selectedSetting.roles"
                            :key="role.id"
                            class="inline-flex items-center gap-1 rounded-sm border px-2 py-0.5 text-xs font-medium"
                            :class="
                                role.team === 'pack'
                                    ? 'border-red-300/25 bg-red-950/30 text-red-100'
                                    : role.category === 'misled'
                                      ? 'border-indigo-300/30 bg-indigo-950/35 text-indigo-100'
                                      : 'border-sky-300/20 bg-sky-950/20 text-sky-100'
                            "
                        >
                            {{ role.name }}
                            <span
                                v-if="role.category === 'misled'"
                                class="text-[9px] tracking-wide uppercase opacity-70"
                                >misled</span
                            >
                        </span>
                    </div>
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                    <div>
                        <span
                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase"
                            >Access</span
                        >
                        <div
                            class="grid grid-cols-2 gap-1 rounded-md border border-white/15 bg-[#0f0e0c] p-1"
                        >
                            <button
                                type="button"
                                class="rounded px-2 py-1.5 text-xs font-medium transition"
                                :class="
                                    visibility === 'private'
                                        ? 'bg-accent-cyan/15 text-gray-50'
                                        : 'text-gray-400 hover:text-gray-200'
                                "
                                @click="visibility = 'private'"
                            >
                                Private link
                            </button>
                            <button
                                type="button"
                                class="rounded px-2 py-1.5 text-xs font-medium transition"
                                :class="
                                    visibility === 'public'
                                        ? 'bg-accent-cyan/15 text-gray-50'
                                        : 'text-gray-400 hover:text-gray-200'
                                "
                                @click="visibility = 'public'"
                            >
                                Public listed
                            </button>
                        </div>
                    </div>

                    <div>
                        <span
                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-gray-500 uppercase"
                            >Who can watch</span
                        >
                        <div
                            class="grid grid-cols-3 gap-1 rounded-md border border-white/15 bg-[#0f0e0c] p-1"
                        >
                            <button
                                type="button"
                                class="rounded px-1.5 py-1.5 text-[10px] font-medium transition"
                                :class="
                                    observationMode === 'participants'
                                        ? 'bg-accent-cyan/15 text-gray-50'
                                        : 'text-gray-400 hover:text-gray-200'
                                "
                                @click="observationMode = 'participants'"
                            >
                                Players
                            </button>
                            <button
                                type="button"
                                class="rounded px-1.5 py-1.5 text-[10px] font-medium transition"
                                :class="
                                    observationMode === 'watch_link'
                                        ? 'bg-accent-cyan/15 text-gray-50'
                                        : 'text-gray-400 hover:text-gray-200'
                                "
                                @click="observationMode = 'watch_link'"
                            >
                                Watch link
                            </button>
                            <button
                                type="button"
                                class="rounded px-1.5 py-1.5 text-[10px] font-medium transition"
                                :class="
                                    observationMode === 'public'
                                        ? 'bg-accent-cyan/15 text-gray-50'
                                        : 'text-gray-400 hover:text-gray-200'
                                "
                                @click="observationMode = 'public'"
                            >
                                Public
                            </button>
                        </div>
                    </div>
                </div>

                <p class="text-[11px] leading-relaxed text-gray-500">
                    {{
                        visibility === 'private'
                            ? 'Private games are unlisted. Invite people with the lobby link.'
                            : 'Public lobbies appear on the open tables list for players to join.'
                    }}
                    Human games are not watchable unless you explicitly enable a
                    watch link or public watch.
                </p>

                <div class="flex items-center justify-end gap-3 border-t border-white/10 pt-4">
                    <Link :href="routes.games.index" class="text-xs text-gray-400 hover:text-gray-100">
                        Cancel
                    </Link>
                    <button
                        type="button"
                        class="btn-brand-solid disabled:cursor-not-allowed disabled:border-gray-700 disabled:bg-gray-800 disabled:text-gray-500"
                        :disabled="!canSubmit"
                        @click="submit"
                    >
                        {{ submitting ? 'Creating lobby…' : 'Create lobby' }}
                    </button>
                </div>
            </div>
        </div>
    </GameLayout>
</template>
