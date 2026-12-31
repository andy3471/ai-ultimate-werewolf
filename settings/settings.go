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
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Monster       string           `json:"monster"`
	Summary       string           `json:"summary"`
	Version       string           `json:"version"`
	MinPlayers    int              `json:"min_players"`
	MaxPlayers    int              `json:"max_players"`
	Roles         []Role           `json:"roles"`
	NightOrder    []RoleID         `json:"night_order"`
	SetupTables   map[int][]RoleID `json:"setup_tables"`
	RequiredRoles []RoleID         `json:"required_roles,omitempty"`
	PackCounts    map[int]int      `json:"pack_counts,omitempty"`
	MaxCopies     map[RoleID]int   `json:"max_copies,omitempty"`
}

func (s Setting) Role(id RoleID) (Role, bool) {
	for _, role := range s.Roles {
		if role.ID == id {
			return role, true
		}
	}

	return Role{}, false
}

func (s Setting) ValidateSetup(roles []RoleID) error {
	count := len(roles)
	if count < s.MinPlayers || count > s.MaxPlayers {
		return fmt.Errorf("setting %s supports %d-%d players, got %d", s.ID, s.MinPlayers, s.MaxPlayers, count)
	}
	counts := map[RoleID]int{}
	packCount := 0
	for _, roleID := range roles {
		role, ok := s.Role(roleID)
		if !ok {
			return fmt.Errorf("role %q is not in setting %s", roleID, s.ID)
		}
		counts[roleID]++
		if maxCopies := s.MaxCopies[roleID]; maxCopies > 0 && counts[roleID] > maxCopies {
			return fmt.Errorf("role %s allows at most %d copy/copies", role.Name, maxCopies)
		}
		if role.Team == TeamPack {
			packCount++
		}
	}
	for _, required := range s.RequiredRoles {
		if counts[required] == 0 {
			role, _ := s.Role(required)
			return fmt.Errorf("setup must include %s", role.Name)
		}
	}
	if wantPack, ok := s.PackCounts[count]; ok && packCount != wantPack {
		return fmt.Errorf("setup for %d players must include %d Pack role(s), got %d", count, wantPack, packCount)
	}
	return nil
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

type PublicSetting struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Monster    string `json:"monster"`
	Summary    string `json:"summary"`
	MinPlayers int    `json:"min_players"`
	MaxPlayers int    `json:"max_players"`
	Roles      []Role `json:"roles"`
}

func (s Setting) Public() PublicSetting {
	return PublicSetting{
		ID:         s.ID,
		Name:       s.Name,
		Monster:    s.Monster,
		Summary:    s.Summary,
		MinPlayers: s.MinPlayers,
		MaxPlayers: s.MaxPlayers,
		Roles:      append([]Role(nil), s.Roles...),
	}
}

func AllPublic() []PublicSetting {
	out := make([]PublicSetting, 0, len(registry))
	for _, setting := range registry {
		out = append(out, setting.Public())
	}
	return out
}

func Public(id string) (PublicSetting, bool) {
	setting, ok := Get(id)
	if !ok {
		return PublicSetting{}, false
	}
	return setting.Public(), true
}

func (s Setting) RecommendedCategoryCounts(playerCount int) (map[string]int, error) {
	roles, ok := s.SetupTables[playerCount]
	if !ok {
		return nil, fmt.Errorf("setting %s does not support %d players", s.ID, playerCount)
	}
	counts := map[string]int{}
	for _, roleID := range roles {
		role, ok := s.Role(roleID)
		if !ok {
			continue
		}
		category := role.Category
		if category == "" {
			category = string(role.Team)
		}
		counts[category]++
	}
	return counts, nil
}
