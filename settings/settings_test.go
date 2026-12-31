package settings

import "testing"

func TestBrewerIsMisledCategory(t *testing.T) {
	role, ok := StarterWerewolves().Role(RoleBrewer)
	if !ok {
		t.Fatal("Brewer should exist in Howl Night")
	}
	if role.Team != TeamVillage || role.Category != "misled" {
		t.Fatalf("Brewer = team %q category %q, want village-aligned misled", role.Team, role.Category)
	}
}

func TestStarterWerewolvesHasCompleteDeterministicSetups(t *testing.T) {
	setting := StarterWerewolves()
	if setting.ID != StarterWerewolvesID || setting.Name == "" || setting.Monster != "Werewolves" {
		t.Fatalf("unexpected setting identity: %+v", setting)
	}
	if setting.MinPlayers != 5 || setting.MaxPlayers != 10 {
		t.Fatalf("player range = %d-%d", setting.MinPlayers, setting.MaxPlayers)
	}

	for count := setting.MinPlayers; count <= setting.MaxPlayers; count++ {
		roles, err := setting.SetupFor(count)
		if err != nil {
			t.Fatalf("setup %d: %v", count, err)
		}
		if len(roles) != count {
			t.Fatalf("setup %d has %d roles", count, len(roles))
		}

		pack := 0
		for _, roleID := range roles {
			role, ok := setting.Role(roleID)
			if !ok {
				t.Fatalf("setup %d references unknown role %q", count, roleID)
			}
			if role.Team == TeamPack {
				pack++
			}
		}
		if pack != 2 && count > 5 {
			t.Fatalf("setup %d has %d pack roles, want 2", count, pack)
		}
		if count == 5 && pack != 1 {
			t.Fatalf("setup 5 has %d pack roles, want 1", pack)
		}
	}

	if _, err := setting.SetupFor(4); err == nil {
		t.Fatal("expected 4-player setup to fail")
	}
	if _, ok := Get(StarterWerewolvesID); !ok {
		t.Fatal("expected registry lookup to find Howl Night")
	}
}

func TestValidateSetup(t *testing.T) {
	setting := StarterWerewolves()
	for count := setting.MinPlayers; count <= setting.MaxPlayers; count++ {
		roles, err := setting.SetupFor(count)
		if err != nil {
			t.Fatal(err)
		}
		if err := setting.ValidateSetup(roles); err != nil {
			t.Fatalf("recommended setup %d invalid: %v", count, err)
		}
	}

	cases := []struct {
		name  string
		roles []RoleID
	}{
		{"too few players", []RoleID{RoleWerewolf, RoleSeer, RoleBodyguard}},
		{"missing werewolf", []RoleID{RoleSeer, RoleBodyguard, RoleTracker, RoleHunter, RoleAmnesiac}},
		{"wrong pack count", []RoleID{RoleWerewolf, RoleAlphaWolf, RoleSeer, RoleBodyguard, RoleHunter}},
		{"duplicate unique role", []RoleID{RoleWerewolf, RoleSeer, RoleSeer, RoleBodyguard, RoleHunter}},
		{"unknown role", []RoleID{RoleWerewolf, RoleID("witch"), RoleSeer, RoleBodyguard, RoleHunter}},
	}
	for _, tc := range cases {
		if err := setting.ValidateSetup(tc.roles); err == nil {
			t.Errorf("%s: expected invalid setup", tc.name)
		}
	}
}

func TestSetupForReturnsCopy(t *testing.T) {
	setting := StarterWerewolves()
	first, err := setting.SetupFor(5)
	if err != nil {
		t.Fatal(err)
	}
	first[0] = RoleHunter
	second, err := setting.SetupFor(5)
	if err != nil {
		t.Fatal(err)
	}
	if second[0] != RoleWerewolf {
		t.Fatalf("setup table was mutated: %v", second)
	}
}
