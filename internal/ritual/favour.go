package ritual

import (
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"poe2filter/internal/overlay"
)

// Known is an item the price list can value: Name as the game writes it and
// ValueEx what one of it is worth in Exalted Orbs. Base is a unique's base
// type, "" for anything else.
type Known struct {
	Name    string
	Base    string
	ValueEx float64
}

// Favour is what one look at the screen found of the Favours window.
type Favour struct {
	Reading
	// Shown tells that the Favours window is on screen.
	Shown bool
	// Hovered tells that a favour's tooltip was read: Name, Count and the
	// prices are that favour's.
	Hovered bool
	// Name is the favour: a known item's name as the price list writes it,
	// or else the tooltip's title as it was read. Priced tells the first.
	Name   string
	Priced bool
	// Count is the favour's stack, 1 for what does not stack. ValueEx is
	// the worth of the whole stack, 0 when not Priced.
	Count   int
	ValueEx float64
}

// nameKey is a name as names are matched: its letters and digits in
// capitals, so case, spaces, apostrophes and the recognizer's stray marks do
// not count. The game writes a tooltip's title in capitals.
func nameKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Look reads the Favours window out of the lines recognized on the game's
// client area (client, in the lines' coordinates) and names the favour
// under the cursor from known.
//
// The window is told by its title, by its button ("Offer Tribute to the
// King", or "Defer Item" in defer mode) or by a favour's price. A tooltip
// may cover the title and the header, so any one of them is enough.
//
// The tooltip is the text standing above the price on the price's own
// middle: the game centres every line of a tooltip. Its topmost line is the
// title; a line among them that is a known item's name names the favour.
func Look(lines []overlay.OcrLine, client image.Rectangle, known []Known) Favour {
	r, at := read(lines, client)
	f := Favour{Reading: r, Count: 1, Hovered: at >= 0}
	deferButton := false
	for _, line := range lines {
		switch {
		case nameKey(line.Text) == "FAVOURS",
			hasWord(line.Text, "TRIBUTE") && hasWord(line.Text, "KING"):
			f.Shown = true
		case nameKey(line.Text) == "DEFERITEM":
			deferButton = true
		}
	}
	f.Shown = f.Shown || f.Hovered || deferButton && r.Available > 0
	if !f.Hovered {
		return f
	}
	body := tooltip(lines, at, client)
	for _, i := range body {
		if n, ok := stackCount(lines[i].Text); ok {
			f.Count = n
			break
		}
	}
	if k, ok := named(lines, body, known); ok {
		f.Name, f.Priced, f.ValueEx = k.Name, k.ValueEx > 0, k.ValueEx*float64(f.Count)
		return f
	}
	if len(body) > 0 {
		f.Name = titled(lines[body[0]].Text)
	}
	return f
}

// tooltip lists the lines of the tooltip that ends in lines[at], top to
// bottom, the price lines themselves left out: those above it whose middle
// stands on its middle. The window's own title and header are not part of
// it, though a tooltip opened under them may share their middle.
func tooltip(lines []overlay.OcrLine, at int, client image.Rectangle) []int {
	anchor := lines[at]
	axis := anchor.X + anchor.W/2
	slack := max(0.02*float64(client.Dx()), 2*anchor.H)
	var body []int
	for i, line := range lines {
		if i == at || line.Y >= anchor.Y || math.Abs(line.X+line.W/2-axis) > slack {
			continue
		}
		if _, _, ok := price(line.Text); ok && hasWord(line.Text, "TRIBUTE") {
			continue
		}
		if nameKey(line.Text) == "FAVOURS" || strings.Trim(strings.ToUpper(strings.TrimSpace(line.Text)), ":. ") == "COST" {
			continue
		}
		if m := headerRE.FindStringSubmatch(strings.TrimSpace(line.Text)); m != nil && hasWord(line.Text, "TRIBUTE") {
			continue
		}
		body = append(body, i)
	}
	slices.SortStableFunc(body, func(a, b int) int {
		return int(math.Copysign(1, lines[a].Y-lines[b].Y))
	})
	return body
}

// named finds the known item among the tooltip's lines: the topmost line
// that is a known name. Failing that the title, and the line under it, are
// tried with a misread letter in eight forgiven, when only one name comes
// that near. A name known on several bases (a unique) goes to the base the
// next line names.
func named(lines []overlay.OcrLine, body []int, known []Known) (Known, bool) {
	byKey := make(map[string][]Known, len(known))
	for _, k := range known {
		if key := nameKey(k.Name); key != "" {
			byKey[key] = append(byKey[key], k)
		}
	}
	pick := func(at int, found []Known) Known {
		if len(found) > 1 && at+1 < len(body) {
			base := nameKey(lines[body[at+1]].Text)
			for _, k := range found {
				if nameKey(k.Base) == base {
					return k
				}
			}
		}
		return found[0]
	}
	for at, i := range body {
		if found := byKey[nameKey(lines[i].Text)]; len(found) > 0 {
			return pick(at, found), true
		}
	}
	for at := 0; at < len(body) && at < 2; at++ {
		key := nameKey(lines[body[at]].Text)
		allowed := len(key) / 8
		if allowed == 0 {
			continue
		}
		best, bestKey, ties := allowed+1, "", 0
		for name := range byKey {
			if d := len(name) - len(key); d > allowed || d < -allowed {
				continue
			}
			switch d := distance(key, name); {
			case d < best:
				best, bestKey, ties = d, name, 1
			case d == best:
				ties++
			}
		}
		if best <= allowed && ties == 1 {
			return pick(at, byKey[bestKey]), true
		}
	}
	return Known{}, false
}

// stackSizes are the stack sizes the game's items come in; they tell a
// misread "1/10" ("1110", the stroke read as a one) from a number.
var stackSizes = []int{5, 10, 20, 30, 40, 50, 60, 100, 200, 300, 500, 1000, 2000, 5000, 10000, 50000}

// stackCount reads the count out of a tooltip's "Stack Size: 3/20" line.
func stackCount(text string) (int, bool) {
	label, rest, ok := strings.Cut(text, ":")
	if !ok || nameKey(label) != "STACKSIZE" {
		return 0, false
	}
	rest = digitFold.Replace(strings.Join(strings.Fields(rest), ""))
	if have, _, ok := strings.Cut(rest, "/"); ok {
		n, err := strconv.Atoi(strings.NewReplacer(".", "", ",", "").Replace(have))
		return max(n, 1), err == nil
	}
	// No stroke read: a one somewhere inside stands for it, where what
	// follows is a stack size the count fits in.
	for i := 1; i+1 < len(rest); i++ {
		if rest[i] != '1' {
			continue
		}
		have, err1 := strconv.Atoi(rest[:i])
		size, err2 := strconv.Atoi(rest[i+1:])
		if err1 == nil && err2 == nil && have >= 1 && have <= size && slices.Contains(stackSizes, size) {
			return have, true
		}
	}
	return 1, true
}

// titled writes a title read in capitals the way names are written:
// "DUSKBLIGHT" as "Duskblight", "OMEN OF LIGHT" as "Omen of Light".
func titled(text string) string {
	words := strings.Fields(strings.ToLower(text))
	for i, w := range words {
		if i > 0 && (w == "of" || w == "the" || w == "and" || w == "to" || w == "in") {
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// distance is the edit distance between a and b.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
