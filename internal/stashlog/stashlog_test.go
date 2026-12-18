package stashlog

import (
	"testing"
	"time"
)

func scan(at int, side float64, slots ...Slot) Scan {
	return Scan{At: time.Unix(int64(1_700_000_000+at), 0), Side: side, Slots: slots}
}

func slot(col, row int, name string, count int) Slot {
	return Slot{X: 0.05 + 0.05*float64(col), Y: 0.15 + 0.056*float64(row), Name: name, Count: count}
}

func TestRecordFollowsATab(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)
	essences := scan(0, 0.044, slot(0, 0, "Essence of the Body", 1), slot(1, 0, "Greater Essence of the Body", 4), slot(1, 1, "Greater Essence of the Mind", 6))
	tab, before, err := store.Record("League", essences, "Essences")
	if err != nil || before != nil || tab.Name != "Essences" {
		t.Fatalf("first read = %+v, %v, %v", tab, before, err)
	}
	// Loot went in and a stack was sold: still that tab.
	later := scan(600, 0.044, slot(1, 0, "Greater Essence of the Body", 7), slot(1, 1, "Greater Essence of the Mind", 6), slot(1, 2, "Greater Essence of Ruin", 2))
	again, before, err := store.Record("League", later, "Essences")
	if err != nil || before == nil || again.ID != tab.ID || !before.At.Equal(essences.At) {
		t.Fatalf("second read = %+v, %+v, %v", again, before, err)
	}
	// The same items in other slots are another tab, and so is a tab of
	// other things; a name already taken gets a number.
	other := scan(700, 0.044, slot(5, 5, "Greater Essence of the Body", 7), slot(6, 5, "Greater Essence of the Mind", 6))
	moved, before, _ := store.Record("League", other, "Essences")
	if before != nil || moved.ID == tab.ID || moved.Name != "Essences 2" {
		t.Fatalf("a tab laid out differently = %+v, %+v", moved, before)
	}
	currency := scan(800, 0.044, slot(1, 0, "Exalted Orb", 40), slot(1, 1, "Chaos Orb", 12))
	if cur, before, _ := store.Record("League", currency, "Currency"); before != nil || cur.Name != "Currency" {
		t.Fatalf("another tab = %+v, %+v", cur, before)
	}
	// Another league knows none of them.
	if _, before, _ := store.Record("Other", later, "Essences"); before != nil {
		t.Fatal("a league's tab was found in another league")
	}
	// The file is read back.
	tabs := New(dir).Tabs("League")
	if len(tabs) != 3 || tabs[0].Name != "Currency" || tabs[2].ID != tab.ID || len(tabs[2].Last.Slots) != 3 {
		t.Fatalf("tabs = %+v", tabs)
	}
	if err := store.Forget("League", tab.ID); err != nil || len(store.Tabs("League")) != 2 {
		t.Fatalf("forget: %v, %d tabs", err, len(store.Tabs("League")))
	}
}

func TestSame(t *testing.T) {
	a := scan(0, 0.044, slot(0, 0, "Exalted Orb", 3), slot(1, 0, "Chaos Orb", 5), slot(2, 0, "Vaal Orb", 1), slot(3, 0, "Regal Orb", 2))
	// Read a few pixels off, counts changed: the same tab.
	b := a
	b.Slots = nil
	for _, s := range a.Slots {
		s.X += 0.004
		s.Count++
		b.Slots = append(b.Slots, s)
	}
	if got := Same(a, b); got != 1 {
		t.Errorf("the same tab read again = %v", got)
	}
	// Half emptied and refilled with loot: still half the same.
	c := scan(0, 0.044, slot(0, 0, "Exalted Orb", 3), slot(1, 0, "Chaos Orb", 5), slot(4, 0, "Divine Orb", 1), slot(5, 0, "Orb of Chance", 2), slot(6, 0, "Orb of Alchemy", 9))
	if got := Same(a, c); got != 0.5 {
		t.Errorf("half kept = %v", got)
	}
	// Another item in a slot is not that slot.
	d := scan(0, 0.044, slot(0, 0, "Chaos Orb", 3), slot(1, 0, "Exalted Orb", 5))
	if got := Same(a, d); got != 0 {
		t.Errorf("items swapped = %v", got)
	}
	// A quad tab's slots are half the size.
	q := a
	q.Side = 0.022
	if Same(a, q) != 0 || Same(a, Scan{}) != 0 {
		t.Error("slots of another size, or no slots, are no tab to compare")
	}
}

func TestChanges(t *testing.T) {
	before := scan(0, 0.044, slot(0, 0, "Exalted Orb", 30), slot(1, 0, "Exalted Orb", 10), slot(2, 0, "Chaos Orb", 5), slot(3, 0, "Vaal Orb", 1), slot(4, 0, "Regal Orb", 2))
	after := scan(60, 0.044, slot(0, 0, "Exalted Orb", 55), slot(2, 0, "Chaos Orb", 5), slot(4, 0, "Regal Orb", 1), slot(5, 0, "Divine Orb", 0))
	after.Slots[2].Unsure = true
	got := Changes(before, after)
	want := []Change{
		{Name: "Exalted Orb", Before: 40, After: 55},
		{Name: "Divine Orb", Before: 0, After: 1}, // a stack with no figure is one
		{Name: "Regal Orb", Before: 2, After: 1, Unsure: true},
		{Name: "Vaal Orb", Before: 1, After: 0},
	}
	if len(got) != len(want) {
		t.Fatalf("changes = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
