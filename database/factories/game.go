package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Game = factory.New(func(fake *factory.Faker) models.Game {
	return models.Game{
		Status:    models.StatusPending,
		Phase:     models.PhaseLobby,
		Round:     0,
		PhaseStep: 0,
	}
}).For(User)
