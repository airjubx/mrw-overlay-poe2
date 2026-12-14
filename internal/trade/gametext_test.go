package trade

import (
	"encoding/json"
	"strings"
	"testing"
)

// A listing as the trade site's fetch sends it (the shape of a real Refined
// Trap listing, 2026-12-14), written out as the game's Ctrl+C text.
func TestGameTextOfAListing(t *testing.T) {
	raw := `{"result":[{"id":"a1b2c3d4e5f60718","listing":{"indexed":"2026-12-14T10:00:00Z","account":{"name":"seller#0000"},"price":{"amount":1,"currency":"exalted"}},
"item":{"name":"Victory Instrument","typeLine":"Refined Trap","baseType":"Refined Trap","rarity":"Rare","ilvl":70,"identified":true,"corrupted":true,
"properties":[{"name":"[Quality]","values":[["+20%",1]]},{"name":"Physical Damage","values":[["36-59",0]]}],
"grantedSkills":[{"name":"Grants Skill","values":[["Shrapnel Trap",25]]}],
"requirements":[{"name":"Level","values":[["61",0]],"type":62},{"name":"[Dexterity|Dex]","values":[["54",0]],"type":64},{"name":"[Intelligence|Int]","values":[["64",0]],"type":65}],
"enchantMods":[{"description":"Allocates [Shrapnel]"}],
"implicitMods":[{"description":"+1 to [Trap] [Limit]"}],
"explicitMods":[{"description":"Adds 49 to 66 [Fire|Fire] Damage"},{"description":"15% increased [Speed|Attack Speed]","domain":"fractured"},{"description":"Gain 35 Life per enemy killed","domain":"desecrated"}],
"runeMods":[{"description":"+10% to [Resistances|Cold Resistance]"}]}}]}`
	var fetched evaluatedFetchResponse
	if err := json.Unmarshal([]byte(raw), &fetched); err != nil {
		t.Fatal(err)
	}
	listings := evaluatedListings(fetched, "")
	if len(listings) != 1 {
		t.Fatalf("%d listings", len(listings))
	}
	got := GameText(listings[0].Item)
	want := `Rarity: Rare
Victory Instrument
Refined Trap
--------
Quality: +20% (augmented)
--------
Requires: Level 61, 54 Dex, 64 Int
--------
Item Level: 70
--------
Allocates Shrapnel (enchant)
+10% to Cold Resistance (rune)
--------
Grants Skill: Shrapnel Trap (implicit)
+1 to Trap Limit (implicit)
--------
Adds 49 to 66 Fire Damage
15% increased Attack Speed (fractured)
Gain 35 Life per enemy killed (desecrated)
--------
Corrupted`
	if got != want {
		t.Fatalf("game text:\n%s\n\nwant:\n%s", got, want)
	}
	// The same item after a trip through the window (JSON, unexported fields lost).
	b, _ := json.Marshal(listings[0].Item)
	var back EvaluatedItem
	json.Unmarshal(b, &back)
	if GameText(back) != want {
		t.Fatalf("after JSON:\n%s", GameText(back))
	}
}

func TestGameTextMagicAndUnique(t *testing.T) {
	magic := GameText(EvaluatedItem{Name: "Athlete's Sirenscale Gloves of Archaeology", BaseType: "Sirenscale Gloves", Rarity: "Magic"})
	if !strings.HasPrefix(magic, "Rarity: Magic\nAthlete's Sirenscale Gloves of Archaeology") || strings.Contains(magic, "\nSirenscale Gloves\n") {
		t.Fatalf("magic:\n%s", magic)
	}
	unique := GameText(EvaluatedItem{Name: "Cospri's Will", BaseType: "Assassin Garb", Rarity: "Unique", Unidentified: true})
	if unique != "Rarity: Unique\nCospri's Will\nAssassin Garb\n--------\nUnidentified" {
		t.Fatalf("unique:\n%s", unique)
	}
}

func TestEnglishBase(t *testing.T) {
	if !EnglishBase("Refined Trap") || !EnglishBase("Plumed Cap") {
		t.Fatal("English bases not known")
	}
	if EnglishBase("Verfeinerte Falle") || EnglishBase("") {
		t.Fatal("a name that is no English base passed")
	}
}
