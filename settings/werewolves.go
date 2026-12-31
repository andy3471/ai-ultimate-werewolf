package settings

const (
	StarterWerewolvesID = "starter-werewolves"

	RoleSeer      RoleID = "seer"
	RoleBodyguard RoleID = "bodyguard"
	RoleTracker   RoleID = "tracker"
	RoleMedium    RoleID = "medium"
	RoleHunter    RoleID = "hunter"
	RoleAmnesiac  RoleID = "amnesiac"
	RoleWerewolf  RoleID = "werewolf"
	RoleAlphaWolf RoleID = "alpha_wolf"
	RoleVenomfang RoleID = "venomfang"

	RoleBrewer   RoleID = "brewer"
	RoleEmpath   RoleID = "empath"
	RoleMarksman RoleID = "marksman"

	RoleWretch  RoleID = "wretch"
	RoleOutcast RoleID = "outcast"
	RoleSaint   RoleID = "saint"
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
				Summary:    "Each night, choose a living player and receive a vague omen — a shadow may mean Pack, misled, or affected.",
				Ability:    "Each night, choose a living player other than yourself. You learn whether a shadow hangs over them. A shadow can mean Pack-aligned, Misled, or under an effect; no shadow means they are clear of those influences.",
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
				Summary:    "Learn a small hint about whether a player stirred in the night; some trails are hard to read.",
				Ability:    "Each night, choose a living player other than yourself. You learn whether they left tracks in the night. Misled players and players under an effect return an unclear trail, so this is only a hint.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleMedium,
				Name:       "Medium",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Once per game, sense whether a dead player walked in the night.",
				Ability:    "Once per game at night, choose a dead player. You learn only whether they had a night action (a vague hint about their role), never their exact role.",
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
				ID:         RoleBrewer,
				Name:       "Brewer",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Each night, make a player drunk so their ability fails and may give false information.",
				Ability:    "Each night, choose a living player other than yourself. They are Drunk tonight and through the next day: their ability fails, and if it would give information they receive a plausible false result.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleEmpath,
				Name:       "Empath",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Each night, receive a vague hint about whether a living neighbour carries a shadow.",
				Ability:    "Each night, you wake and learn whether at least one of your two closest living neighbours registers as Pack-aligned. You are not told which neighbour or how many; Outcast also registers as a shadow.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleMarksman,
				Name:       "Marksman",
				Team:       TeamVillage,
				Category:   "villager",
				Summary:    "Once per game during the day, shoot a player. If they are Pack, they die.",
				Ability:    "Once per game during the day, choose a living player other than yourself and publicly take a shot at them. If they are Pack-aligned, they die. If not, nothing happens. The shot is spent either way.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleAmnesiac,
				Name:       "Amnesiac",
				Team:       TeamVillage,
				Category:   "misled",
				Summary:    "You believe you are a different Village role that is not in play, and receive plausible false results.",
				Ability:    "You are Village-aligned. The Keeper tells you that you are a different Village role not assigned to you. You receive plausible but arbitrary results for that role. Your real ability does nothing.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleWerewolf,
				Name:       "Werewolf",
				Team:       TeamPack,
				Category:   "pack",
				Summary:    "From Night 2, choose a player to kill. The Pack wins when no Village-aligned players remain.",
				Ability:    "On Night 1 you wake only to recognise your Pack and no kill happens. From Night 2, choose a living player other than yourself each night. They die unless protected. You win with the Pack when no Village-aligned players remain alive.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleVenomfang,
				Name:       "Venomfang",
				Team:       TeamPack,
				Category:   "pack",
				Summary:    "Each night, poison a player so their ability fails and may give false information.",
				Ability:    "Each night, choose a living player other than yourself. They are Poisoned tonight and through the next day: their ability fails, and if it would give information they receive a plausible false result. You win with the Pack.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleWretch,
				Name:       "Wretch",
				Team:       TeamVillage,
				Category:   "misled",
				Summary:    "When you die, the Keeper secretly makes one living player permanently Drunk.",
				Ability:    "You are Village-aligned. When you die, the Keeper secretly chooses one living player to become permanently Drunk: their ability fails and they may receive plausible false information for the rest of the game. Nobody is told who. If you are Drunk or Poisoned when you die, this does nothing.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleOutcast,
				Name:       "Outcast",
				Team:       TeamVillage,
				Category:   "misled",
				Summary:    "You register as Pack to information abilities, but you are Village-aligned.",
				Ability:    "You are Village-aligned. Seer and Empath treat you as Pack-aligned. You have no active ability.",
				Provenance: "generic-open",
			},
			{
				ID:         RoleSaint,
				Name:       "Saint",
				Team:       TeamVillage,
				Category:   "misled",
				Summary:    "If you are banished during the day, the Pack wins immediately.",
				Ability:    "You are Village-aligned. If you are banished by a day charge while not Drunk or Poisoned, the Pack wins immediately.",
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
			RoleBrewer:    1,
			RoleEmpath:    1,
			RoleMarksman:  1,
			RoleAmnesiac:  1,
			RoleWretch:    1,
			RoleOutcast:   1,
			RoleSaint:     1,
			RoleWerewolf:  1,
			RoleAlphaWolf: 1,
			RoleVenomfang: 1,
		},
		NightOrder: []RoleID{
			RoleAlphaWolf,
			RoleVenomfang,
			RoleBrewer,
			RoleWerewolf,
			RoleBodyguard,
			RoleSeer,
			RoleTracker,
			RoleEmpath,
			RoleMedium,
		},
		SetupTables: map[int][]RoleID{
			5:  {RoleWerewolf, RoleSeer, RoleBodyguard, RoleHunter, RoleAmnesiac},
			6:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleAmnesiac},
			7:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleEmpath, RoleWretch},
			8:  {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleEmpath, RoleBrewer, RoleWretch},
			9:  {RoleWerewolf, RoleVenomfang, RoleSeer, RoleBodyguard, RoleTracker, RoleEmpath, RoleBrewer, RoleMedium, RoleOutcast},
			10: {RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleTracker, RoleEmpath, RoleBrewer, RoleMarksman, RoleMedium, RoleSaint},
		},
	}
}
