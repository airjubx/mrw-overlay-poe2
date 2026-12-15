package storeupdate

import (
	"errors"
	"testing"

	"poe2filter/internal/appupdate"
)

type fakeStore struct {
	found   bool
	err     error
	outcome Outcome
	window  uintptr
	during  func()
}

func (f *fakeStore) Available() (bool, error) { return f.found, f.err }
func (f *fakeStore) Install(window uintptr) (Outcome, error) {
	f.window = window
	if f.during != nil {
		f.during()
	}
	return f.outcome, f.err
}

func TestCheckReportsWhatTheStoreSays(t *testing.T) {
	store := &fakeStore{}
	var seen []string
	m := New(Options{CurrentVersion: "2.30.0", DataDir: t.TempDir(), Source: store,
		OnChange: func(st appupdate.State) { seen = append(seen, st.Status) }})

	if st, err := m.Check(); err != nil || st.Status != "up_to_date" || !st.Store {
		t.Fatalf("no update: %+v, %v", st, err)
	}
	store.found = true
	if st, _ := m.Check(); st.Status != "available" || !st.CanInstall {
		t.Fatalf("update: %+v", st)
	}
	// A later check that fails does not hide the update already found.
	store.err = errors.New("offline")
	if st, err := m.Check(); err == nil || st.Status != "available" || st.Error == "" {
		t.Fatalf("failed check: %+v, %v", st, err)
	}
	if want := 6; len(seen) != want || seen[0] != "checking" {
		t.Fatalf("events: %v", seen)
	}
}

func TestInstall(t *testing.T) {
	store := &fakeStore{found: true, outcome: Canceled}
	m := New(Options{CurrentVersion: "2.30.0", DataDir: t.TempDir(), Source: store})
	if m.Install(7) == nil {
		t.Fatal("installed before an update was found")
	}
	_, _ = m.Check()
	store.during = func() {
		if m.State().Status != "installing" {
			t.Errorf("status while installing: %s", m.State().Status)
		}
		if m.Install(7) == nil {
			t.Error("a second installation started")
		}
	}
	if err := m.Install(7); err != nil || store.window != 7 {
		t.Fatalf("declined: %v, window %d", err, store.window)
	}
	if st := m.State(); st.Status != "available" || st.Error != "" {
		t.Fatalf("after declining: %+v", st)
	}
	store.during, store.outcome = nil, Failed
	if m.Install(7) == nil || m.State().Status != "available" || m.State().Error == "" {
		t.Fatalf("after a failure: %+v", m.State())
	}
	// "Completed" while the Store still offers the update: Windows refused it.
	store.outcome = Installed
	if m.Install(7) == nil || m.State().Status != "available" {
		t.Fatalf("after a refused package: %+v", m.State())
	}
	store.during = func() { store.found = false }
	if err := m.Install(7); err != nil || m.State().Status != "up_to_date" {
		t.Fatalf("after installing: %v %+v", err, m.State())
	}
}

func TestNotificationOncePerVersion(t *testing.T) {
	dir := t.TempDir()
	open := func(version string) *Manager {
		m := New(Options{CurrentVersion: version, DataDir: dir, Source: &fakeStore{found: true}})
		if m.TakeNotification() {
			t.Fatal("notified before a check")
		}
		_, _ = m.Check()
		return m
	}
	m := open("2.30.0")
	if !m.TakeNotification() || m.TakeNotification() {
		t.Fatal("want one notification")
	}
	if open("2.30.0").TakeNotification() {
		t.Fatal("notified again after a restart")
	}
	if !open("2.31.0").TakeNotification() {
		t.Fatal("no notification after moving to a new version")
	}
}
