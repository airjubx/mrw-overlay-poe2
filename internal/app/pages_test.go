package app

import (
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// stubWindow stands for a window whose making and loading the test plays.
type stubWindow struct {
	application.Window
	name    string
	visible bool
}

func (w *stubWindow) Name() string { return w.name }

func (w *stubWindow) IsVisible() bool { return w.visible }

// stubPages counts how often each window is made.
func stubPages() (*pages, func(w application.Window) int) {
	var mu sync.Mutex
	made := map[application.Window]int{}
	p := &pages{}
	p.make = func(w application.Window) {
		mu.Lock()
		made[w]++
		mu.Unlock()
	}
	return p, func(w application.Window) int {
		mu.Lock()
		defer mu.Unlock()
		return made[w]
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal(what)
}

func TestPageIsMadeWhenFirstWanted(t *testing.T) {
	p, made := stubPages()
	w, other := &stubWindow{name: "market"}, &stubWindow{name: "craft"}
	pg := p.track(w, hides)
	p.track(other, hides)
	p.start()

	var did []string
	p.with(w, func() { did = append(did, "first") })
	p.with(w, func() { did = append(did, "second") })
	eventually(t, "not made", func() bool { return made(w) == 1 })
	if p.isReady(w) || len(did) != 0 {
		t.Fatalf("used before its page is up: ready %v, did %v", p.isReady(w), did)
	}

	// In whatever order the page comes up, only the last step makes it ready,
	// and only what was asked last is done.
	eventually(t, "made step missing", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return pg.steps&pageMade != 0 })
	p.pass(pg, pageLoaded)
	if p.isReady(w) {
		t.Fatal("ready before the page's script runs")
	}
	p.pass(pg, pageRuntime)
	if !p.isReady(w) || len(did) != 1 || did[0] != "second" {
		t.Fatalf("after loading: ready %v, did %v", p.isReady(w), did)
	}

	// From then on it is used at once, and a page loading again changes nothing.
	p.with(w, func() { did = append(did, "third") })
	p.pass(pg, pageRuntime)
	p.pass(pg, pageLoaded)
	if len(did) != 2 || did[1] != "third" || made(w) != 1 {
		t.Fatalf("later: did %v, made %d times", did, made(w))
	}
	if made(other) != 0 {
		t.Fatal("a window nobody asked for was made")
	}
}

// Asked for before the app runs, a window is made once it does.
func TestPageWantedBeforeTheAppRuns(t *testing.T) {
	p, made := stubPages()
	w := &stubWindow{name: "lootbox"}
	pg := p.track(w, stays)
	done := false
	if p.open(w, func() { done = true }) {
		t.Fatal("ready before it is made")
	}
	time.Sleep(20 * time.Millisecond)
	if made(w) != 0 {
		t.Fatal("made before the app runs")
	}
	p.start()
	eventually(t, "not made at start", func() bool { return made(w) == 1 })
	eventually(t, "made step missing", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return pg.steps&pageMade != 0 })
	p.pass(pg, pageRuntime|pageLoaded)
	if !done {
		t.Fatal("what was asked before the start is lost")
	}
}

// Leaving the game hides the windows that say so and are on screen; one not
// made yet is not asked.
func TestPagesHiddenOnLeave(t *testing.T) {
	p, _ := stubPages()
	p.start()
	build, card, box, unmade := &stubWindow{name: "build", visible: true}, &stubWindow{name: "invscan"}, &stubWindow{name: "lootbox", visible: true}, &stubWindow{name: "craft", visible: true}
	p.pass(p.track(build, hides), pageDone)
	p.pass(p.track(card, hides), pageDone)
	p.pass(p.track(box, stays), pageDone)
	p.track(unmade, hides)
	if got := p.hiding(); len(got) != 1 || got[0] != build {
		t.Fatalf("hidden on leaving: %v, want the build window only", got)
	}
}

// A window the app made itself at start (the tray panel) is used at once.
func TestPageNotTracked(t *testing.T) {
	p, made := stubPages()
	w := &stubWindow{name: "panel"}
	did := false
	p.with(w, func() { did = true })
	if !did || !p.isReady(w) || made(w) != 0 {
		t.Fatalf("did %v, ready %v, made %d", did, p.isReady(w), made(w))
	}
}
