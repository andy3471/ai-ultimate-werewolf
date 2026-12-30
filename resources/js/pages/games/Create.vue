<script setup lang="ts">
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import GameQuota from '@/components/game/GameQuota.vue';
import RoleTooltip from '@/components/game/RoleTooltip.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { routes } from '@/routes';

interface ModelOption {
    id: string;
    name: string;
    expensive: boolean;
}

interface ProviderOption {
    id: string;
    name: string;
    models: ModelOption[];
}

interface PlayerSlot {
    name: string;
    provider: string;
    model: string;
    personality: string;
}

type Quota = {
    limit: number;
    used: number;
    remaining: number;
    resets_at: string;
};

const props = defineProps<{
    availableProviders: ProviderOption[];
    availablePersonalities: string[];
    expensiveModelLimit: number;
    quota: Quota;
}>();

const page = usePage();
const serverError = computed(() => {
    const errors = page.props.errors as Record<string, string> | undefined;
    return errors?.limit ?? errors?.players ?? null;
});
const hasQuota = computed(
    () => props.quota.limit <= 0 || props.quota.remaining > 0,
);

const playerNames = [
    'Mara',
    'Felix',
    'June',
    'Oren',
    'Silas',
    'Nora',
    'Hazel',
    'Ivo',
    'Tessa',
    'Bram',
    'Lena',
    'Casper',
];

function nextName(existingNames: string[]): string {
    const available = playerNames.find((name) => !existingNames.includes(name));
    if (available) {
        return available;
    }

    const base =
        playerNames[existingNames.length % playerNames.length] ?? 'Player';
    let i = 2;
    while (existingNames.includes(`${base} ${i}`)) {
        i++;
    }
    return `${base} ${i}`;
}

function buildDefaultPlayers(): PlayerSlot[] {
    const providers = props.availableProviders;
    const personalities = props.availablePersonalities;
    if (providers.length === 0 || personalities.length === 0) {
        return [];
    }

    const allModels: {
        provider: string;
        model: string;
        expensive: boolean;
    }[] = [];
    for (const provider of providers) {
        for (const model of provider.models) {
            allModels.push({
                provider: provider.id,
                model: model.id,
                expensive: model.expensive,
            });
        }
    }
    if (allModels.length === 0) {
        return [];
    }
    const standardModels = allModels.filter((entry) => !entry.expensive);
    const expensiveModels = allModels.filter((entry) => entry.expensive);
    const count = Math.min(7, Math.max(5, allModels.length));
    const expensiveLimit =
        props.expensiveModelLimit < 0
            ? expensiveModels.length * count
            : props.expensiveModelLimit;
    const usedNames: string[] = [];
    let expensiveUsed = 0;
    return Array.from({ length: count }, (_, i) => {
        let entry = allModels[i % allModels.length];
        if (i < standardModels.length) {
            entry = standardModels[i];
        } else if (
            expensiveModels.length > 0 &&
            expensiveUsed < expensiveLimit
        ) {
            entry = expensiveModels[expensiveUsed % expensiveModels.length];
        } else if (standardModels.length > 0) {
            entry = standardModels[i % standardModels.length];
        }
        if (entry.expensive) {
            expensiveUsed++;
        }
        const name = nextName(usedNames);
        usedNames.push(name);
        return {
            name,
            provider: entry.provider,
            model: entry.model,
            personality: personalities[i % personalities.length],
        };
    });
}

const players = ref<PlayerSlot[]>(buildDefaultPlayers());
const hasProviders = computed(() =>
    props.availableProviders.some((provider) => provider.models.length > 0),
);
const submitting = ref(false);

function getModelsForProvider(providerId: string): ModelOption[] {
    return (
        props.availableProviders.find((p) => p.id === providerId)?.models ?? []
    );
}

function isExpensive(providerId: string, modelId: string): boolean {
    return (
        getModelsForProvider(providerId).find((model) => model.id === modelId)
            ?.expensive ?? false
    );
}

const expensiveCount = computed(
    () =>
        players.value.filter((player) =>
            isExpensive(player.provider, player.model),
        ).length,
);

function canSelectExpensive(
    providerId: string,
    modelId: string,
    currentProvider: string,
    currentModel: string,
): boolean {
    if (props.expensiveModelLimit < 0) {
        return true;
    }
    if (!isExpensive(providerId, modelId)) {
        return true;
    }
    if (
        providerId === currentProvider &&
        modelId === currentModel &&
        isExpensive(currentProvider, currentModel)
    ) {
        return true;
    }
    return expensiveCount.value < props.expensiveModelLimit;
}

function addPlayer() {
    if (!hasProviders.value) {
        return;
    }

    const providerIndex =
        players.value.length % props.availableProviders.length;
    const provider = props.availableProviders[providerIndex];
    const model =
        provider?.models.find((option) => !option.expensive) ??
        provider?.models[0];
    if (!provider || !model) {
        return;
    }

    players.value.push({
        name: nextName(players.value.map((p) => p.name)),
        provider: provider.id,
        model: model.id,
        personality:
            props.availablePersonalities[
                players.value.length % props.availablePersonalities.length
            ],
    });
}

function removePlayer(index: number) {
    if (players.value.length > 5) {
        players.value.splice(index, 1);
    }
}

function onProviderChange(index: number) {
    const slot = players.value[index];
    const models = getModelsForProvider(slot.provider);
    const standard = models.find((model) => !model.expensive);
    if (standard) {
        slot.model = standard.id;
        return;
    }
    if (models.length > 0) {
        slot.model = models[0].id;
    }
}

function submit() {
    submitting.value = true;
    router.post(
        routes.games.store,
        { players: players.value },
        {
            onFinish: () => {
                submitting.value = false;
            },
        },
    );
}

const canSubmit = computed(
    () =>
        hasProviders.value &&
        hasQuota.value &&
        players.value.length >= 5 &&
        players.value.length <= 12,
);

const roleBreakdown = computed(() => {
    const n = players.value.length;
    const wolves = n <= 6 ? 1 : n <= 11 ? 2 : 3;
    const specialCount = wolves + 3 + (n >= 7 ? 1 : 0);
    const villagers = Math.max(0, n - specialCount);

    const roles: {
        name: string;
        icon: string;
        count: number;
        team: string;
        teamColor: string;
        bg: string;
    }[] = [
        {
            name: 'Werewolf',
            icon: 'W',
            count: wolves,
            team: 'Werewolf',
            teamColor: 'text-red-400',
            bg: 'bg-red-950/40 ring-1 ring-red-900/40',
        },
        {
            name: 'Seer',
            icon: 'S',
            count: 1,
            team: 'Village',
            teamColor: 'text-sky-400',
            bg: 'bg-sky-950/30 ring-1 ring-sky-900/30',
        },
        {
            name: 'Bodyguard',
            icon: 'B',
            count: 1,
            team: 'Village',
            teamColor: 'text-emerald-400',
            bg: 'bg-emerald-950/30 ring-1 ring-emerald-900/30',
        },
        {
            name: 'Hunter',
            icon: 'H',
            count: 1,
            team: 'Village',
            teamColor: 'text-amber-400',
            bg: 'bg-amber-950/30 ring-1 ring-amber-900/30',
        },
    ];
    if (n >= 7) {
        roles.push({
            name: 'Tanner',
            icon: 'T',
            count: 1,
            team: 'Neutral',
            teamColor: 'text-accent-yellow',
            bg: 'bg-yellow-950/30 ring-1 ring-yellow-900/30',
        });
    }
    roles.push({
        name: 'Villager',
        icon: 'V',
        count: villagers,
        team: 'Village',
        teamColor: 'text-accent-blue',
        bg: 'bg-blue-950/30 ring-1 ring-blue-900/30',
    });

    return roles;
});
</script>

<template>
    <GameLayout>
        <Head title="Create Game" />

        <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6 lg:px-8">
            <div class="mb-8">
                <Link :href="routes.games.index" class="text-sm link-quiet">
                    ← Back to games
                </Link>
                <div
                    class="mt-3 flex flex-wrap items-end justify-between gap-3"
                >
                    <div>
                        <h1 class="page-title">Create game</h1>
                        <p class="mt-2 text-sm text-slate-400">
                            Set the table for {{ players.length }} players
                            (5–12). Roles are shuffled at kickoff.
                        </p>
                        <div class="mt-3 flex flex-wrap items-center gap-2">
                            <GameQuota :quota="quota" />
                            <span
                                v-if="expensiveModelLimit >= 0"
                                class="inline-flex rounded-full border border-white/10 bg-white/[0.03] px-3 py-1.5 text-xs text-slate-400"
                            >
                                Expensive models: {{ expensiveCount }}/{{
                                    expensiveModelLimit
                                }}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            <div
                v-if="!hasQuota"
                class="mb-6 border border-accent-yellow/30 bg-accent-yellow/5 px-5 py-4 text-sm text-accent-yellow"
                role="alert"
            >
                You have used all {{ quota.limit }} games for this month. Your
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
                class="mb-6 border border-red-400/25 bg-red-950/20 px-5 py-4 text-sm text-red-200"
                role="alert"
            >
                {{ serverError }}
            </div>

            <div
                v-if="!hasProviders"
                class="border border-accent-yellow/30 bg-accent-yellow/5 px-5 py-5 text-accent-yellow"
                role="alert"
            >
                <h2 class="font-semibold text-accent-yellow">
                    No providers configured
                </h2>
                <p class="mt-2 text-sm text-accent-yellow/80">
                    Add at least one provider key from
                    <code class="rounded bg-black/30 px-1.5 py-0.5"
                        >.env.example</code
                    >
                    to the environment, then redeploy.
                </p>
            </div>

            <ol v-else class="space-y-3" aria-label="Player slots">
                <li
                    v-for="(player, index) in players"
                    :key="index"
                    class="surface-panel px-4 py-3.5"
                >
                    <div class="flex items-start gap-4">
                        <div
                            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-white/10 bg-dark-tertiary text-sm font-semibold text-slate-300"
                            aria-hidden="true"
                        >
                            {{ index + 1 }}
                        </div>

                        <div class="min-w-0 flex-1 space-y-3">
                            <div class="flex flex-wrap items-end gap-3">
                                <div class="min-w-[12rem] flex-1">
                                    <label
                                        class="mb-1 block text-[10px] font-medium tracking-wide text-slate-500 uppercase"
                                        :for="`name-${index}`"
                                    >
                                        Name
                                    </label>
                                    <input
                                        :id="`name-${index}`"
                                        v-model="player.name"
                                        type="text"
                                        placeholder="Player name"
                                        maxlength="30"
                                        class="field-brand"
                                    />
                                </div>
                                <div class="min-w-[11rem] flex-1">
                                    <label
                                        class="mb-1 block text-[10px] font-medium tracking-wide text-slate-500 uppercase"
                                        :for="`personality-${index}`"
                                    >
                                        Personality
                                    </label>
                                    <select
                                        :id="`personality-${index}`"
                                        v-model="player.personality"
                                        class="field-brand"
                                    >
                                        <option
                                            v-for="personality in availablePersonalities"
                                            :key="personality"
                                            :value="personality"
                                        >
                                            {{
                                                personality.length > 48
                                                    ? personality.slice(0, 48) +
                                                      '…'
                                                    : personality
                                            }}
                                        </option>
                                    </select>
                                </div>
                            </div>

                            <div class="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label
                                        class="mb-1 block text-[10px] font-medium tracking-wide text-slate-500 uppercase"
                                        :for="`provider-${index}`"
                                    >
                                        Provider
                                    </label>
                                    <select
                                        :id="`provider-${index}`"
                                        v-model="player.provider"
                                        class="field-brand"
                                        @change="onProviderChange(index)"
                                    >
                                        <option
                                            v-for="provider in availableProviders"
                                            :key="provider.id"
                                            :value="provider.id"
                                        >
                                            {{ provider.name }}
                                        </option>
                                    </select>
                                </div>

                                <div>
                                    <label
                                        class="mb-1 block text-[10px] font-medium tracking-wide text-slate-500 uppercase"
                                        :for="`model-${index}`"
                                    >
                                        Model
                                    </label>
                                    <select
                                        :id="`model-${index}`"
                                        v-model="player.model"
                                        class="field-brand"
                                    >
                                        <option
                                            v-for="model in getModelsForProvider(
                                                player.provider,
                                            )"
                                            :key="model.id"
                                            :value="model.id"
                                            :disabled="
                                                !canSelectExpensive(
                                                    player.provider,
                                                    model.id,
                                                    player.provider,
                                                    player.model,
                                                )
                                            "
                                        >
                                            {{ model.name
                                            }}{{
                                                model.expensive
                                                    ? ' (expensive)'
                                                    : ''
                                            }}
                                        </option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <button
                            v-if="players.length > 5"
                            type="button"
                            class="mt-5 shrink-0 rounded-md p-2 text-slate-500 transition hover:bg-white/5 hover:text-red-400"
                            :aria-label="`Remove player ${index + 1}`"
                            @click="removePlayer(index)"
                        >
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                class="h-4 w-4"
                                viewBox="0 0 20 20"
                                fill="currentColor"
                                aria-hidden="true"
                            >
                                <path
                                    fill-rule="evenodd"
                                    d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z"
                                    clip-rule="evenodd"
                                />
                            </svg>
                        </button>
                    </div>
                </li>
            </ol>

            <div v-if="hasProviders" class="mt-4">
                <button
                    v-if="players.length < 12"
                    type="button"
                    class="inline-flex items-center gap-2 rounded-md border border-dashed border-white/20 px-4 py-2.5 text-sm text-slate-400 transition hover:border-white/40 hover:text-slate-200"
                    @click="addPlayer"
                >
                    + Add player
                </button>
            </div>

            <div v-if="hasProviders" class="mt-8 border-t border-white/10 pt-6">
                <div class="mb-5 flex flex-wrap items-center gap-2">
                    <span
                        class="mr-1 text-xs font-medium tracking-wide text-slate-500 uppercase"
                        >{{ players.length }} players · role mix</span
                    >
                    <RoleTooltip
                        v-for="role in roleBreakdown"
                        :key="role.name"
                        :role="role.name"
                    >
                        <span
                            :class="[
                                'inline-flex items-center gap-1.5 rounded-md px-2.5 py-0.5 text-xs font-medium text-gray-100',
                                role.bg,
                            ]"
                        >
                            <span
                                class="text-[10px] font-semibold text-slate-400"
                                aria-hidden="true"
                                >{{ role.icon }}</span
                            >
                            <span>{{ role.count }}× {{ role.name }}</span>
                        </span>
                    </RoleTooltip>
                </div>
                <div class="flex justify-end">
                    <button
                        type="button"
                        class="btn-brand-solid disabled:cursor-not-allowed disabled:border-slate-600 disabled:bg-slate-700 disabled:text-slate-400"
                        :disabled="!canSubmit || submitting"
                        @click="submit"
                    >
                        <span v-if="submitting">Creating…</span>
                        <span v-else>Create game</span>
                    </button>
                </div>
            </div>
        </div>
    </GameLayout>
</template>
