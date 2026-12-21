package app

import (
	"image"
	"log"
	"sort"
	"sync"
	"time"

	"poe2filter/internal/invscan"
	"poe2filter/internal/overlay"
	"poe2filter/internal/stashlog"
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
	moved = moved && image.Pt(x, y).In(area) && !overlay.MouseButtonDown() && s.stashMayBeOpen()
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

// stashMayBeOpen tells whether the player may be at a stash: in a hideout
// or a town, or where the game's log does not say. In a map there is none,
// and the pointer stays where it is: the tooltip under it may be the favour
// of a Ritual that the same read is for.
func (s *AppService) stashMayBeOpen() bool {
	path, _ := s.gameLog.Load().(string)
	if path == "" {
		return true
	}
	area, ok := overlay.CurrentArea(path)
	return !ok || area.Rest()
}

// readStash finds the listed items of the stash tab in pic (the stash
// panel's part of a game client area height pixels high): the tab is taken
// for a plain one first, then for a quad tab, whose slots are half the
// size. side is the side of the slots read, sure how many slots were found
// by their ground; noIcons tells slots were found but the item pictures
// they are told by are not loaded yet.
func (s *AppService) readStash(pic invscan.Img, height int) (read []invscan.Slot, side, sure int, noIcons bool) {
	for _, kind := range []invscan.Kind{invscan.Plain, invscan.Quad} {
		slots, found := invscan.StashSlots(pic, height, kind)
		if len(slots) == 0 {
			continue
		}
		sure = max(sure, found)
		m := s.invScanMatcher(slots[0].Dx())
		if m == nil {
			noIcons = true
			continue
		}
		if read = m.ReadSlots(pic, slots, found); len(read) > 0 {
			return read, slots[0].Dx(), found, false
		}
	}
	return nil, 0, sure, noIcons
}

// stashView looks for a stash tab in shot (the left of the game's client
// area, height pixels high) and prices the listed items in its slots; ok is
// false when shot shows no stash.
func (s *AppService) stashView(shot *image.RGBA, height int) (view ExpeditionView, ok bool) {
	area := invscan.StashArea(height).Intersect(shot.Bounds())
	pic := invscan.FromImage(shot, area)
	read, _, sure, noIcons := s.readStash(pic, height)
	if noIcons {
		if sure < stashLikely {
			return view, false
		}
		s.loadScanIcons()
		view.Message = "stashLoading"
		return view, true
	}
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

// StashChange is one item whose number in a stash tab differs from the
// tab's read before: how many more (or fewer), one's worth now and the
// difference's. Unsure tells a stack of it was not read for sure in either
// read; the difference is then left out of the change's worth.
type StashChange struct {
	Name    string  `json:"name"`
	Delta   int     `json:"delta"`
	EachEx  float64 `json:"eachEx"`
	TotalEx float64 `json:"totalEx"`
	Unsure  bool    `json:"unsure"`
	Bg      string  `json:"bg"`
	Color   string  `json:"color"`
	Border  string  `json:"border"`
}

// StashScanView is what a read of a stash tab adds to the worth card: the
// tab's name, and against the tab's read before (First: there was none)
// when that was made, what changed and what the change is worth at today's
// prices, both reads valued alike. Guessed counts the changes left out of
// that worth for a stack not read for sure.
type StashScanView struct {
	Tab      string        `json:"tab"`
	First    bool          `json:"first"`
	SinceMs  int64         `json:"sinceMs"`
	Changes  []StashChange `json:"changes"`
	ChangeEx float64       `json:"changeEx"`
	Guessed  int           `json:"guessed"`
}

// stashScanOn tells whether the stash scan's shortcut is in use.
func (s *AppService) stashScanOn() bool {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	return s.overlaySettings.Enabled && s.overlaySettings.StashScan
}

// captureStash reads the open stash tab off the screen once and shows its
// currency's worth, and what changed since that tab was last read, over
// the game; pressed again while that shows, it hides it. The inventory is
// not read.
func (s *AppService) captureStash() {
	if !s.stashScanOn() || s.invScanWindow == nil {
		return
	}
	if s.invScanWindow.IsVisible() {
		s.invScanWindow.Hide()
		return
	}
	if !overlay.IsGameWindow(overlay.ForegroundWindow()) {
		return
	}
	s.invScan.mu.Lock()
	if s.invScan.busy {
		s.invScan.mu.Unlock()
		return
	}
	s.invScan.busy = true
	s.invScan.mu.Unlock()
	defer func() {
		s.invScan.mu.Lock()
		s.invScan.busy = false
		s.invScan.mu.Unlock()
	}()

	client, ok := overlay.GameClient()
	if !ok {
		return
	}
	height := client.Dy()
	area := invscan.StashArea(height)
	view := InvScanView{Stash: &StashScanView{}, Left: float64(area.Max.X) + 0.02*float64(height), Top: float64(area.Min.Y), Scale: float64(height) / 2160}
	if overlay.MouseButtonDown() {
		view.Message = "button"
		s.showInvScan(view, client)
		return
	}
	// Price labels left on the slots would be read as part of them.
	if s.expeditionShowing() {
		s.hideExpedition()
		time.Sleep(expeditionClearFor + invScanSettle)
	}
	restore := s.clearStash()
	img, err := overlay.CaptureScreenRect(area.Add(client.Min))
	restore()
	if err != nil {
		log.Printf("stash scan: screen: %v", err)
		view.Message = "error"
		s.showInvScan(view, client)
		return
	}
	pic := invscan.FromImage(img, img.Bounds())
	read, side, _, noIcons := s.readStash(pic, height)
	if noIcons {
		s.loadScanIcons()
		view.Message = "loading"
		s.showInvScan(view, client)
		return
	}
	if len(read) == 0 {
		view.Message = "stashNone"
		s.showInvScan(view, client)
		return
	}
	snap := s.eng.Prices()
	scan := stashlog.Scan{At: time.Now(), Side: float64(side) / float64(height)}
	groups := map[string]int{}
	for _, slot := range read {
		e, known := invscan.Pick(slot.Entries, slot.Marks)
		if !known {
			e, known = onlyPriced(slot.Entries, snap)
		}
		if !known {
			scan.Unknown++
			continue
		}
		groups[e.Group]++
		at := slot.Rect.Add(area.Min)
		scan.Slots = append(scan.Slots, stashlog.Slot{
			X: float64(at.Min.X+at.Max.X) / 2 / float64(height), Y: float64(at.Min.Y+at.Max.Y) / 2 / float64(height),
			Name: e.Name, Count: slot.Stack, Unsure: slot.Unsure,
		})
	}
	if len(scan.Slots) == 0 {
		view.Message = "stashNone"
		s.showInvScan(view, client)
		return
	}
	tab, before, err := s.stashLog.Record(s.overlayClient.League(), scan, stashTabName(groups, len(scan.Slots)))
	if err != nil {
		log.Printf("stash scan: %v", err)
	}
	s.priceStash(&view, tab.Name, scan, before)
	s.showInvScan(view, client)
}

// stashTabName names a tab first read after the kind of thing most of its
// slots hold (the trade site's exchange section: "Essences", "Currency");
// a tab of several kinds is a plain "Stash".
func stashTabName(groups map[string]int, slots int) string {
	for group, n := range groups {
		if group != "" && n*5 >= slots*3 {
			return group
		}
	}
	return "Stash"
}

// priceStash fills the card with a tab's read: what it holds, item by item,
// and against the read before what changed. Both reads are valued at
// today's prices: the change is what went in and out, not how prices moved.
func (s *AppService) priceStash(view *InvScanView, name string, scan stashlog.Scan, before *stashlog.Scan) {
	snap := s.eng.Prices()
	view.DivineEx = overlay.QuoteCurrency(snap, "Divine Orb").DivineEx
	style := s.expeditionStyler(snap)
	each := func(item string) float64 {
		if q := overlay.QuoteCurrency(snap, item); q.Found {
			return q.ValueEx
		}
		return 0
	}
	view.Unsure = scan.Unknown
	for item, n := range stashlog.Totals(scan) {
		r := InvScanRow{Name: item, Count: n, EachEx: each(item)}
		r.TotalEx = r.EachEx * float64(n)
		if r.EachEx <= 0 {
			view.Unpriced++
		}
		p := ExpeditionPrice{Name: item, ValueEx: r.TotalEx}
		style(&p)
		r.Bg, r.Color, r.Border = p.Bg, p.Color, p.Border
		view.TotalEx += r.TotalEx
		view.Rows = append(view.Rows, r)
	}
	sort.Slice(view.Rows, func(i, j int) bool {
		if view.Rows[i].TotalEx != view.Rows[j].TotalEx {
			return view.Rows[i].TotalEx > view.Rows[j].TotalEx
		}
		return view.Rows[i].Name < view.Rows[j].Name
	})
	st := &StashScanView{Tab: name, First: before == nil}
	view.Stash = st
	if before == nil {
		return
	}
	st.SinceMs = before.At.UnixMilli()
	for _, c := range stashlog.Changes(*before, scan) {
		ch := StashChange{Name: c.Name, Delta: c.After - c.Before, EachEx: each(c.Name), Unsure: c.Unsure}
		ch.TotalEx = ch.EachEx * float64(ch.Delta)
		p := ExpeditionPrice{Name: c.Name, ValueEx: ch.EachEx * float64(max(ch.Delta, -ch.Delta))}
		style(&p)
		ch.Bg, ch.Color, ch.Border = p.Bg, p.Color, p.Border
		if c.Unsure {
			st.Guessed++
		} else {
			st.ChangeEx += ch.TotalEx
		}
		st.Changes = append(st.Changes, ch)
	}
	sort.SliceStable(st.Changes, func(i, j int) bool {
		a, b := st.Changes[i].TotalEx, st.Changes[j].TotalEx
		return max(a, -a) > max(b, -b)
	})
}
