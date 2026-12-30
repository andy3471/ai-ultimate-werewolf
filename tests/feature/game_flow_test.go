package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/model"

	"app/agents"
	"app/database/factories"
	"app/game"
	"app/models"
	"app/tests"
)

func TestFullGamePlaysToCompletion(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game)
	user := client.Create(factories.User)
	gameModel.UserID = user.ID
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleBodyguard, models.RoleHunter, models.RoleVillager}
	for i, role := range roles {
		createPlayer(client, gameModel, role, i)
	}

	currentNominationTarget := func() int {
		event, err := model.Query[models.GameEvent]().
			WhereEq("game_id", gameModel.ID).
			WhereEq("round", gameModel.Round).
			WhereEq("type", "nomination_result").
			OrderByDesc("id").
			First(client.Context())
		if err != nil || event.TargetPlayerID == nil {
			return 1
		}
		player, err := model.Query[models.Player]().WhereEq("id", *event.TargetPlayerID).First(client.Context())
		if err != nil {
			return 1
		}
		return player.Order + 1
	}

	fake := aitest.New(client).PreventStrayPrompts()
	fake.RespondFunc(func(req aitest.RecordedRequest) (aitest.Reply, error) {
		switch req.Agent {
		case "discussion":
			return aitest.Structured(agents.DiscussionResult{
				Thinking:          "strategy",
				Message:           "I think player 2 is suspicious, they are a werewolf.",
				AddressedPlayerID: 0,
				WantsToSpeak:      true,
			}), nil
		case "night-action":
			return aitest.Structured(agents.NightActionResult{
				Thinking:        "choose target",
				TargetID:        1,
				PublicReasoning: "gut feeling",
			}), nil
		case "vote":
			prompt := req.LastUserText()
			target := 1
			if strings.Contains(prompt, "second") || strings.Contains(prompt, "fate") || strings.Contains(strings.ToLower(prompt), "trial") {
				target = currentNominationTarget()
			}
			return aitest.Structured(agents.VoteResult{
				Thinking:        "vote logic",
				TargetID:        target,
				PublicReasoning: "they seem guilty",
			}), nil
		default:
			return aitest.Text(fmt.Sprintf("narrator for %s", req.Agent)), nil
		}
	})

	engine := game.NewEngine()
	if err := engine.StartGame(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}

	for steps := 0; steps < 400; steps++ {
		client.Refresh(&gameModel)
		if gameModel.Phase == models.PhaseGameOver || gameModel.Status == models.StatusFinished {
			break
		}
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatalf("step %d: %v", steps, err)
		}
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseGameOver || gameModel.Status != models.StatusFinished {
		t.Fatalf("game did not finish: phase=%s status=%s round=%d step=%d", gameModel.Phase, gameModel.Status, gameModel.Round, gameModel.PhaseStep)
	}
	if gameModel.Winner == nil {
		t.Fatal("expected a winner")
	}
	endEvent, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "game_end").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := endEvent.Values()["winner"]; !ok {
		t.Fatal("game_end missing winner")
	}
}
