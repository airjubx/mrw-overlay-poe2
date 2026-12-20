//go:build windows

package overlay

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLocalReadout reads the experience figures off every picture of the
// bar's tooltip in the folder OVERLAY_READOUT (PNG files, as the app keeps
// them) and logs what the recognizer saw at each size.
func TestLocalReadout(t *testing.T) {
	dir := os.Getenv("OVERLAY_READOUT")
	if dir == "" {
		t.Skip("OVERLAY_READOUT not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no pictures in %s", dir)
	}
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		src, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(src.Bounds())
		draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
		// The pictures are of a 2160 pixel high client unless the name says
		// otherwise; the part kept is 6.5% of it.
		height := img.Bounds().Dy() * 1000 / 65
		t.Logf("%s", filepath.Base(path))
		ink := tooltipInk(img, img.Bounds())
		for _, scale := range readoutScales(height) {
			lines, err := recognizeRGBA(enlarge(ink, ink.Bounds(), scale))
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range readoutRows(lines) {
				t.Logf("  x%d  %q", scale, row)
			}
		}
		start := time.Now()
		e, ok := ReadExperience(img, img.Bounds(), height)
		t.Logf("  read %v in %d ms: %d of %d", ok, time.Since(start).Milliseconds(), e.Current, e.Next)
	}
}
