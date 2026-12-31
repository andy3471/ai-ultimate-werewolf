package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/appearances"
	"app/handlers/gameactions"
	"app/handlers/gameends"
	"app/handlers/gamejoins"
	"app/handlers/gamekeeper"
	"app/handlers/gamelobby"
	"app/handlers/gamepresences"
	"app/handlers/gamereadies"
	"app/handlers/games"
	"app/handlers/gamesharelinks"
	"app/handlers/gamestarts"
	"app/handlers/gamestates"
	"app/handlers/gamevoices"
	"app/handlers/home"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwords"
	"app/handlers/profiles"
	"app/handlers/registrations"
	"app/handlers/rules"
	"app/handlers/sessions"
	"app/handlers/twofactor"
	"app/handlers/userpasswords"
	"app/handlers/verifications"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/rules", rules.Show).Name("rules")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).Name("password.email")
		route.Get("/reset-password/{token}", passwords.ResetForm).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Name("password.update")
		route.Get("/two-factor-challenge", twofactor.ShowChallenge).Name("two-factor.challenge")
		route.Post("/two-factor-challenge", twofactor.Challenge).Name("two-factor.login.store")
	})
	route.Post("/logout", sessions.Destroy).Name("logout").Middleware(auth.Authenticate{})

	route.Get("/games", games.Index).Name("games.index")
	route.Get("/api/games/{game}/state", gamestates.Show).Name("games.state")
	route.Post("/api/games/{game}/presence", gamepresences.Store).Name("games.presence.store")
	route.Delete("/api/games/{game}/presence", gamepresences.Destroy).Name("games.presence.destroy")

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/games/create", games.Create).Name("games.create")
		route.Post("/games", games.Store).Name("games.store")
		route.Post("/games/{game}/join", gamejoins.Store).Name("games.join")
		route.Post("/games/{game}/seats", gamelobby.AddSeat).Name("games.seats.store")
		route.Delete("/games/{game}/seats/{player}", gamelobby.RemoveSeat).Name("games.seats.destroy")
		route.Post("/games/{game}/keeper/claim", gamelobby.ClaimKeeper).Name("games.keeper.claim")
		route.Delete("/games/{game}/keeper/claim", gamelobby.LeaveKeeper).Name("games.keeper.leave")
		route.Post("/games/{game}/ready", gamereadies.Store).Name("games.ready")
		route.Delete("/games/{game}/seat", gamejoins.Destroy).Name("games.leave")
		route.Post("/games/{game}/actions", gameactions.Store).Name("games.actions.store").Middleware(middleware.ThrottlePerMinute(60))
		route.Post("/games/{game}/voice", gamevoices.Store).Name("games.voice.store").Middleware(middleware.ThrottlePerMinute(30))
		route.Post("/games/{game}/voice-token", gamevoices.Token).Name("games.voice.token").Middleware(middleware.ThrottlePerMinute(30))
		route.Get("/api/games/{game}/keeper", gamekeeper.Show).Name("games.keeper.show")
		route.Post("/api/games/{game}/keeper/setup", gamekeeper.Setup).Name("games.keeper.setup")
		route.Post("/api/games/{game}/keeper/actions", gamekeeper.Action).Name("games.keeper.actions")
		route.Post("/games/{game}/share-links", gamesharelinks.Store).Name("games.share-links.store")
		route.Delete("/games/{game}/share-links/{link}", gamesharelinks.Destroy).Name("games.share-links.destroy")
		route.Post("/games/{game}/start", gamestarts.Store).Name("games.start")
		route.Post("/games/{game}/end", gameends.Store).Name("games.end")

		route.Get("/settings/profile", profiles.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profiles.Update).Name("profile.update")

		route.Get("/email/verify", verifications.Notice).Name("verification.notice")
		route.Get("/email/verify/{id}/{hash}", verifications.Verify).Name("verification.verify")
		route.Post("/email/verification-notification", verifications.Send).Name("verification.send")

		route.Get("/user/confirm-password", passwordconfirmations.Create).Name("password.confirm")
		route.Post("/user/confirm-password", passwordconfirmations.Store).Name("password.confirm.store")
		route.Get("/user/confirmed-password-status", passwordconfirmations.Status).Name("password.confirmed-status")

		route.Middleware(auth.RequirePassword{}).Group(func(route *routing.Router) {
			route.Get("/settings/two-factor", twofactor.Show).Name("two-factor.show").Middleware(auth.RequireVerifiedEmail{})
			route.Post("/user/two-factor-authentication", twofactor.Enable).Name("two-factor.enable")
			route.Post("/user/confirmed-two-factor-authentication", twofactor.Confirm).Name("two-factor.confirm")
			route.Get("/user/two-factor-qr-code", twofactor.QrCode).Name("two-factor.qr-code")
			route.Get("/user/two-factor-secret-key", twofactor.SecretKey).Name("two-factor.secret-key")
			route.Get("/user/two-factor-recovery-codes", twofactor.RecoveryCodes).Name("two-factor.recovery-codes")
			route.Post("/user/two-factor-recovery-codes", twofactor.RegenerateRecoveryCodes).Name("two-factor.recovery-codes.regenerate")
			route.Delete("/user/two-factor-authentication", twofactor.Disable).Name("two-factor.disable")
		})
	})

	route.Get("/share/{token}", gamesharelinks.Show).Name("share.show")
	route.Get("/games/{game}", games.Show).Name("games.show")

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Delete("/settings/profile", profiles.Destroy).Name("profile.destroy")
		route.Get("/settings/password", userpasswords.Edit).Name("user-password.edit")
		route.Put("/settings/password", userpasswords.Update).Name("user-password.update").Middleware(middleware.ThrottlePerMinute(6))
		route.Get("/settings/appearance", appearances.Edit).Name("appearance.edit")
	})

	route.Redirect("/settings", "/settings/profile")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
