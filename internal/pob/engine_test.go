//go:build windows

package pob

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The test binary is also the engine: run with POB_TEST_ENGINE set, it does
// what the app does with -pob-engine.
func TestMain(m *testing.M) {
	if dir := os.Getenv("POB_TEST_ENGINE"); dir != "" {
		os.Exit(RunEngine(dir))
	}
	os.Exit(m.Run())
}

func testCommand(dir string) (*exec.Cmd, error) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "POB_TEST_ENGINE="+dir)
	return cmd, nil
}

// engineOptions finds Path of Building's files: POB_FILES (a folder named pob,
// such as a checkout), or the ones built into the package.
func engineOptions(t *testing.T) Options {
	t.Helper()
	opt := Options{StorePath: filepath.Join(t.TempDir(), "build.json"), Command: testCommand, Logf: t.Logf}
	if dir := os.Getenv("POB_FILES"); dir != "" && filepath.Base(dir) == "pob" {
		opt.ExeDir = filepath.Dir(dir)
	} else if hasPacked() {
		opt.ExeDir = t.TempDir()
		cache, err := os.UserCacheDir()
		if err != nil {
			t.Skip(err)
		}
		opt.CacheDir = filepath.Join(cache, "PoE2Filtre", "pob")
	} else {
		t.Skip("no Path of Building files: set POB_FILES or run go run ./build/pob")
	}
	return opt
}

const betterWand = `Item Class: Wands
Rarity: Rare
Doom Song
Galvanic Wand
--------
Item Level: 80
--------
+1 to Level of all Lightning Spell Skills
90% increased Spell Damage
+30 to maximum Mana`

func TestEngine(t *testing.T) {
	opt := engineOptions(t)
	opt.Idle = 3 * time.Second
	m := New(opt)
	defer m.Close()
	if st := m.Status(); st.State != StateOff || st.HasBuild {
		t.Fatalf("no build: %+v", st)
	}
	code, _ := os.ReadFile("testdata/stormweaver.txt")
	v, err := m.Load(string(code))
	if err != nil {
		t.Fatal(err)
	}
	if v.Build.Ascendancy != "Stormweaver" || v.Build.Level != 70 || v.Verify == nil || v.Verify.Same != v.Verify.Values || v.Edited {
		t.Fatalf("load: %s %d verify %+v", v.Build.Ascendancy, v.Build.Level, v.Verify)
	}
	if st := m.Status(); st.State != StateReady || st.Version == "" || !st.HasBuild {
		t.Fatalf("after load: %+v", st)
	}

	c, err := m.Compare(betterWand)
	if err != nil {
		t.Fatal(err)
	}
	raised := false
	for _, s := range c.Slots {
		for _, r := range s.Diff.Player {
			if s.Slot == "Weapon 1" && r.Stat == "TotalDPS" && r.Diff > 0 {
				raised = true
			}
		}
	}
	if !raised {
		t.Fatalf("better wand: %+v", c.Slots)
	}
	if _, err := m.Compare("Item Class: Wands\nRarity: Rare\nX\nNo Such Base Wand"); err != ErrUnknownItem {
		t.Fatalf("unknown base: %v", err)
	}

	rev := m.Status().Rev
	if _, err := m.SetMain(1, 1); err != nil {
		t.Fatal(err)
	}
	if m.Status().Rev == rev {
		t.Fatal("a new main skill did not change the build's revision")
	}
	deadline := time.Now().Add(10 * time.Second)
	for m.Status().State != StateSleeping && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if st := m.Status(); st.State != StateSleeping || !st.HasBuild {
		t.Fatalf("after idle: %+v", st)
	}
	back, err := m.View()
	if err != nil || back.Build.Ascendancy != "Stormweaver" || back.Build.MainGroup != 1 || back.Verify == nil {
		t.Fatalf("view after sleeping: %v %+v", err, back)
	}

	if _, err := m.Equip(betterWand, "Weapon 1"); err != nil {
		t.Fatal(err)
	}
	m.Close()
	again := New(opt)
	defer again.Close()
	if st := again.Status(); st.State != StateSleeping {
		t.Fatalf("kept build after a restart: %+v", st)
	}
	ev, err := again.View()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range ev.Build.Gear {
		found = found || strings.HasPrefix(g.Name, "Doom Song") // PoB names a rare "Doom Song, Galvanic Wand"
	}
	if !found || !ev.Edited || ev.Verify != nil {
		t.Fatalf("edited build not kept: found %v edited %v verify %+v", found, ev.Edited, ev.Verify)
	}

	if err := again.Forget(); err != nil {
		t.Fatal(err)
	}
	if st := again.Status(); st.State != StateOff || st.HasBuild {
		t.Fatalf("after forget: %+v", st)
	}
	if _, err := os.Stat(opt.StorePath); !os.IsNotExist(err) {
		t.Fatal("build.json stays after forget")
	}
}
