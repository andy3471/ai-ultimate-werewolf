package feature_test

import (
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func createPlayer(client *laraveltest.Client, gameModel models.Game, role models.GameRole, order int) models.Player {
	factory := factories.Player.For(gameModel).State(factories.WithRole(role), factories.PlayerOrder(order))
	return client.Create(factory)
}
