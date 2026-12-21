package app

import (
	"image"
	"sync"
	"time"

	"poe2filter/internal/overlay"
	"poe2filter/internal/prices"
	"poe2filter/internal/ritual"
)

// ritualShowFor is how long the list of a Ritual's favours stays over the
// game after the last look. Unlike the price labels it stays through clicks
// (a favour is bought with one) and through the next press of the shortcut,
// which looks at the next favour; Escape, which closes the Favours window
// too, takes it away.
const ritualShowFor = 3 * time.Minute

// ritualIdleReset is how long a list outlives its last look: a Favours
// window is done with in minutes, and the next Ritual starts a new list even
// where the game's log cannot tell the maps apart.
const ritualIdleReset = 20 * time.Minute

// RitualView is the list of a Ritual's favours: each favour looked at with
// the shortcut, the best worth per 1,000 Tribute first, and the Tribute the
// player has. Last names the favour just looked at. Note is "hover" when the
// window is open but no favour was under the cursor, "unread" when a favour
// was but its name could not be read. ClearKey is the shortcut that empties
// the list.
type RitualView struct {
	Entries    []ritual.Entry `json:"entries"`
	Available  int            `json:"available"`
	BasketEx   float64        `json:"basketEx"`
	BasketCost int            `json:"basketCost"`
	Last       string         `json:"last"`
	Note       string         `json:"note"`
	ClearKey   string         `json:"clearKey"`
}

type ritualState struct {
	mu      sync.Mutex
	session ritual.Session
}

// ritualKnown lists what the price list can value among a Ritual's favours:
// its currency (omens, orbs, runes…) by name, and its uniques by name and
// base.
func ritualKnown(snap *prices.Snapshot) []ritual.Known {
	if snap == nil {
		return nil
	}
	known := make([]ritual.Known, 0, len(snap.Currency)+2*len(snap.UniqueBases))
	for _, c := range snap.Currency {
		if c.ValueEx > 0 {
			known = append(known, ritual.Known{Name: c.Name, ValueEx: c.ValueEx})
		}
	}
	for base, b := range snap.UniqueBases {
		for _, u := range b.Uniques {
			if u.ValueEx > 0 {
				known = append(known, ritual.Known{Name: u.Name, Base: base, ValueEx: u.ValueEx})
			}
		}
	}
	return known
}

// ritualView reads the Favours window out of the lines of one screen read
// (pixels of the game's client area, whose size is size) and adds the favour
// under the cursor to the list. ok is false when the window is not on
// screen: the read is then some other panel's.
func (s *AppService) ritualView(lines []overlay.OcrLine, size image.Point) (ExpeditionView, bool) {
	snap := s.eng.Prices()
	favour := ritual.Look(lines, image.Rectangle{Max: size}, ritualKnown(snap))
	if !favour.Shown {
		return ExpeditionView{}, false
	}
	place := ""
	if path, _ := s.gameLog.Load().(string); path != "" {
		if a, ok := overlay.CurrentArea(path); ok {
			place = a.ID + "|" + a.Seed
		}
	}
	s.overlayMu.RLock()
	clearKey := s.overlaySettings.ExpeditionUndoHotkey
	s.overlayMu.RUnlock()
	now := time.Now()

	s.ritual.mu.Lock()
	sess := &s.ritual.session
	if sess.Len() > 0 && (place != "" && sess.Place != "" && place != sess.Place || now.Sub(sess.Last) > ritualIdleReset) {
		sess.Clear()
	}
	if place != "" {
		sess.Place = place
	}
	last := sess.Add(favour, now)
	entries, sum := sess.Entries()
	s.ritual.mu.Unlock()

	view := RitualView{Entries: entries, Available: sum.Available, BasketEx: sum.BasketEx, BasketCost: sum.BasketCost, Last: last, ClearKey: clearKey}
	switch {
	case !favour.Hovered:
		view.Note = "hover"
	case last == "":
		view.Note = "unread"
	}
	return ExpeditionView{Ritual: &view, DivineEx: overlay.QuoteCurrency(snap, "Divine Orb").DivineEx}, true
}

// ritualShowing tells whether the labels on screen are a Ritual's list.
func (s *AppService) ritualShowing() bool {
	s.expedition.mu.Lock()
	defer s.expedition.mu.Unlock()
	return s.expedition.up && s.expedition.view.Ritual != nil
}

// clearRitual empties the list of a Ritual's favours and takes it off the
// screen; false when no such list is up.
func (s *AppService) clearRitual() bool {
	if !s.ritualShowing() {
		return false
	}
	s.ritual.mu.Lock()
	s.ritual.session.Clear()
	s.ritual.mu.Unlock()
	s.hideExpedition()
	return true
}
