package anoint

import (
	"strings"

	"poe2filter/internal/prices"
)

// EmotionPrice is an emotion with its price. Found is false when the price
// list does not carry it, ValueEx then 0. Image is its art, "" when unknown.
type EmotionPrice struct {
	Key     string  `json:"key"`
	Item    string  `json:"item"`
	ValueEx float64 `json:"valueEx"`
	Found   bool    `json:"found"`
	Image   string  `json:"image,omitempty"`
}

// Cost is what anointing a passive costs: TotalEx is the sum of its three
// emotions' prices in Exalted Orbs, an emotion named twice counted twice.
// With Complete false one or more had no price, and TotalEx is the least it
// costs rather than the cost.
type Cost struct {
	Notable
	TotalEx  float64 `json:"totalEx"`
	Complete bool    `json:"complete"`
}

// Priced is a Cost with the three emotions behind it, in the recipe's
// order.
type Priced struct {
	Cost
	Emotions []EmotionPrice `json:"emotions"`
}

// Pricer prices recipes from one price list.
type Pricer struct {
	table  *Table
	prices map[string]EmotionPrice // by recipe key
}

// NewPricer reads the emotions' prices out of snap; with a nil snap none
// has a price. images gives an item's art by its lower-cased name and may be
// nil.
func NewPricer(t *Table, snap *prices.Snapshot, images map[string]string) *Pricer {
	p := &Pricer{table: t, prices: make(map[string]EmotionPrice, len(t.Emotions))}
	values := map[string]float64{}
	if snap != nil {
		for _, c := range snap.Currency {
			if c.ValueEx > 0 {
				values[strings.ToLower(c.Name)] = c.ValueEx
			}
		}
	}
	for _, e := range t.Emotions {
		name := strings.ToLower(e.Item)
		v, ok := values[name]
		p.prices[e.Key] = EmotionPrice{Key: e.Key, Item: e.Item, ValueEx: v, Found: ok, Image: images[name]}
	}
	return p
}

// Emotions are the table's emotions with their prices, in the table's order
// (the game's tiers, lowest first).
func (p *Pricer) Emotions() []EmotionPrice {
	out := make([]EmotionPrice, 0, len(p.table.Emotions))
	for _, e := range p.table.Emotions {
		out = append(out, p.prices[e.Key])
	}
	return out
}

// Price works out what anointing n costs, with the emotions it takes.
func (p *Pricer) Price(n Notable) Priced {
	out := Priced{Cost: Cost{Notable: n, Complete: len(n.Recipe) > 0}, Emotions: make([]EmotionPrice, 0, len(n.Recipe))}
	for _, key := range n.Recipe {
		e, ok := p.prices[key]
		if !ok {
			e = EmotionPrice{Key: key, Item: key}
		}
		if e.Found {
			out.TotalEx += e.ValueEx
		} else {
			out.Complete = false
		}
		out.Emotions = append(out.Emotions, e)
	}
	return out
}

// Costs prices every passive of the table, in its order.
func (p *Pricer) Costs() []Cost {
	out := make([]Cost, len(p.table.Notables))
	for i, n := range p.table.Notables {
		out[i] = p.Price(n).Cost
	}
	return out
}
