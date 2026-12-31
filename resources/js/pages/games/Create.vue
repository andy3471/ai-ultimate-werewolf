<script setup lang="ts">
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import GameBackdrop from '@/components/game/GameBackdrop.vue';
import GameQuota from '@/components/game/GameQuota.vue';
import GameTable from '@/components/game/GameTable.vue';
import RoleTooltip from '@/components/game/RoleTooltip.vue';
import GameLayout from '@/layouts/GameLayout.vue';
import { roleMeta } from '@/lib/game';
import { routes } from '@/routes';
import type { PlayerData } from '@/types';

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
    controller: 'ai' | 'human';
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
    initialPlayers?: PlayerSlot[];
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
    'Rowan',
    'Maeve',
    'Aldric',
    'Freya',
    'Corwin',
    'Elspeth',
    'Gideon',
    'Isolde',
    'Jasper',
    'Kestrel',
    'Lyra',
    'Magnus',
    'Nessa',
    'Orla',
    'Percival',
    'Quinn',
    'Rosalind',
    'Soren',
    'Thea',
    'Ulric',
    'Vesper',
    'Wren',
    'Yarrow',
    'Zeke',
    'Astrid',
    'Brannoc',
    'Cora',
    'Dax',
    'Elowen',
    'Fen',
    'Greer',
    'Hollis',
    'Ines',
    'Jory',
    'Kael',
    'Lark',
    'Maren',
    'Nolan',
    'Odette',
    'Pippa',
    'Rhys',
    'Sabine',
    'Talon',
    'Una',
    'Varek',
    'Wilhelmina',
    'Ysolt',
    'Zora',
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

type ModelChoice = {
    provider: string;
    model: string;
    expensive: boolean;
};

function flattenModels(providers: ProviderOption[]): ModelChoice[] {
    return providers.flatMap((provider) =>
        provider.models.map((model) => ({
            provider: provider.id,
            model: model.id,
            expensive: model.expensive,
        })),
    );
}

function buildDefaultHumanPlayers(): PlayerSlot[] {
    return Array.from({ length: 7 }, () => ({
        name: '',
        controller: 'human',
        provider: '',
        model: '',
        personality: '',
    }));
}

function buildDefaultAIPlayers(
    providers: ProviderOption[],
    personalities: string[],
    expensiveModelLimit: number,
): PlayerSlot[] {
    const allModels = flattenModels(providers);
    if (allModels.length === 0 || personalities.length === 0) {
        return [];
    }

    const standardModels = allModels.filter((entry) => !entry.expensive);
    const expensiveModels = allModels.filter((entry) => entry.expensive);
    const playerCount = Math.min(7, Math.max(5, allModels.length));
    const expensiveLimit =
        expensiveModelLimit < 0
            ? expensiveModels.length * playerCount
            : expensiveModelLimit;
    const usedNames: string[] = [];
    let expensiveUsed = 0;

    return Array.from({ length: playerCount }, (_, index) => {
        let entry = allModels[index % allModels.length];
        if (index < standardModels.length) {
            entry = standardModels[index];
        } else if (
            expensiveModels.length > 0 &&
            expensiveUsed < expensiveLimit
        ) {
            entry = expensiveModels[expensiveUsed % expensiveModels.length];
        } else if (standardModels.length > 0) {
            entry = standardModels[index % standardModels.length];
        }
        if (entry.expensive) {
            expensiveUsed++;
        }
        const name = nextName(usedNames);
        usedNames.push(name);
        return {
            name,
            controller: 'ai',
            provider: entry.provider,
            model: entry.model,
            personality: personalities[index % personalities.length],
        };
    });
}

function buildSourcePlayers(
    source: PlayerSlot[],
    providers: ProviderOption[],
    personalities: string[],
): PlayerSlot[] | null {
    if (source.length < 5 || source.length > 12) {
        return null;
    }
    const usableProviders = providers.filter(
        (provider) => provider.models.length > 0,
    );
    const hasAISource = source.some((slot) => slot.controller === 'ai');
    if (hasAISource && (usableProviders.length === 0 || personalities.length === 0)) {
        return null;
    }

    const usedNames: string[] = [];
    return source.map((slot, index) => {
        const controller: 'ai' | 'human' =
            slot.controller === 'human' ? 'human' : 'ai';
        const name = slot.name.trim()
            ? slot.name.trim().slice(0, 30)
            : nextName(usedNames);
        usedNames.push(name);
        if (controller === 'human') {
            return {
                name: '',
                controller,
                provider: '',
                model: '',
                personality: '',
            };
        }
        const provider =
            usableProviders.find((item) => item.id === slot.provider) ??
            usableProviders[index % usableProviders.length]!;
        const model =
            provider.models.find((item) => item.id === slot.model) ??
            provider.models.find((item) => !item.expensive) ??
            provider.models[0]!;
        return {
            name,
            controller,
            provider: provider.id,
            model: model.id,
            personality: personalities.includes(slot.personality)
                ? slot.personality
                : personalities[index % personalities.length]!,
        };
    });
}

function initialPlayerSetup(): PlayerSlot[] {
    if (props.initialPlayers) {
        const source = buildSourcePlayers(
            props.initialPlayers,
            props.availableProviders,
            props.availablePersonalities,
        );
        if (source) {
            return source;
        }
    }
    return buildDefaultHumanPlayers();
}

const players = ref<PlayerSlot[]>(initialPlayerSetup());
const hasInitialHumans = players.value.some(
    (player) => player.controller === 'human',
);
const visibility = ref<'private' | 'public'>(
    hasInitialHumans ? 'private' : 'public',
);
const observationMode = ref<'participants' | 'watch_link' | 'public'>(
    hasInitialHumans ? 'participants' : 'public',
);
const keeperMode = ref<'human' | 'ai'>('human');
const selectedIndex = ref(0);
const hasProviders = computed(() =>
    props.availableProviders.some((provider) => provider.models.length > 0),
);
const submitting = ref(false);

const selectedSlot = computed(() => players.value[selectedIndex.value] ?? null);

const setupPlayers = computed<PlayerData[]>(() =>
    players.value.map((player, index) => ({
        id: `slot-${index}`,
        name:
            player.controller === 'human'
                ? 'Open seat'
                : player.name || `Player ${index + 1}`,
        controller: player.controller,
        provider: player.provider,
        model: player.model,
        role: null,
        is_alive: true,
        personality: player.personality,
        order: index,
        user_id: null,
        ready_at: null,
    })),
);

function selectSlot(playerId: string) {
    const index = Number(playerId.replace('slot-', ''));
    if (!Number.isNaN(index) && index >= 0 && index < players.value.length) {
        selectedIndex.value = index;
    }
}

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
    if (players.value.length >= 12) {
        return;
    }
    players.value.push({
        name: '',
        controller: 'human',
        provider: '',
        model: '',
        personality: '',
    });
    selectedIndex.value = players.value.length - 1;
}

function addAIPlayer() {
    if (!hasProviders.value || players.value.length >= 12) {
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
        controller: 'ai',
        provider: provider.id,
        model: model.id,
        personality:
            props.availablePersonalities[
                players.value.length % props.availablePersonalities.length
            ],
    });
    selectedIndex.value = players.value.length - 1;
}

function setController(index: number, controller: 'ai' | 'human') {
    const slot = players.value[index];
    if (!slot || slot.controller === controller) {
        return;
    }
    slot.controller = controller;
    if (controller === 'human') {
        slot.name = '';
        slot.provider = '';
        slot.model = '';
        slot.personality = '';
        return;
    }
    slot.name = nextName(players.value.map((p) => p.name));
    const provider = props.availableProviders[0];
    const model =
        provider?.models.find((option) => !option.expensive) ??
        provider?.models[0];
    if (provider && model) {
        slot.provider = provider.id;
        slot.model = model.id;
        slot.personality = props.availablePersonalities[0] ?? '';
    }
}

function switchToAIMode() {
    const slots = buildDefaultAIPlayers(
        props.availableProviders,
        props.availablePersonalities,
        props.expensiveModelLimit,
    );
    if (slots.length < 5) {
        return;
    }
    players.value = slots;
    visibility.value = 'public';
    observationMode.value = 'public';
    selectedIndex.value = 0;
}

function switchToHumanMode() {
    players.value = buildDefaultHumanPlayers();
    visibility.value = 'private';
    observationMode.value = 'participants';
    keeperMode.value = 'human';
    selectedIndex.value = 0;
}

function removePlayer(index: number) {
    if (players.value.length <= 5) {
        return;
    }
    players.value.splice(index, 1);
    if (selectedIndex.value >= players.value.length) {
        selectedIndex.value = players.value.length - 1;
    } else if (index < selectedIndex.value) {
        selectedIndex.value--;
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

function submit(start: boolean) {
    submitting.value = true;
    router.post(
        routes.games.store,
        {
            players: players.value,
            start,
            visibility: visibility.value,
            observation_mode: observationMode.value,
            keeper_mode: keeperMode.value,
        },
        {
            onFinish: () => {
                submitting.value = false;
            },
        },
    );
}

const hasAI = computed(() =>
    players.value.some((player) => player.controller === 'ai'),
);
const hasHumanSeats = computed(() =>
    players.value.some((player) => player.controller === 'human'),
);
const canSubmit = computed(
    () =>
        (!hasAI.value || hasProviders.value) &&
        hasQuota.value &&
        players.value.length >= 5 &&
        players.value.length <= 12,
);

const roleBreakdown = computed(() => {
    const count = players.value.length;
    const wolves = count <= 6 ? 1 : count <= 11 ? 2 : 3;
    const specialCount = wolves + 3 + (count >= 7 ? 1 : 0);
    const counts: Array<[string, number]> = [
        ['Werewolf', wolves],
        ['Seer', 1],
        ['Bodyguard', 1],
        ['Hunter', 1],
    ];
    if (count >= 7) {
        counts.push(['Tanner', 1]);
    }
    counts.push(['Villager', Math.max(0, count - specialCount)]);

    return counts.map(([name, roleCount]) => {
        const meta = roleMeta(name);
        return {
            name,
            icon: meta?.mark ?? name.charAt(0),
            count: roleCount,
            bg: `${meta?.bg ?? 'bg-dark-tertiary'} ring-1 ring-amber-100/10`,
        };
    });
});
</script>

<template>
    <GameLayout>
        <Head title="New game" />

        <div
            class="game-canvas relative isolate min-h-[calc(100vh-4rem)] overflow-hidden text-stone-100"
        >
            <GameBackdrop phase="lobby" />
            <div class="relative z-10 min-h-[calc(100vh-4rem)]">
                <div class="relative min-h-[calc(100vh-4rem)] xl:mr-[27rem]">
                    <header class="absolute inset-x-0 top-0 z-30 p-4 sm:p-6">
                        <Link
                            :href="routes.games.index"
                            class="text-xs text-stone-300/60 transition hover:text-stone-100"
                        >
                            ← All games
                        </Link>
                        <div class="mt-1.5 flex flex-wrap items-center gap-2.5">
                            <h1
                                class="text-2xl font-semibold tracking-tight text-stone-50 drop-shadow-[0_2px_8px_rgba(0,0,0,0.7)] sm:text-3xl"
                            >
                                New game
                            </h1>
                            <span
                                class="inline-flex items-center gap-1.5 rounded-full border border-amber-200/30 bg-black/35 px-2.5 py-1 text-[11px] font-medium text-amber-100/90"
                            >
                                Setup
                            </span>
                        </div>
                        <p
                            class="mt-1.5 max-w-xl text-xs text-stone-300/65 sm:text-sm"
                        >
                            Seat the players, give each one a personality, then
                            start the game.
                        </p>
                    </header>

                    <GameTable
                        :players="setupPlayers"
                        phase="lobby"
                        :round="0"
                        :description="`${players.length} players at the table · 5–12 seats`"
                        headline="New game"
                        :selected-player-id="`slot-${selectedIndex}`"
                        :center-action-active="true"
                        @select="selectSlot"
                    >
                        <template #center-action>
                            <div class="flex flex-col items-center gap-2.5">
                                <div
                                    class="rounded-xl border border-amber-100/20 bg-[#11100e]/95 px-2.5 py-2 shadow-[0_10px_30px_rgba(0,0,0,0.35)]"
                                >
                                    <div
                                        class="mb-1 flex items-center justify-center gap-1.5 text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                    >
                                        <span>Keeper</span>
                                        <span
                                            class="inline-flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-[9px] tracking-normal normal-case"
                                            :class="
                                                keeperMode === 'human'
                                                    ? 'border-emerald-300/40 bg-emerald-400/10 text-emerald-100'
                                                    : 'border-sky-300/40 bg-sky-400/10 text-sky-100'
                                            "
                                        >
                                            <span
                                                class="h-1.5 w-1.5 rounded-full"
                                                :class="
                                                    keeperMode === 'human'
                                                        ? 'bg-emerald-300'
                                                        : 'bg-sky-300'
                                                "
                                            />
                                            {{
                                                keeperMode === 'human'
                                                    ? 'Human'
                                                    : 'AI'
                                            }}
                                        </span>
                                    </div>
                                    <div
                                        class="inline-flex rounded-md border border-amber-100/15 bg-[#0f0e0c] p-1"
                                    >
                                        <button
                                            type="button"
                                            class="rounded px-2.5 py-1 text-[11px] font-medium transition"
                                            :class="
                                                keeperMode === 'human'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="keeperMode = 'human'"
                                        >
                                            Human
                                        </button>
                                        <button
                                            type="button"
                                            class="rounded px-2.5 py-1 text-[11px] font-medium transition"
                                            :class="
                                                keeperMode === 'ai'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="keeperMode = 'ai'"
                                        >
                                            AI
                                        </button>
                                    </div>
                                    <p class="mt-1.5 max-w-[14rem] text-[10px] leading-relaxed text-stone-500">
                                        {{
                                            keeperMode === 'human'
                                                ? 'You run the game as Keeper.'
                                                : 'AI Keeper handles rules and rulings.'
                                        }}
                                    </p>
                                </div>
                                <div
                                    v-if="players.length < 12"
                                    class="flex flex-wrap items-center justify-center gap-1.5"
                                >
                                    <button
                                        type="button"
                                        class="inline-flex items-center gap-1.5 rounded-md border border-amber-100/25 bg-black/35 px-3 py-1.5 text-xs font-medium text-stone-100 transition hover:bg-black/55"
                                        @click="addPlayer"
                                    >
                                        + Add human seat
                                    </button>
                                    <button
                                        v-if="hasProviders"
                                        type="button"
                                        class="inline-flex items-center gap-1.5 rounded-md border border-amber-100/15 bg-black/25 px-3 py-1.5 text-xs font-medium text-stone-300 transition hover:bg-black/50"
                                        @click="addAIPlayer"
                                    >
                                        + Add AI seat
                                    </button>
                                </div>
                                <p
                                    v-else-if="!hasProviders && hasAI"
                                    class="text-xs text-amber-200/80"
                                >
                                    Add a provider key to seat AI players.
                                </p>
                            </div>
                        </template>
                    </GameTable>
                </div>

                <aside
                    class="relative z-30 mx-4 mb-4 h-[42rem] xl:absolute xl:top-4 xl:right-4 xl:bottom-4 xl:mx-0 xl:mb-0 xl:h-auto xl:w-[24.5rem]"
                >
                    <div
                        class="flex h-full flex-col overflow-hidden rounded-xl border border-amber-100/15 bg-[#11100e]"
                    >
                        <div
                            class="flex items-center justify-between gap-3 border-b border-amber-100/10 px-4 py-3"
                        >
                            <div>
                                <h2 class="text-sm font-semibold text-stone-100">
                                    Setup
                                </h2>
                                <p class="mt-0.5 text-[11px] text-stone-500">
                                    {{ players.length }} / 12 players ·
                                    {{ expensiveCount }}/{{
                                        expensiveModelLimit < 0
                                            ? '∞'
                                            : expensiveModelLimit
                                    }}
                                    expensive
                                </p>
                            </div>
                            <GameQuota :quota="quota" />
                        </div>

                        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
                            <div
                                v-if="!hasQuota"
                                class="border border-amber-300/25 bg-[#1d1710] px-3 py-2.5 text-xs text-amber-100/90"
                                role="alert"
                            >
                                You have used all {{ quota.limit }} games this
                                month. Your quota resets on
                                {{
                                    new Date(
                                        quota.resets_at,
                                    ).toLocaleDateString('en-GB', {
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

                            <div
                                v-if="!hasProviders && hasAI"
                                class="border border-amber-300/25 bg-[#1d1710] px-3 py-3 text-xs text-amber-100/85"
                                role="alert"
                            >
                                <p class="font-semibold text-amber-100">
                                    No providers configured
                                </p>
                                <p class="mt-1">
                                    Add at least one provider key to
                                    <code class="rounded bg-black/35 px-1 py-0.5"
                                        >.env</code
                                    >
                                    and redeploy.
                                </p>
                            </div>

                                                        <section
                                class="space-y-3 rounded-lg border border-amber-100/10 bg-black/25 p-3"
                            >
                                <h3
                                    class="text-xs font-semibold text-stone-200"
                                >
                                    Table settings
                                </h3>
                            <div
                                class="space-y-3"
                            >
                                <div>
                                    <span
                                        class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                        >Access</span
                                    >
                                    <div
                                        class="grid grid-cols-2 gap-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] p-1"
                                    >
                                        <button
                                            type="button"
                                            class="rounded px-2 py-1.5 text-xs font-medium transition"
                                            :class="
                                                visibility === 'private'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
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
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="visibility = 'public'"
                                        >
                                            Public listed
                                        </button>
                                    </div>
                                </div>

                                <div>
                                    <span
                                        class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                        >Who can watch</span
                                    >
                                    <div
                                        class="grid grid-cols-3 gap-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] p-1"
                                    >
                                        <button
                                            type="button"
                                            class="rounded px-1.5 py-1.5 text-[10px] font-medium transition"
                                            :class="
                                                observationMode ===
                                                'participants'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="
                                                observationMode =
                                                    'participants'
                                            "
                                        >
                                            Players
                                        </button>
                                        <button
                                            type="button"
                                            class="rounded px-1.5 py-1.5 text-[10px] font-medium transition"
                                            :class="
                                                observationMode ===
                                                'watch_link'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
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
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="observationMode = 'public'"
                                        >
                                            Public
                                        </button>
                                    </div>
                                </div>
                            </div>

                            <div
                                v-if="roleBreakdown.length > 0"
                                class="border-t border-amber-100/10 pt-3"
                            >
                                <p
                                    class="text-[10px] font-medium tracking-[0.16em] text-stone-500 uppercase"
                                >
                                    Role mix at {{ players.length }} players
                                </p>
                                <div class="mt-2 flex flex-wrap gap-1.5">
                                    <RoleTooltip
                                        v-for="role in roleBreakdown"
                                        :key="role.name"
                                        :role="role.name"
                                    >
                                        <span
                                            :class="[
                                                'inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-medium text-stone-100',
                                                role.bg,
                                            ]"
                                        >
                                            <span
                                                class="text-[10px] font-semibold text-stone-300/70"
                                                aria-hidden="true"
                                                >{{ role.icon }}</span
                                            >
                                            <span
                                                >{{ role.count }}×
                                                {{ role.name }}</span
                                            >
                                        </span>
                                    </RoleTooltip>
                                </div>
                            </div>

                            <p class="text-[11px] leading-relaxed text-stone-500">
                                {{
                                    visibility === 'private'
                                        ? 'Private games are unlisted and only people with the share link can find the lobby.'
                                        : 'Public lobbies appear on the homepage for players to join.'
                                }}
                                Human games are not watchable unless you explicitly enable a watch link or public watch.
                            </p>
                            </section>

                            <section
                                class="space-y-3 rounded-lg border border-amber-100/15 bg-black/25 p-3"
                            >
                                <h3
                                    class="text-xs font-semibold text-stone-200"
                                >
                                    Selected seat
                                </h3>
<template v-if="selectedSlot">
                                <div
                                    class="flex items-center justify-between gap-2"
                                >
                                    <p
                                        class="text-[10px] font-medium tracking-[0.16em] text-stone-500 uppercase"
                                    >
                                        Seat {{ selectedIndex + 1 }} of
                                        {{ players.length }}
                                    </p>
                                    <button
                                        v-if="players.length > 5"
                                        type="button"
                                        class="rounded border border-red-300/20 px-2 py-1 text-[11px] font-medium text-red-200/80 transition hover:bg-red-950/30"
                                        @click="removePlayer(selectedIndex)"
                                    >
                                        Remove seat
                                    </button>
                                </div>

                                <div>
                                    <span
                                        class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                        >Seat type</span
                                    >
                                    <div
                                        class="grid grid-cols-2 gap-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] p-1"
                                    >
                                        <button
                                            type="button"
                                            class="rounded px-2 py-1.5 text-xs font-medium transition"
                                            :class="
                                                selectedSlot.controller === 'ai'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="setController(selectedIndex, 'ai')"
                                        >
                                            AI player
                                        </button>
                                        <button
                                            type="button"
                                            class="rounded px-2 py-1.5 text-xs font-medium transition"
                                            :class="
                                                selectedSlot.controller ===
                                                'human'
                                                    ? 'bg-amber-100/15 text-stone-50'
                                                    : 'text-stone-400 hover:text-stone-200'
                                            "
                                            @click="setController(selectedIndex, 'human')"
                                        >
                                            Human seat
                                        </button>
                                    </div>
                                </div>

                                <div
                                    v-if="selectedSlot.controller === 'human'"
                                    class="border border-sky-300/20 bg-[#111820] px-3 py-2.5 text-xs leading-relaxed text-sky-100/80"
                                >
                                    Open human seat. A player claims this seat
                                    from the lobby; their account name replaces
                                    "Open seat" and they ready up before start.
                                </div>

                                <label
                                    v-else
                                    class="block"
                                >
                                    <span
                                        class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                        >AI name</span
                                    >
                                    <div class="flex gap-1.5">
                                        <input
                                            v-model="selectedSlot.name"
                                            type="text"
                                            maxlength="30"
                                            placeholder="AI name"
                                            class="min-w-0 flex-1 rounded-md border border-amber-100/15 bg-[#0f0e0c] px-3 py-2 text-sm text-stone-100 placeholder:text-stone-600 focus:border-amber-200/50 focus:outline-none"
                                        />
                                        <button
                                            type="button"
                                            class="shrink-0 rounded-md border border-amber-100/15 bg-black/30 px-2.5 py-2 text-[11px] font-medium text-stone-300 transition hover:bg-black/50"
                                            @click="
                                                selectedSlot.name = nextName(
                                                    players
                                                        .filter(
                                                            (p) =>
                                                                p !==
                                                                selectedSlot,
                                                        )
                                                        .map((p) => p.name),
                                                )
                                            "
                                        >
                                            New name
                                        </button>
                                    </div>
                                </label>

                                <div
                                    v-if="selectedSlot.controller === 'ai'"
                                    class="grid grid-cols-2 gap-3"
                                >
                                    <label class="block">
                                        <span
                                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                            >Provider</span
                                        >
                                        <select
                                            v-model="selectedSlot.provider"
                                            class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-2 text-sm text-stone-100 focus:border-amber-200/50 focus:outline-none"
                                            @change="
                                                onProviderChange(selectedIndex)
                                            "
                                        >
                                            <option
                                                v-for="provider in availableProviders"
                                                :key="provider.id"
                                                :value="provider.id"
                                            >
                                                {{ provider.name }}
                                            </option>
                                        </select>
                                    </label>
                                    <label class="block">
                                        <span
                                            class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                            >Model</span
                                        >
                                        <select
                                            v-model="selectedSlot.model"
                                            class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-2 text-sm text-stone-100 focus:border-amber-200/50 focus:outline-none"
                                        >
                                            <option
                                                v-for="model in getModelsForProvider(
                                                    selectedSlot.provider,
                                                )"
                                                :key="model.id"
                                                :value="model.id"
                                                :disabled="
                                                    !canSelectExpensive(
                                                        selectedSlot.provider,
                                                        model.id,
                                                        selectedSlot.provider,
                                                        selectedSlot.model,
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
                                    </label>
                                </div>

                                <label
                                    v-if="selectedSlot.controller === 'ai'"
                                    class="block"
                                >
                                    <span
                                        class="mb-1 block text-[10px] font-medium tracking-[0.14em] text-stone-500 uppercase"
                                        >Personality</span
                                    >
                                    <select
                                        v-model="selectedSlot.personality"
                                        class="w-full rounded-md border border-amber-100/15 bg-[#0f0e0c] px-2.5 py-2 text-sm text-stone-100 focus:border-amber-200/50 focus:outline-none"
                                    >
                                        <option
                                            v-for="personality in availablePersonalities"
                                            :key="personality"
                                            :value="personality"
                                        >
                                            {{
                                                personality.length > 56
                                                    ? personality.slice(
                                                          0,
                                                          56,
                                                      ) + '…'
                                                    : personality
                                            }}
                                        </option>
                                    </select>
                                    <p
                                        class="mt-2 border-l-2 border-amber-100/15 pl-2.5 text-xs leading-relaxed text-stone-400 italic"
                                    >
                                        {{ selectedSlot.personality }}
                                    </p>
                                </label>
                            </template>

                            </section>
                        </div>

                        <div
                            class="space-y-2 border-t border-amber-100/10 p-4"
                        >
                            <button
                                type="button"
                                class="btn-brand-solid w-full justify-center disabled:cursor-not-allowed disabled:border-slate-600 disabled:bg-slate-700 disabled:text-slate-400"
                                :disabled="!canSubmit || submitting"
                                @click="submit(!hasHumanSeats)"
                            >
                                {{
                                    submitting
                                        ? hasHumanSeats
                                            ? 'Creating lobby…'
                                            : 'Starting…'
                                        : hasHumanSeats
                                          ? 'Create lobby'
                                          : 'Start game'
                                }}
                            </button>
                            <p
                                v-if="hasHumanSeats"
                                class="text-[11px] leading-relaxed text-stone-500"
                            >
                                Creates the lobby and seats you in the first
                                human seat. Share the game link so other humans
                                can claim a seat; everyone readies up, then the
                                host starts.
                            </p>
                            <button
                                v-else
                                type="button"
                                class="w-full rounded-md border border-amber-100/15 bg-transparent px-3 py-2 text-xs font-medium text-stone-300 transition hover:bg-black/30 disabled:cursor-not-allowed disabled:opacity-40"
                                :disabled="!canSubmit || submitting"
                                @click="submit(false)"
                            >
                                Save lobby for later
                            </button>
                            <button
                                v-if="hasHumanSeats && hasProviders"
                                type="button"
                                class="w-full rounded-md border border-amber-100/10 bg-transparent px-3 py-2 text-[11px] font-medium text-stone-400 transition hover:bg-black/30 hover:text-stone-200"
                                :disabled="submitting"
                                @click="switchToAIMode"
                            >
                                Switch to AI-only game
                            </button>
                            <button
                                v-if="hasAI && !hasHumanSeats"
                                type="button"
                                class="w-full rounded-md border border-amber-100/10 bg-transparent px-3 py-2 text-[11px] font-medium text-stone-400 transition hover:bg-black/30 hover:text-stone-200"
                                :disabled="submitting"
                                @click="switchToHumanMode"
                            >
                                Back to human-first setup
                            </button>
                        </div>
                    </div>
                </aside>
            </div>
        </div>
    </GameLayout>
</template>

<style scoped>
.game-canvas {
    background-color: #181612;
}
</style>
