// Package storeupdate asks the Microsoft Store for a newer version of the
// packaged app and, when the player presses Update, has Windows install it.
// The GitHub release uses package appupdate instead.
package storeupdate

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"poe2filter/internal/appupdate"
)

// Interval is the time between two automatic checks.
const Interval = 6 * time.Hour

// Outcome is how an installation the player started ended while the app was
// still running. Usually Windows closes the app before there is one.
type Outcome int

const (
	Installed Outcome = iota
	Canceled
	Failed
)

// Source is the Microsoft Store. Tests replace it.
type Source interface {
	// Available reports whether the Store has a newer package.
	Available() (bool, error)
	// Install installs the update. Where Windows insists on its own question,
	// that opens over the window.
	Install(window uintptr) (Outcome, error)
}

type Options struct {
	CurrentVersion string
	DataDir        string
	Source         Source
	OnChange       func(appupdate.State)
}

// Manager keeps the update status the panel shows. The Store does not tell
// the new version's number, so LatestVersion stays empty.
type Manager struct {
	opts Options
	mu   sync.Mutex
	st   appupdate.State
}

func New(opts Options) *Manager {
	return &Manager{opts: opts, st: appupdate.State{Status: "idle", CurrentVersion: opts.CurrentVersion, Store: true}}
}

func (m *Manager) State() appupdate.State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st
}

var errBusy = errors.New("an application update is already in progress")

// begin moves to a working status unless another one is running.
func (m *Manager) begin(status string) (previous appupdate.State, err error) {
	m.mu.Lock()
	if m.st.Status == "checking" || m.st.Status == "installing" {
		st := m.st
		m.mu.Unlock()
		return st, errBusy
	}
	previous = m.st
	m.st.Status, m.st.Error = status, ""
	st := m.st
	m.mu.Unlock()
	m.emit(st)
	return previous, nil
}

func (m *Manager) finish(change func(*appupdate.State)) appupdate.State {
	m.mu.Lock()
	change(&m.st)
	st := m.st
	m.mu.Unlock()
	m.emit(st)
	return st
}

func (m *Manager) emit(st appupdate.State) {
	if m.opts.OnChange != nil {
		m.opts.OnChange(st)
	}
}

// Check asks the Store now. A failed check keeps an update found earlier.
func (m *Manager) Check() (appupdate.State, error) {
	previous, err := m.begin("checking")
	if err != nil {
		return previous, err
	}
	found, err := m.opts.Source.Available()
	if err != nil {
		log.Printf("store update: check: %v", err)
	}
	return m.finish(func(st *appupdate.State) {
		switch {
		case err != nil && previous.Status == "available":
			st.Status, st.Error = "available", err.Error()
		case err != nil:
			st.Status, st.Error = "error", err.Error()
		case found:
			st.Status, st.CanInstall = "available", true
		default:
			st.Status, st.CanInstall = "up_to_date", false
		}
		if err == nil {
			st.CheckedAtMs = time.Now().UnixMilli()
		}
	}), err
}

// Install has Windows install the update. It returns only when the app was
// not closed for it: the player declined or it failed.
func (m *Manager) Install(window uintptr) error {
	if m.State().Status != "available" {
		return errors.New("no application update is available")
	}
	if _, err := m.begin("installing"); err != nil {
		return err
	}
	outcome, err := m.opts.Source.Install(window)
	if err == nil && outcome == Installed {
		// The Store also reports success when Windows refused the package, and
		// a real installation closes the app: ask again instead of believing it.
		if found, checkErr := m.opts.Source.Available(); checkErr != nil || found {
			outcome = Failed
		}
	}
	if err == nil && outcome == Failed {
		err = errors.New("the Microsoft Store could not install the update")
	}
	if err != nil {
		log.Printf("store update: install: %v", err)
	}
	m.finish(func(st *appupdate.State) {
		st.Status = "available"
		if err != nil {
			st.Error = err.Error()
		} else if outcome == Installed {
			st.Status, st.CanInstall = "up_to_date", false
		}
	})
	return err
}

type notice struct {
	Version string `json:"notified_version"`
}

// TakeNotification is true once per installed version, across launches.
func (m *Manager) TakeNotification() bool {
	if m.State().Status != "available" {
		return false
	}
	path := filepath.Join(m.opts.DataDir, "store-update.json")
	var seen notice
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &seen)
	}
	if seen.Version == m.opts.CurrentVersion {
		return false
	}
	b, _ := json.Marshal(notice{Version: m.opts.CurrentVersion})
	if err := os.WriteFile(path, b, 0o644); err != nil {
		log.Printf("store update: %v", err)
	}
	return true
}
