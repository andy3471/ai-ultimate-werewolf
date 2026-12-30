package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/agents"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestRunGameBootstrapsAndDispatchesPhaseRunner(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game)
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleBodyguard, models.RoleHunter, models.RoleVillager}
	for i, role := range roles {
		createPlayer(client, gameModel, role, i)
	}
	queued := queuetest.New(client)

	client.Attempt(jobs.RunGame{GameID: gameModel.ID}).AssertSucceeded()
	client.Refresh(&gameModel)
	if gameModel.Status != models.StatusRunning || gameModel.Phase != models.PhaseNight || gameModel.Round != 1 || gameModel.PhaseStep != 0 {
		t.Fatalf("game state = status:%s phase:%s round:%d step:%d", gameModel.Status, gameModel.Phase, gameModel.Round, gameModel.PhaseStep)
	}
	if gameModel.RoleDistribution == nil || len(gameModel.RoleDistribution.V) == 0 {
		t.Fatal("expected role distribution")
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunCurrentPhase]) bool {
		return job.Job.GameID == gameModel.ID &&
			job.Job.ExpectedRound == 1 &&
			job.Job.ExpectedPhase == string(models.PhaseNight) &&
			job.Job.ExpectedPhaseStep == 0
	})
}

func TestRunCurrentPhaseDelayAndStaleNoop(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDusk
		g.Round = 2
		g.PhaseStep = 0
	})
	createPlayer(client, gameModel, models.RoleWerewolf, 0)
	createPlayer(client, gameModel, models.RoleVillager, 1)
	createPlayer(client, gameModel, models.RoleVillager, 2)
	queued := queuetest.New(client)

	client.Attempt(jobs.RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     2,
		ExpectedPhase:     string(models.PhaseDusk),
		ExpectedPhaseStep: 0,
	}).AssertSucceeded()

	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseNight || gameModel.Round != 3 || gameModel.PhaseStep != 0 {
		t.Fatalf("game state = phase:%s round:%d step:%d", gameModel.Phase, gameModel.Round, gameModel.PhaseStep)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunCurrentPhase]) bool {
		return job.Job.GameID == gameModel.ID &&
			job.Job.ExpectedRound == 3 &&
			job.Job.ExpectedPhase == string(models.PhaseNight) &&
			job.Job.ExpectedPhaseStep == 0 &&
			job.Delay == 2*time.Second
	})

}

func TestRunCurrentPhasePausesWithoutViewerAndResumes(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"GAME_AUTO_PAUSE": "true"}))
	user := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDusk
		g.Round = 2
		g.PhaseStep = 0
	})
	createPlayer(client, gameModel, models.RoleWerewolf, 0)
	createPlayer(client, gameModel, models.RoleVillager, 1)
	createPlayer(client, gameModel, models.RoleVillager, 2)
	queued := queuetest.New(client)

	client.Attempt(jobs.RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     2,
		ExpectedPhase:     string(models.PhaseDusk),
		ExpectedPhaseStep: 0,
	}).AssertSucceeded()

	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDusk || gameModel.Round != 2 {
		t.Fatalf("paused game advanced: phase:%s round:%d", gameModel.Phase, gameModel.Round)
	}
	queued.AssertNothingPushed()

	client.ActingAs(&user).Post("/api/games/"+gameModel.ID+"/presence", nil).AssertOK()
	client.Refresh(&gameModel)
	if gameModel.Status != models.StatusRunning {
		t.Fatalf("status = %s, want running", gameModel.Status)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunCurrentPhase]) bool {
		return job.Job.GameID == gameModel.ID &&
			job.Job.ExpectedRound == 2 &&
			job.Job.ExpectedPhase == string(models.PhaseDusk) &&
			job.Job.ExpectedPhaseStep == 0
	})
}

func TestRunCurrentPhaseStaleNoop(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 2
		g.PhaseStep = 3
	})
	queued := queuetest.New(client)

	client.Attempt(jobs.RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     2,
		ExpectedPhase:     string(models.PhaseDayDiscussion),
		ExpectedPhaseStep: 2,
	}).AssertSucceeded()

	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 3 {
		t.Fatalf("stale job changed phase_step to %d", gameModel.PhaseStep)
	}
	queued.AssertNothingPushed()
}

func TestRunCurrentPhaseTerminalStateNoop(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusFinished
		g.Phase = models.PhaseGameOver
		g.Round = 4
	})
	queued := queuetest.New(client)

	client.Attempt(jobs.RunCurrentPhase{
		GameID:        gameModel.ID,
		ExpectedRound: 4,
		ExpectedPhase: string(models.PhaseGameOver),
	}).AssertSucceeded()
	queued.AssertNothingPushed()
}

func TestRunCurrentPhaseFailureMarksGameFailed(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 3
		g.PhaseStep = 1
	})
	job := jobs.RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     3,
		ExpectedPhase:     string(models.PhaseDayDiscussion),
		ExpectedPhaseStep: 1,
	}
	if err := job.Failed(client.Context(), errors.New("simulated failure")); err != nil {
		t.Fatal(err)
	}

	client.Refresh(&gameModel)
	if gameModel.Status != models.StatusFailed {
		t.Fatalf("status = %s, want failed", gameModel.Status)
	}
	event, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "game_failed").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Phase != string(models.PhaseDayDiscussion) {
		t.Fatalf("failure event phase = %s", event.Phase)
	}
}

func TestRunCurrentPhaseWithAI(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 2
		g.PhaseStep = 0
	})
	createPlayer(client, gameModel, models.RoleVillager, 0)
	createPlayer(client, gameModel, models.RoleVillager, 1)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(aitest.Structured(agents.VoteResult{Thinking: "t", TargetID: 0, PublicReasoning: ""}))

	queued := queuetest.New(client)
	client.Attempt(jobs.RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     2,
		ExpectedPhase:     string(models.PhaseDayVoting),
		ExpectedPhaseStep: 0,
	}).AssertSucceeded()
	queued.AssertPushedTimes[jobs.RunCurrentPhase](1)
}
