package app

import (
	"image"
	"sync"
	"time"

	"poe2filter/internal/invscan"
	"poe2filter/internal/overlay"
)

// StashLabel is the price label of one stash slot: the slot's square in the
// game's client area (physical pixels), the item in it and what one of it is
// worth. Count is the stack as read off the slot, CountSure whether every
// figure of it was read, TotalEx the stack's worth then. Known is false for
// an item recognised by its picture alone when several share it (an orb's
// tiers) and the slot's figures do not tell which. Below, Bg, Color and
// Border are as on an Expedition label (see ExpeditionPrice).
type StashLabel struct {
	Name      string  `json:"name"`
	Known     bool    `json:"known"`
	EachEx    float64 `json:"eachEx"`
	Count     int     `json:"count"`
	CountSure bool    `json:"countSure"`
	TotalEx   float64 `json:"totalEx"`
	Below     bool    `json:"below"`
	Bg        string  `json:"bg"`
	Color     string  `json:"color"`
	Border    string  `json:"border"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	W         float64 `json:"w"`
	H         float64 `json:"h"`
}

// stashLikely is how many slots found by their ground make the picture a
// stash tab for sure, before any item in them could be told.
const stashLikely = 3

// clearStash gets the stash panel's part of the screen ready for the read
// that follows: the boxes the app lays over it are kept out of the read, and
// a pointer resting on it is moved to the panel's title, since an item's
// tooltip hides the slots behind it. The returned function puts both back;
// it does so once, however often it is called.
func (s *AppService) clearStash() func() {
	client, ok := overlay.GameClient()
	if !ok {
		return func() {}
	}
	area := invscan.StashArea(client.Dy()).Add(client.Min)
	boxes := s.boxesOutOfRead(area)
	x, y, moved := overlay.CursorPosition()
	moved = moved && image.Pt(x, y).In(area) && !overlay.MouseButtonDown()
	if moved {
		rest := invscan.StashRest(client.Dy()).Add(client.Min)
		overlay.MoveCursor(rest.X, rest.Y)
		time.Sleep(invScanSettle)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if moved {
				overlay.MoveCursor(x, y)
			}
			boxes()
		})
	}
}

// stashView looks for a stash tab in shot (the left of the game's client
// area, height pixels high) and prices the listed items in its slots; ok is
// false when shot shows no stash.
func (s *AppService) stashView(shot *image.RGBA, height int) (view ExpeditionView, ok bool) {
	area := invscan.StashArea(height).Intersect(shot.Bounds())
	pic := invscan.FromImage(shot, area)
	slots, sure := invscan.StashSlots(pic, height)
	if len(slots) == 0 {
		return view, false
	}
	m := s.invScanMatcher(slots[0].Dx())
	if m == nil {
		if sure < stashLikely {
			return view, false
		}
		s.loadScanIcons()
		view.Message = "stashLoading"
		return view, true
	}
	read := m.ReadSlots(pic, slots, sure)
	if len(read) == 0 {
		return view, false
	}
	snap := s.eng.Prices()
	view.DivineEx = overlay.QuoteCurrency(snap, "Divine Orb").DivineEx
	threshold := 0.0
	if last := s.eng.State().Last; last != nil {
		threshold = last.ThresholdEx
	}
	style := s.expeditionStyler(snap)
	for _, slot := range read {
		at := slot.Rect.Add(area.Min)
		label := StashLabel{Count: slot.Stack, CountSure: !slot.Unsure,
			X: float64(at.Min.X), Y: float64(at.Min.Y), W: float64(at.Dx()), H: float64(at.Dy())}
		e, known := invscan.Pick(slot.Entries, slot.Marks)
		if !known {
			e, known = onlyPriced(slot.Entries, snap)
		}
		label.Known = known
		if !known {
			label.Name = baseName(slot.Entries)
			view.Stash = append(view.Stash, label)
			continue
		}
		label.Name = e.Name
		if q := overlay.QuoteCurrency(snap, e.Name); q.Found {
			label.EachEx = q.ValueEx
			label.TotalEx = q.ValueEx * float64(max(1, slot.Stack))
			label.Below = threshold > 0 && label.EachEx < threshold
			p := ExpeditionPrice{Name: e.Name, ValueEx: label.EachEx}
			style(&p)
			label.Bg, label.Color, label.Border = p.Bg, p.Color, p.Border
		}
		view.Stash = append(view.Stash, label)
	}
	return view, true
}
