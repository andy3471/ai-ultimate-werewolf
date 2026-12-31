package table

import (
	"context"
	"fmt"
	"strings"

	"app/settings"
)

type Vote struct {
	Yes        bool   `json:"yes"`
	Kind       string `json:"kind"`
	TokenSpent bool   `json:"token_spent"`
}

type Charge struct {
	Sequence  int             `json:"sequence"`
	AccuserID string          `json:"accuser_id"`
	AccusedID string          `json:"accused_id"`
	Votes     map[string]Vote `json:"votes"`
	Defended  bool            `json:"defended"`
}

type ChargeResult struct {
	Sequence        int           `json:"sequence"`
	AccuserID       string        `json:"accuser_id"`
	AccusedID       string        `json:"accused_id"`
	Yes             int           `json:"yes"`
	No              int           `json:"no"`
	Required        int           `json:"required"`
	Passed          bool          `json:"passed"`
	PendingHunterID string        `json:"pending_hunter_id,omitempty"`
	Winner          settings.Team `json:"winner,omitempty"`
	GameOver        bool          `json:"game_over"`
}

func (g *Game) StartDay(ctx context.Context) error {
	if g.Phase != PhaseDawn {
		return fmt.Errorf("day can only start after dawn")
	}
	if g.PendingHunterID != "" {
		return fmt.Errorf("the dying shot is still pending")
	}
	if g.Status == StatusFinished {
		return fmt.Errorf("the game is already over")
	}

	g.Phase = PhaseDay
	g.Day = g.Night
	g.ActiveCharge = nil
	g.BanishmentUsedToday = false
	g.chargeSequence = 0
	for _, player := range g.Players {
		player.ChargesUsedToday = 0
		player.ChargedToday = false
	}
	g.addEvent("day_started", "", "", fmt.Sprintf("Day %d begins.", g.Day), nil)
	return nil
}

func (g *Game) EndDay(ctx context.Context) error {
	if g.Phase != PhaseDay && g.Phase != PhaseDusk {
		return fmt.Errorf("day can only end during day or dusk")
	}
	if g.ActiveCharge != nil {
		return fmt.Errorf("resolve the open charge before ending the day")
	}
	if g.PendingHunterID != "" {
		return fmt.Errorf("resolve the dying shot before ending the day")
	}
	if g.Status == StatusFinished {
		return fmt.Errorf("the game is already over")
	}

	g.Phase = PhaseNight
	g.Night++
	g.ActiveCharge = nil
	g.BanishmentUsedToday = false
	g.addEvent("night_started", "", "", fmt.Sprintf("Night %d falls.", g.Night), nil)
	g.beginNight()
	return nil
}

func (g *Game) Speak(playerID, text string) error {
	return g.SpeakTo(playerID, text, "")
}

func (g *Game) SpeakTo(playerID, text, addressedPlayerID string) error {
	if g.Phase != PhaseDay && g.Phase != PhaseDusk {
		return fmt.Errorf("players can only speak during the day")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	message := strings.TrimSpace(text)
	if message == "" {
		return fmt.Errorf("speech cannot be empty")
	}
	if len([]rune(message)) > 1000 {
		return fmt.Errorf("speech must be under 1000 characters")
	}

	data := map[string]any{"alive": player.Alive}
	if g.ActiveCharge != nil {
		data["charge_sequence"] = g.ActiveCharge.Sequence
	}
	if addressedPlayerID != "" {
		data["addressed_player_id"] = addressedPlayerID
	}
	g.addEvent("discussion", player.ID, "", message, data)
	return nil
}

func (g *Game) Reply(playerID, text string, replyTo int) error {
	return g.ReplyTo(playerID, text, replyTo, "")
}

func (g *Game) ReplyTo(playerID, text string, replyTo int, addressedPlayerID string) error {
	if g.Phase != PhaseDay && g.Phase != PhaseDusk {
		return fmt.Errorf("players can only speak during the day")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	message := strings.TrimSpace(text)
	if message == "" {
		return fmt.Errorf("speech cannot be empty")
	}
	if len([]rune(message)) > 1000 {
		return fmt.Errorf("speech must be under 1000 characters")
	}
	data := map[string]any{"alive": player.Alive, "reply_to_sequence": replyTo}
	if g.ActiveCharge != nil {
		data["charge_sequence"] = g.ActiveCharge.Sequence
	}
	if addressedPlayerID != "" {
		data["addressed_player_id"] = addressedPlayerID
	}
	g.addEvent("discussion", player.ID, "", message, data)
	return nil
}

func (g *Game) SkipReply(playerID string, replyTo int) error {
	if g.Phase != PhaseDay && g.Phase != PhaseDusk {
		return fmt.Errorf("players can only pass during the day")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	data := map[string]any{"alive": player.Alive, "reply_to_sequence": replyTo}
	if g.ActiveCharge != nil {
		data["charge_sequence"] = g.ActiveCharge.Sequence
	}
	g.addEvent("discussion_pass", player.ID, "", "", data)
	return nil
}

func (g *Game) SkipDiscussion(playerID string) error {
	if g.Phase != PhaseDay && g.Phase != PhaseDusk {
		return fmt.Errorf("players can only pass during the day")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	data := map[string]any{"alive": player.Alive}
	if g.ActiveCharge != nil {
		data["charge_sequence"] = g.ActiveCharge.Sequence
	}
	g.addEvent("discussion_pass", player.ID, "", "", data)
	return nil
}

func (g *Game) OpenCharge(ctx context.Context, accuserID, accusedID string) error {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return fmt.Errorf("charges can only be made during the day")
	}
	if g.ActiveCharge != nil {
		return fmt.Errorf("a charge is already open")
	}
	if g.BanishmentUsedToday {
		return fmt.Errorf("someone has already been banished today")
	}
	if g.PendingHunterID != "" {
		return fmt.Errorf("resolve the dying shot before another charge")
	}
	accuser, err := g.requirePlayer(accuserID)
	if err != nil {
		return err
	}
	accused, err := g.requirePlayer(accusedID)
	if err != nil {
		return err
	}
	if !accuser.Alive {
		return fmt.Errorf("dead players cannot make a charge")
	}
	if !accused.Alive {
		return fmt.Errorf("dead players cannot be charged")
	}
	if accuser.ID == accused.ID {
		return fmt.Errorf("a player cannot charge themselves")
	}
	if accuser.ChargesUsedToday > 0 {
		return fmt.Errorf("%s has already made a charge today", accuser.Name)
	}
	if accused.ChargedToday {
		return fmt.Errorf("%s has already been charged today", accused.Name)
	}

	accuser.ChargesUsedToday++
	accused.ChargedToday = true
	g.chargeSequence++
	g.ActiveCharge = &Charge{
		Sequence:  g.chargeSequence,
		AccuserID: accuser.ID,
		AccusedID: accused.ID,
		Votes:     map[string]Vote{},
	}
	g.addEvent("charge_opened", accuser.ID, accused.ID, fmt.Sprintf("%s charged %s.", accuser.Name, accused.Name), map[string]any{
		"sequence": g.chargeSequence,
	})
	return nil
}

func (g *Game) DefendCharge(ctx context.Context, playerID, text string) error {
	return g.DefendChargeTo(ctx, playerID, text, "")
}

func (g *Game) DefendChargeTo(ctx context.Context, playerID, text, addressedPlayerID string) error {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return fmt.Errorf("defense is only allowed during the day")
	}
	if g.ActiveCharge == nil {
		return fmt.Errorf("there is no open charge to defend")
	}
	if g.ActiveCharge.Defended {
		return fmt.Errorf("the accused has already defended themselves")
	}
	if g.ActiveCharge.AccusedID != playerID {
		return fmt.Errorf("only the accused can give a defense")
	}
	accused, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	message := strings.TrimSpace(text)
	if message == "" {
		return fmt.Errorf("defense cannot be empty")
	}
	if len([]rune(message)) > 1000 {
		return fmt.Errorf("defense must be under 1000 characters")
	}
	g.ActiveCharge.Defended = true
	data := map[string]any{
		"sequence": g.ActiveCharge.Sequence,
	}
	if addressedPlayerID != "" {
		data["addressed_player_id"] = addressedPlayerID
	}
	g.addEvent("defense", accused.ID, g.ActiveCharge.AccuserID, message, data)
	return nil
}

func (g *Game) PassDefense(playerID string) error {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return fmt.Errorf("defense is only allowed during the day")
	}
	if g.ActiveCharge == nil {
		return fmt.Errorf("there is no open charge to defend")
	}
	if g.ActiveCharge.Defended {
		return fmt.Errorf("the accused has already responded")
	}
	if g.ActiveCharge.AccusedID != playerID {
		return fmt.Errorf("only the accused can respond to the charge")
	}
	accused, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	g.ActiveCharge.Defended = true
	g.addEvent("defense_pass", accused.ID, g.ActiveCharge.AccuserID, fmt.Sprintf("%s declined to defend themselves.", accused.Name), map[string]any{
		"sequence": g.ActiveCharge.Sequence,
	})
	return nil
}

func (g *Game) CastVote(ctx context.Context, voterID string, yes bool) error {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return fmt.Errorf("votes can only be cast during the day")
	}
	if g.ActiveCharge == nil {
		return fmt.Errorf("there is no open charge to vote on")
	}
	if !g.ActiveCharge.Defended {
		accused, err := g.requirePlayer(g.ActiveCharge.AccusedID)
		if err == nil {
			return fmt.Errorf("wait for %s to defend themselves before voting", accused.Name)
		}
		return fmt.Errorf("wait for the accused to defend themselves before voting")
	}
	voter, err := g.requirePlayer(voterID)
	if err != nil {
		return err
	}
	if _, voted := g.ActiveCharge.Votes[voter.ID]; voted {
		return fmt.Errorf("%s has already voted on this charge", voter.Name)
	}

	vote := Vote{Yes: yes, Kind: "living"}
	if !voter.Alive {
		if voter.FinalVoteUsed {
			return fmt.Errorf("%s has already used their final vote", voter.Name)
		}
		voter.FinalVoteUsed = true
		vote.Kind = "final"
		vote.TokenSpent = true
	}
	g.ActiveCharge.Votes[voter.ID] = vote

	choice := "no"
	if yes {
		choice = "yes"
	}
	g.addEvent("vote_cast", voter.ID, g.ActiveCharge.AccusedID, fmt.Sprintf("%s voted %s.", voter.Name, choice), map[string]any{
		"vote": choice,
	})
	return nil
}

func (g *Game) ResolveCharge(ctx context.Context) (ChargeResult, error) {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return ChargeResult{}, fmt.Errorf("charges can only be resolved during the day")
	}
	if g.ActiveCharge == nil {
		return ChargeResult{}, fmt.Errorf("there is no open charge to resolve")
	}
	if !g.ActiveCharge.Defended {
		return ChargeResult{}, fmt.Errorf("wait for the accused to defend themselves before resolving the charge")
	}

	charge := g.ActiveCharge
	g.ActiveCharge = nil
	living := len(g.alivePlayers())
	required := living/2 + 1
	yes := 0
	no := 0
	for _, vote := range charge.Votes {
		if vote.Yes {
			yes++
		} else {
			no++
		}
	}
	passed := yes >= required
	accused, err := g.requirePlayer(charge.AccusedID)
	if err != nil {
		return ChargeResult{}, err
	}
	g.addEvent("charge_result", charge.AccuserID, accused.ID, fmt.Sprintf("Charge on %s: %d yes, %d no (needed %d).", accused.Name, yes, no, required), map[string]any{
		"sequence": charge.Sequence,
		"yes":      yes,
		"no":       no,
		"required": required,
		"passed":   passed,
	})

	result := ChargeResult{
		Sequence:  charge.Sequence,
		AccuserID: charge.AccuserID,
		AccusedID: accused.ID,
		Yes:       yes,
		No:        no,
		Required:  required,
		Passed:    passed,
	}
	if !passed {
		result.Winner = g.Winner
		result.GameOver = g.Status == StatusFinished
		return result, nil
	}

	accused.Alive = false
	g.BanishmentUsedToday = true
	g.Phase = PhaseDusk
	g.addEvent("banishment", "", accused.ID, fmt.Sprintf("%s was banished.", accused.Name), nil)
	g.applyWretchCurse(accused)
	result.PendingHunterID = ""
	switch {
	case accused.Role == settings.RoleHunter && len(g.alivePlayers()) > 0:
		g.PendingHunterID = accused.ID
		result.PendingHunterID = accused.ID
	case accused.Role == settings.RoleSaint && !g.playerHasActiveEffect(accused):
		g.addEvent("saint_banished", "", accused.ID, fmt.Sprintf("%s was the Saint. The Pack wins.", accused.Name), nil)
		g.finish(settings.TeamPack, "The Saint was banished. The Pack wins.")
	default:
		g.checkWin()
	}
	result.Winner = g.Winner
	result.GameOver = g.Status == StatusFinished
	return result, nil
}

func (g *Game) ResolveHunterShot(ctx context.Context, targetID string) error {
	if g.PendingHunterID == "" {
		return fmt.Errorf("there is no pending dying shot")
	}
	if g.Phase != PhaseDawn && g.Phase != PhaseDusk && g.Phase != PhaseDay {
		return fmt.Errorf("a dying shot can only be resolved during dawn, day or dusk")
	}
	target, err := g.requirePlayer(targetID)
	if err != nil {
		return err
	}
	if !target.Alive {
		return fmt.Errorf("the dying shot must target a living player")
	}
	if target.ID == g.PendingHunterID {
		return fmt.Errorf("the dying shot cannot target the dead shooter")
	}

	hunterID := g.PendingHunterID
	g.PendingHunterID = ""
	target.Alive = false
	g.addKeeperEvent("keeper_action", hunterID, target.ID, fmt.Sprintf("The dying shot struck %s.", target.Name), map[string]any{"role": string(settings.RoleHunter)})
	g.addEvent("dying_shot", hunterID, target.ID, fmt.Sprintf("%s was struck down by a dying shot.", target.Name), nil)
	g.applyWretchCurse(target)
	g.checkWin()
	return nil
}

func (g *Game) MarksmanShot(ctx context.Context, playerID, targetID string) error {
	if g.Status != StatusRunning || g.Phase != PhaseDay {
		return fmt.Errorf("the marksman can only shoot during the day")
	}
	if g.PendingHunterID != "" {
		return fmt.Errorf("resolve the dying shot before another shot")
	}
	actor, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	if actor.Role != settings.RoleMarksman {
		return fmt.Errorf("%s is not the Marksman", actor.Name)
	}
	if !actor.Alive {
		return fmt.Errorf("dead players cannot shoot")
	}
	if actor.MarksmanUsed {
		return fmt.Errorf("%s has already used their shot", actor.Name)
	}
	target, err := g.requirePlayer(targetID)
	if err != nil {
		return err
	}
	if !target.Alive {
		return fmt.Errorf("the shot must target a living player")
	}
	if target.ID == actor.ID {
		return fmt.Errorf("the Marksman cannot shoot themselves")
	}
	actor.MarksmanUsed = true
	if g.playerHasActiveEffect(actor) {
		g.addEvent("marksman_shot", actor.ID, target.ID, fmt.Sprintf("%s took a shot at %s — nothing happened.", actor.Name, target.Name), map[string]any{"hit": false, "blocked": true})
		return nil
	}
	if g.teamFor(target.Role) == settings.TeamPack {
		target.Alive = false
		g.addEvent("marksman_shot", actor.ID, target.ID, fmt.Sprintf("%s struck down %s with a once-per-game shot.", actor.Name, target.Name), map[string]any{"hit": true})
		g.applyWretchCurse(target)
		if target.Role == settings.RoleHunter && len(g.alivePlayers()) > 0 {
			g.PendingHunterID = target.ID
		} else {
			g.checkWin()
		}
		return nil
	}
	g.addEvent("marksman_shot", actor.ID, target.ID, fmt.Sprintf("%s took a shot at %s — nothing happened.", actor.Name, target.Name), map[string]any{"hit": false})
	return nil
}

func (g *Game) KeeperSpeak(text string) error {
	if g.Status == StatusFinished {
		return fmt.Errorf("the game has ended")
	}
	message := strings.TrimSpace(text)
	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}
	if len([]rune(message)) > 1000 {
		return fmt.Errorf("message must be under 1000 characters")
	}
	g.addEvent("keeper_say", "", "", message, map[string]any{"from": "keeper"})
	return nil
}
