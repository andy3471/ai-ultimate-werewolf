import type { HowlState } from './howl';

export type GameRole =
    | 'werewolf'
    | 'villager'
    | 'seer'
    | 'bodyguard'
    | 'hunter'
    | 'tanner'
    | 'tracker'
    | 'medium'
    | 'amnesiac'
    | 'alpha_wolf'
    | 'venomfang'
    | 'brewer'
    | 'empath'
    | 'marksman'
    | 'wretch'
    | 'outcast'
    | 'saint';
export type GameTeam = 'village' | 'werewolves' | 'neutral';
export type GameEventType =
    | 'werewolf_kill'
    | 'seer_investigate'
    | 'bodyguard_protect'
    | 'bodyguard_save'
    | 'discussion'
    | 'dying_speech'
    | 'nomination'
    | 'nomination_result'
    | 'nomination_second'
    | 'nomination_block'
    | 'defense_speech'
    | 'vote'
    | 'vote_outcome'
    | 'vote_tally'
    | 'vote_tie'
    | 'no_elimination'
    | 'death'
    | 'elimination'
    | 'hunter_shot'
    | 'hunter_shot_followup_done'
    | 'narration'
    | 'no_death'
    | 'game_end'
    | 'error';

export type PlayerData = {
    id: string;
    name: string;
    controller: 'ai' | 'human';
    provider: string;
    model: string;
    role: GameRole | null;
    is_alive: boolean;
    personality: string;
    order: number;
    user_id: string | null;
    ready_at: string | null;
    marksman_used?: boolean;
    effects?: {
        kind: string;
        source_id?: string;
        permanent?: boolean;
        expires_night?: number;
    }[];
};

export type GameEventData = {
    id: string;
    round: number;
    phase: string;
    type: string;
    actor_player_id: string | null;
    target_player_id: string | null;
    message: string | null;
    thinking: string | null;
    public_reasoning: string | null;
    is_public: boolean;
    created_at: string;
    audio_url: string | null;
    data: Record<string, string | number | boolean | null> | null;
};

export type GameData = {
    id: string;
    name: string;
    reference: string;
    userId: string;
    status: string;
    phase: string;
    round: number;
    winner: GameTeam | null;
    role_distribution: Record<string, number> | null;
    players: PlayerData[];
    events: GameEventData[];
    viewer_player_id: string | null;
    setting_id: string;
    visibility: string;
    observation_mode: string;
    keeper_mode: string;
    keeper_user_id: string | null;
    auto_fill_ai: boolean;
    howl_state?: HowlState | null;
    created_at: string;
};

export type SettingRole = {
    id: string;
    name: string;
    team: 'village' | 'pack';
    category: string;
    summary: string;
    ability: string;
    provenance: string;
};

export type SettingData = {
    id: string;
    name: string;
    monster: string;
    summary: string;
    min_players: number;
    max_players: number;
    roles: SettingRole[];
};
