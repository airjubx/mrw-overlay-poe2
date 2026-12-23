package overlay

import "testing"

func TestFindIslandRumoursNoisyHandwrittenOCR(t *testing.T) {
	// Real OCR output captured from an Uncharted Waters tooltip with handwritten font.
	lines := []OcrLine{
		{Text: "UNCHARTED WATERS", X: 520, Y: 40, W: 360, H: 40},
		{Text: "ISLAND RUMOURS", X: 560, Y: 140, W: 260, H: 32},
		{Text: "Endless clif’", X: 610, Y: 210, W: 190, H: 36},
		{Text: "Bleak and awful...", X: 600, Y: 270, W: 220, H: 36},
		{Text: "Wild voaming free...", X: 590, Y: 330, W: 240, H: 36},
		{Text: "Expedition Logbook", X: 600, Y: 440, W: 240, H: 34},
	}

	got, ok := FindIslandRumours(lines)
	if !ok {
		t.Fatal("expected FindIslandRumours to match")
	}
	if len(got.Rumours) != 3 {
		t.Fatalf("got %d rumours, want 3: %+v", len(got.Rumours), got.Rumours)
	}
	wantTitles := []string{"Endless Cliffs", "Bleak and Awful", "Wild Roaming Free"}
	for i, want := range wantTitles {
		if got.Rumours[i].Title != want {
			t.Fatalf("rumour[%d] = %q, want %q", i, got.Rumours[i].Title, want)
		}
	}
	if got.PanelLeft != 520 || got.PanelTop != 40 {
		t.Fatalf("panel origin = (%v,%v), want (520,40)", got.PanelLeft, got.PanelTop)
	}
}

func TestFindIslandRumoursRejectsSingleWithoutHeader(t *testing.T) {
	lines := []OcrLine{
		{Text: "Endless cliffs...", X: 100, Y: 100, W: 180, H: 28},
	}
	if _, ok := FindIslandRumours(lines); ok {
		t.Fatal("expected single rumour without header not to trigger")
	}
}

func TestFindIslandRumoursMatchesTwoWithoutHeader(t *testing.T) {
	lines := []OcrLine{
		{Text: "Fallen stars...", X: 600, Y: 200, W: 190, H: 32},
		{Text: "Sulphite!", X: 620, Y: 260, W: 140, H: 32},
	}
	got, ok := FindIslandRumours(lines)
	if !ok || len(got.Rumours) != 2 {
		t.Fatalf("got ok=%v len=%d, want true and 2", ok, len(got.Rumours))
	}
	if got.Rumours[0].Tier != "S" || got.Rumours[1].Tier != "A" {
		t.Fatalf("unexpected tiers: %+v", got.Rumours)
	}
}

func TestFindIslandRumoursMergesSplitWords(t *testing.T) {
	lines := []OcrLine{
		{Text: "UNCHARTED WATERS", X: 520, Y: 40, W: 360, H: 40},
		{Text: "Bleak and", X: 600, Y: 210, W: 110, H: 32},
		{Text: "anfil", X: 720, Y: 212, W: 65, H: 30},
		{Text: "Nothin'", X: 600, Y: 270, W: 85, H: 32},
		{Text: "1o drink", X: 695, Y: 271, W: 95, H: 30},
		{Text: "Cold as ice...", X: 620, Y: 330, W: 140, H: 32},
	}
	got, ok := FindIslandRumours(lines)
	if !ok || len(got.Rumours) != 3 {
		t.Fatalf("got ok=%v len=%d (%+v), want true and 3", ok, len(got.Rumours), got.Rumours)
	}
}
