package game

import (
	"context"
	"sort"

	"app/models"
)

type nightRole struct {
	role  Role
	order int
}

func (e *Engine) runNightStep(ctx context.Context, game *models.Game) (bool, error) {
	slots, err := e.nightActionSlots(ctx, game)
	if err != nil {
		return false, err
	}

	if len(slots) == 0 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDawn, false)
	}

	step := game.PhaseStep
	if step < len(slots) {
		if err := slots[step](); err != nil {
			return false, err
		}
		if e.Waiting {
			return false, nil
		}
		if step < len(slots)-1 {
			return false, nil
		}
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDawn, false)
}

func (e *Engine) nightActionSlots(ctx context.Context, game *models.Game) ([]func() error, error) {
	roles := e.nightRoles()
	slots := make([]func() error, 0)

	for _, role := range roles {
		if role.SkipNightPhase(game) {
			continue
		}
		actors, err := role.NightActors(ctx, game)
		if err != nil {
			return nil, err
		}
		if len(actors) == 0 {
			continue
		}

		if role.RequiresAllActorsBeforeResolve() {
			for i := range actors {
				actor := &actors[i]
				slots = append(slots, func() error {
					return e.ExecuteRoleNightAction(ctx, game, role.ID(), actor)
				})
			}
			slots = append(slots, func() error {
				return role.ResolveNightPhase(ctx, game)
			})
			continue
		}

		actor := &actors[0]
		slots = append(slots, func() error {
			if err := e.ExecuteRoleNightAction(ctx, game, role.ID(), actor); err != nil {
				return err
			}
			return role.ResolveNightPhase(ctx, game)
		})
	}

	return slots, nil
}

func (e *Engine) nightRoles() []Role {
	roles := make([]nightRole, 0)
	for _, role := range e.Roles.All() {
		if !role.HasNightAction() {
			continue
		}
		order, ok := role.NightActionPipelineOrder()
		if !ok {
			continue
		}
		roles = append(roles, nightRole{role: role, order: order})
	}
	sort.SliceStable(roles, func(i, j int) bool { return roles[i].order < roles[j].order })

	ordered := make([]Role, len(roles))
	for i, entry := range roles {
		ordered[i] = entry.role
	}

	return ordered
}
