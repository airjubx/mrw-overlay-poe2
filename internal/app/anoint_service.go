package app

import (
	"context"
	"strings"
	"time"

	"poe2filter/internal/anoint"
	"poe2filter/internal/overlay"
)

// AnointSheet is the anoint lookup's list: every passive an amulet can be
// anointed with and what its three emotions cost at the filter's prices.
// Emotions are the thirteen emotions with their prices; a passive names its
// three by their keys. Game is the game version the recipes were read from.
type AnointSheet struct {
	Notables    []anoint.Cost         `json:"notables"`
	Emotions    []anoint.EmotionPrice `json:"emotions"`
	DivineEx    float64               `json:"divineEx"`
	League      string                `json:"league"`
	GeneratedAt time.Time             `json:"generatedAt"`
	Game        string                `json:"game"`
}

// AnointQuote is the anoint of one amulet with its cost, and the Divine
// rate to show it with.
type AnointQuote struct {
	anoint.Priced
	DivineEx float64 `json:"divineEx"`
}

// anointPricer prices anoints from the filter's price list, with the
// emotions' art from the trade site's currency list when it is loaded.
func (s *AppService) anointPricer() (*anoint.Pricer, float64) {
	snap := s.eng.Prices()
	var images map[string]string
	if catalog, err := s.overlayCatalog.Load(context.Background()); err == nil {
		images = make(map[string]string, len(catalog.Currencies))
		for _, e := range catalog.Currencies {
			if key := strings.ToLower(e.Text); images[key] == "" {
				images[key] = e.Image
			}
		}
	}
	return anoint.NewPricer(anoint.Load(), snap, images), overlay.QuoteCurrency(snap, "Divine Orb").DivineEx
}

// Anoints lists every anoint with its cost. Nothing goes online: the recipes
// are the app's own table and the prices the filter's.
func (s *AppService) Anoints() AnointSheet {
	pricer, divine := s.anointPricer()
	sheet := AnointSheet{Notables: pricer.Costs(), Emotions: pricer.Emotions(), DivineEx: divine, Game: anoint.Load().Game}
	if snap := s.eng.Prices(); snap != nil {
		sheet.League, sheet.GeneratedAt = snap.League, snap.GeneratedAt
	}
	return sheet
}

// AnointOf prices the anoint a trade stat names (the "Allocates #" enchant
// of a price-checked amulet, whatever language the game runs in); nil when
// the stat is no anoint the table knows.
func (s *AppService) AnointOf(statID string) *AnointQuote {
	notable, ok := anoint.Load().ByStatID(statID)
	if !ok {
		return nil
	}
	pricer, divine := s.anointPricer()
	return &AnointQuote{Priced: pricer.Price(notable), DivineEx: divine}
}
