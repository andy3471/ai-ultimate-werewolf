package game

import (
	"fmt"

	"app/models"
)

type Tanner struct{ roleBase }

func NewTanner() *Tanner              { return &Tanner{roleBase{id: models.RoleTanner}} }
func (*Tanner) Name() string          { return "Tanner" }
func (*Tanner) Team() models.GameTeam { return models.RoleTanner.Team() }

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
