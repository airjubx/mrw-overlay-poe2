package overlay

import (
	"sort"
	"strings"
	"time"

	"poe2filter/internal/prices"
)

// RateSheet is the price list's basic currencies in Exalted Orbs, with the
// three currencies listings are priced in set apart, for a window that
// converts between them.
type RateSheet struct {
	League      string    `json:"league"`
	GeneratedAt time.Time `json:"generatedAt"`
	DivineEx    float64   `json:"divineEx"`
	ChaosEx     float64   `json:"chaosEx"`
	// Main holds Divine, Chaos and Exalted, in that order, each only when its
	// rate is known.
	Main []RateRow `json:"main"`
	// Rows are the other basic currencies, dearest first.
	Rows []RateRow `json:"rows"`
}

// RateRow is one currency of a RateSheet.
type RateRow struct {
	Name    string  `json:"name"`
	Image   string  `json:"image"`
	ValueEx float64 `json:"valueEx"`
}

// listRates are the Divine and Chaos rates in Exalted Orbs. The list's own
// prices win over Rates when it has them: the listed values come from the same
// source, while Rates may come from another one and would mix two markets in
// one figure.
func listRates(snap *prices.Snapshot) (divineEx, chaosEx float64) {
	divineEx, chaosEx = snap.Rates.DivineEx, snap.Rates.ChaosEx
	for _, c := range snap.Currency {
		switch {
		case c.ValueEx <= 0:
		case strings.EqualFold(c.Name, "Divine Orb"):
			divineEx = c.ValueEx
		case strings.EqualFold(c.Name, "Chaos Orb"):
			chaosEx = c.ValueEx
		}
	}
	return divineEx, chaosEx
}

// Rates builds the sheet from the snapshot. The icons are the trade site's
// currency list; a currency it does not carry has no image.
func Rates(snap *prices.Snapshot, icons []CurrencyEntry) RateSheet {
	sheet := RateSheet{Main: []RateRow{}, Rows: []RateRow{}}
	if snap == nil {
		return sheet
	}
	image := make(map[string]string, len(icons))
	for _, e := range icons {
		key := strings.ToLower(e.Text)
		if image[key] == "" {
			image[key] = e.Image
		}
	}
	row := func(name string, valueEx float64) RateRow {
		return RateRow{Name: name, Image: image[strings.ToLower(name)], ValueEx: valueEx}
	}

	sheet.League, sheet.GeneratedAt = snap.League, snap.GeneratedAt
	sheet.DivineEx, sheet.ChaosEx = listRates(snap)
	if sheet.DivineEx > 0 {
		sheet.Main = append(sheet.Main, row("Divine Orb", sheet.DivineEx))
	}
	if sheet.ChaosEx > 0 {
		sheet.Main = append(sheet.Main, row("Chaos Orb", sheet.ChaosEx))
	}
	sheet.Main = append(sheet.Main, row("Exalted Orb", 1))

	seen := map[string]bool{"divine orb": true, "chaos orb": true, "exalted orb": true}
	for _, c := range snap.Currency {
		key := strings.ToLower(c.Name)
		if c.ValueEx <= 0 || seen[key] || !strings.EqualFold(c.Category, "currency") {
			continue
		}
		seen[key] = true
		sheet.Rows = append(sheet.Rows, row(c.Name, c.ValueEx))
	}
	sort.SliceStable(sheet.Rows, func(i, j int) bool {
		if sheet.Rows[i].ValueEx != sheet.Rows[j].ValueEx {
			return sheet.Rows[i].ValueEx > sheet.Rows[j].ValueEx
		}
		return sheet.Rows[i].Name < sheet.Rows[j].Name
	})
	return sheet
}
