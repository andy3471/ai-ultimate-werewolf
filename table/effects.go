package table

import (
	"math/rand"
	"sort"

	"app/settings"
)

type EffectKind string

const (
	EffectDrunk    EffectKind = "drunk"
	EffectPoisoned EffectKind = "poisoned"
)

type Effect struct {
	Kind         EffectKind `json:"kind"`
	SourceID     string     `json:"source_id,omitempty"`
	Permanent    bool       `json:"permanent,omitempty"`
	ExpiresNight int        `json:"expires_night,omitempty"`
}

func (g *Game) effectActive(effect Effect) bool {
	return effect.Permanent || effect.ExpiresNight >= g.Night
}

func (g *Game) playerHasActiveEffect(player *Player) bool {
	if player == nil {
		return false
	}
	for _, effect := range player.Effects {
		if effect.Kind != EffectDrunk && effect.Kind != EffectPoisoned {
			continue
		}
		if g.effectActive(effect) {
			return true
		}
	}
	return false
}

func (g *Game) clearExpiredEffects() {
	for _, player := range g.Players {
		active := player.Effects[:0]
		for _, effect := range player.Effects {
			if effect.Permanent || effect.ExpiresNight >= g.Night {
				active = append(active, effect)
			}
		}
		player.Effects = active
	}
}

func (g *Game) applyEffect(target *Player, kind EffectKind, sourceID string, permanent bool) {
	if target == nil {
		return
	}
	for i := range target.Effects {
		if target.Effects[i].Kind != kind {
			continue
		}
		if permanent {
			target.Effects[i].Permanent = true
			target.Effects[i].ExpiresNight = 0
			target.Effects[i].SourceID = sourceID
		} else if !target.Effects[i].Permanent {
			target.Effects[i].ExpiresNight = g.Night
			target.Effects[i].SourceID = sourceID
		}
		return
	}
	effect := Effect{Kind: kind, SourceID: sourceID, Permanent: permanent}
	if !permanent {
		effect.ExpiresNight = g.Night
	}
	target.Effects = append(target.Effects, effect)
}

func (g *Game) applyWretchCurse(dead *Player) {
	if dead == nil || dead.Role != settings.RoleWretch {
		return
	}
	if g.playerHasActiveEffect(dead) {
		return
	}
	alive := g.alivePlayers()
	if len(alive) == 0 {
		return
	}
	target := alive[rand.Intn(len(alive))]
	g.applyEffect(target, EffectDrunk, dead.ID, true)
	g.addEvent("wretch_curse", "", "", "A lingering haze settles over one of the living.", map[string]any{"source": dead.ID})
}

func (g *Game) hasShadowReading(player *Player) bool {
	if player == nil {
		return false
	}
	if g.isPackReading(player) || g.playerHasActiveEffect(player) {
		return true
	}
	role, ok := g.Setting.Role(player.Role)
	return ok && role.Category == "misled"
}

func (g *Game) unclearTrail(target *Player) bool {
	if target == nil || g.playerHasActiveEffect(target) {
		return true
	}
	role, ok := g.Setting.Role(target.Role)
	return ok && role.Category == "misled"
}

func (g *Game) roleActsAtNight(roleID settings.RoleID) bool {
	for _, id := range g.Setting.NightOrder {
		if id == roleID {
			return true
		}
	}
	return false
}

func (g *Game) empathHasShadowNeighbour(player *Player) bool {
	for _, neighbour := range g.livingNeighbours(player) {
		if g.isPackReading(neighbour) {
			return true
		}
	}
	return false
}

func (g *Game) livingNeighbours(player *Player) []*Player {
	players := g.sortedPlayers()
	if len(players) < 3 {
		return nil
	}
	index := -1
	for i, candidate := range players {
		if candidate.ID == player.ID {
			index = i
			break
		}
	}
	if index == -1 {
		return nil
	}
	neighbours := make([]*Player, 0, 2)
	for offset := 1; offset < len(players); offset++ {
		candidate := players[(index-offset+len(players))%len(players)]
		if candidate.Alive {
			neighbours = append(neighbours, candidate)
			break
		}
	}
	for offset := 1; offset < len(players); offset++ {
		candidate := players[(index+offset)%len(players)]
		if !candidate.Alive {
			continue
		}
		if len(neighbours) > 0 && neighbours[0].ID == candidate.ID {
			break
		}
		neighbours = append(neighbours, candidate)
		break
	}
	sort.SliceStable(neighbours, func(i, j int) bool { return neighbours[i].Order < neighbours[j].Order })
	return neighbours
}

func (g *Game) isPackReading(player *Player) bool {
	if player == nil {
		return false
	}
	if player.Role == settings.RoleOutcast {
		return true
	}
	return g.teamFor(player.Role) == settings.TeamPack
}
