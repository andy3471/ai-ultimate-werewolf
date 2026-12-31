package actions

import (
	"context"
	"math"
	"sort"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type TeamStat struct {
	Team    string  `json:"team"`
	Wins    int     `json:"wins"`
	WinRate float64 `json:"win_rate"`
}

type ModelStat struct {
	Provider string  `json:"provider"`
	Model    string  `json:"model"`
	Games    int     `json:"games"`
	Wins     int     `json:"wins"`
	WinRate  float64 `json:"win_rate"`
}

type HomeStats struct {
	CompletedGames int         `json:"completed_games"`
	LiveGames      int         `json:"live_games"`
	TotalPlayers   int         `json:"total_players"`
	TeamWins       []TeamStat  `json:"team_wins"`
	TopModels      []ModelStat `json:"top_models"`
}

type teamCountRow struct {
	Winner string `json:"winner"`
	Total  int    `json:"total"`
}

type modelPlayerRow struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Role     string `json:"role"`
	Winner   string `json:"winner"`
}

const topModelLimit = 8

func LoadHomeStats(ctx context.Context) (HomeStats, error) {
	completedGames, err := model.Query[models.Game]().
		WhereEq("status", string(models.StatusFinished)).
		Count(ctx)
	if err != nil {
		return HomeStats{}, err
	}
	liveGames, err := model.Query[models.Game]().
		WhereEq("status", string(models.StatusRunning)).
		Count(ctx)
	if err != nil {
		return HomeStats{}, err
	}
	totalPlayers, err := db.Table("players as p").
		Join("games as g", "g.id", "=", "p.game_id").
		WhereNe("g.status", string(models.StatusFailed)).
		Count(ctx)
	if err != nil {
		return HomeStats{}, err
	}

	teamWins, err := teamStats(ctx)
	if err != nil {
		return HomeStats{}, err
	}
	topModels, err := modelStats(ctx)
	if err != nil {
		return HomeStats{}, err
	}

	return HomeStats{
		CompletedGames: completedGames,
		LiveGames:      liveGames,
		TotalPlayers:   totalPlayers,
		TeamWins:       teamWins,
		TopModels:      topModels,
	}, nil
}

func teamStats(ctx context.Context) ([]TeamStat, error) {
	rows, err := db.Table("games").
		WhereEq("status", string(models.StatusFinished)).
		WhereNotNull("winner").
		GroupBy("winner").
		SelectRaw("winner as winner, count(*) as total").
		Get[teamCountRow](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(rows))
	totalWins := 0
	for _, row := range rows {
		counts[row.Winner] = row.Total
		totalWins += row.Total
	}

	orderedTeams := []models.GameTeam{
		models.TeamVillage,
		models.TeamWerewolves,
		models.TeamNeutral,
	}
	stats := make([]TeamStat, 0, len(orderedTeams))
	for _, team := range orderedTeams {
		wins := counts[string(team)]
		stats = append(stats, TeamStat{
			Team:    string(team),
			Wins:    wins,
			WinRate: percent(wins, totalWins),
		})
	}

	return stats, nil
}

func modelStats(ctx context.Context) ([]ModelStat, error) {
	rows, err := db.Table("players as p").
		Join("games as g", "g.id", "=", "p.game_id").
		WhereEq("g.status", string(models.StatusFinished)).
		WhereNotNull("g.winner").
		WhereNotNull("p.role").
		SelectRaw("p.provider as provider, p.model as model, p.role as role, g.winner as winner").
		Get[modelPlayerRow](ctx)
	if err != nil {
		return nil, err
	}

	type modelKey struct {
		provider string
		model    string
	}
	totals := map[modelKey]ModelStat{}
	for _, row := range rows {
		key := modelKey{provider: row.Provider, model: row.Model}
		stat := totals[key]
		stat.Provider = row.Provider
		stat.Model = row.Model
		stat.Games++
		if models.GameRole(row.Role).Team() == models.GameTeam(row.Winner) {
			stat.Wins++
		}
		totals[key] = stat
	}

	stats := make([]ModelStat, 0, len(totals))
	for _, stat := range totals {
		stat.WinRate = percent(stat.Wins, stat.Games)
		stats = append(stats, stat)
	}
	sort.SliceStable(stats, func(i, j int) bool {
		if stats[i].WinRate != stats[j].WinRate {
			return stats[i].WinRate > stats[j].WinRate
		}
		if stats[i].Wins != stats[j].Wins {
			return stats[i].Wins > stats[j].Wins
		}
		if stats[i].Games != stats[j].Games {
			return stats[i].Games > stats[j].Games
		}
		if stats[i].Provider != stats[j].Provider {
			return stats[i].Provider < stats[j].Provider
		}
		return stats[i].Model < stats[j].Model
	})
	if len(stats) > topModelLimit {
		stats = stats[:topModelLimit]
	}

	return stats, nil
}

func GamesByStatus(ctx context.Context, viewer *models.User, status string, limit int) ([]models.GameData, error) {
	games, err := model.Query[models.Game]().
		WhereEq("status", status).
		WhereEq("visibility", string(models.VisibilityPublic)).
		With("players").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	data := make([]models.GameData, 0, len(games))
	for i := range games {
		if games[i].HasHumanPlayers() && games[i].ObservationMode != string(models.ObservationPublic) {
			continue
		}
		sort.SliceStable(games[i].Players, func(a, b int) bool {
			return games[i].Players[a].Order < games[i].Players[b].Order
		})
		data = append(data, games[i].ToDataFor(viewer))
	}

	return data, nil
}

func JoinableGames(ctx context.Context, viewer *models.User, limit int) ([]models.GameData, error) {
	games, err := model.Query[models.Game]().
		WhereEq("status", string(models.StatusPending)).
		WhereEq("visibility", string(models.VisibilityPublic)).
		With("players").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	data := make([]models.GameData, 0)
	for i := range games {
		gameModel := &games[i]
		if !gameModel.HasHumanPlayers() {
			continue
		}
		open := false
		for _, player := range gameModel.Players {
			if player.IsHuman() && player.UserID == nil {
				open = true
				break
			}
		}
		if !open {
			continue
		}
		sort.SliceStable(gameModel.Players, func(a, b int) bool {
			return gameModel.Players[a].Order < gameModel.Players[b].Order
		})
		data = append(data, gameModel.ToDataFor(viewer))
		if len(data) >= limit {
			break
		}
	}

	return data, nil
}

func percent(part, total int) float64 {
	if total == 0 {
		return 0
	}

	return math.Round(float64(part)*1000/float64(total)) / 10
}
