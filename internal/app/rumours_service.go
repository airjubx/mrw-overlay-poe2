package app

import (
	"image"

	"poe2filter/internal/overlay"
)

// RumourEntry is one Uncharted Waters rumour shown on the overlay.
type RumourEntry struct {
	Phrase string `json:"phrase"`
	Title  string `json:"title"`
	Island string `json:"island"`
	Tier   string `json:"tier"`
	Note   string `json:"note"`
}

// RumoursView is the Uncharted Waters / Island Rumours card for the tooltip
// currently on screen (single read, no accumulation across nodes).
type RumoursView struct {
	Grade      string        `json:"grade"`
	Entries    []RumourEntry `json:"entries"`
	PanelLeft  float64       `json:"panelLeft"`
	PanelTop   float64       `json:"panelTop"`
	PanelRight float64       `json:"panelRight"`
}

func rumourTierScore(tier string) int {
	switch tier {
	case "S":
		return 5
	case "A":
		return 4
	case "B":
		return 3
	case "C":
		return 2
	default:
		return 1
	}
}

func rumourOverallGrade(entries []RumourEntry) string {
	if len(entries) == 0 {
		return "C"
	}
	best := 0
	sum := 0
	for _, e := range entries {
		sc := rumourTierScore(e.Tier)
		if sc > best {
			best = sc
		}
		sum += sc
	}
	if best >= 5 {
		return "S"
	}
	avg := float64(sum) / float64(len(entries))
	switch {
	case avg >= 3.6 || (best >= 4 && avg >= 3.2):
		return "A"
	case avg >= 2.6:
		return "B"
	case avg >= 1.8:
		return "C"
	default:
		return "D"
	}
}

// refineIslandRumours re-reads just the detected Uncharted Waters tooltip at 2x
// scale when the initial 1x read caught fewer than 3 handwritten rumour lines.
func refineIslandRumours(match overlay.IslandRumoursMatch, client image.Rectangle) overlay.IslandRumoursMatch {
	if len(match.Rumours) >= 3 || client.Empty() {
		return match
	}
	scale := float64(client.Dy()) / 1080.0
	if scale < 0.75 {
		scale = 0.75
	}
	padX := int(140 * scale)
	padY := int(260 * scale)
	x0 := max(client.Min.X, client.Min.X+int(match.PanelLeft)-padX)
	y0 := max(client.Min.Y, client.Min.Y+int(match.PanelTop)-padY)
	x1 := min(client.Max.X, client.Min.X+int(match.PanelRight)+padX)
	y1 := min(client.Max.Y, client.Min.Y+int(match.PanelBottom)+padY)
	box := image.Rect(x0, y0, x1, y1)
	if box.Dx() < 60 || box.Dy() < 60 {
		return match
	}
	lines2x, err := overlay.ReadRectTextScaled(box, client.Min, 2)
	if err != nil || len(lines2x) == 0 {
		return match
	}
	if better, ok := overlay.FindIslandRumours(lines2x); ok && len(better.Rumours) > len(match.Rumours) {
		return better
	}
	return match
}

// readIslandRumoursNearCursor captures a compact box around the mouse cursor
// (where the Uncharted Waters tooltip opens above the hovered boat icon) at 2x
// scale on Linux, avoiding a slow 1x full-screen OCR pass. On Windows (where
// ReadRectTextScaled is a no-op), it falls back to ReadGameText.
func readIslandRumoursNearCursor(client image.Rectangle) (overlay.IslandRumoursMatch, bool) {
	if !client.Empty() {
		if cx, cy, ok := overlay.CursorPosition(); ok {
			scale := float64(client.Dy()) / 1080.0
			if scale < 0.75 {
				scale = 0.75
			}
			halfW := int(360 * scale)
			above := int(580 * scale)
			below := int(180 * scale)
			box := image.Rect(
				max(client.Min.X, cx-halfW),
				max(client.Min.Y, cy-above),
				min(client.Max.X, cx+halfW),
				min(client.Max.Y, cy+below),
			)
			if box.Dx() >= 80 && box.Dy() >= 80 {
				if lines, err := overlay.ReadRectTextScaled(box, client.Min, 2); err == nil && len(lines) > 0 {
					return overlay.FindIslandRumours(lines)
				}
			}
		}
	}
	if fullLines, _, _, err := overlay.ReadGameText(); err == nil {
		return overlay.FindIslandRumours(fullLines)
	}
	return overlay.IslandRumoursMatch{}, false
}

func (s *AppService) rumoursView(match overlay.IslandRumoursMatch, client image.Rectangle) ExpeditionView {
	match = refineIslandRumours(match, client)
	entries := make([]RumourEntry, 0, len(match.Rumours))
	for _, r := range match.Rumours {
		entries = append(entries, RumourEntry{
			Phrase: r.Phrase,
			Title:  r.Title,
			Island: r.Island,
			Tier:   r.Tier,
			Note:   r.Note,
		})
	}
	return ExpeditionView{
		Rumours: &RumoursView{
			Grade:      rumourOverallGrade(entries),
			Entries:    entries,
			PanelLeft:  match.PanelLeft,
			PanelTop:   match.PanelTop,
			PanelRight: match.PanelRight,
		},
	}
}
