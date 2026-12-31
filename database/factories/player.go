package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Player = factory.New(func(fake *factory.Faker) models.Player {
	return models.Player{
		Name:        fake.Unique().FirstName(),
		Controller:  models.PlayerControllerAI,
		Provider:    "openai",
		ModelName:   "gpt-4o-mini",
		Personality: "balanced",
		Order:       0,
		IsAlive:     true,
	}
}).For(Game)

func WithRole(role models.GameRole) func(*factory.Faker, *models.Player) {
	return func(_ *factory.Faker, player *models.Player) {
		player.Role = &role
	}
}

func Dead(_ *factory.Faker, player *models.Player) {
	player.IsAlive = false
}

func PlayerOrder(order int) func(*factory.Faker, *models.Player) {
	return func(_ *factory.Faker, player *models.Player) {
		player.Order = order
	}
}
