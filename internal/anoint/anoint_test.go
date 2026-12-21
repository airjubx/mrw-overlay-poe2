package anoint

import (
	"strings"
	"testing"

	"poe2filter/internal/prices"
)

func TestEmbeddedTableReads(t *testing.T) {
	table, err := Parse(embeddedJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Emotions) != 13 {
		t.Errorf("emotions = %d, want 13", len(table.Emotions))
	}
	if len(table.Notables) < 900 {
		t.Errorf("passives = %d, want the whole tree's", len(table.Notables))
	}
	// The order of the three counts, so no two passives share a recipe.
	seen := map[string]string{}
	for _, n := range table.Notables {
		key := strings.Join(n.Recipe, ">")
		if other, dup := seen[key]; dup {
			t.Errorf("%s and %s share the recipe %s", other, n.Name, key)
		}
		seen[key] = n.Name
		if len(n.Stats) == 0 {
			t.Errorf("%s has no stat lines", n.Name)
		}
		for _, line := range n.Stats {
			if strings.ContainsAny(line, "[]{}\n") || strings.TrimSpace(line) != line || line == "" {
				t.Errorf("%s: line %q is not plain text", n.Name, line)
			}
		}
	}
}

const sample = `{"version":1,"game":"1.0.0.5.3","built":"2026-12-20T14:07:24Z",
"emotions":[{"key":"Ire","item":"Diluted Liquid Ire"},{"key":"Envy","item":"Liquid Envy"},{"key":"Isolation","item":"Concentrated Liquid Isolation"}],
"notables":[
 {"id":56666,"name":"Thaumaturgic Generator","stats":["A"],"recipe":["Ire","Ire","Envy"]},
 {"id":7777,"name":"Breaking Point","stats":["B","C"],"recipe":["Envy","Isolation","Ire"]}
]}`

func TestParseRefusesBrokenTables(t *testing.T) {
	for name, raw := range map[string]string{
		"another version":  strings.Replace(sample, `"version":1`, `"version":2`, 1),
		"no build time":    strings.Replace(sample, `"built":"2026-12-20T14:07:24Z",`, ``, 1),
		"unknown emotion":  strings.Replace(sample, `"Isolation","Ire"]`, `"Fear","Ire"]`, 1),
		"two emotions":     strings.Replace(sample, `["Ire","Ire","Envy"]`, `["Ire","Envy"]`, 1),
		"an id twice":      strings.Replace(sample, `"id":7777`, `"id":56666`, 1),
		"a nameless entry": strings.Replace(sample, `"name":"Breaking Point"`, `"name":""`, 1),
		"no passives":      `{"version":1,"built":"2026-12-20T14:07:24Z","emotions":[{"key":"Ire","item":"Diluted Liquid Ire"}],"notables":[]}`,
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
	if _, err := Parse([]byte(sample)); err != nil {
		t.Fatalf("the sample itself: %v", err)
	}
}

func TestByStatIDTakesOnlyTheEnchant(t *testing.T) {
	table, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := table.ByStatID("enchant.stat_2954116742|56666"); !ok || n.Name != "Thaumaturgic Generator" {
		t.Errorf("anoint = %q, %v", n.Name, ok)
	}
	for _, id := range []string{
		"explicit.stat_2954116742|56666", // rolled on the item, not anointed
		"fractured.stat_2954116742|56666",
		"enchant.stat_2954116742|1",   // a passive the table lacks
		"enchant.stat_2954116742|x",   // no number
		"enchant.stat_2954116742",     // no option
		"enchant.stat_1234567|56666",  // another stat
		"enchant.stat_29541167420|56", // a longer stat number
	} {
		if n, ok := table.ByStatID(id); ok {
			t.Errorf("%s was read as %s", id, n.Name)
		}
	}
}

func TestPriceAddsTheThreeEmotions(t *testing.T) {
	table, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	snap := &prices.Snapshot{Currency: []prices.CurrencyPrice{
		{Name: "Diluted Liquid Ire", ValueEx: 0.75},
		{Name: "liquid envy", ValueEx: 8},
		{Name: "Ancient Liquid Envy", ValueEx: 3},
		{Name: "Concentrated Liquid Isolation", ValueEx: 0}, // listed, but with no price
	}}
	p := NewPricer(table, snap, map[string]string{"liquid envy": "/envy.png"})

	// Ire twice and Envy once: 0.75 + 0.75 + 8.
	generator, _ := table.ByID(56666)
	got := p.Price(generator)
	if !got.Complete || got.TotalEx != 9.5 || len(got.Emotions) != 3 {
		t.Errorf("Thaumaturgic Generator = %+v", got)
	}
	if got.Emotions[0].Item != "Diluted Liquid Ire" || got.Emotions[2].ValueEx != 8 || got.Emotions[2].Image != "/envy.png" {
		t.Errorf("emotions = %+v", got.Emotions)
	}

	// Isolation has no price: the total is what the other two cost, and the
	// answer says it is not the whole cost.
	breaking, _ := table.ByID(7777)
	got = p.Price(breaking)
	if got.Complete || got.TotalEx != 8.75 {
		t.Errorf("Breaking Point = %+v", got)
	}
	if got.Emotions[1].Found || got.Emotions[1].Item != "Concentrated Liquid Isolation" {
		t.Errorf("unpriced emotion = %+v", got.Emotions[1])
	}

	// The list carries the same totals, and the emotions their prices in
	// the table's order.
	costs := p.Costs()
	if len(costs) != 2 || costs[0].TotalEx != 9.5 || costs[1].Complete {
		t.Errorf("costs = %+v", costs)
	}
	if e := p.Emotions(); len(e) != 3 || e[0].Key != "Ire" || e[0].ValueEx != 0.75 || e[2].Found {
		t.Errorf("emotions = %+v", e)
	}

	// No price list: nothing is priced, nothing is called complete.
	for _, n := range NewPricer(table, nil, nil).Costs() {
		if n.Complete || n.TotalEx != 0 {
			t.Errorf("%s priced without a price list: %+v", n.Name, n)
		}
	}
}

func TestUsePutsADownloadedTableInPlace(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	if Load() != embedded() {
		t.Fatal("the built-in table is not the one in use")
	}
	table, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	Use(table)
	if len(Load().Notables) != 2 {
		t.Error("the downloaded table is not in use")
	}
	Use(nil)
	if Load() != embedded() {
		t.Error("the built-in table did not come back")
	}
	if EmbeddedBuilt().IsZero() {
		t.Error("the built-in table has no build time")
	}
}
