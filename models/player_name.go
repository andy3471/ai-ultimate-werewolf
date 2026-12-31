package models

var playerNamePool = []string{
	"Mara", "Felix", "June", "Oren", "Silas", "Nora", "Hazel", "Ivo", "Tessa", "Bram",
	"Lena", "Casper", "Rowan", "Maeve", "Aldric", "Freya", "Corwin", "Elspeth", "Gideon", "Isolde",
	"Jasper", "Kestrel", "Lyra", "Magnus", "Nessa", "Orla", "Percival", "Quinn", "Rosalind", "Soren",
	"Thea", "Ulric", "Vesper", "Wren", "Yarrow", "Zeke", "Astrid", "Brannoc", "Cora", "Dax",
	"Elowen", "Fen", "Greer", "Hollis", "Ines", "Jory", "Kael", "Lark", "Maren", "Nolan",
	"Odette", "Pippa", "Rhys", "Sabine", "Talon", "Una", "Varek", "Wilhelmina", "Ysolt", "Zora",
}

func NextPlayerName(existing []string) string {
	used := make(map[string]bool, len(existing))
	for _, name := range existing {
		used[name] = true
	}
	for _, name := range playerNamePool {
		if !used[name] {
			return name
		}
	}
	for i := 2; ; i++ {
		name := playerNamePool[(len(used)+i)%len(playerNamePool)] + " " + string(rune('0'+i%10))
		if !used[name] {
			return name
		}
	}
}
