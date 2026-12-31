package models

import (
	"hash/fnv"
	"math/rand"
	"strings"
)

var gameNameAdjectives = []string{
	"Ashen",
	"Bleak",
	"Blood",
	"Broken",
	"Crimson",
	"Cursed",
	"Dark",
	"Dusk",
	"Eerie",
	"Feral",
	"Frozen",
	"Gilded",
	"Gloomy",
	"Golden",
	"Haunted",
	"Hollow",
	"Howling",
	"Iron",
	"Lunar",
	"Midnight",
	"Misty",
	"Moonlit",
	"Obsidian",
	"Pale",
	"Phantom",
	"Quiet",
	"Raven",
	"Restless",
	"Silver",
	"Silent",
	"Smoldering",
	"Starless",
	"Stormy",
	"Thorned",
	"Twilight",
	"Veiled",
	"Whispering",
	"Wild",
	"Withered",
	"Wolfish",
}

var gameNameNouns = []string{
	"Barrow",
	"Cabin",
	"Cairn",
	"Canyon",
	"Chapel",
	"Clearing",
	"Council",
	"Crossroads",
	"Dawn",
	"Dell",
	"Ember",
	"Forest",
	"Glen",
	"Grave",
	"Grove",
	"Harbor",
	"Hearth",
	"Hollow",
	"Hound",
	"Keep",
	"Lantern",
	"Manor",
	"Marsh",
	"Meadow",
	"Mill",
	"Mire",
	"Moon",
	"Orchard",
	"Outpost",
	"Pass",
	"Ridge",
	"River",
	"Ruins",
	"Shrine",
	"Square",
	"Tavern",
	"Thicket",
	"Tower",
	"Trail",
	"Vale",
	"Verdict",
	"Village",
	"Watch",
	"Well",
	"Woods",
}

func GenerateGameName() string {
	adjective := gameNameAdjectives[rand.Intn(len(gameNameAdjectives))]
	noun := gameNameNouns[rand.Intn(len(gameNameNouns))]

	return adjective + " " + noun
}

func (g Game) DisplayName() string {
	if name := strings.TrimSpace(g.Name); name != "" {
		return name
	}

	return deterministicGameName(g.ID)
}

func deterministicGameName(id string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(id))
	seed := hash.Sum32()
	adjective := gameNameAdjectives[int(seed)%len(gameNameAdjectives)]
	noun := gameNameNouns[int(seed/uint32(len(gameNameAdjectives)))%len(gameNameNouns)]

	return adjective + " " + noun
}
