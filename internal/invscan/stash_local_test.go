package invscan

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"testing"
	"time"
)

// TestLocalStash finds the slots of a stash tab screenshot (INVSCAN_SHOT) and
// names their items from the app's icon cache (INVSCAN_CACHE, the folder of
// cached icons) and the trade site's list (INVSCAN_STATIC, trade_static.json).
func TestLocalStash(t *testing.T) {
	shot, cache, static := os.Getenv("INVSCAN_SHOT"), os.Getenv("INVSCAN_CACHE"), os.Getenv("INVSCAN_STATIC")
	if shot == "" || cache == "" || static == "" {
		t.Skip("INVSCAN_SHOT, INVSCAN_CACHE and INVSCAN_STATIC not set")
	}
	f, err := os.Open(shot)
	if err != nil {
		t.Fatal(err)
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(static)
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Result []struct {
			ID      string
			Entries []struct{ ID, Text, Image string }
		}
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	var sources []Source
	for _, g := range list.Result {
		for _, e := range g.Entries {
			if e.Image != "" && InScope(g.ID) {
				sources = append(sources, Source{Entry: Entry{ID: e.ID, Name: e.Text, Group: g.ID}, URL: "https://web.poecdn.com" + e.Image})
			}
		}
	}
	icons, err := IconCache{Dir: cache}.Load(context.Background(), sources)
	t.Logf("%d icons (%v)", len(icons), err)

	b := src.Bounds()
	pic := FromImage(src, b)
	start := time.Now()
	// The shot is the left of a game client area 2160 pixels high.
	area := StashArea(2160).Intersect(b)
	// INVSCAN_AREA: the part of the shot to read instead, "x0,y0,x1,y1".
	if at := os.Getenv("INVSCAN_AREA"); at != "" {
		var x0, y0, x1, y1 int
		if _, err := fmt.Sscanf(at, "%d,%d,%d,%d", &x0, &y0, &x1, &y1); err != nil {
			t.Fatal(err)
		}
		area = image.Rect(x0, y0, x1, y1).Intersect(b)
	}
	pic = pic.crop(area)
	kind := Plain
	if os.Getenv("INVSCAN_QUAD") != "" {
		kind = Quad
	}
	slots, sure := StashSlots(pic, 2160, kind)
	for i, r := range slots {
		t.Logf("slot %2d sure %v %4d,%4d light %.0f", i, i < sure, r.Min.X+area.Min.X, r.Min.Y+area.Min.Y, light(pic, r))
	}
	t.Logf("%d slots (%d by their ground) in %v", len(slots), sure, time.Since(start))
	if len(slots) == 0 {
		t.Fatal("no slots")
	}
	m := NewMatcher(icons, slots[0].Dx())
	// INVSCAN_ALL: what every slot shows, whether or not it passes.
	if os.Getenv("INVSCAN_ALL") != "" {
		for i, r := range slots {
			res := m.classify(pic.crop(r.Inset(-Pad(float64(r.Dx())))), 0, 0)
			t.Logf("all %2d sure %-5v %4d,%4d light %3.0f  %-34s shape %.2f around %.2f margin %.2f", i, i < sure, r.Min.X+area.Min.X, r.Min.Y+area.Min.Y, light(pic, r), res.Entries[0].Name, res.Score, res.Around, res.Margin)
		}
	}
	start = time.Now()
	read := m.ReadSlots(pic, slots, sure)
	t.Logf("%d items in %v", len(read), time.Since(start))
	// INVSCAN_OUT: the items as JSON, in the shot's own pixels.
	if out := os.Getenv("INVSCAN_OUT"); out != "" {
		type item struct {
			Name       string
			Names      []string
			X, Y, W, H int
			Stack      int
			Corner     int
			Unsure     bool
		}
		var items []item
		for _, s := range read {
			it := item{Name: s.Entries[0].Name, X: s.Rect.Min.X + area.Min.X, Y: s.Rect.Min.Y + area.Min.Y, W: s.Rect.Dx(), H: s.Rect.Dy(), Stack: s.Stack, Corner: s.Corner, Unsure: s.Unsure}
			for _, e := range s.Entries {
				it.Names = append(it.Names, e.Name)
			}
			if e, ok := Pick(s.Entries, s.Marks); ok {
				it.Name = e.Name
			}
			items = append(items, it)
		}
		raw, _ := json.Marshal(items)
		if err := os.WriteFile(out, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range read {
		t.Logf("%4d,%4d  %-38s shape %.2f around %.2f margin %.2f  x%d unsure %v", s.Rect.Min.X, s.Rect.Min.Y, s.Entries[0].Name, s.Score, s.Around, s.Margin, s.Stack, s.Unsure)
	}
}
