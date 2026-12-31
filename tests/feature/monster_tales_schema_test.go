package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMonsterTalesSchemaPersistsNewGameData(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	keeper := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = "starter-werewolves"
		g.SettingVersion = "1"
		g.RulesetVersion = "v1"
		g.KeeperMode = "human"
		g.KeeperUserID = &keeper.ID
		g.DayNumber = 1
		g.BanishmentUsedToday = true
		g.Visibility = "private"
		g.ObservationMode = "participants"
		g.ShareLinkVersion = 2
	})
	perceived := string(models.GameRole("tracker"))
	player := client.Create(factories.Player.For(gameModel), func(p *models.Player) {
		p.PerceivedRole = &perceived
		p.FinalVoteUsed = true
		p.ChargesUsedToday = 1
	})

	vote := models.GameVote{
		GameID:         gameModel.ID,
		DayNumber:      1,
		ChargeSequence: 1,
		VoterPlayerID:  player.ID,
		Vote:           "yes",
		VoteKind:       "final",
		TokenSpent:     true,
	}
	if err := model.Create(client.Context(), &vote); err != nil {
		t.Fatalf("create vote: %v", err)
	}
	if vote.ID == "" {
		t.Fatal("expected generated vote id")
	}

	options := db.NewJSON([]map[string]any{{"key": "pack"}, {"key": "village"}})
	decision := models.GameKeeperDecision{
		GameID:       gameModel.ID,
		PlayerID:     &player.ID,
		Kind:         "info_result",
		Prompt:       "Choose a result",
		Options:      &options,
		ChosenOption: "village",
	}
	if err := model.Create(client.Context(), &decision); err != nil {
		t.Fatalf("create keeper decision: %v", err)
	}
	if decision.ID == "" {
		t.Fatal("expected generated keeper decision id")
	}

	link := models.GameShareLink{
		GameID:    gameModel.ID,
		TokenHash: "hash-one",
		Scope:     "watch",
	}
	if err := model.Create(client.Context(), &link); err != nil {
		t.Fatalf("create share link: %v", err)
	}
	if link.ID == "" {
		t.Fatal("expected generated share link id")
	}

	loadedGame, err := model.Find[models.Game](client.Context(), gameModel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedGame.SettingID != "starter-werewolves" || loadedGame.KeeperMode != "human" ||
		!loadedGame.BanishmentUsedToday || loadedGame.Visibility != "private" ||
		loadedGame.ObservationMode != "participants" || loadedGame.ShareLinkVersion != 2 ||
		loadedGame.KeeperUserID == nil || *loadedGame.KeeperUserID != keeper.ID {
		t.Fatalf("game fields = %+v", loadedGame)
	}
	loadedPlayer, err := model.Find[models.Player](client.Context(), player.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedPlayer.PerceivedRole == nil || *loadedPlayer.PerceivedRole != "tracker" ||
		!loadedPlayer.FinalVoteUsed || loadedPlayer.ChargesUsedToday != 1 {
		t.Fatalf("player fields = %+v", loadedPlayer)
	}

	loadedVote, err := model.Find[models.GameVote](client.Context(), vote.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedVote.Vote != "yes" || loadedVote.VoteKind != "final" || !loadedVote.TokenSpent {
		t.Fatalf("vote fields = %+v", loadedVote)
	}
	loadedDecision, err := model.Find[models.GameKeeperDecision](client.Context(), decision.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedDecision.ChosenOption != "village" || loadedDecision.Options == nil {
		t.Fatalf("decision fields = %+v", loadedDecision)
	}
	loadedLink, err := model.Find[models.GameShareLink](client.Context(), link.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedLink.Scope != "watch" {
		t.Fatalf("share link fields = %+v", loadedLink)
	}
}
