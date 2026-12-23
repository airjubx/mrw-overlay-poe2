//go:build linux && cgo

package overlay

import "testing"

func TestKeymapHelpers(t *testing.T) {
	var empty [32]byte
	if keymapHasAnyDown(empty) {
		t.Fatal("empty keymap should report no keys down")
	}

	var f5 [32]byte
	f5[8] = 1 << 7 // keycode 71 (F5)
	if !keymapHasAnyDown(f5) {
		t.Fatal("f5 keymap should report key down")
	}
	if keymapReleasedAny(f5, f5) {
		t.Fatal("unchanged keymap should not report release")
	}
	if !keymapReleasedAny(f5, empty) {
		t.Fatal("releasing f5 should report release")
	}

	// Holding W while tapping and releasing F5 should still detect F5 release.
	var wAndF5, wOnly [32]byte
	wAndF5[3] = 1 << 1
	wAndF5[8] = 1 << 7
	wOnly[3] = 1 << 1
	if !keymapReleasedAny(wAndF5, wOnly) {
		t.Fatal("releasing F5 while W stays held should report release")
	}
}
