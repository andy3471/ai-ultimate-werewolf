package game

import (
	"math"

	"app/models"
)

type Villager struct{ roleBase }

func NewVillager() *Villager            { return &Villager{roleBase{id: models.RoleVillager}} }
func (*Villager) Name() string          { return "Villager" }
func (*Villager) Team() models.GameTeam { return models.RoleVillager.Team() }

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
