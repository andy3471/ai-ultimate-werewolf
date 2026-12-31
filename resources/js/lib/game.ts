import type { GameRole, GameTeam } from '@/types';

const providerLabels: Record<string, string> = {
    openai: 'OpenAI',
    anthropic: 'Anthropic',
    gemini: 'Gemini',
};

const providerColors: Record<string, string> = {
    openai: 'text-emerald-400/80',
    anthropic: 'text-orange-400/80',
    gemini: 'text-accent-blue/80',
};

export function providerLabel(provider: string): string {
    return providerLabels[provider] ?? provider;
}

export function providerColor(provider: string): string {
    return providerColors[provider] ?? 'text-gray-500';
}

function titleWord(word: string): string {
    if (/^\d/.test(word)) {
        return word;
    }

    return word.charAt(0).toUpperCase() + word.slice(1);
}

export function modelLabel(provider: string, model: string): string {
    if (!model) {
        return providerLabel(provider);
    }

    if (model.startsWith('gpt-')) {
        return `GPT-${model.slice(4).split('-').map(titleWord).join(' ')}`;
    }
    if (model.startsWith('claude-')) {
        return `Claude ${model
            .slice(7)
            .replace(/-20\d{6}$/, '')
            .split('-')
            .map(titleWord)
            .join(' ')}`;
    }
    if (model.startsWith('gemini-')) {
        return `Gemini ${model.slice(7).split('-').map(titleWord).join(' ')}`;
    }

    return model;
}

export type PhaseMeta = {
    label: string;
    mark: string;
    bg: string;
    description: string;
};

export const PHASE_META: Record<string, PhaseMeta> = {
    lobby: {
        label: 'Lobby',
        mark: 'Lobby',
        bg: 'bg-[#1a1712]',
        description: 'Waiting for game to start...',
    },
    night: {
        label: 'Night',
        mark: 'Night',
        bg: 'bg-[#11151c]',
        description: 'Night actions are in progress.',
    },
    dawn: {
        label: 'Dawn',
        mark: 'Dawn',
        bg: 'bg-[#211a13]',
        description: 'Night actions are resolved.',
    },
    day_discussion: {
        label: 'Discussion',
        mark: 'Day',
        bg: 'bg-[#161f1d]',
        description: 'Players discuss in turn; nominations start after.',
    },
    day_voting: {
        label: 'Voting',
        mark: 'Vote',
        bg: 'bg-[#211614]',
        description: 'Nominations, second, defense, then trial vote.',
    },
    dusk: {
        label: 'Dusk',
        mark: 'Dusk',
        bg: 'bg-[#1f1914]',
        description: 'Trial resolved; night may follow.',
    },
    game_over: {
        label: 'Game Over',
        mark: 'End',
        bg: 'bg-[#1a1712]',
        description: 'The game has ended.',
    },
};

export function phaseMeta(phase: string): PhaseMeta {
    return (
        PHASE_META[phase] ?? {
            label: phase,
            mark: '?',
            bg: 'bg-[#1a1712]',
            description: '',
        }
    );
}

export function phaseLabel(phase: string): string {
    return phaseMeta(phase).label;
}

export function phaseDescription(phase: string): string {
    return phaseMeta(phase).description;
}

export type RoleMeta = {
    mark: string;
    icon: string;
    label: string;
    team: string;
    teamColor: string;
    bg: string;
    short: string;
};

const ROLE_META_BY_ENUM: Record<GameRole, RoleMeta> = {
    werewolf: {
        mark: 'W',
        icon: 'W',
        label: 'Werewolf',
        team: 'Pack',
        teamColor: 'text-red-300',
        bg: 'bg-red-950/60',
        short: "Wakes each night to choose a victim with the pack. On Night 1, werewolves only learn each other's identities.",
    },
    seer: {
        mark: 'S',
        icon: 'S',
        label: 'Seer',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Each night learns a vague omen: a shadow means Pack, Misled, or affected — not a hard check.',
    },
    bodyguard: {
        mark: 'B',
        icon: 'B',
        label: 'Bodyguard',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Protects one player each night from werewolf attack. Cannot guard the same player twice in a row.',
    },
    hunter: {
        mark: 'H',
        icon: 'H',
        label: 'Hunter',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'When eliminated (day or night), takes one other player down with them.',
    },
    villager: {
        mark: 'V',
        icon: 'V',
        label: 'Villager',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'No special ability. Uses discussion and logic to find the werewolves.',
    },
    tracker: {
        mark: 'T',
        icon: 'T',
        label: 'Tracker',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Learns a small hint about whether a player stirred; Misled or affected players give an unclear trail.',
    },
    medium: {
        mark: 'M',
        icon: 'M',
        label: 'Medium',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Once per game, learns only whether a dead player had a night action — never their exact role.',
    },
    amnesiac: {
        mark: 'A',
        icon: 'A',
        label: 'Amnesiac',
        team: 'Village',
        teamColor: 'text-indigo-300',
        bg: 'bg-indigo-950/60',
        short: 'Believes they are a different Village role and receives plausible false results.',
    },
    alpha_wolf: {
        mark: 'α',
        icon: 'α',
        label: 'Alpha Wolf',
        team: 'Pack',
        teamColor: 'text-red-300',
        bg: 'bg-red-950/60',
        short: 'Knows the Werewolf. Once per game, curses a player so their ability fails that night.',
    },
    venomfang: {
        mark: 'Vf',
        icon: 'Vf',
        label: 'Venomfang',
        team: 'Pack',
        teamColor: 'text-red-300',
        bg: 'bg-red-950/60',
        short: 'Each night poisons a player: ability fails and information may be false tonight and through the next day.',
    },
    brewer: {
        mark: 'Br',
        icon: 'Br',
        label: 'Brewer',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Each night makes a player Drunk: ability fails and information may be false tonight and through the next day.',
    },
    empath: {
        mark: 'E',
        icon: 'E',
        label: 'Empath',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Learns only whether at least one living neighbour carries a shadow — not who or how many.',
    },
    marksman: {
        mark: 'Mk',
        icon: 'Mk',
        label: 'Marksman',
        team: 'Village',
        teamColor: 'text-sky-300',
        bg: 'bg-sky-950/60',
        short: 'Once per game by day, takes a public shot at a player. If they are Pack they die; otherwise nothing happens.',
    },
    wretch: {
        mark: 'Wr',
        icon: 'Wr',
        label: 'Wretch',
        team: 'Village',
        teamColor: 'text-indigo-300',
        bg: 'bg-indigo-950/60',
        short: 'Village-aligned. When you die, the Keeper secretly makes one living player permanently Drunk.',
    },
    outcast: {
        mark: 'O',
        icon: 'O',
        label: 'Outcast',
        team: 'Village',
        teamColor: 'text-indigo-300',
        bg: 'bg-indigo-950/60',
        short: 'Village-aligned, but Seer and Empath register you as Pack-aligned.',
    },
    saint: {
        mark: 'St',
        icon: 'St',
        label: 'Saint',
        team: 'Village',
        teamColor: 'text-indigo-300',
        bg: 'bg-indigo-950/60',
        short: 'Village-aligned. If banished by a day charge while not affected, the Pack wins immediately.',
    },
    tanner: {
        mark: 'T',
        icon: 'T',
        label: 'Tanner',
        team: 'Neutral',
        teamColor: 'text-accent-cyan',
        bg: 'bg-cyan-950/60',
        short: 'Wins alone if eliminated by the village during the day vote. Tries to act suspicious.',
    },
};

const DISPLAY_NAME_TO_ROLE: Record<string, GameRole> = {
    Werewolf: 'werewolf',
    Seer: 'seer',
    Bodyguard: 'bodyguard',
    Hunter: 'hunter',
    Villager: 'villager',
    Tanner: 'tanner',
    Tracker: 'tracker',
    Medium: 'medium',
    Amnesiac: 'amnesiac',
    'Alpha Wolf': 'alpha_wolf',
    Venomfang: 'venomfang',
    Brewer: 'brewer',
    Empath: 'empath',
    Marksman: 'marksman',
    Wretch: 'wretch',
    Outcast: 'outcast',
    Saint: 'saint',
};

export function normalizeRoleKey(role: string): GameRole | null {
    if (role in ROLE_META_BY_ENUM) {
        return role as GameRole;
    }

    return DISPLAY_NAME_TO_ROLE[role] ?? null;
}

export function roleMeta(role: string): RoleMeta | null {
    const key = normalizeRoleKey(role);

    return key ? ROLE_META_BY_ENUM[key] : null;
}

export const ROLE_META = ROLE_META_BY_ENUM;

export type WinnerDisplay = {
    label: string;
    icon: string;
    color: string;
    textColor: string;
    shortLabel: string;
};

export function winnerDisplay(
    winner: GameTeam | string | null,
): WinnerDisplay | null {
    if (!winner) {
        return null;
    }

    if (winner === 'village') {
        return {
            label: 'The Village Wins',
            shortLabel: 'Village wins',
            icon: 'V',
            color: 'bg-sky-950/40',
            textColor: 'text-sky-300',
        };
    }

    if (winner === 'neutral') {
        return {
            label: 'The Tanner Wins',
            shortLabel: 'Tanner wins',
            icon: 'T',
            color: 'bg-yellow-950/40',
            textColor: 'text-yellow-300',
        };
    }

    return {
        label: 'The Werewolves Win',
        shortLabel: 'Werewolves win',
        icon: 'W',
        color: 'bg-red-950/40',
        textColor: 'text-red-300',
    };
}

const ROLE_DISPLAY_ORDER = [
    'werewolf',
    'seer',
    'bodyguard',
    'hunter',
    'tanner',
    'villager',
];

export type RoleEntry = {
    role: string;
    count: number;
    label: string;
    mark: string;
    bg: string;
};

export function roleEntries(
    distribution: Record<string, number> | null | undefined,
): RoleEntry[] {
    return Object.entries(distribution ?? {})
        .map(([role, count]) => {
            const meta = roleMeta(role);
            return {
                role,
                count,
                label:
                    meta?.label ?? role.charAt(0).toUpperCase() + role.slice(1),
                mark: meta?.mark ?? '?',
                bg: meta?.bg ?? 'bg-dark-tertiary',
            };
        })
        .sort((a, b) => {
            const aKey = normalizeRoleKey(a.role) ?? a.role;
            const bKey = normalizeRoleKey(b.role) ?? b.role;
            const aIndex = ROLE_DISPLAY_ORDER.indexOf(aKey);
            const bIndex = ROLE_DISPLAY_ORDER.indexOf(bKey);
            return (
                (aIndex === -1 ? ROLE_DISPLAY_ORDER.length : aIndex) -
                (bIndex === -1 ? ROLE_DISPLAY_ORDER.length : bIndex)
            );
        });
}

export type GameStatusMeta = {
    label: string;
    pill: string;
    dot: string;
};

type StatusTone = 'amber' | 'emerald' | 'slate' | 'red';

const STATUS_TONES: Record<StatusTone, Omit<GameStatusMeta, 'label'>> = {
    amber: {
        pill: 'border-accent-cyan/20 bg-accent-cyan/10 text-accent-cyan',
        dot: 'bg-accent-cyan',
    },
    emerald: {
        pill: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
        dot: 'bg-emerald-400',
    },
    slate: {
        pill: 'border-white/10 bg-white/[0.04] text-gray-400',
        dot: 'bg-gray-500',
    },
    red: {
        pill: 'border-red-400/20 bg-red-400/10 text-red-300',
        dot: 'bg-red-400',
    },
};

function statusMeta(label: string, tone: StatusTone): GameStatusMeta {
    return { label, ...STATUS_TONES[tone] };
}

export function gameStatusMeta(state: {
    isPending: boolean;
    isEnded: boolean;
    hasWinner: boolean;
    isFinished: boolean;
    isAbandoned: boolean;
}): GameStatusMeta {
    if (state.isPending) {
        return statusMeta('Waiting', 'amber');
    }
    if (state.isEnded && !state.hasWinner) {
        return statusMeta('Ended', 'amber');
    }
    if (state.isFinished) {
        return statusMeta('Complete', 'slate');
    }
    if (state.isAbandoned) {
        return statusMeta('Abandoned', 'red');
    }

    return statusMeta('Live', 'emerald');
}

export function gameListStatusMeta(status: string): GameStatusMeta {
    switch (status) {
        case 'pending':
            return statusMeta('Waiting', 'amber');
        case 'running':
            return statusMeta('Live', 'emerald');
        case 'finished':
            return statusMeta('Finished', 'slate');
        case 'failed':
            return statusMeta('Abandoned', 'red');
        default:
            return statusMeta(status, 'slate');
    }
}

export function formatDateTime(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

const INTERNAL_LOG_EVENT_TYPES = new Set([
    'discussion_plan',
    'discussion_pass',
    'discussion_extension',
    'discussion_warning_closing',
    'discussion_warning_final_call',
    'nomination_skip',
    'nomination_block',
    'vote_outcome',
    'hunter_shot_followup_done',
    'dawn_resolution',
]);

export function isVisibleLogEvent(event: {
    type: string;
}): boolean {
    return !INTERNAL_LOG_EVENT_TYPES.has(event.type);
}
