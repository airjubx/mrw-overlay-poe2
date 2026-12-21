// Package anoint knows which three Liquid Emotions anoint each passive on an
// amulet, and what they cost at the price list's figures.
//
// The table (data/anoints.json) is made from the game's own files: the
// recipes, the passives' names and ids and the text of their stats. A newer
// one can come with a game data pack (Use).
package anoint

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed data/anoints.json
var embeddedJSON []byte

// Version is the table layout this package reads.
const Version = 1

// allocatesStat is the trade site's "Allocates #" stat; its option is the
// passive's id.
const allocatesStat = "stat_2954116742"

// Emotion is one of the Liquid Emotions: Key as a recipe names it ("Ire"),
// Item the currency that is traded ("Diluted Liquid Ire").
type Emotion struct {
	Key  string `json:"key"`
	Item string `json:"item"`
}

// Notable is a passive an amulet can be anointed with. ID is the passive's
// id on the skill tree, which the trade site's "Allocates #" option carries
// too. Stats are its lines as the game words them. Recipe names the three
// emotions in the order the bench takes them; the order counts, and an
// emotion may be named twice.
type Notable struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Stats  []string `json:"stats"`
	Recipe []string `json:"recipe"`
}

// Table is a parsed anoints.json. Game is the game version it was made
// from, Built when.
type Table struct {
	Version  int       `json:"version"`
	Game     string    `json:"game"`
	Built    time.Time `json:"built"`
	Emotions []Emotion `json:"emotions"`
	Notables []Notable `json:"notables"`

	byID     map[int]int
	emotions map[string]Emotion
}

// Parse reads a table and checks that it can be priced: every passive has an
// id of its own, a name and three emotions the table knows.
func Parse(raw []byte) (*Table, error) {
	t := &Table{}
	if err := json.Unmarshal(raw, t); err != nil {
		return nil, err
	}
	if t.Version != Version {
		return nil, fmt.Errorf("table version %d, this app reads %d", t.Version, Version)
	}
	if t.Built.IsZero() {
		return nil, errors.New("table has no build time")
	}
	if len(t.Emotions) == 0 || len(t.Notables) == 0 {
		return nil, errors.New("table has no emotions or no passives")
	}
	t.emotions = make(map[string]Emotion, len(t.Emotions))
	for _, e := range t.Emotions {
		if e.Key == "" || e.Item == "" {
			return nil, errors.New("an emotion without key or item")
		}
		t.emotions[e.Key] = e
	}
	t.byID = make(map[int]int, len(t.Notables))
	for i, n := range t.Notables {
		if n.ID <= 0 || n.Name == "" {
			return nil, fmt.Errorf("passive %d has no id or name", i)
		}
		if _, dup := t.byID[n.ID]; dup {
			return nil, fmt.Errorf("passive %d is listed twice", n.ID)
		}
		if len(n.Recipe) != 3 {
			return nil, fmt.Errorf("%s: recipe of %d emotions", n.Name, len(n.Recipe))
		}
		for _, key := range n.Recipe {
			if _, ok := t.emotions[key]; !ok {
				return nil, fmt.Errorf("%s: unknown emotion %q", n.Name, key)
			}
		}
		t.byID[n.ID] = i
	}
	return t, nil
}

var embedded = sync.OnceValue(func() *Table {
	t, err := Parse(embeddedJSON)
	if err != nil {
		// The tests read the built-in file; an empty table keeps the rest
		// of the app working should it ever be broken.
		return &Table{byID: map[int]int{}, emotions: map[string]Emotion{}}
	}
	return t
})

var downloaded atomic.Pointer[Table]

// Load returns the table in use: a downloaded one, else the built-in.
func Load() *Table {
	if t := downloaded.Load(); t != nil {
		return t
	}
	return embedded()
}

// EmbeddedBuilt is when the table built into the app was made.
func EmbeddedBuilt() time.Time { return embedded().Built }

// Use puts a downloaded table in place of the built-in one; nil goes back to
// the built-in table.
func Use(t *Table) { downloaded.Store(t) }

// ByID finds a passive by its id.
func (t *Table) ByID(id int) (Notable, bool) {
	i, ok := t.byID[id]
	if !ok {
		return Notable{}, false
	}
	return t.Notables[i], true
}

// ByStatID finds the passive an anoint's trade stat names
// ("enchant.stat_2954116742|56666"). Only the enchant is an anoint: the same
// stat as an explicit or a fractured modifier is a line the item rolled.
func (t *Table) ByStatID(statID string) (Notable, bool) {
	option, ok := strings.CutPrefix(statID, "enchant."+allocatesStat+"|")
	if !ok {
		return Notable{}, false
	}
	id, err := strconv.Atoi(option)
	if err != nil {
		return Notable{}, false
	}
	return t.ByID(id)
}

// Emotion returns the emotion a recipe names.
func (t *Table) Emotion(key string) (Emotion, bool) {
	e, ok := t.emotions[key]
	return e, ok
}
