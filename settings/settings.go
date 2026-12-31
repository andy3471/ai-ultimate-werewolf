package settings

import "fmt"

type Team string

const (
	TeamVillage Team = "village"
	TeamPack    Team = "pack"
)

type RoleID string

type Role struct {
	ID         RoleID `json:"id"`
	Name       string `json:"name"`
	Team       Team   `json:"team"`
	Category   string `json:"category"`
	Summary    string `json:"summary"`
	Ability    string `json:"ability"`
	Provenance string `json:"provenance"`
}

type Setting struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Monster     string           `json:"monster"`
	Summary     string           `json:"summary"`
	Version     string           `json:"version"`
	MinPlayers  int              `json:"min_players"`
	MaxPlayers  int              `json:"max_players"`
	Roles       []Role           `json:"roles"`
	NightOrder  []RoleID         `json:"night_order"`
	SetupTables map[int][]RoleID `json:"setup_tables"`
}

func (s Setting) Role(id RoleID) (Role, bool) {
	for _, role := range s.Roles {
		if role.ID == id {
			return role, true
		}
	}

	return Role{}, false
}

func (s Setting) SetupFor(playerCount int) ([]RoleID, error) {
	roles, ok := s.SetupTables[playerCount]
	if !ok {
		return nil, fmt.Errorf("setting %s does not support %d players", s.ID, playerCount)
	}

	return append([]RoleID(nil), roles...), nil
}

var registry = []Setting{
	StarterWerewolves(),
}

func All() []Setting {
	return append([]Setting(nil), registry...)
}

func Get(id string) (Setting, bool) {
	for _, setting := range registry {
		if setting.ID == id {
			return setting, true
		}
	}

	return Setting{}, false
}
