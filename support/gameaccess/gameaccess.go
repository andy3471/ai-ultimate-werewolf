package gameaccess

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const shareSessionPrefix = "game_share_access."

func GrantShare(r *web.Request, gameID, scope string) {
	if !r.HasSession() {
		return
	}
	r.Session().Put(shareSessionPrefix+gameID, scope)
}

func ShareScope(r *web.Request, gameID string) string {
	if !r.HasSession() {
		return ""
	}
	return r.Session().ValueOr(shareSessionPrefix+gameID, "")
}

func HasShareGrant(r *web.Request, gameID string) bool {
	return ShareScope(r, gameID) != ""
}

func IsManager(game *models.Game, user *models.User) bool {
	if user == nil || game == nil {
		return false
	}
	if user.ID == game.UserID {
		return true
	}
	return game.KeeperUserID != nil && *game.KeeperUserID == user.ID
}

func IsParticipant(ctx context.Context, gameID string, user *models.User) (bool, error) {
	if user == nil {
		return false, nil
	}
	return model.Query[models.Player]().
		WhereEq("game_id", gameID).
		WhereEq("user_id", user.ID).
		Exists(ctx)
}

func hasHumanPlayers(ctx context.Context, gameID string) (bool, error) {
	return model.Query[models.Player]().
		WhereEq("game_id", gameID).
		WhereEq("controller", string(models.PlayerControllerHuman)).
		Exists(ctx)
}

func CanView(r *web.Request, game *models.Game, user *models.User) (bool, error) {
	if game == nil {
		return false, nil
	}
	if IsManager(game, user) {
		return true, nil
	}
	participant, err := IsParticipant(r, game.ID, user)
	if err != nil {
		return false, err
	}
	if participant {
		return true, nil
	}
	if HasShareGrant(r, game.ID) {
		return true, nil
	}

	hasHumans, err := hasHumanPlayers(r, game.ID)
	if err != nil {
		return false, err
	}
	if game.Visibility == string(models.VisibilityPrivate) {
		return false, nil
	}
	if !hasHumans {
		return true, nil
	}
	if game.Status == models.StatusPending && game.Phase == models.PhaseLobby {
		return true, nil
	}
	return game.ObservationMode == string(models.ObservationPublic), nil
}

func CanJoin(r *web.Request, game *models.Game, user *models.User) (bool, error) {
	if user == nil || game == nil {
		return false, nil
	}
	if IsManager(game, user) {
		return true, nil
	}
	if game.Visibility != string(models.VisibilityPrivate) {
		return true, nil
	}
	if ShareScope(r, game.ID) == models.ShareScopeJoin {
		return true, nil
	}
	return IsParticipant(r, game.ID, user)
}
