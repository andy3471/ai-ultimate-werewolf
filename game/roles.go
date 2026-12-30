package game

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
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

type Werewolf struct{ roleBase }

func NewWerewolf() *Werewolf                            { return &Werewolf{roleBase{id: models.RoleWerewolf}} }
func (*Werewolf) Name() string                          { return "Werewolf" }
func (*Werewolf) Team() models.GameTeam                 { return models.TeamWerewolves }
func (*Werewolf) HasNightAction() bool                  { return true }
func (*Werewolf) NightActionPipelineOrder() (int, bool) { return 10, true }
func (*Werewolf) RequiresAllActorsBeforeResolve() bool  { return true }
func (*Werewolf) MaxPerGame() int                       { return 2 }
func (*Werewolf) NightActionPrompt() string {
	return `IMPORTANT RULE: On Round/Night 1, werewolves do NOT kill anyone. The first werewolf kill starts on Round/Night 2.
You are a Werewolf. It is night time and you must choose a player to kill.
You know who the other werewolves are — coordinate with them to eliminate villagers strategically.
Choose a player who you think is dangerous to your team (e.g., the Seer or Doctor).
You cannot target another werewolf or yourself.`
}
func (*Werewolf) BaseInstructions() string {
	return `You are a Werewolf in a game of Ultimate Werewolf. Your goal is to eliminate all villagers without being discovered.
IMPORTANT RULE: There is NO werewolf kill on Night 1. Werewolf kills begin on Night 2.
During the day, you must blend in with the villagers and deflect suspicion away from yourself and your fellow werewolves.
You can accuse others, defend yourself, and try to manipulate nominations and votes to eliminate villagers.
At night, you and your fellow werewolves coordinate to choose a victim to eliminate.
Remember: if the villagers discover you, they will nominate and vote to eliminate you.
The village uses a nomination → trial → vote system. Players nominate suspects, the most-nominated goes on trial, and a majority vote is needed to eliminate.`
}
func (*Werewolf) RulesPrompt() string {
	return "Werewolf (Werewolves team): Knows fellow werewolves. On Night 1 there is no kill. From Night 2 onward, werewolves choose a victim each night. Wins when werewolves equal or outnumber the village."
}
func (*Werewolf) SecretKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	fellowWolves, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("role", string(models.RoleWerewolf)).
		WhereNe("id", player.ID).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return "", err
	}
	if len(fellowWolves) == 0 {
		return "", nil
	}

	wolfList := make([]string, 0, len(fellowWolves))
	for _, werewolf := range fellowWolves {
		wolfList = append(wolfList, fmt.Sprintf("[%d] %s", werewolf.Order+1, werewolf.Name))
	}

	return fmt.Sprintf("## Secret Knowledge\nYour fellow werewolf(s): %s. Coordinate to eliminate villagers without being discovered.", strings.Join(wolfList, ", ")), nil
}
func (*Werewolf) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt: execution.Engine.Roles.mustGet(models.RoleWerewolf).NightActionPrompt(),
		userPrompt:   "Choose your target for tonight.",
		eventType:    "werewolf_kill",
		excludeActor: true,
	})
}
func (*Werewolf) SkipNightPhase(game *models.Game) bool { return game.Round == 1 }
func (*Werewolf) ResolveNightPhase(ctx context.Context, game *models.Game) error {
	events, err := phaseEvents(ctx, game, "werewolf_kill")
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}

	counts := map[string]int{}
	order := []string{}
	for _, event := range events {
		if event.TargetPlayerID == nil {
			continue
		}
		id := *event.TargetPlayerID
		if counts[id] == 0 {
			order = append(order, id)
		}
		counts[id]++
	}
	if len(order) == 0 {
		return nil
	}
	finalTarget := order[0]
	for _, id := range order {
		if counts[id] > counts[finalTarget] {
			finalTarget = id
		}
	}

	_, err = model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "werewolf_kill").
		Update(ctx, map[string]any{"target_player_id": finalTarget})

	return err
}
func (*Werewolf) ReadNightResolutionContribution(ctx context.Context, game *models.Game, round int) (map[string]*string, error) {
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", round).
		WhereEq("type", "werewolf_kill").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return map[string]*string{"kill_target": nil}, nil
		}
		return nil, err
	}

	return map[string]*string{"kill_target": event.TargetPlayerID}, nil
}
func (*Werewolf) StandardDeckCopies(playerCount int) int {
	switch {
	case playerCount <= 6:
		return 1
	case playerCount <= 11:
		return 2
	default:
		return 3
	}
}
func (*Werewolf) StandardDeckCompositionOrder() int { return 10 }

type Villager struct{ roleBase }

func NewVillager() *Villager            { return &Villager{roleBase{id: models.RoleVillager}} }
func (*Villager) Name() string          { return "Villager" }
func (*Villager) Team() models.GameTeam { return models.TeamVillage }
func (*Villager) BaseInstructions() string {
	return `You are a Villager in a game of Ultimate Werewolf. Your goal is to identify and eliminate the werewolves.
You have no special abilities, but you can use logic, observation, and social deduction during the day phase.
Pay attention to who is acting suspiciously, who is deflecting accusations, and who seems to know too much.
The village uses a nomination → trial → vote system. Nominate suspicious players, and vote wisely during trials.
Eliminating a werewolf brings you closer to victory.`
}
func (*Villager) RulesPrompt() string {
	return "Villager (Village team): No special night ability. Uses discussion, nominations, and trial voting to identify and eliminate werewolves. Wins when all werewolves are eliminated."
}
func (*Villager) MaxPerGame() int                   { return math.MaxInt }
func (*Villager) StandardDeckCompositionOrder() int { return 900 }

type Seer struct{ roleBase }

func NewSeer() *Seer                                { return &Seer{roleBase{id: models.RoleSeer}} }
func (*Seer) Name() string                          { return "Seer" }
func (*Seer) Team() models.GameTeam                 { return models.TeamVillage }
func (*Seer) HasNightAction() bool                  { return true }
func (*Seer) NightActionPipelineOrder() (int, bool) { return 20, true }
func (*Seer) NightActionPrompt() string {
	return `You are the Seer. It is night time and you may investigate one player to learn their true allegiance.
Choose a player you are suspicious of. You will learn whether they are a Werewolf or a Villager (aligned with the village).
Use this information wisely during the day — but be careful about revealing yourself, or the werewolves will target you.
Important: Do NOT infer role from model/provider/name metadata. Those are not game signals.
If evidence is weak (especially on night 1), make an uncertainty-aware pick rather than overconfident certainty.`
}
func (*Seer) BaseInstructions() string {
	return `You are the Seer in a game of Ultimate Werewolf. Your goal is to identify the werewolves and help the village eliminate them.
Each night, you can investigate one player to learn their true allegiance (Werewolf or Village).
During the day, you must decide how to use this information. You can share it openly, hint at it subtly,
or keep it secret to avoid being targeted by the werewolves. Balance information sharing with self-preservation.
The village uses a nomination → trial → vote system. Help guide nominations toward confirmed werewolves.
Never treat a player's model name, provider name, or formatting style as evidence of role alignment.`
}
func (*Seer) RulesPrompt() string {
	return "Seer (Village team): Investigates one player each night and learns whether they are Werewolves-aligned or Village-aligned. Wins when all werewolves are eliminated."
}
func (*Seer) DescribeNightResult(ctx context.Context, actor, target *models.Player, game *models.Game) (string, bool) {
	role, err := NewRoleRegistry().Get(*target.Role)
	if err != nil {
		return "", false
	}
	alignment := "Village"
	if role.Team() == models.TeamWerewolves {
		alignment = "Werewolves"
	}

	return fmt.Sprintf("%s is aligned with the %s.", target.Name, alignment), true
}
func (*Seer) SecretKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("actor_player_id", player.ID).
		WhereEq("type", "seer_investigate").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return "", err
	}
	if len(events) == 0 {
		return "", nil
	}

	lines := []string{"## Your Investigation Results"}
	for _, event := range events {
		result := stringData(event.Values(), "result")
		if result == "" {
			result = "Unknown"
		}
		lines = append(lines, fmt.Sprintf("- Round %d: %s", event.Round, result))
	}

	return strings.Join(lines, "\n"), nil
}
func (*Seer) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt: execution.Engine.Roles.mustGet(models.RoleSeer).NightActionPrompt(),
		userPrompt:   "Choose a player to investigate.",
		eventType:    "seer_investigate",
		excludeActor: true,
		buildExtraData: func(targetID *string, actor *models.Player, result agentsNightResult) (map[string]any, error) {
			var target *models.Player
			if targetID != nil {
				found, err := findPlayer(ctx, *targetID)
				if err == nil {
					target = found
				}
			}
			investigationResult := "The investigation revealed nothing."
			if target != nil && target.Role != nil {
				role := execution.Engine.Roles.mustGet(*target.Role)
				alignment := "Village"
				if role.Team() == models.TeamWerewolves {
					alignment = "Werewolves"
				}
				investigationResult = fmt.Sprintf("%s is aligned with the %s.", target.Name, alignment)
			}
			return map[string]any{
				"result":              investigationResult,
				"requested_target_id": result.TargetID,
				"resolved_target_id":  targetIDValue(targetID),
			}, nil
		},
	})
}
func (*Seer) StandardDeckCopies(int) int        { return 1 }
func (*Seer) StandardDeckCompositionOrder() int { return 20 }

type Bodyguard struct{ roleBase }

func NewBodyguard() *Bodyguard                           { return &Bodyguard{roleBase{id: models.RoleBodyguard}} }
func (*Bodyguard) Name() string                          { return "Bodyguard" }
func (*Bodyguard) Team() models.GameTeam                 { return models.TeamVillage }
func (*Bodyguard) HasNightAction() bool                  { return true }
func (*Bodyguard) NightActionPipelineOrder() (int, bool) { return 30, true }
func (*Bodyguard) NightActionPrompt() string {
	return `You are the Bodyguard. It is night time and you may protect one player from being killed by the werewolves.
Choose a player you think the werewolves might target. If the werewolves target the player you protect, they will survive.
You may also choose to protect yourself.
IMPORTANT: You CANNOT protect the same player two nights in a row. If you protected someone last night, you must choose a different player tonight.`
}
func (*Bodyguard) BaseInstructions() string {
	return `You are the Bodyguard in a game of Ultimate Werewolf. Your goal is to protect villagers from werewolf attacks.
Each night, you can choose one player to protect. If the werewolves target that player, they will survive.
CRITICAL RULE: You cannot protect the same player two consecutive nights. You must switch your protection each night.
During the day, be careful about revealing your role — if the werewolves know who you are, they may try to eliminate you.
Use your protection wisely: protect players who seem valuable to the village (like a suspected Seer).`
}
func (*Bodyguard) RulesPrompt() string {
	return "Bodyguard (Village team): Protects one player each night from werewolf kill. Cannot protect the same player on consecutive nights (self-protection allowed). Wins when all werewolves are eliminated."
}
func (*Bodyguard) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	bodyguard := execution.Actor
	if bodyguard == nil {
		return nil
	}

	lastProfiles, err := model.Query[models.GameEvent]().
		WhereEq("game_id", execution.Game.ID).
		WhereEq("type", "bodyguard_protect").
		WhereEq("actor_player_id", bodyguard.ID).
		WhereEq("round", execution.Game.Round-1).
		OrderBy("id").
		First(ctx)
	var lastProtectedID *string
	if err == nil {
		lastProtectedID = lastProfiles.TargetPlayerID
	} else if !isNotFound(err) {
		return err
	}

	contextSuffix := ""
	lastProtectedName := ""
	if lastProtectedID != nil {
		lastPlayer, findErr := findPlayer(ctx, *lastProtectedID)
		if findErr == nil {
			lastProtectedName = lastPlayer.Name
		} else {
			lastProtectedName = "Unknown"
		}
		contextSuffix = fmt.Sprintf("\n\n## Bodyguard Restriction\nYou protected **%s** (ID: %s) last night. You CANNOT protect them again tonight. You must choose a different player.", lastProtectedName, *lastProtectedID)
	}

	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt:  execution.Engine.Roles.mustGet(models.RoleBodyguard).NightActionPrompt(),
		userPrompt:    "Choose a player to protect tonight.",
		eventType:     "bodyguard_protect",
		contextSuffix: contextSuffix,
		excludeActor:  false,
		adjustTargetID: func(targetID *string) (*string, error) {
			if targetID != nil && lastProtectedID != nil && *targetID == *lastProtectedID {
				fallback, err := model.Query[models.Player]().
					WhereEq("game_id", execution.Game.ID).
					WhereEq("is_alive", true).
					WhereNe("id", *lastProtectedID).
					InRandomOrder().
					First(ctx)
				if err != nil {
					return nil, nil
				}
				return &fallback.ID, nil
			}
			return targetID, nil
		},
	})
}
func (*Bodyguard) SkipNightPhase(game *models.Game) bool { return game.Round == 1 }
func (*Bodyguard) ReadNightResolutionContribution(ctx context.Context, game *models.Game, round int) (map[string]*string, error) {
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", round).
		WhereEq("type", "bodyguard_protect").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return map[string]*string{"protect_target": nil}, nil
		}
		return nil, err
	}

	return map[string]*string{"protect_target": event.TargetPlayerID}, nil
}
func (*Bodyguard) StandardDeckCopies(int) int        { return 1 }
func (*Bodyguard) StandardDeckCompositionOrder() int { return 30 }

type Hunter struct{ roleBase }

func NewHunter() *Hunter              { return &Hunter{roleBase{id: models.RoleHunter}} }
func (*Hunter) Name() string          { return "Hunter" }
func (*Hunter) Team() models.GameTeam { return models.TeamVillage }
func (*Hunter) BaseInstructions() string {
	return `You are the Hunter in a game of Ultimate Werewolf. You are on the Village team.
Your goal is to identify and eliminate the werewolves through discussion and voting.

**Your special ability:** When you are eliminated (whether by werewolf attack at night or
by village vote during the day), you get to take one other player down with you.
You will choose someone to "shoot" with your dying action.

Strategy tips:
- Pay close attention to who seems suspicious — if you die, your revenge shot is powerful.
- You can reveal you are the Hunter to deter werewolves from targeting you (risky but effective).
- If you are on trial, reminding people you will shoot someone if eliminated can be persuasive.
- Your shot should ideally target someone you believe is a werewolf.
- The village uses a nomination → trial → vote system. Participate actively in discussions.`
}
func (*Hunter) RulesPrompt() string {
	return "Hunter (Village team): If eliminated (day or night), immediately shoots one player, eliminating them as well. Wins when all werewolves are eliminated."
}
func (*Hunter) PendingEliminationFollowUp(ctx context.Context, game *models.Game, eliminated *models.Player) (bool, error) {
	exists, err := hasEvent(ctx, game.ID, game.Round, string(game.Phase), "hunter_shot")
	if err != nil {
		return false, err
	}

	return !exists, nil
}
func (*Hunter) StandardDeckCopies(int) int        { return 1 }
func (*Hunter) StandardDeckCompositionOrder() int { return 40 }
func (*Hunter) OnElimination(ctx context.Context, game *models.Game, eliminated *models.Player, engine *Engine) error {
	contextText, err := engine.Context.BuildForPlayer(ctx, game, eliminated)
	if err != nil {
		return err
	}
	contextText += "\n\n## HUNTER'S REVENGE\nYou have been eliminated, but as the Hunter, you get to take one player down with you! Choose wisely — target who you believe is a werewolf."

	role := engine.Roles.mustGet(models.RoleHunter)
	result, err := executeNightActionAgent(ctx, role, eliminated, contextText, "You are the Hunter. Choose one alive player to shoot with your dying action. Pick who you believe is a werewolf.", "Choose a player to take down with you.")
	if err != nil {
		slog.WarnContext(ctx, "failed to process hunter revenge", "player_id", eliminated.ID, "error", err)
		return nil
	}

	targetID, err := engine.ResolveTargetID(ctx, game, result.TargetID, &eliminated.ID)
	if err != nil {
		return err
	}
	var target *models.Player
	if targetID != nil {
		target, err = findPlayer(ctx, *targetID)
		if err != nil {
			target = nil
		}
	}
	if target != nil && target.IsAlive {
		target.IsAlive = false
		if err := model.Save(ctx, target); err != nil {
			return err
		}
		roleValue := ""
		if target.Role != nil {
			roleValue = string(*target.Role)
		}
		hunterMessage := fmt.Sprintf("%s was the Hunter and shoots %s with their dying breath! %s was a %s.", eliminated.Name, target.Name, target.Name, roleValue)
		gameEvent, err := createEvent(ctx, game, string(game.Phase), "hunter_shot", &eliminated.ID, &target.ID, map[string]any{
			"thinking":         result.Thinking,
			"public_reasoning": result.PublicReasoning,
			"message":          hunterMessage,
			"role_revealed":    roleValue,
		}, true)
		if err != nil {
			return err
		}
		if err := engine.Narration.GenerateAndAttachAudio(ctx, gameEvent, eliminated, hunterMessage); err != nil {
			return err
		}
		if refreshed, err := loadEvent(ctx, gameEvent.ID); err == nil {
			gameEvent = refreshed
		}
		if err := event.Dispatch(ctx, events.PlayerEliminated{
			GameID:   game.ID,
			Event:    gameEvent.ToData(),
			PlayerID: target.ID,
			Role:     roleValue,
		}); err != nil {
			slog.WarnContext(ctx, "broadcast player eliminated failed", "error", err)
		}
		engine.AddDelaySeconds(engine.Narration.ConsumeWaitDelaySeconds(ctx))
	}

	return nil
}

type Tanner struct{ roleBase }

func NewTanner() *Tanner              { return &Tanner{roleBase{id: models.RoleTanner}} }
func (*Tanner) Name() string          { return "Tanner" }
func (*Tanner) Team() models.GameTeam { return models.TeamNeutral }
func (*Tanner) BaseInstructions() string {
	return `You are the Tanner in a game of Ultimate Werewolf. You are on NO team — you play for yourself.

**Your win condition:** You WIN if you get eliminated (by village vote during the day).
If you are killed by werewolves at night, you do NOT win.
If the game ends without you being eliminated by the village, you LOSE.

Strategy tips:
- You WANT the village to vote to eliminate you, but you can't be too obvious about it.
- Act slightly suspicious — but not so suspicious that people think you're a werewolf (they
  might skip voting for you if they think a werewolf is more important to catch first).
- Don't act like a Tanner. Act like a bad werewolf — fumble your cover story, make small
  contradictions, seem nervous when accused.
- If the village catches on that you're the Tanner, they will avoid eliminating you, so
  subtlety is key.
- You don't care if village or werewolves win — you only care about getting voted out.
- The village uses a nomination → trial → vote system. Getting nominated is step one.`
}
func (*Tanner) RulesPrompt() string {
	return "Tanner (Neutral team): Wins only if eliminated by village vote during the day. If killed at night or still alive when another team wins, Tanner loses."
}
func (*Tanner) VillageEliminationWinOutcome(game *models.Game, eliminated *models.Player) *VillageWinOutcome {
	return &VillageWinOutcome{
		Team:             models.TeamNeutral,
		Message:          fmt.Sprintf("%s was the Tanner and WANTED to be eliminated! The Tanner wins!", eliminated.Name),
		BroadcastMessage: fmt.Sprintf("%s was the Tanner and wins!", eliminated.Name),
	}
}
func (*Tanner) GameOverVoiceWinnerAddendum(winner models.GameTeam) *string {
	if winner == models.TeamNeutral {
		message := "The Tanner wins — they tricked the village into eliminating them!"
		return &message
	}

	return nil
}
func (*Tanner) StandardDeckCopies(playerCount int) int {
	if playerCount >= 7 {
		return 1
	}

	return 0
}
func (*Tanner) StandardDeckCompositionOrder() int { return 50 }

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
