package overlay

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

// IslandRumour describes a single Uncharted Waters Expedition island rumour.
type IslandRumour struct {
	Phrase string `json:"phrase"`
	Title  string `json:"title"`
	Island string `json:"island"`
	Tier   string `json:"tier"`
	Note   string `json:"note"`
}

// IslandRumoursMatch is what FindIslandRumours reads off an Uncharted Waters
// panel on screen: the matched rumours and the panel's bounds in physical pixels.
type IslandRumoursMatch struct {
	Rumours     []IslandRumour
	PanelLeft   float64
	PanelTop    float64
	PanelRight  float64
	PanelBottom float64
}

var islandRumourCatalog = []IslandRumour{
	{Phrase: "Fallen stars...", Title: "Fallen Stars", Island: "Moor of Fallen Skies", Tier: "S", Note: "Guaranteed Aldur's Saga · heavily buffed 10-rune remnants"},
	{Phrase: "Origin of the fall...", Title: "Origin of the Fall", Island: "Obscure Island", Tier: "S", Note: "Boss: Olroth, Origin of the Fall · Shattered Triskelion"},
	{Phrase: "Unknown ruins...", Title: "Unknown Ruins", Island: "Exhumed Ruins", Tier: "S", Note: "3 leylines activate Precursor Tower revealing a free region"},
	{Phrase: "Crazed Chieftain...", Title: "Crazed Chieftain", Island: "The Jade Isles", Tier: "S", Note: "Manoki boss encounter · chance for Rakiata's Flow"},
	{Phrase: "Reflective waters...", Title: "Reflective Waters", Island: "The Fractured Lake", Tier: "A", Note: "Mirrored rares · Fragmented Mirror · special ring bases"},
	{Phrase: "End of the circle...", Title: "End of the Circle", Island: "Sprawling Jungle", Tier: "A", Note: "Boss: Medved, the Fallen Seer"},
	{Phrase: "The last to fall...", Title: "The Last to Fall", Island: "Mournful Cliffside", Tier: "A", Note: "Boss: Vorana, Last to Fall"},
	{Phrase: "Stardrinker...", Title: "Stardrinker", Island: "Secluded Temple", Tier: "A", Note: "Boss: Uhtred, the Stardrinker"},
	{Phrase: "Almost paradise...", Title: "Almost Paradise", Island: "Untainted Paradise", Tier: "A", Note: "Unique map · +200-400% Experience (no item drops)"},
	{Phrase: "A good fellow...", Title: "A Good Fellow", Island: "Moment of Zen", Tier: "A", Note: "Nameless Seer offering a random unique item"},
	{Phrase: "Endless cliffs...", Title: "Endless Cliffs", Island: "Craggy Peninsula", Tier: "A", Note: "Rarity / Rogue Exiles"},
	{Phrase: "Sulphite!", Title: "Sulphite!", Island: "Scorched Cay", Tier: "A", Note: "Increased Rarity · hidden boss encounter"},
	{Phrase: "All that glitters...", Title: "All That Glitters", Island: "Castaway", Tier: "B", Note: "Boss: Torrek · drops converted to gold / buried treasure"},
	{Phrase: "Cold as ice...", Title: "Cold as Ice", Island: "Frigid Bluffs", Tier: "B", Note: "Monster-buffing remnants"},
	{Phrase: "Wild roaming free...", Title: "Wild Roaming Free", Island: "Lush Island", Tier: "B", Note: "Exp / Azmeri Spirits / Hoards"},
	{Phrase: "Nothin' to drink...", Title: "Nothin' to Drink", Island: "Stagnant Basin", Tier: "B", Note: "Open layout · explosive oil derrick remnants"},
	{Phrase: "It's dry at least...", Title: "It's Dry at Least", Island: "Sloughed Gully", Tier: "C", Note: "+20% monster effectiveness remnants"},
	{Phrase: "Warm but risky...", Title: "Warm but Risky", Island: "Wayward Isle", Tier: "C", Note: "Uncharted Waters island variant"},
	{Phrase: "Somethin' fishy...", Title: "Somethin' Fishy", Island: "Barren Shoals", Tier: "C", Note: "Isolated island layout"},
	{Phrase: "Bleak and awful...", Title: "Bleak and Awful", Island: "Bleached Shoals", Tier: "D", Note: "Strongbox — known immortal and invisible enemies bug"},
}

var rumourHeaderAnchors = []string{
	"uncharted waters",
	"island rumours",
	"island rumors",
	"use a logbook to chart",
	"expedition logbook",
}

func normalizeRumourText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min(del, min(ins, sub))
		}
		prev, curr = curr, prev
	}
	return prev[len(rb)]
}

func matchRumourHeader(norm string) bool {
	if len(norm) < 7 {
		return false
	}
	for _, anchor := range rumourHeaderAnchors {
		if strings.Contains(norm, anchor) {
			return true
		}
		if math.Abs(float64(len(norm)-len(anchor))) <= 5 {
			d := levenshtein(norm, anchor)
			if float64(d)/float64(max(len(norm), len(anchor))) <= 0.34 {
				return true
			}
		}
	}
	return false
}

func matchIslandRumour(norm string) (IslandRumour, bool) {
	if len(norm) < 5 {
		return IslandRumour{}, false
	}
	compact := strings.ReplaceAll(norm, " ", "")
	bestIdx := -1
	bestRatio := 1.0
	for i, r := range islandRumourCatalog {
		target := normalizeRumourText(r.Phrase)
		targetCompact := strings.ReplaceAll(target, " ", "")
		if norm == target || compact == targetCompact {
			return r, true
		}
		// Allow short prefix truncation from handwritten OCR (e.g. "endless clif" -> "endless cliffs").
		if len(compact) >= 7 && strings.HasPrefix(targetCompact, compact) && float64(len(compact))/float64(len(targetCompact)) >= 0.72 {
			ratio := 1.0 - float64(len(compact))/float64(len(targetCompact))
			if ratio < bestRatio {
				bestRatio = ratio
				bestIdx = i
			}
			continue
		}
		d := levenshtein(compact, targetCompact)
		maxLen := max(len(compact), len(targetCompact))
		ratio := float64(d) / float64(maxLen)
		if ratio <= 0.28 && ratio < bestRatio {
			bestRatio = ratio
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		return islandRumourCatalog[bestIdx], true
	}
	return IslandRumour{}, false
}

// mergeRumourRows joins OCR fragments that lie on the same visual line (e.g.
// when Tesseract --psm 11 splits handwritten words into separate blocks).
func mergeRumourRows(lines []OcrLine) []OcrLine {
	if len(lines) <= 1 {
		return lines
	}
	sorted := slices.Clone(lines)
	slices.SortFunc(sorted, func(a, b OcrLine) int {
		if c := cmp.Compare(a.Y, b.Y); c != 0 {
			return c
		}
		return cmp.Compare(a.X, b.X)
	})
	var rows [][]OcrLine
	for _, l := range sorted {
		placed := false
		for i := range rows {
			ref := rows[i][0]
			refMid := ref.Y + ref.H/2
			lMid := l.Y + l.H/2
			tol := max(10.0, max(ref.H, l.H)*0.65)
			if math.Abs(lMid-refMid) <= tol {
				// Only merge horizontally nearby chunks (within 140px).
				last := rows[i][len(rows[i])-1]
				if l.X-last.Right() <= 140 {
					rows[i] = append(rows[i], l)
					placed = true
					break
				}
			}
		}
		if !placed {
			rows = append(rows, []OcrLine{l})
		}
	}
	out := make([]OcrLine, 0, len(rows))
	for _, grp := range rows {
		slices.SortFunc(grp, func(a, b OcrLine) int { return cmp.Compare(a.X, b.X) })
		minX, minY := grp[0].X, grp[0].Y
		maxX, maxY := grp[0].Right(), grp[0].Y+grp[0].H
		var b strings.Builder
		for i, g := range grp {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strings.TrimSpace(g.Text))
			minX = min(minX, g.X)
			minY = min(minY, g.Y)
			maxX = max(maxX, g.Right())
			maxY = max(maxY, g.Y+g.H)
		}
		out = append(out, OcrLine{
			Text: b.String(),
			X:    minX,
			Y:    minY,
			W:    maxX - minX,
			H:    maxY - minY,
		})
	}
	return out
}

// FindIslandRumours inspects OCR lines for an Uncharted Waters / Island Rumours
// tooltip and returns the matched rumours along with the detected panel bounds.
func FindIslandRumours(lines []OcrLine) (IslandRumoursMatch, bool) {
	merged := mergeRumourRows(lines)
	type matchedLine struct {
		rumour IslandRumour
		line   OcrLine
	}
	var (
		hasHeader bool
		hdrLines  []OcrLine
		matched   []matchedLine
		seen      = map[string]bool{}
	)
	for _, l := range merged {
		norm := normalizeRumourText(l.Text)
		if norm == "" {
			continue
		}
		if matchRumourHeader(norm) {
			hasHeader = true
			hdrLines = append(hdrLines, l)
			continue
		}
		if r, ok := matchIslandRumour(norm); ok && !seen[r.Title] {
			seen[r.Title] = true
			matched = append(matched, matchedLine{rumour: r, line: l})
		}
	}
	if len(matched) == 0 {
		return IslandRumoursMatch{}, false
	}
	if !hasHeader && len(matched) < 2 {
		return IslandRumoursMatch{}, false
	}
	minX := matched[0].line.X
	minY := matched[0].line.Y
	maxX := matched[0].line.Right()
	maxY := matched[0].line.Y + matched[0].line.H
	res := IslandRumoursMatch{Rumours: make([]IslandRumour, 0, len(matched))}
	for _, m := range matched {
		res.Rumours = append(res.Rumours, m.rumour)
		minX = min(minX, m.line.X)
		minY = min(minY, m.line.Y)
		maxX = max(maxX, m.line.Right())
		maxY = max(maxY, m.line.Y+m.line.H)
	}
	for _, h := range hdrLines {
		// Only include header lines near the matched rumours horizontally.
		if h.Right() >= minX-200 && h.X <= maxX+200 {
			minX = min(minX, h.X)
			minY = min(minY, h.Y)
			maxX = max(maxX, h.Right())
			maxY = max(maxY, h.Y+h.H)
		}
	}
	res.PanelLeft = minX
	res.PanelTop = minY
	res.PanelRight = maxX
	res.PanelBottom = maxY
	return res, true
}
