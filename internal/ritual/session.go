package ritual

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// What became of a favour, as far as the Tribute told.
const (
	StateBought   = "bought"
	StateDeferred = "deferred"
)

// Entry is one favour looked at.
type Entry struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	// ValueEx is the worth of the whole stack in Exalted Orbs; with Priced
	// false the price list does not know the favour (a rare, a magic item)
	// and ValueEx is 0.
	ValueEx float64 `json:"valueEx"`
	Priced  bool    `json:"priced"`
	// Cost is the Tribute it costs, 0 when only its defer tooltip was read.
	Cost int `json:"cost"`
	// DeferTotal is the Tribute deferring it takes and Discount what of
	// that comes off its cost the next time; 0 when not read and no cost to
	// tell them from. DeferGuess marks a DeferTotal worked out as a tenth
	// of the cost (rounded up) rather than read off the tooltip.
	DeferTotal int  `json:"deferTotal"`
	Discount   int  `json:"discount"`
	DeferGuess bool `json:"deferGuess"`
	// PerK is ValueEx per 1,000 Tribute; 0 without a price or a cost.
	PerK float64 `json:"perK"`
	// State is StateBought or StateDeferred once the Tribute fell by what
	// buying or deferring the favour takes; "" otherwise.
	State string `json:"state"`
	// Affordable tells that the Tribute the player has covers Cost. Basket
	// marks the favours that together are worth the most the Tribute can
	// buy (see basket).
	Affordable bool `json:"affordable"`
	Basket     bool `json:"basket"`

	order int
}

// Session is the favours looked at in one Favours window. It lives in
// memory only and is not safe for concurrent use; the caller guards it.
type Session struct {
	entries   []Entry
	available int
	order     int
	// Place is the map the window stands in ("" when unknown) and Last when
	// a favour was last looked at: the caller starts anew in another map or
	// long after.
	Place string
	Last  time.Time
}

func key(name string, count int) string {
	return strings.ToLower(strings.TrimSpace(name)) + "|" + strconv.Itoa(count)
}

// Add takes in one look at the window and returns the name of the favour it
// was about, "" when none was under the cursor.
//
// The Tribute the player has is settled first: when it fell since the last
// look by exactly what buying one favour of the list takes, that favour was
// bought; failing that, by what deferring one takes, it was deferred. A fall
// that fits no favour, or more than one, marks nothing.
//
// The favour under the cursor then joins the list. Looked at again it
// replaces its first entry, the cost and the deferral figures each kept from
// the look that read them (the tooltip shows one or the other).
func (s *Session) Add(f Favour, now time.Time) string {
	s.Last = now
	if f.Available > 0 && !truncated(s.available, f.Available) {
		if s.available > f.Available {
			s.settle(s.available - f.Available)
		}
		s.available = f.Available
	}
	if !f.Hovered || f.Name == "" {
		return ""
	}
	e := Entry{Name: f.Name, Count: max(f.Count, 1), ValueEx: f.ValueEx, Priced: f.Priced,
		Cost: f.Cost, DeferTotal: f.DeferTotal, Discount: f.Discount}
	if !e.Priced {
		e.ValueEx = 0
	}
	s.order++
	e.order = s.order
	if i := slices.IndexFunc(s.entries, func(o Entry) bool { return key(o.Name, o.Count) == key(e.Name, e.Count) }); i >= 0 {
		old := s.entries[i]
		// What this look did not read is kept from the earlier one, unless
		// the two no longer go together: a favour deferred since then costs
		// less, and its old deferral figures are not its new ones.
		switch {
		case e.Cost == 0 && fits(old.Cost, e.DeferTotal):
			e.Cost = old.Cost
		case e.DeferTotal == 0 && fits(e.Cost, old.DeferTotal):
			e.DeferTotal, e.Discount = old.DeferTotal, old.Discount
		}
		// Seen in the window again, it is there to be had: an earlier mark
		// was of another copy.
		e.order = old.order
		s.entries[i] = e
	} else {
		s.entries = append(s.entries, e)
	}
	return e.Name
}

// truncated tells a reading that is the last one with its leading digits
// lost ("158" after "12.158": the number half under a tooltip), which is a
// misread and no Tribute spent.
func truncated(full, n int) bool {
	a, b := strconv.Itoa(full), strconv.Itoa(n)
	return full > n && len(b) < len(a) && strings.HasSuffix(a, b)
}

// fits tells whether a cost and a deferral total may be the same favour's:
// either is unknown, or the total is a tenth of the cost, give or take the
// rounding.
func fits(cost, deferTotal int) bool {
	if cost == 0 || deferTotal == 0 {
		return true
	}
	d := deferTotal - (cost+9)/10
	return d >= -2 && d <= 2
}

// deferCost is the Tribute deferring e takes: read off its tooltip, or else
// a tenth of its cost rounded up (770 took 77 and 1,950 took 195).
func deferCost(e Entry) (total int, guess bool) {
	if e.DeferTotal > 0 {
		return e.DeferTotal, false
	}
	if e.Cost > 0 {
		return (e.Cost + 9) / 10, true
	}
	return 0, false
}

// settle marks the one favour the Tribute's fall by spent fits.
func (s *Session) settle(spent int) {
	only := func(fits func(Entry) bool) int {
		at := -1
		for i, e := range s.entries {
			if e.State != "" || !fits(e) {
				continue
			}
			if at >= 0 {
				return -1
			}
			at = i
		}
		return at
	}
	if i := only(func(e Entry) bool { return e.Cost == spent }); i >= 0 {
		s.entries[i].State = StateBought
		return
	}
	if i := only(func(e Entry) bool { d, _ := deferCost(e); return d == spent }); i >= 0 {
		s.entries[i].State = StateDeferred
	}
}

// Available is the Tribute the player has, 0 when never read.
func (s *Session) Available() int { return s.available }

// Len is the number of favours looked at.
func (s *Session) Len() int { return len(s.entries) }

// Clear empties the session.
func (s *Session) Clear() { *s = Session{} }

// Summary is the list's bottom line: the Tribute the player has and the
// basket's worth and cost.
type Summary struct {
	Available  int     `json:"available"`
	BasketEx   float64 `json:"basketEx"`
	BasketCost int     `json:"basketCost"`
}

// Entries are the favours looked at, in the order the list shows them, with
// what the list tells of each:
//
//   - PerK is the worth per 1,000 Tribute, ValueEx / Cost * 1000;
//   - the favours still to be had come first, the best PerK on top; those
//     with a price but no cost follow by worth, then the ones without a
//     price, then the ones bought or deferred;
//   - Affordable and Basket are told by the Tribute the player has, and are
//     left unset when that was never read.
func (s *Session) Entries() ([]Entry, Summary) {
	out := slices.Clone(s.entries)
	for i := range out {
		e := &out[i]
		e.PerK = 0
		if e.Priced && e.Cost > 0 {
			e.PerK = e.ValueEx / float64(e.Cost) * 1000
		}
		if total, guess := deferCost(*e); e.DeferTotal == 0 && total > 0 {
			e.DeferTotal, e.DeferGuess = total, guess
		}
		e.Affordable = s.available > 0 && e.Cost > 0 && e.Cost <= s.available
	}
	rank := func(e Entry) int {
		switch {
		case e.State != "":
			return 3
		case e.Priced && e.Cost > 0:
			return 0
		case e.Priced:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(out, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(b.PerK, a.PerK), cmp.Compare(b.ValueEx, a.ValueEx), cmp.Compare(a.order, b.order))
	})
	sum := Summary{Available: s.available}
	for _, i := range basket(out, s.available) {
		out[i].Basket = true
		sum.BasketEx += out[i].ValueEx
		sum.BasketCost += out[i].Cost
	}
	return out, sum
}

// basketMost is how many favours the basket is worked out over: every way
// of choosing among them is tried, 2^20 at most.
const basketMost = 20

// basket picks, among the favours still to be had that have a price and a
// cost, the ones worth the most together that the Tribute covers: every
// choice of them is tried and the dearest kept, the cheaper of two worth
// the same. Taking favours by their worth per Tribute from the top does not
// always find it: with 100 Tribute, one favour of 60 Tribute worth 7 and two
// of 50 worth 5 each, the first has the best worth per Tribute, yet the two
// others together are worth more. It returns their places in entries.
func basket(entries []Entry, available int) []int {
	var open []int
	for i, e := range entries {
		if e.State == "" && e.Priced && e.ValueEx > 0 && e.Cost > 0 && e.Cost <= available {
			open = append(open, i)
		}
	}
	if len(open) > basketMost {
		open = open[:basketMost] // the best worth per Tribute, as sorted
	}
	bestMask, bestValue, bestCost := 0, 0.0, 0
	for mask := 1; mask < 1<<len(open); mask++ {
		value, cost := 0.0, 0
		for bit, i := range open {
			if mask&(1<<bit) != 0 {
				value += entries[i].ValueEx
				cost += entries[i].Cost
			}
		}
		if cost > available {
			continue
		}
		if value > bestValue+1e-9 || value > bestValue-1e-9 && cost < bestCost {
			bestMask, bestValue, bestCost = mask, value, cost
		}
	}
	var out []int
	for bit, i := range open {
		if bestMask&(1<<bit) != 0 {
			out = append(out, i)
		}
	}
	return out
}
