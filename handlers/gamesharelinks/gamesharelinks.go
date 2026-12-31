package gamesharelinks

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/gameaccess"
)

type StoreRequest struct {
	Scope string `json:"scope"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Scope, rule.Required, rule.In(models.ShareScopeJoin, models.ShareScopeWatch)),
	)
}

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}
	link, token, err := actions.CreateShareLink(r, gameModel.ID, models.CurrentUser(r).ID, form.Scope, nil)
	if err != nil {
		return web.Fail(err)
	}

	baseURL := strings.TrimRight(config.From(r).App.URL, "/")
	return web.JSON(map[string]any{
		"id":    link.ID,
		"scope": link.Scope,
		"url":   baseURL + "/share/" + token,
	})
}

func Destroy(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	if err := actions.RevokeShareLink(r, gameModel.ID, r.PathValue("link")); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"revoked": true})
}

func Show(r *web.Request) *web.Response {
	link, err := actions.ResolveShareLink(r, r.PathValue("token"))
	if err != nil {
		if errors.Is(err, actions.ErrShareLinkUnavailable) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	gameaccess.GrantShare(r, link.GameID, link.Scope)
	return web.RedirectRoute("games.show", link.GameID)
}
