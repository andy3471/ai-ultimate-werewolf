package game

import (
	"context"
	"fmt"
	"hash/crc32"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/ai"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/agents"
	"app/models"
)

var openAIVoices = []string{
	"alloy",
	"ash",
	"coral",
	"echo",
	"fable",
	"nova",
	"onyx",
	"sage",
	"shimmer",
	"verse",
}

var elevenLabsVoices = []string{
	"JBFqnCBsd6RMkjVDRZzb",
	"TX3LPaxmHKxFdv7VOQHJ",
	"XB0fDUnXU5powFXDhCwa",
	"Xb7hH8MSUJpSbSDYk0k2",
	"bIHbv24MWmeRgasZH58o",
	"cgSgspJ2msm6clMCkdW9",
	"cjVigY5qzO86Huf0OWal",
	"iP95p4xoKVk53GoZ742B",
	"nPczCjzI2devNBz1zQrb",
	"onwK4e9ZLuTAKqWW03F9",
	"pFZP5JQG7iQjIQuC4Bku",
	"pqHfZKP75CvOlQylNhV4",
}

const (
	narratorVoiceOpenAI = "onyx"
	narratorVoiceEleven = "nPczCjzI2devNBz1zQrb"
	openAISpeechSpeed   = 1.12
)

var narratedPhases = map[string]bool{
	"night":          true,
	"dawn":           true,
	"day_discussion": true,
	"day_voting":     true,
	"game_over":      true,
}

type VoiceService struct {
	roles *RoleRegistry
}

type SpeechResult struct {
	URL      string
	Duration float64
}

type NarrationResult struct {
	Text     string
	URL      string
	Duration float64
}

func NewVoiceService(roles *RoleRegistry) *VoiceService {
	return &VoiceService{roles: roles}
}

func (s *VoiceService) Provider(ctx context.Context) string {
	cfg := config.From(ctx)
	if cfg != nil && cfg.AI.ElevenLabs.APIKey != "" {
		return "eleven"
	}
	if cfg != nil && cfg.AI.OpenAI.APIKey != "" {
		return "openai"
	}

	return ""
}

func (s *VoiceService) IsAvailable(ctx context.Context) bool {
	return s.Provider(ctx) != ""
}

func (s *VoiceService) AssignVoices(ctx context.Context, game *models.Game) error {
	provider := s.Provider(ctx)
	if provider == "" {
		return nil
	}

	voices := openAIVoices
	if provider == "eleven" {
		voices = elevenLabsVoices
	}

	players, err := model.Query[models.Player]().WhereEq("game_id", game.ID).OrderBy("order").Get(ctx)
	if err != nil {
		return err
	}

	used := []string{}
	for index := range players {
		player := &players[index]
		if player.IsHuman() {
			continue
		}
		hash := crc32.ChecksumIEEE([]byte(player.Name))
		preferredIndex := int(hash % uint32(len(voices)))
		voiceID := ""
		for i := 0; i < len(voices); i++ {
			candidateIndex := (preferredIndex + i) % len(voices)
			candidate := voices[candidateIndex]
			if !slices.Contains(used, candidate) {
				voiceID = candidate
				break
			}
		}
		if voiceID == "" {
			voiceID = voices[preferredIndex]
		}
		used = append(used, voiceID)
		voice := provider + ":" + voiceID
		player.Voice = &voice
		if err := model.Save(ctx, player); err != nil {
			return err
		}
	}

	return nil
}

func (s *VoiceService) GenerateSpeech(ctx context.Context, player *models.Player, text, eventID string) (*SpeechResult, error) {
	if !s.IsAvailable(ctx) || player.Voice == nil || *player.Voice == "" || strings.TrimSpace(text) == "" {
		return nil, nil
	}

	parts := strings.SplitN(*player.Voice, ":", 2)
	if len(parts) < 2 {
		return nil, nil
	}
	provider, voiceID := parts[0], parts[1]

	request := ai.Audio(text).
		Voice(voiceID).
		Provider(ai.Provider(provider)).
		Instructions(playerSpeechInstructions(player.Personality))
	if provider == "openai" {
		request = request.ProviderOption("openai", "speed", openAISpeechSpeed)
	}
	audio, err := request.Run(ctx)
	if err != nil {
		slog.WarnContext(ctx, "tts generation failed", "player_id", player.ID, "voice", *player.Voice, "error", err)
		return nil, nil
	}

	directory := fmt.Sprintf("audio/game-%s", player.GameID)
	url, duration, err := s.storeGeneratedAudio(ctx, audio, directory, eventID+".mp3")
	if err != nil {
		slog.WarnContext(ctx, "tts storage failed", "player_id", player.ID, "error", err)
		return nil, nil
	}

	return &SpeechResult{URL: url, Duration: duration}, nil
}

func playerSpeechInstructions(personality string) string {
	return "Speak naturally like a real person in a tense tabletop game conversation. " +
		"Use a lively conversational pace, natural emphasis, and subtle emotion. " +
		"Avoid a flat robotic announcer voice. Personality: " + strings.TrimSpace(personality)
}

func (s *VoiceService) storeGeneratedAudio(ctx context.Context, audio *ai.AudioResponse, directory, filename string) (string, float64, error) {
	path, err := audio.StoreAs(ctx, directory, filename, ai.Disk("public"))
	if err != nil {
		return "", 0, err
	}
	url, err := storage.Use("public").URL(ctx, path)
	if err != nil {
		return "", 0, err
	}

	return url, s.getAudioDuration(ctx, audio.Bytes, audio.Extension()), nil
}

func (s *VoiceService) getAudioDuration(ctx context.Context, audioBytes []byte, extension string) float64 {
	pattern := "werewolf-audio-*"
	if extension != "" {
		pattern += "." + extension
	}
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return 0
	}
	filePath := file.Name()
	defer os.Remove(filePath)
	if _, err := file.Write(audioBytes); err != nil {
		_ = file.Close()
		return 0
	}
	if err := file.Close(); err != nil {
		return 0
	}

	output, err := exec.CommandContext(ctx, "ffprobe", "-v", "quiet", "-show_entries", "format=duration", "-of", "csv=p=0", filePath).Output()
	if err != nil {
		return 0
	}
	duration, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil || duration <= 0 {
		return 0
	}

	return duration
}

func (s *VoiceService) ShouldNarrate(ctx context.Context, phase string) bool {
	return s.IsAvailable(ctx) && narratedPhases[phase]
}

func (s *VoiceService) GenerateNarrationSpeech(ctx context.Context, game *models.Game, text, filename string) (*SpeechResult, error) {
	if !s.IsAvailable(ctx) || strings.TrimSpace(text) == "" {
		return nil, nil
	}
	provider := s.Provider(ctx)
	voiceID := narratorVoiceOpenAI
	if provider == "eleven" {
		voiceID = narratorVoiceEleven
	}
	audio, err := ai.Audio(text).
		Voice(voiceID).
		Provider(ai.Provider(provider)).
		Instructions("Speak in a deep, dramatic narrator voice for a campy werewolf tabletop game. Atmospheric and clear, with natural conversational pacing.").
		ProviderOption("openai", "speed", 1.06).
		Run(ctx)
	if err != nil {
		return nil, err
	}
	directory := fmt.Sprintf("audio/game-%s", game.ID)
	url, duration, err := s.storeGeneratedAudio(ctx, audio, directory, filename)
	if err != nil {
		return nil, err
	}
	return &SpeechResult{URL: url, Duration: duration}, nil
}

func (s *VoiceService) Narrate(ctx context.Context, game *models.Game, phase models.GamePhase) (*NarrationResult, error) {
	if !s.ShouldNarrate(ctx, string(phase)) {
		return nil, nil
	}

	narrationText, err := s.generateNarrationText(ctx, game, phase)
	if err != nil {
		slog.WarnContext(ctx, "narrator generation failed", "game_id", game.ID, "phase", phase, "error", err)
		return nil, nil
	}
	if narrationText == "" {
		return nil, nil
	}

	provider := s.Provider(ctx)
	voiceID := narratorVoiceOpenAI
	if provider == "eleven" {
		voiceID = narratorVoiceEleven
	}

	audio, err := ai.Audio(narrationText).
		Voice(voiceID).
		Provider(ai.Provider(provider)).
		Instructions("Speak in a deep, dramatic narrator voice. Atmospheric and commanding, with natural conversational pacing rather than a slow drawl.").
		ProviderOption("openai", "speed", 1.06).
		Run(ctx)
	if err != nil {
		slog.WarnContext(ctx, "narrator tts failed", "game_id", game.ID, "phase", phase, "error", err)
		return nil, nil
	}

	directory := fmt.Sprintf("audio/game-%s", game.ID)
	filename := fmt.Sprintf("narrator-%d-%s.mp3", game.Round, phase)
	url, duration, err := s.storeGeneratedAudio(ctx, audio, directory, filename)
	if err != nil {
		slog.WarnContext(ctx, "narrator storage failed", "game_id", game.ID, "error", err)
		return nil, nil
	}

	return &NarrationResult{Text: narrationText, URL: url, Duration: duration}, nil
}

func (s *VoiceService) generateNarrationText(ctx context.Context, game *models.Game, phase models.GamePhase) (string, error) {
	aliveCount, err := model.Query[models.Player]().WhereEq("game_id", game.ID).WhereEq("is_alive", true).Count(ctx)
	if err != nil {
		return "", err
	}

	contextText, err := s.buildNarrationContext(ctx, game, string(phase), game.Round, aliveCount)
	if err != nil {
		return "", err
	}

	text, err := agents.Narration(ctx, contextText)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(text), nil
}

func (s *VoiceService) buildNarrationContext(ctx context.Context, game *models.Game, phase string, round, aliveCount int) (string, error) {
	recent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("is_public", true).
		With("actor", "target").
		OrderByDesc("id").
		Limit(10).
		Get(ctx)
	if err != nil {
		return "", err
	}
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	firstWhere := func(eventType string) *models.GameEvent {
		for i := range recent {
			if recent[i].Type == eventType {
				return &recent[i]
			}
		}
		return nil
	}

	parts := []string{}
	switch phase {
	case "night":
		if round == 1 {
			playerCount, _ := model.Query[models.Player]().WhereEq("game_id", game.ID).Count(ctx)
			parts = append(parts, fmt.Sprintf("Announce: It is Night 1. %d players have gathered in the village.", playerCount))
			parts = append(parts, "The village falls asleep. Somewhere in the darkness, the werewolves stir.")
			parts = append(parts, "IMPORTANT: Do NOT list or name any players. Do NOT name or hint at who the werewolves are.")
		} else {
			parts = append(parts, fmt.Sprintf("Announce: Night %d begins. %d players remain.", round, aliveCount))
			if dayEvent := firstWhere("elimination"); dayEvent != nil {
				parts = append(parts, "Earlier today: "+stringData(dayEvent.Values(), "message"))
			}
			if noElim := firstWhere("no_elimination"); noElim != nil {
				parts = append(parts, "Earlier today: "+stringData(noElim.Values(), "message"))
			}
			parts = append(parts, "The werewolves must now choose their next victim.")
			parts = append(parts, "IMPORTANT: Do NOT name or hint at who the werewolves are.")
		}
	case "dawn":
		parts = append(parts, fmt.Sprintf("Announce: Dawn breaks on Day %d.", round))
		death := firstWhere("death")
		save := firstWhere("bodyguard_save")
		noDeath := firstWhere("no_death")
		if death != nil {
			targetName := "someone"
			if death.Target != nil {
				targetName = death.Target.Name
			}
			parts = append(parts, fmt.Sprintf("%s was killed by the werewolves during the night.", targetName))
			if role := stringData(death.Values(), "role_revealed"); role != "" {
				parts = append(parts, fmt.Sprintf("Their role is revealed: they were the %s.", role))
			}
			parts = append(parts, fmt.Sprintf("%d players remain.", aliveCount))
		} else if save != nil {
			parts = append(parts, "No one was killed last night — the bodyguard successfully protected the werewolves' target!")
		} else if noDeath != nil {
			if round == 1 {
				parts = append(parts, "It is the first morning. The village gathers to begin discussion.")
			} else {
				parts = append(parts, "No one was killed during the night.")
			}
		}
		if hunter := firstWhere("hunter_shot"); hunter != nil {
			shooterName := "The Hunter"
			if hunter.Actor != nil {
				shooterName = hunter.Actor.Name
			}
			shotTargetName := "someone"
			if hunter.Target != nil {
				shotTargetName = hunter.Target.Name
			}
			parts = append(parts, fmt.Sprintf("%s was the Hunter — with their dying breath, they shot and killed %s!", shooterName, shotTargetName))
		}
	case "day_discussion":
		parts = append(parts, fmt.Sprintf("Announce: Day %d discussion begins. %d players remain.", round, aliveCount))
		if round == 1 {
			parts = append(parts, "The village gathers for the first time. Everyone must introduce themselves and share their suspicions.")
		} else if death := firstWhere("death"); death != nil {
			targetName := "someone"
			if death.Target != nil {
				targetName = death.Target.Name
			}
			parts = append(parts, fmt.Sprintf("After the loss of %s, the village must figure out who the werewolves are.", targetName))
		} else {
			parts = append(parts, "The village must discuss and try to identify the werewolves among them.")
		}
	case "day_voting":
		parts = append(parts, "Announce: It's time to vote.")
		parts = append(parts, "Discussion has ended. Each player will now nominate someone for elimination, then the village will hold a trial.")
	case "game_over":
		parts = append(parts, "Announce: The game is over!")
		if gameEnd := firstWhere("game_end"); gameEnd != nil {
			parts = append(parts, stringData(gameEnd.Values(), "message"))
		}
		if game.Winner != nil {
			switch *game.Winner {
			case models.TeamVillage:
				parts = append(parts, "The village has won — all werewolves have been eliminated!")
			case models.TeamWerewolves:
				parts = append(parts, "The werewolves have won — they outnumber the villagers!")
			case models.TeamNeutral:
				addendum := ""
				for _, role := range s.roles.All() {
					if message := role.GameOverVoiceWinnerAddendum(*game.Winner); message != nil {
						addendum = *message
						break
					}
				}
				if addendum == "" {
					addendum = "A neutral player has won."
				}
				parts = append(parts, addendum)
			}
		}
		survivors, err := model.Query[models.Player]().
			WhereEq("game_id", game.ID).
			WhereEq("is_alive", true).
			OrderBy("order").
			Pluck[string](ctx, "name")
		if err != nil {
			return "", err
		}
		if len(survivors) > 0 {
			parts = append(parts, fmt.Sprintf("Survivors: %s.", strings.Join(survivors, ", ")))
		}
	}

	return strings.Join(parts, " "), nil
}
