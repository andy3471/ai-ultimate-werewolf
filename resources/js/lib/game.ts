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
    return providerColors[provider] ?? 'text-slate-500';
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
        bg: 'from-dark-tertiary to-dark-primary',
        description: 'Waiting for game to start...',
    },
    night: {
        label: 'Night',
        mark: 'Night',
        bg: 'from-slate-950 to-dark-primary',
        description: 'Night actions are in progress.',
    },
    dawn: {
        label: 'Dawn',
        mark: 'Dawn',
        bg: 'from-amber-950/80 to-dark-primary',
        description: 'Night actions are resolved.',
    },
    day_discussion: {
        label: 'Discussion',
        mark: 'Day',
        bg: 'from-sky-950/70 to-dark-primary',
        description: 'Players discuss in turn; nominations start after.',
    },
    day_voting: {
        label: 'Voting',
        mark: 'Vote',
        bg: 'from-red-950/70 to-dark-primary',
        description: 'Nominations, second, defense, then trial vote.',
    },
    dusk: {
        label: 'Dusk',
        mark: 'Dusk',
        bg: 'from-orange-950/70 to-dark-primary',
        description: 'Trial resolved; night may follow.',
    },
    game_over: {
        label: 'Game Over',
        mark: 'End',
        bg: 'from-dark-tertiary to-dark-primary',
        description: 'The game has ended.',
    },
};

export function phaseMeta(phase: string): PhaseMeta {
    return (
        PHASE_META[phase] ?? {
            label: phase,
            mark: '?',
            bg: 'from-dark-tertiary to-dark-primary',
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
        team: 'Werewolf',
        teamColor: 'text-red-400',
        bg: 'bg-red-950/60',
        short: "Wakes each night to choose a victim with the pack. On Night 1, werewolves only learn each other's identities.",
    },
    seer: {
        mark: 'S',
        icon: 'S',
        label: 'Seer',
        team: 'Village',
        teamColor: 'text-sky-400',
        bg: 'bg-sky-950/60',
        short: 'Investigates one player each night to learn if they are a werewolf.',
    },
    bodyguard: {
        mark: 'B',
        icon: 'B',
        label: 'Bodyguard',
        team: 'Village',
        teamColor: 'text-emerald-400',
        bg: 'bg-emerald-950/60',
        short: 'Protects one player each night from werewolf attack. Cannot guard the same player twice in a row.',
    },
    hunter: {
        mark: 'H',
        icon: 'H',
        label: 'Hunter',
        team: 'Village',
        teamColor: 'text-amber-400',
        bg: 'bg-amber-950/60',
        short: 'When eliminated (day or night), takes one other player down with them.',
    },
    villager: {
        mark: 'V',
        icon: 'V',
        label: 'Villager',
        team: 'Village',
        teamColor: 'text-accent-blue',
        bg: 'bg-blue-950/60',
        short: 'No special ability. Uses discussion and logic to find the werewolves.',
    },
    tanner: {
        mark: 'T',
        icon: 'T',
        label: 'Tanner',
        team: 'Neutral',
        teamColor: 'text-accent-yellow',
        bg: 'bg-yellow-950/60',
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
        };
    }

    if (winner === 'neutral') {
        return {
            label: 'The Tanner Wins',
            shortLabel: 'Tanner wins',
            icon: 'T',
            color: 'bg-yellow-950/40',
        };
    }

    return {
        label: 'The Werewolves Win',
        shortLabel: 'Werewolves win',
        icon: 'W',
        color: 'bg-red-950/40',
    };
}
