package app

import (
	"log"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"poe2filter/internal/overlay"
)

// The app's windows are web pages, and every loaded page is a process of its
// own that keeps tens of megabytes. Only the tray panel is made when the app
// starts; any other window is made the first time it is wanted and stays
// from then on, hidden while it is not. Until then it answers like a hidden
// window: it is not visible, has no native handle and hears no events.
//
// A window is made hidden and shown only once its page is up, so it never
// shows blank, and what was asked of it meanwhile is done then (open, with).

// pageWait is how long a page may take before its window is used anyway.
const pageWait = 5 * time.Second

// pageStep is one of the things a new window has to get through before it
// can be shown.
type pageStep uint8

const (
	pageMade    pageStep = 1 << iota // the native window is there and placed
	pageRuntime                      // the page's script runs and hears events
	pageLoaded                       // the page has loaded
	pageDone    = pageMade | pageRuntime | pageLoaded
)

// onLeave is what becomes of a window when the player leaves the game for
// another program. Every window says so when it is added: one that was
// forgotten would stay on top of the browser.
type onLeave uint8

const (
	// stays: an ordinary window, or a box, which its own sync hides.
	stays onLeave = iota
	// hides: a window over the game that is opened by a key and closed.
	hides
)

type page struct {
	window       application.Window
	leave        onLeave
	asked        bool     // being made, or made
	steps        pageStep // passed so far
	ready        bool     // to be used like any window
	confine      bool     // kept inside the game window while it is dragged
	clickThrough bool     // let mouse events pass through to the game
	alwaysOnTop  bool     // keep window above the game
	transparent  bool     // transparent GTK4 window background
	then         func()   // what was last asked of it while it was not ready
}

type pages struct {
	mu      sync.Mutex
	of      map[application.Window]*page
	running bool // the app runs, so windows can be made
	// making lets one window be made at a time.
	making sync.Mutex
	// make makes the native window and starts loading its page (replaced in
	// tests).
	make func(application.Window)
}

// add takes a window to be made when it is first wanted. Closing it only
// hides it; closed, when set, is called first.
func (p *pages) add(opt application.WebviewWindowOptions, leave onLeave, closed func()) application.Window {
	w := application.NewWindow(opt)
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if closed != nil {
			closed()
		}
		w.Hide()
		e.Cancel()
	})
	pg := p.track(w, leave)
	pg.clickThrough = opt.IgnoreMouseEvents
	pg.alwaysOnTop = opt.AlwaysOnTop
	pg.transparent = opt.BackgroundType == application.BackgroundTypeTransparent
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { p.pass(pg, pageRuntime) })
	w.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) { p.pass(pg, pageLoaded) })
	w.OnWindowEvent(events.Linux.WindowLoadFinished, func(*application.WindowEvent) { p.pass(pg, pageLoaded) })
	return w
}

func (p *pages) track(w application.Window, leave onLeave) *page {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.of == nil {
		p.of = map[application.Window]*page{}
	}
	pg := &page{window: w, leave: leave}
	p.of[w] = pg
	return pg
}

// hiding are the windows on screen that go when the player leaves the game.
func (p *pages) hiding() []application.Window {
	p.mu.Lock()
	var out []application.Window
	for w, pg := range p.of {
		if pg.leave == hides && pg.ready {
			out = append(out, w)
		}
	}
	p.mu.Unlock()
	return slices.DeleteFunc(out, func(w application.Window) bool { return !w.IsVisible() })
}

// keepInGame has the windows kept inside the game window while the player
// drags or sizes them.
func (p *pages) keepInGame(windows ...application.Window) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, w := range windows {
		if pg := p.of[w]; pg != nil {
			pg.confine = true
		}
	}
}

// start is called once the app runs: windows wanted before that are made now.
func (p *pages) start() {
	p.mu.Lock()
	p.running = true
	var due []*page
	for _, pg := range p.of {
		if pg.then != nil && !pg.asked {
			pg.asked = true
			due = append(due, pg)
		}
	}
	p.mu.Unlock()
	for _, pg := range due {
		go p.build(pg)
	}
}

// isReady tells whether w can be used now: its page is up, or it is a window
// made when the app started.
func (p *pages) isReady(w application.Window) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	pg := p.of[w]
	return pg == nil || pg.ready
}

// open tells whether w can be used now. If not, it is made, and then is
// called once it can be; asked again before that, only the last then is.
// It never waits, so it may be called with locks held.
func (p *pages) open(w application.Window, then func()) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	pg := p.of[w]
	if pg == nil || pg.ready {
		return true
	}
	pg.then = then
	if p.running && !pg.asked {
		pg.asked = true
		go p.build(pg)
	}
	return false
}

// with does what is asked of w: at once when w can be used, otherwise as
// soon as it can (open).
func (p *pages) with(w application.Window, do func()) {
	if p.open(w, do) {
		do()
	}
}

func (p *pages) build(pg *page) {
	p.making.Lock()
	p.make(pg.window)
	p.making.Unlock()
	time.AfterFunc(pageWait, func() {
		if !p.isReady(pg.window) {
			log.Printf("window %s: its page is not up after %s", pg.window.Name(), pageWait)
			p.pass(pg, pageDone)
		}
	})
	p.pass(pg, pageMade)
}

// pass notes that pg got through steps; with the last of them the window can
// be used, and does what was asked of it meanwhile.
func (p *pages) pass(pg *page, steps pageStep) {
	p.mu.Lock()
	had := pg.steps
	pg.steps |= steps
	done := had != pageDone && pg.steps == pageDone
	confine := pg.confine
	clickThrough := pg.clickThrough
	alwaysOnTop := pg.alwaysOnTop
	transparent := pg.transparent
	p.mu.Unlock()
	if !done {
		return
	}
	if application.Get() != nil {
		application.InvokeSync(func() {
			hwnd := uintptr(pg.window.NativeWindow())
			overlay.RegisterWindow(hwnd, clickThrough, alwaysOnTop, transparent)
			if confine {
				// The window procedure must be replaced on the UI thread.
				overlay.Confine(hwnd)
			}
		})
	}
	p.mu.Lock()
	pg.ready = true
	then := pg.then
	pg.then = nil
	p.mu.Unlock()
	if then != nil {
		then()
	}
}
