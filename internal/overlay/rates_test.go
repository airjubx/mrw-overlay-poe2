package overlay

import (
	"testing"

	"poe2filter/internal/prices"
)

func TestRates(t *testing.T) {
	snap := &prices.Snapshot{
		League: "Test League",
		Rates:  prices.Rates{DivineEx: 250, ChaosEx: 12},
		Currency: []prices.CurrencyPrice{
			{Name: "Vaal Orb", Category: "currency", ValueEx: 4},
			{Name: "Divine Orb", Category: "currency", ValueEx: 300},
			{Name: "Orb of Annulment", Category: "currency", ValueEx: 80},
			{Name: "Exalted Orb", Category: "currency", ValueEx: 1},
			{Name: "Greater Rune of Leadership", Category: "runes", ValueEx: 900},
			{Name: "Regal Shard", Category: "currency", ValueEx: 0},
			{Name: "Orb of Chance", Category: "Currency", ValueEx: 12},
		},
	}
	icons := []CurrencyEntry{
		{ID: "divine", Text: "Divine Orb", Image: "divine.png"},
		{ID: "annul", Text: "Orb of Annulment", Image: "annul.png"},
	}

	sheet := Rates(snap, icons)
	if sheet.League != "Test League" || sheet.DivineEx != 300 || sheet.ChaosEx != 12 {
		t.Fatalf("sheet = %+v, want the list's Divine price and the Chaos rate", sheet)
	}
	wantMain := []RateRow{
		{Name: "Divine Orb", Image: "divine.png", ValueEx: 300},
		{Name: "Chaos Orb", ValueEx: 12},
		{Name: "Exalted Orb", ValueEx: 1},
	}
	if len(sheet.Main) != len(wantMain) {
		t.Fatalf("main = %+v, want %+v", sheet.Main, wantMain)
	}
	for i, want := range wantMain {
		if sheet.Main[i] != want {
			t.Errorf("main[%d] = %+v, want %+v", i, sheet.Main[i], want)
		}
	}
	// Other categories, unpriced rows and the three main currencies stay out;
	// the rest come dearest first.
	wantRows := []RateRow{
		{Name: "Orb of Annulment", Image: "annul.png", ValueEx: 80},
		{Name: "Orb of Chance", ValueEx: 12},
		{Name: "Vaal Orb", ValueEx: 4},
	}
	if len(sheet.Rows) != len(wantRows) {
		t.Fatalf("rows = %+v, want %+v", sheet.Rows, wantRows)
	}
	for i, want := range wantRows {
		if sheet.Rows[i] != want {
			t.Errorf("rows[%d] = %+v, want %+v", i, sheet.Rows[i], want)
		}
	}
}

func TestRatesWithoutPrices(t *testing.T) {
	sheet := Rates(nil, nil)
	if sheet.Main == nil || sheet.Rows == nil || len(sheet.Main) != 0 || len(sheet.Rows) != 0 {
		t.Fatalf("sheet = %+v, want empty lists", sheet)
	}

	// A list without rates still knows what an Exalted Orb is worth.
	sheet = Rates(&prices.Snapshot{}, nil)
	if len(sheet.Main) != 1 || sheet.Main[0].Name != "Exalted Orb" || sheet.DivineEx != 0 {
		t.Fatalf("sheet = %+v, want Exalted alone", sheet)
	}
}
