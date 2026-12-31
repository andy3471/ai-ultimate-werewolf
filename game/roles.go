package game

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

type VillageWinOutcome struct {
	Team             models.GameTeam
	Message          string
	BroadcastMessage string
}

type RoleExecutionContext struct {
	Ctx    context.Context
	Game   *models.Game
	Engine *Engine
	Actor  *models.Player
}

type Role interface {
	ID() models.GameRole
	Name() string
	Team() models.GameTeam
	BaseInstructions() string
	RulesPrompt() string
	SecretKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error)
	HasNightAction() bool
	NightActionPipelineOrder() (int, bool)
	NightActionPrompt() string
	DescribeNightResult(ctx context.Context, actor, target *models.Player, game *models.Game) (string, bool)
	MaxPerGame() int
	OnNightAction(ctx context.Context, execution *RoleExecutionContext) error
	SkipNightPhase(game *models.Game) bool
	NightActors(ctx context.Context, game *models.Game) ([]models.Player, error)
	ResolveNightPhase(ctx context.Context, game *models.Game) error
	RequiresAllActorsBeforeResolve() bool
	OnElimination(ctx context.Context, game *models.Game, eliminated *models.Player, engine *Engine) error
	VillageEliminationWinOutcome(game *models.Game, eliminated *models.Player) *VillageWinOutcome
	PendingEliminationFollowUp(ctx context.Context, game *models.Game, eliminated *models.Player) (bool, error)
	ReadNightResolutionContribution(ctx context.Context, game *models.Game, round int) (map[string]*string, error)
	StandardDeckCopies(playerCount int) int
	StandardDeckCompositionOrder() int
	GameOverVoiceWinnerAddendum(winner models.GameTeam) *string
}

type roleBase struct {
	id models.GameRole
}

func (r roleBase) ID() models.GameRole { return r.id }
func (r roleBase) RulesPrompt() string { return "" }
func (r roleBase) SecretKnowledge(context.Context, *models.Game, *models.Player) (string, error) {
	return "", nil
}
func (r roleBase) HasNightAction() bool                  { return false }
func (r roleBase) NightActionPipelineOrder() (int, bool) { return 0, false }
func (r roleBase) NightActionPrompt() string             { return "" }
func (r roleBase) DescribeNightResult(context.Context, *models.Player, *models.Player, *models.Game) (string, bool) {
	return "", false
}
func (r roleBase) MaxPerGame() int                                            { return 1 }
func (r roleBase) OnNightAction(context.Context, *RoleExecutionContext) error { return nil }
func (r roleBase) SkipNightPhase(*models.Game) bool                           { return false }
func (r roleBase) NightActors(ctx context.Context, game *models.Game) ([]models.Player, error) {
	players, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("is_alive", true).
		WhereEq("role", string(r.id)).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return players, nil
}
func (r roleBase) ResolveNightPhase(context.Context, *models.Game) error { return nil }
func (r roleBase) RequiresAllActorsBeforeResolve() bool                  { return false }
func (r roleBase) OnElimination(context.Context, *models.Game, *models.Player, *Engine) error {
	return nil
}
func (r roleBase) VillageEliminationWinOutcome(*models.Game, *models.Player) *VillageWinOutcome {
	return nil
}
func (r roleBase) PendingEliminationFollowUp(context.Context, *models.Game, *models.Player) (bool, error) {
	return false, nil
}
func (r roleBase) ReadNightResolutionContribution(context.Context, *models.Game, int) (map[string]*string, error) {
	return map[string]*string{}, nil
}
func (r roleBase) StandardDeckCopies(int) int                          { return 0 }
func (r roleBase) StandardDeckCompositionOrder() int                   { return 100 }
func (r roleBase) GameOverVoiceWinnerAddendum(models.GameTeam) *string { return nil }

type RoleRegistry struct {
	roles map[models.GameRole]Role
	order []models.GameRole
}

func NewRoleRegistry() *RoleRegistry {
	registry := &RoleRegistry{roles: map[models.GameRole]Role{}}
	registry.Register(NewWerewolf())
	registry.Register(NewVillager())
	registry.Register(NewSeer())
	registry.Register(NewBodyguard())
	registry.Register(NewHunter())
	registry.Register(NewTanner())
	return registry
}

func (r *RoleRegistry) Register(role Role) {
	if _, exists := r.roles[role.ID()]; !exists {
		r.order = append(r.order, role.ID())
	}
	r.roles[role.ID()] = role
}

func (r *RoleRegistry) Get(role models.GameRole) (Role, error) {
	if found, ok := r.roles[role]; ok {
		return found, nil
	}

	return nil, fmt.Errorf("role [%s] is not registered", role)
}

func (r *RoleRegistry) All() []Role {
	roles := make([]Role, 0, len(r.order))
	for _, id := range r.order {
		roles = append(roles, r.roles[id])
	}

	return roles
}

func (r *RoleRegistry) mustGet(role models.GameRole) Role {
	found, err := r.Get(role)
	if err != nil {
		panic(err)
	}

	return found
}

type agentsNightResult struct {
	Thinking        string
	TargetID        int
	PublicReasoning string
}

type nightActionOptions struct {
	actionPrompt   string
	userPrompt     string
	eventType      string
	contextSuffix  string
	excludeActor   bool
	adjustTargetID func(*string) (*string, error)
	buildExtraData func(*string, *models.Player, agentsNightResult) (map[string]any, error)
}

func targetIDValue(id *string) any {
	if id == nil {
		return nil
	}

	return *id
}
