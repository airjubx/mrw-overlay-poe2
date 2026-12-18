// Package stashlog keeps the last read of each stash tab the player had
// read, so that the next read of a tab can be told from the one before it:
// what came in and what went out. Nothing here reads the screen.
package stashlog

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"poe2filter/internal/prices"
)

const fileVersion = 1

// maxTabs is how many tabs a league keeps; the one read longest ago goes.
const maxTabs = 60

// Slot is one stash slot holding a listed item: its middle in the game's
// client area, in heights of that area (so that a read at another size
// compares), the item's English name and its stack as read. Unsure tells a
// figure of the stack may be missing.
type Slot struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Name   string  `json:"name"`
	Count  int     `json:"count"`
	Unsure bool    `json:"unsure,omitempty"`
}

// Scan is one read of a tab: its slots, their side (heights of the client
// area) and how many filled slots held an item that could not be told.
type Scan struct {
	At      time.Time `json:"at"`
	Side    float64   `json:"side"`
	Slots   []Slot    `json:"slots"`
	Unknown int       `json:"unknown,omitempty"`
}

// Tab is a stash tab as its reads know it: the latest read, and a name
// given when it was first read.
type Tab struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Last Scan   `json:"last"`
}

type file struct {
	Version int               `json:"version"`
	Leagues map[string][]*Tab `json:"leagues"`
}

// Store is the local file of stash reads.
type Store struct {
	mu   sync.Mutex
	path string
	data *file
}

// New opens the store at dataDir/data/stash_scans.json; the file is read on
// first use.
func New(dataDir string) *Store {
	return &Store{path: filepath.Join(dataDir, "data", "stash_scans.json")}
}

func (s *Store) load() *file {
	if s.data != nil {
		return s.data
	}
	f := &file{}
	if raw, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(raw, f)
	}
	if f.Leagues == nil {
		f.Leagues = map[string][]*Tab{}
	}
	f.Version = fileVersion
	s.data = f
	return f
}

func (s *Store) save() error {
	raw, err := json.Marshal(s.load())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return prices.WriteFileAtomic(s.path, raw)
}

// Record keeps a read. It is a tab's next read when it holds enough of what
// that tab's last read held, slot for slot (Same); before is then that last
// read. Otherwise it starts a tab named name (numbered when the name is
// taken) and before is nil.
func (s *Store) Record(league string, sc Scan, name string) (tab Tab, before *Scan, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.load()
	tabs := f.Leagues[league]
	var found *Tab
	best := 0.0
	for _, t := range tabs {
		if share := Same(t.Last, sc); share >= sameShare && share > best {
			found, best = t, share
		}
	}
	if found != nil {
		last := found.Last
		before = &last
		found.Last = sc
		return *found, before, s.save()
	}
	t := &Tab{ID: sc.At.UnixNano(), Name: freeName(tabs, name), Last: sc}
	tabs = append(tabs, t)
	if len(tabs) > maxTabs {
		sort.SliceStable(tabs, func(i, j int) bool { return tabs[i].Last.At.After(tabs[j].Last.At) })
		tabs = tabs[:maxTabs]
	}
	f.Leagues[league] = tabs
	return *t, nil, s.save()
}

// Tabs returns the league's tabs, the one read last first.
func (s *Store) Tabs(league string) []Tab {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Tab
	for _, t := range s.load().Leagues[league] {
		out = append(out, *t)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Last.At.After(out[j].Last.At) })
	return out
}

// Forget drops a tab's reads; the tab's next read starts it anew.
func (s *Store) Forget(league string, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.load()
	kept := f.Leagues[league][:0]
	for _, t := range f.Leagues[league] {
		if t.ID != id {
			kept = append(kept, t)
		}
	}
	f.Leagues[league] = kept
	return s.save()
}

func freeName(tabs []*Tab, name string) string {
	taken := map[string]bool{}
	for _, t := range tabs {
		taken[t.Name] = true
	}
	if !taken[name] {
		return name
	}
	for n := 2; ; n++ {
		if next := name + " " + strconv.Itoa(n); !taken[next] {
			return next
		}
	}
}

// sameShare is how much of the smaller read's slots must hold the same item
// in the same place for two reads to be of one tab. Loot goes into empty
// slots and selling empties some, so most of a tab stays where it was
// between two reads; another tab shares next to nothing, slot for slot.
const sameShare = 0.5

// Same is the share of the smaller read's slots that hold the same item at
// the same place in the other read; 0 when the slots are of different
// sizes (a quad tab against a plain one) or either read is empty.
func Same(a, b Scan) float64 {
	if len(a.Slots) == 0 || len(b.Slots) == 0 || a.Side <= 0 || b.Side <= 0 {
		return 0
	}
	if r := a.Side / b.Side; r < 0.87 || r > 1.15 {
		return 0
	}
	reach := 0.4 * math.Min(a.Side, b.Side)
	used := make([]bool, len(b.Slots))
	same := 0
	for _, x := range a.Slots {
		for j, y := range b.Slots {
			if !used[j] && x.Name == y.Name && math.Abs(x.X-y.X) <= reach && math.Abs(x.Y-y.Y) <= reach {
				used[j] = true
				same++
				break
			}
		}
	}
	return float64(same) / float64(min(len(a.Slots), len(b.Slots)))
}

// Change is how many of an item a tab held at two reads. Unsure tells that
// a stack of it was not read for sure in either: the difference is then a
// guess, and is left out of what the change is worth.
type Change struct {
	Name   string
	Before int
	After  int
	Unsure bool
}

// Totals adds a read's stacks up by item.
func Totals(sc Scan) map[string]int {
	out := map[string]int{}
	for _, s := range sc.Slots {
		out[s.Name] += max(1, s.Count)
	}
	return out
}

// Changes lists the items whose number differs between two reads of a tab,
// those with the largest difference first.
func Changes(before, after Scan) []Change {
	b, a := Totals(before), Totals(after)
	unsure := map[string]bool{}
	for _, sc := range []Scan{before, after} {
		for _, s := range sc.Slots {
			if s.Unsure {
				unsure[s.Name] = true
			}
		}
	}
	names := map[string]bool{}
	for n := range b {
		names[n] = true
	}
	for n := range a {
		names[n] = true
	}
	var out []Change
	for n := range names {
		if b[n] != a[n] {
			out = append(out, Change{Name: n, Before: b[n], After: a[n], Unsure: unsure[n]})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		di, dj := abs(out[i].After-out[i].Before), abs(out[j].After-out[j].Before)
		if di != dj {
			return di > dj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
