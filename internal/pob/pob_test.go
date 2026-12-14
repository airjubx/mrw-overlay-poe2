package pob

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodeRoundTrip(t *testing.T) {
	x := `<PathOfBuilding2><Build level="1"><PlayerStat stat="Life" value="100"/></Build><Items><Item id="1">a</Item></Items></PathOfBuilding2>`
	back, err := DecodeBuild("  " + EncodeBuild(x) + "\n")
	if err != nil || back != x {
		t.Fatalf("round trip: %v %q", err, back)
	}
	if savedStats(x)["Life"] != "100" || itemCount(x) != 1 {
		t.Fatal("saved values or items not read")
	}
	for in, want := range map[string]error{"": ErrNoCode, "https://poe.ninja/x": ErrLink, "not a code at all": ErrNotCode, "eJwLSS0u": ErrNotCode} {
		if _, err := DecodeBuild(in); err != want {
			t.Errorf("DecodeBuild(%q) = %v, want %v", in, err, want)
		}
	}
}

func TestSampleCodeDecodes(t *testing.T) {
	x := sampleXML(t)
	if !strings.Contains(x, `ascendClassName="Stormweaver"`) || len(savedStats(x)) == 0 {
		t.Fatal("sample build not read")
	}
}

func sampleXML(t *testing.T) string {
	t.Helper()
	code, err := os.ReadFile("testdata/stormweaver.txt")
	if err != nil {
		t.Fatal(err)
	}
	x, err := DecodeBuild(string(code))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestEmptyLuaTableAsNumbers(t *testing.T) {
	var b Build
	if err := json.Unmarshal([]byte(`{"check":[],"groups":[],"stats":[{"stat":"Life","value":1e300}]}`), &b); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"check":{"Life":63.5}}`), &b); err != nil || b.Check["Life"] != 63.5 {
		t.Fatalf("check: %v %v", err, b.Check)
	}
}

func TestVerify(t *testing.T) {
	v := verifyOf(map[string]string{"Life": "1000", "Mana": "200", "Odd": "x", "Gone": "5"}, numbers{"Life": 1004, "Mana": 150, "Odd": 1})
	if v == nil || v.Values != 2 || v.Same != 1 {
		t.Fatalf("verify = %+v, want 2 values, 1 same (Life within 0.5%%)", v)
	}
	if verifyOf(nil, numbers{"Life": 1}) != nil {
		t.Fatal("no saved values: no check")
	}
}

func TestBridgeErrorsHaveTheirOwnWords(t *testing.T) {
	if bridgeError("PoB did not recognise this item (unknown base type)") != ErrUnknownItem {
		t.Fatal("unknown base not mapped")
	}
	if bridgeError("something else").Error() != "something else" {
		t.Fatal("PoB's own message lost")
	}
	if err := decodeAnswer([]byte(`{"error":"This item does not fit that slot"}`), nil); err != ErrWrongSlot {
		t.Fatalf("answer error = %v", err)
	}
}

func TestSavedBuild(t *testing.T) {
	path := filepath.Join(t.TempDir(), "build.json")
	if s, err := readSaved(path); err != nil || s.Code != "" {
		t.Fatalf("missing file: %v %+v", err, s)
	}
	if err := writeSaved(path, saved{Code: "abc", Group: 2, Active: 1, Edited: true}); err != nil {
		t.Fatal(err)
	}
	s, err := readSaved(path)
	if err != nil || s.Code != "abc" || s.Group != 2 || s.Active != 1 || !s.Edited || s.At.IsZero() {
		t.Fatalf("read back: %v %+v", err, s)
	}
	if err := writeSaved(path, saved{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("an empty build should remove the file")
	}
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

func TestFilesUnpackOnceAndTidy(t *testing.T) {
	data := zipOf(t, map[string]string{"src/HeadlessWrapper.lua": "-- x", "runtime/lua51.dll": "dll"})
	oldFiles, oldHas := packedFiles, hasPacked
	packedFiles, hasPacked = func() []byte { return data }, func() bool { return true }
	defer func() { packedFiles, hasPacked = oldFiles, oldHas }()

	cache := t.TempDir()
	stale := filepath.Join(cache, "0123456789ab")
	keep := filepath.Join(cache, "not-ours")
	os.MkdirAll(stale, 0o755)
	os.MkdirAll(keep, 0o755)
	exeDir := t.TempDir()
	dir, err := Files(exeDir, cache)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "runtime", "lua51.dll")); err != nil || string(b) != "dll" {
		t.Fatalf("not unpacked: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("an older unpacked version stays")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Error("a folder Files did not make was removed")
	}
	again, err := Files(exeDir, cache)
	if err != nil || again != dir {
		t.Fatalf("second call: %v %s", err, again)
	}
	// a pob folder beside the exe comes first
	os.MkdirAll(filepath.Join(exeDir, "pob", "src"), 0o755)
	os.WriteFile(filepath.Join(exeDir, "pob", "src", "HeadlessWrapper.lua"), nil, 0o644)
	if got, _ := Files(exeDir, cache); got != filepath.Join(exeDir, "pob") {
		t.Fatalf("beside the exe: %s", got)
	}
}

func TestUnzipRefusesNamesOutside(t *testing.T) {
	for _, name := range []string{"../evil.txt", "a/../../evil.txt", "C:/evil.txt"} {
		if err := unzip(zipOf(t, map[string]string{name: "x"}), t.TempDir()); err == nil {
			t.Errorf("%q unpacked", name)
		}
	}
}

func TestNoFilesNoEngine(t *testing.T) {
	oldFiles, oldHas := packedFiles, hasPacked
	packedFiles, hasPacked = func() []byte { return nil }, func() bool { return false }
	defer func() { packedFiles, hasPacked = oldFiles, oldHas }()
	m := New(Options{ExeDir: t.TempDir(), CacheDir: t.TempDir(), StorePath: filepath.Join(t.TempDir(), "build.json")})
	defer m.Close()
	if st := m.Status(); st.State != StateUnavailable || st.HasBuild {
		t.Fatalf("status = %+v", st)
	}
	code, _ := os.ReadFile("testdata/stormweaver.txt")
	if _, err := m.Load(string(code)); err != ErrUnavailable {
		t.Fatalf("load without files: %v", err)
	}
}

// The credit shows Path of Building's own licence file: from a pob folder
// beside the exe, else from the built-in files, and nothing without either.
func TestLicence(t *testing.T) {
	oldFiles := packedFiles
	defer func() { packedFiles = oldFiles }()
	packedFiles = func() []byte {
		return zipOf(t, map[string]string{"LICENSE.md": "Path of Building Community:\r\n\r\nCopyright (c) 2016 David Gowor\r\n", "src/x.lua": "--"})
	}
	exeDir := t.TempDir()
	if got := Licence(exeDir); got != "Path of Building Community:\n\nCopyright (c) 2016 David Gowor" {
		t.Fatalf("built-in licence: %q", got)
	}
	os.MkdirAll(filepath.Join(exeDir, "pob"), 0o755)
	os.WriteFile(filepath.Join(exeDir, "pob", "LICENSE.md"), []byte("beside the exe\n"), 0o644)
	if got := Licence(exeDir); got != "beside the exe" {
		t.Fatalf("licence beside the exe: %q", got)
	}
	packedFiles = func() []byte { return nil }
	if got := Licence(t.TempDir()); got != "" {
		t.Fatalf("no files: %q", got)
	}
}

// The real archive carries Path of Building's licence and LuaJIT's.
func TestPackedLicenceNamesLuaJIT(t *testing.T) {
	if !hasPacked() {
		t.Skip("no built-in Path of Building files (go run ./build/pob)")
	}
	l := Licence(t.TempDir())
	if !strings.Contains(l, "Copyright (c) 2016 David Gowor") || !strings.Contains(l, "LuaJIT") || !strings.Contains(l, "Mike Pall") {
		t.Fatalf("licence: %.200q", l)
	}
}
