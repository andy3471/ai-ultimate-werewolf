package game

import (
	"context"
	"math/rand"
	"sort"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type PlayerSlot struct {
	Name        string                  `json:"name"`
	Controller  models.PlayerController `json:"controller"`
	Provider    string                  `json:"provider"`
	Model       string                  `json:"model"`
	Personality string                  `json:"personality"`
}

type GameSetupOptions struct {
	SettingID       string
	SettingVersion  string
	RulesetVersion  string
	Visibility      string
	ObservationMode string
	KeeperMode      string
	KeeperUserID    *string
	SetupMode       string
}

type GameSetupService struct {
	roles *RoleRegistry
	voice *VoiceService
}

func NewGameSetupService(roles *RoleRegistry, voice *VoiceService) *GameSetupService {
	return &GameSetupService{roles: roles, voice: voice}
}

func (s *GameSetupService) CreatePendingGame(ctx context.Context, user *models.User, slots []PlayerSlot, option ...GameSetupOptions) (*models.Game, error) {
	options := GameSetupOptions{
		SettingID:       "classic",
		SettingVersion:  "1",
		RulesetVersion:  "classic-v1",
		Visibility:      string(models.VisibilityPrivate),
		ObservationMode: string(models.ObservationParticipants),
		KeeperMode:      string(models.KeeperModeHuman),
		SetupMode:       string(models.SetupModeRecommended),
	}
	if len(option) > 0 {
		given := option[0]
		if given.SettingID != "" {
			options.SettingID = given.SettingID
		}
		if given.SettingVersion != "" {
			options.SettingVersion = given.SettingVersion
		}
		if given.RulesetVersion != "" {
			options.RulesetVersion = given.RulesetVersion
		}
		if given.Visibility != "" {
			options.Visibility = given.Visibility
		}
		if given.ObservationMode != "" {
			options.ObservationMode = given.ObservationMode
		}
		if given.KeeperMode != "" {
			options.KeeperMode = given.KeeperMode
		}
		if given.SetupMode != "" {
			options.SetupMode = given.SetupMode
		}
		options.KeeperUserID = given.KeeperUserID
	}
	game := models.Game{
		Name:             models.GenerateGameName(),
		UserID:           user.ID,
		Status:           models.StatusPending,
		Phase:            models.PhaseLobby,
		Round:            0,
		PhaseStep:        0,
		SettingID:        options.SettingID,
		SettingVersion:   options.SettingVersion,
		RulesetVersion:   options.RulesetVersion,
		Visibility:       options.Visibility,
		ObservationMode:  options.ObservationMode,
		KeeperMode:       options.KeeperMode,
		KeeperUserID:     options.KeeperUserID,
		ShareLinkVersion: 1,
		SetupMode:        options.SetupMode,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &game); err != nil {
			return err
		}
		for index, slot := range slots {
			controller := slot.Controller
			if controller == "" {
				controller = models.PlayerControllerHuman
			}
			player := models.Player{
				GameID:      game.ID,
				Name:        slot.Name,
				Controller:  controller,
				Provider:    slot.Provider,
				ModelName:   slot.Model,
				Personality: slot.Personality,
				Order:       index,
				IsAlive:     true,
			}
			if err := model.Create(ctx, &player); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &game, nil
}

func (s *GameSetupService) Start(ctx context.Context, game *models.Game) error {
	if err := refreshGame(ctx, game); err != nil {
		return err
	}
	if game.Status == models.StatusRunning {
		return nil
	}

	players, err := loadPlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	roles := s.DistributeRoles(len(players))
	distribution := s.buildRoleDistribution(roles)

	shuffled := append([]models.GameRole(nil), roles...)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	for index := range players {
		role := shuffled[index]
		players[index].Role = &role
		if err := model.Save(ctx, &players[index]); err != nil {
			return err
		}
	}

	if err := s.voice.AssignVoices(ctx, game); err != nil {
		return err
	}

	game.Status = models.StatusRunning
	game.Round = 1
	game.PhaseStep = 0
	game.Phase = models.PhaseNight
	jsonDistribution := db.NewJSON(distribution)
	game.RoleDistribution = &jsonDistribution
	if err := model.Save(ctx, game); err != nil {
		return err
	}

	return nil
}

func (s *GameSetupService) DistributeRoles(playerCount int) []models.GameRole {
	allRoles := append([]Role(nil), s.roles.All()...)
	sort.SliceStable(allRoles, func(i, j int) bool {
		return allRoles[i].StandardDeckCompositionOrder() < allRoles[j].StandardDeckCompositionOrder()
	})

	roles := make([]models.GameRole, 0, playerCount)
	for _, role := range allRoles {
		copies := role.StandardDeckCopies(playerCount)
		for i := 0; i < copies; i++ {
			roles = append(roles, role.ID())
		}
	}
	villagersNeeded := playerCount - len(roles)
	for i := 0; i < villagersNeeded; i++ {
		roles = append(roles, models.RoleVillager)
	}

	return roles
}

func (s *GameSetupService) buildRoleDistribution(roles []models.GameRole) map[string]int {
	distribution := map[string]int{}
	for _, roleID := range roles {
		distribution[s.roles.mustGet(roleID).Name()]++
	}

	return distribution
}
