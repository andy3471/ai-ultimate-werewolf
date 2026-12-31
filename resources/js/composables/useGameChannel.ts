import type { Channel } from 'laravel-echo';
import { onMounted, onUnmounted, ref } from 'vue';
import type { GameEventData } from '@/types';

export interface PhaseChangedEvent {
    gameId: string;
    phase: string;
    round: number;
    description: string;
    narration: string | null;
    narration_audio_url: string | null;
}

export interface PlayerActedEvent {
    gameId: string;
    event: GameEventData;
}

export interface PlayerEliminatedEvent {
    gameId: string;
    event: GameEventData;
    playerId: string;
    role: string;
}

export interface GameEndedEvent {
    gameId: string;
    winner: string;
    message: string;
}

export interface UseGameChannelOptions {
    onEvent?: (event: GameEventData) => void;
    onPhaseChanged?: (data: PhaseChangedEvent) => void;
}

export function useGameChannel(
    gameId: string,
    options: UseGameChannelOptions = {},
) {
    const currentPhase = ref<string>('');
    const currentRound = ref<number>(0);
    const phaseDescription = ref<string>('');
    const narration = ref<string | null>(null);
    const events = ref<GameEventData[]>([]);
    const eliminatedPlayerIds = ref<Set<string>>(new Set());
    const revealedRoles = ref<Map<string, string>>(new Map());
    const winner = ref<string | null>(null);
    const winnerMessage = ref<string>('');
    const ended = ref(false);
    const isConnected = ref(false);
    const narrating = ref(false);

    let channel: Channel | null = null;

    function connect() {
        if (!window.Echo) {
            return;
        }

        const gameChannel = window.Echo.channel(`game.${gameId}`);
        channel = gameChannel;

        gameChannel.listen('.phase.changed', (data: PhaseChangedEvent) => {
            currentPhase.value = data.phase;
            currentRound.value = data.round;
            phaseDescription.value = data.description;
            narration.value = data.narration;
            narrating.value = Boolean(data.narration || data.narration_audio_url);
            options.onPhaseChanged?.(data);
        });

        gameChannel.listen('.player.acted', (data: PlayerActedEvent) => {
            if (!data.event.is_public) {
                return;
            }
            narrating.value = false;
            events.value.push(data.event);
            options.onEvent?.(data.event);
        });

        gameChannel.listen(
            '.player.eliminated',
            (data: PlayerEliminatedEvent) => {
                narrating.value = false;
                events.value.push(data.event);
                eliminatedPlayerIds.value.add(data.playerId);
                revealedRoles.value.set(data.playerId, data.role);
                options.onEvent?.(data.event);
            },
        );

        gameChannel.listen('.game.ended', (data: GameEndedEvent) => {
            ended.value = true;
            if (data.winner) {
                winner.value = data.winner;
            }
            winnerMessage.value = data.message;
        });

        isConnected.value = true;
    }

    function disconnect() {
        if (channel && window.Echo) {
            window.Echo.leave(`game.${gameId}`);
            channel = null;
        }
        isConnected.value = false;
    }

    onMounted(connect);
    onUnmounted(disconnect);

    return {
        currentPhase,
        currentRound,
        phaseDescription,
        narration,
        events,
        eliminatedPlayerIds,
        revealedRoles,
        winner,
        winnerMessage,
        ended,
        isConnected,
        narrating,
    };
}
