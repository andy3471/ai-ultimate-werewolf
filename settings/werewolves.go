package settings

const (
	StarterWerewolvesID = "starter-werewolves"

	RoleSeer      RoleID = "seer"
	RoleBodyguard RoleID = "bodyguard"
	RoleTracker   RoleID = "tracker"
	RoleMedium    RoleID = "medium"
	RoleHunter    RoleID = "hunter"
	RoleVillager  RoleID = "villager"
	RoleAmnesiac  RoleID = "amnesiac"
	RoleWerewolf  RoleID = "werewolf"
	RoleAlphaWolf RoleID = "alpha_wolf"
)

func StarterWerewolves() Setting {
	return Setting{
		ID:         StarterWerewolvesID,
		Name:       "Howl Night",
		Monster:    "Werewolves",
		Summary:    "An isolated moorland village under a long moon — classic werewolf paranoia with unreliable information.",
		Version:    "1",
		MinPlayers: 5,
		MaxPlayers: 10,
		Roles: []Role{
			{
				ID:         RoleSeer,
				Name:       "Seer",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Each night, learn whether one living player is Pack-aligned or Village-aligned.",
				Ability:    "Each night, choose a living player other than yourself. You learn whether they are Pack-aligned or Village-aligned.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleBodyguard,
				Name:       "Bodyguard",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Protect another living player from the Pack at night.",
				Ability:    "Each night, choose a living player other than yourself. They cannot die to the Pack tonight. You cannot choose the same player on consecutive nights.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleTracker,
				Name:       "Tracker",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Learn whether a player woke during the night.",
				Ability:    "Each night, choose a living player other than yourself. You learn whether that player woke during the night.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleMedium,
				Name:       "Medium",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Once per game, learn the true role of a dead player.",
				Ability:    "Once per game at night, choose a dead player. You learn their true role.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleHunter,
				Name:       "Hunter",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "When you die, take one living player with you.",
				Ability:    "When you die, choose a living player. They die too.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleVillager,
				Name:       "Villager",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "No special ability. Your voice and your vote are your tools.",
				Ability:    "No special ability.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleAmnesiac,
				Name:       "Amnesiac",
				Team:       TeamVillage,
				Category:   "misled",
				Summary:    "You believe you are a different Villager role that is not in play, and receive plausible false results.",
				Ability:    "You are Village-aligned. The Keeper tells you that you are a different Villager role not assigned to you. You receive plausible but arbitrary results for that role. Your real ability does nothing.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleWerewolf,
				Name:       "Werewolf",
				Team:       TeamPack,
				Category:   "pack",
				Summary:    "Each night, choose a player to kill. The Pack wins when only two players remain.",
				Ability:    "Each night, choose a living player other than yourself. They die unless protected. You win with the Pack when only two players remain alive.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleAlphaWolf,
				Name:       "Alpha Wolf",
				Team:       TeamPack,
				Category:   "pack",
				Summary:    "Knows the Werewolf. Once per game, curses a player so their ability fails that night.",
				Ability:    "You know who the Werewolf is. Once per game at night, choose a living player other than yourself. Their ability fails tonight. If it would reveal information, the Keeper may give them a plausible false result. You win with the Pack.",
				Provenance: "generic-open",
			},
		},
		RequiredRoles: []RoleID{RoleWerewolf},
		PackCounts: map[int]int{
			5:  1,
			6:  2,
			7:  2,
			8:  2,
			9:  2,
			10: 2,
		},
		MaxCopies: map[RoleID]int{
			RoleSeer:      1,
			RoleBodyguard: 1,
			RoleTracker:   1,
			RoleMedium:    1,
			RoleHunter:    1,
			RoleAmnesiac:  1,
			RoleWerewolf:  1,
			RoleAlphaWolf: 1,
		},
		NightOrder: []RoleID{
			RoleAlphaWolf,
			RoleWerewolf,
			RoleBodyguard,
			RoleSeer,
			RoleTracker,
			RoleMedium,
		},
		SetupTables: map[int][]RoleID{
			5:  {RoleWerewolf, RoleSeer, RoleBodyguard, RoleVillager, RoleAmnesiac},
			6:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleAmnesiac},
			7:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleVillager, RoleAmnesiac},
			8:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleMedium, RoleVillager, RoleAmnesiac},
			9:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleMedium, RoleHunter, RoleVillager, RoleAmnesiac},
			10: {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleMedium, RoleHunter, RoleVillager, RoleVillager, RoleAmnesiac},
		},
	}
}
