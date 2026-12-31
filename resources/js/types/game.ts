export type GameRole =
    'werewolf' | 'villager' | 'seer' | 'bodyguard' | 'hunter' | 'tanner';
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
    setup_mode: string;
    created_at: string;
};
