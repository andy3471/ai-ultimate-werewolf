package game

import (
	"context"
	"log/slog"
	"math"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type NarrationAudioService struct {
	voice             *VoiceService
	lastAudioDuration float64
}

func NewNarrationAudioService(voice *VoiceService) *NarrationAudioService {
	return &NarrationAudioService{voice: voice}
}

func (s *NarrationAudioService) GenerateAndAttachAudio(ctx context.Context, eventModel *models.GameEvent, player *models.Player, text string) error {
	s.lastAudioDuration = 0
	result, err := s.voice.GenerateSpeech(ctx, player, text, eventModel.ID)
	if err != nil {
		return err
	}
	if result != nil {
		eventModel.AudioURL = &result.URL
		if err := model.Save(ctx, eventModel); err != nil {
			return err
		}
		s.lastAudioDuration = result.Duration
	}

	return nil
}

func (s *NarrationAudioService) ConsumeWaitDelaySeconds(ctx context.Context) int {
	duration := s.lastAudioDuration
	s.lastAudioDuration = 0
	if duration > 0 {
		const generationLeadSeconds = 4
		return max(1, int(math.Ceil(duration))-generationLeadSeconds)
	}
	if s.voice.IsAvailable(ctx) {
		return 2
	}

	return 1
}

func (s *NarrationAudioService) BroadcastPhaseChange(ctx context.Context, game *models.Game, narrate bool) (int, error) {
	if err := refreshGame(ctx, game); err != nil {
		return 0, err
	}
	phase := game.Phase
	var narrationText *string
	var narrationAudioURL *string
	delaySeconds := 0

	if narrate {
		narration, err := s.voice.Narrate(ctx, game, phase)
		if err != nil {
			slog.WarnContext(ctx, "phase narration failed", "error", err)
		}
		if narration != nil {
			narrationText = &narration.Text
			narrationAudioURL = &narration.URL
			narrationEvent, err := createEvent(ctx, game, string(phase), "narration", nil, nil, map[string]any{"message": narration.Text}, true)
			if err != nil {
				return 0, err
			}
			narrationEvent.AudioURL = &narration.URL
			if err := model.Save(ctx, narrationEvent); err != nil {
				return 0, err
			}
			s.lastAudioDuration = narration.Duration
			delaySeconds += s.ConsumeWaitDelaySeconds(ctx)
		}
	}

	if err := event.Dispatch(ctx, events.GamePhaseChanged{
		GameID:            game.ID,
		Phase:             string(phase),
		Round:             game.Round,
		Description:       phase.Description(),
		Narration:         narrationText,
		NarrationAudioURL: narrationAudioURL,
	}); err != nil {
		slog.WarnContext(ctx, "phase broadcast failed", "error", err)
	}

	return delaySeconds, nil
}

func (s *NarrationAudioService) GenerateAndBroadcastNarration(ctx context.Context, game *models.Game) (int, error) {
	if err := refreshGame(ctx, game); err != nil {
		return 0, err
	}
	phase := game.Phase
	narration, err := s.voice.Narrate(ctx, game, phase)
	if err != nil {
		return 0, err
	}
	if narration == nil {
		return 0, nil
	}

	eventModel, err := createEvent(ctx, game, string(phase), "narration", nil, nil, map[string]any{"message": narration.Text}, true)
	if err != nil {
		return 0, err
	}
	eventModel.AudioURL = &narration.URL
	if err := model.Save(ctx, eventModel); err != nil {
		return 0, err
	}

	if err := event.Dispatch(ctx, events.GamePhaseChanged{
		GameID:            game.ID,
		Phase:             string(phase),
		Round:             game.Round,
		Description:       phase.Description(),
		Narration:         &narration.Text,
		NarrationAudioURL: &narration.URL,
	}); err != nil {
		slog.WarnContext(ctx, "phase broadcast failed", "error", err)
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		slog.WarnContext(ctx, "player acted broadcast failed", "error", err)
	}

	s.lastAudioDuration = narration.Duration

	return s.ConsumeWaitDelaySeconds(ctx), nil
}
