// Package ritual reads the Tribute figures of a Ritual's Favours window off
// the text recognized on the screen: what the favour under the cursor costs,
// what deferring it costs, and the Tribute the player has.
//
// Everything here is pure: the screen is read by the caller, once, when the
// player asks.
package ritual

import (
	"image"
	"math"
	"regexp"
	"strconv"
	"strings"

	"poe2filter/internal/overlay"
)

// Reading is what one look at the Favours window told. A zero field was not
// read.
//
// The tooltip of a favour ends in one of two ways. With the window set to
// buy:
//
//	Cost:
//	723x Tribute
//
// and with it set to defer:
//
//	Future Discount: 47x Tribute
//	Deferral Fee: 30x Tribute
//	Total Deferral Cost: 77x Tribute
//
// The total is the discount and the fee together: of the Tribute paid to
// defer, the discount comes off the favour's cost the next time it is
// offered and the fee is spent.
type Reading struct {
	// Cost is the Tribute the favour under the cursor costs.
	Cost int `json:"cost"`
	// Discount, Fee and DeferTotal are the three lines of a tooltip in
	// defer mode.
	Discount   int `json:"discount"`
	Fee        int `json:"fee"`
	DeferTotal int `json:"deferTotal"`
	// Available is the Tribute the player has.
	Available int `json:"available"`
}

// maxTribute bounds a believable amount: two numbers the recognizer ran
// together are dropped rather than taken.
const maxTribute = 9_999_999

// priceRE is an amount as a tooltip writes a price, a number and an "x"
// before the Tribute icon: "723x", "1.020x", "202 x". The recognizer reads
// the game's capitals, so the x is often "X", a zero "O" and a one "I" or
// "l".
var priceRE = regexp.MustCompile(`(^|[^0-9A-Za-z])([0-9OoIl|][0-9OoIl|.,' ]*?)\s?[xX×]([^0-9A-Za-z]|$)`)

// digitFold maps what the recognizer reads in the game's numbers to digits.
var digitFold = strings.NewReplacer("O", "0", "o", "0", "I", "1", "l", "1", "|", "1")

// amount reads a whole number of Tribute out of a run of digits with its
// thousands separators ("1.020", "1,020", "1 020"). A run without a real
// digit is a word, not a number. One leading zero before other digits is
// the icon beside the number read as a digit ("0363") and is left out.
func amount(run string) (int, bool) {
	if !strings.ContainsAny(run, "0123456789") {
		return 0, false
	}
	var b strings.Builder
	for _, r := range digitFold.Replace(run) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == ',' || r == '\'' || r == ' ' || r == '\u00a0' || r == '\u202f':
		default:
			return 0, false
		}
	}
	digits := b.String()
	if len(digits) > 1 {
		digits = strings.TrimPrefix(digits, "0")
	}
	n, err := strconv.Atoi(digits)
	if err != nil || n <= 0 || n > maxTribute {
		return 0, false
	}
	return n, true
}

// price is the amount of a line written as a price ("723X TRIBUTE"), and
// what stands before it on the line.
func price(text string) (n int, label string, ok bool) {
	for _, m := range priceRE.FindAllStringSubmatchIndex(text, -1) {
		if n, ok := amount(text[m[4]:m[5]]); ok {
			return n, strings.ToUpper(text[:m[4]]), true
		}
	}
	return 0, "", false
}

// hasWord tells whether text holds word as a word of its own, capitals and
// the recognizer's digit-for-letter misreads aside ("TR1BUTE").
func hasWord(text, word string) bool {
	fold := strings.NewReplacer("0", "O", "1", "I", "|", "I")
	for _, field := range strings.FieldsFunc(strings.ToUpper(text), func(r rune) bool {
		return !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '|'
	}) {
		if fold.Replace(field) == word {
			return true
		}
	}
	return false
}

// Read finds the Tribute figures among the lines recognized on the game's
// client area; client is that area in the lines' coordinates.
//
// A price line names Tribute after an amount with an "x". The words before
// the amount tell which price it is: none for the cost (it stands under a
// "Cost:" line of its own), "Future Discount", "Deferral Fee" and "Total
// Deferral Cost" for the three of defer mode. "Total Deferral Cost" holds
// the word cost, so the label is read before the amount is taken for one.
//
// The Tribute the player has is written twice, both without an "x": in the
// window's header ("363 Tribute") and in the counter at the bottom centre
// of the screen ("363"). A tooltip may cover the header and the recognizer
// may take the icon beside either for a character, so the two are read
// apart and compared (see available).
func Read(lines []overlay.OcrLine, client image.Rectangle) Reading {
	r, _ := read(lines, client)
	return r
}

// read is Read with the price line the tooltip was told by: the cost's, or
// in defer mode the total's (the lowest of the three); -1 without one.
func read(lines []overlay.OcrLine, client image.Rectangle) (r Reading, at int) {
	type cost struct{ n, line int }
	var costs []cost
	under, deferAt := -1, -1
	for i, line := range lines {
		n, label, ok := price(line.Text)
		if !ok || !hasWord(line.Text, "TRIBUTE") {
			continue
		}
		switch {
		case strings.Contains(label, "DISCOUNT"):
			r.Discount = n
		case strings.Contains(label, "TOTAL"):
			r.DeferTotal = n
		case strings.Contains(label, "FEE"):
			r.Fee = n
		case strings.TrimSpace(label) == "" || hasWord(label, "COST"):
			costs = append(costs, cost{n, i})
			if under < 0 && underCost(lines, i) {
				under = len(costs) - 1
			}
			continue
		default:
			continue
		}
		if deferAt < 0 || line.Y > lines[deferAt].Y {
			deferAt = i
		}
	}
	at = deferAt
	switch {
	case under >= 0:
		r.Cost, at = costs[under].n, costs[under].line
	case len(costs) == 1:
		r.Cost, at = costs[0].n, costs[0].line
	}
	// Two of the three deferral lines give the third.
	switch {
	case r.DeferTotal == 0 && r.Discount > 0 && r.Fee > 0:
		r.DeferTotal = r.Discount + r.Fee
	case r.Fee == 0 && r.DeferTotal > r.Discount && r.Discount > 0:
		r.Fee = r.DeferTotal - r.Discount
	case r.Discount == 0 && r.DeferTotal > r.Fee && r.Fee > 0:
		r.Discount = r.DeferTotal - r.Fee
	}
	r.Available = available(lines, client)
	return r, at
}

// underCost tells whether lines[i] stands right under a line that reads
// "Cost:" and nothing else.
func underCost(lines []overlay.OcrLine, i int) bool {
	l := lines[i]
	for j, c := range lines {
		if j == i || c.H <= 0 {
			continue
		}
		if text := strings.Trim(strings.ToUpper(strings.TrimSpace(c.Text)), ":. "); text != "COST" && text != "C0ST" {
			continue
		}
		gap := l.Y - (c.Y + c.H)
		if gap < -0.5*c.H || gap > 2.5*c.H {
			continue
		}
		if math.Abs((l.X+l.W/2)-(c.X+c.W/2)) <= max(l.W, c.W) {
			return true
		}
	}
	return false
}

// headerRE is the window's header: an amount and the word Tribute, with at
// most a stray mark before the amount (the icon beside it).
var headerRE = regexp.MustCompile(`^[^0-9A-Za-z]{0,2}([0-9OoIl|][0-9OoIl|.,' ]*?)\s+\S+$`)

// available is the Tribute the player has. The header and the bottom
// counter are read apart; when both were read and agree, that is it. When
// only one was read, it is taken. When they differ, the one whose text
// read clean (digits and separators only) wins, the counter before the
// header: the header's icon is read as a digit more often.
func available(lines []overlay.OcrLine, client image.Rectangle) int {
	type seen struct {
		n     int
		clean bool
	}
	var header, counter seen
	midX := float64(client.Min.X+client.Max.X) / 2
	w, h := float64(client.Dx()), float64(client.Dy())
	lowest := math.Inf(-1)
	for _, line := range lines {
		text := strings.TrimSpace(line.Text)
		if _, _, ok := price(text); ok {
			continue // a price of the tooltip, not what the player has
		}
		if m := headerRE.FindStringSubmatch(text); m != nil && hasWord(text, "TRIBUTE") && header.n == 0 {
			if n, ok := amount(m[1]); ok {
				header = seen{n, cleanNumber(strings.TrimSpace(text[:strings.Index(text, m[1])+len(m[1])]))}
			}
			continue
		}
		if client.Empty() {
			continue
		}
		cx, cy := line.X+line.W/2, line.Y+line.H/2
		if math.Abs(cx-midX) > 0.06*w || cy < float64(client.Min.Y)+0.88*h || cy > float64(client.Max.Y) {
			continue
		}
		if n, ok := amount(text); ok && cy > lowest {
			lowest, counter = cy, seen{n, cleanNumber(text)}
		}
	}
	switch {
	case header.n == 0:
		return counter.n
	case counter.n == 0 || counter.n == header.n:
		return header.n
	case counter.clean:
		return counter.n
	case header.clean:
		return header.n
	}
	return counter.n
}

// cleanNumber tells a number read as written: digits with single
// separators between groups of three, no leading zero.
var cleanRE = regexp.MustCompile(`^[1-9][0-9]{0,2}([.,' ][0-9]{3})*$|^[1-9][0-9]*$`)

func cleanNumber(text string) bool { return cleanRE.MatchString(text) }
