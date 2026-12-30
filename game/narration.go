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
	if s.lastAudioDuration > 0 {
		delay := int(math.Ceil(s.lastAudioDuration)) + 2
		s.lastAudioDuration = 0
		return delay
	}
	s.lastAudioDuration = 0
	if s.voice.IsAvailable(ctx) {
		return 4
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
			_, err := createEvent(ctx, game, string(phase), "narration", nil, nil, map[string]any{"message": narration.Text}, true)
			if err != nil {
				return 0, err
			}
			// ensure audio_url is set on narration event
			if events, err := model.Query[models.GameEvent]().
				WhereEq("game_id", game.ID).
				WhereEq("round", game.Round).
				WhereEq("phase", string(phase)).
				WhereEq("type", "narration").
				OrderByDesc("id").
				First(ctx); err == nil {
				events.AudioURL = &narration.URL
				_ = model.Save(ctx, &events)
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
