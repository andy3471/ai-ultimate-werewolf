import type { GameRole } from './game';

export type HowlEffect = {
    kind: 'drunk' | 'poisoned' | string;
    source_id?: string;
    permanent?: boolean;
    expires_night?: number;
};

export type HowlPlayer = {
    id: string;
    name: string;
    order?: number;
    controller: 'ai' | 'human';
    role?: GameRole;
    perceived_role?: GameRole;
    alive: boolean;
    final_vote_used: boolean;
    charges_used_today: number;
    charged_today?: boolean;
    marksman_used: boolean;
    effects?: HowlEffect[];
};

export type HowlEvent = {
    sequence: number;
    phase: string;
    night: number;
    day: number;
    type: string;
    actor_id?: string;
    target_id?: string;
    message?: string;
    data?: Record<string, unknown>;
};

export type HowlPrompt = {
    player_id: string;
    player_name: string;
    actual_role?: string;
    role: string;
    prompt: string;
    can_skip: boolean;
    target_ids: string[];
};

export type HowlVote = {
    yes: boolean;
    kind: string;
    token_spent: boolean;
};

export type HowlCharge = {
    sequence: number;
    accuser_id: string;
    accused_id: string;
    votes: Record<string, HowlVote>;
    defended: boolean;
};

export type HowlResult = {
    player_id?: string;
    role?: string;
    target_id: string;
    kind: string;
    value: string;
    label: string;
    false?: boolean;
    night: number;
};

export type HowlState = {
    id: string;
    setting_id: string;
    phase: string;
    night: number;
    day: number;
    status: string;
    winner?: string;
    players: HowlPlayer[];
    events: HowlEvent[];
    keeper_events?: HowlEvent[];
    active_charge?: HowlCharge | null;
    banishment_used_today: boolean;
    pending_hunter: boolean;
    pending_hunter_id?: string;
    my_prompt?: HowlPrompt | null;
    current_prompt?: HowlPrompt | null;
    night_prompts?: HowlPrompt[];
    night_prompt_index?: number;
    my_results?: HowlResult[];
    charge_sequence?: number;
    category_counts?: Record<string, number>;
};
