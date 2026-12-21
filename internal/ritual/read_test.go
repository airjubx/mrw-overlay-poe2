package ritual

import (
	"image"
	"testing"

	"poe2filter/internal/overlay"
)

// The lines below are what Windows' recognizer read on screenshots of the
// Favours window (game version 1.0, 2000 by 1125 pixels), with other text of
// the same screens around them.
var screen = image.Rect(0, 0, 2000, 1125)

func line(x, y, w, h float64, text string) overlay.OcrLine {
	return overlay.OcrLine{Text: text, X: x, Y: y, W: w, H: h}
}

var around = []overlay.OcrLine{
	line(1154, 74, 138, 16, "Monster Level: 79"),
	line(114, 876, 41, 16, "10.63"),
	line(194, 876, 29, 16, "634"),
	line(550, 915, 205, 11, "OFFER TRIBUTE TO THE KING"),
	line(1365, 912, 61, 13, "3.196.095"),
	line(162, 180, 29, 8, "z 131"),
	line(205, 853, 16, 19, "111"),
}

func TestReadOnTheScreenshots(t *testing.T) {
	cases := []struct {
		name  string
		lines []overlay.OcrLine
		want  Reading
	}{
		{"an omen the Tribute does not cover, the header's icon read as a zero", []overlay.OcrLine{
			line(224, 107, 247, 17, "OMEN OF AMELIORATION"),
			line(280, 145, 136, 20, "STACK SIZE: 1110"),
			line(325, 335, 45, 14, "COST:"),
			line(275, 362, 145, 16, "723X TRIBUTE"),
			line(575, 218, 176, 42, "0363 TRIBUTE"),
			line(982, 1076, 38, 21, "363"),
		}, Reading{Cost: 723, Available: 363}},
		{"an omen within the Tribute", []overlay.OcrLine{
			line(584, 226, 167, 34, "'363 TRIBUTE"),
			line(249, 427, 306, 17, "OMEN OF GREATER EXALTATION"),
			line(380, 610, 45, 14, "COST:"),
			line(330, 636, 144, 15, "202X TRIBUTE"),
			line(982, 1076, 38, 21, "363"),
		}, Reading{Cost: 202, Available: 363}},
		{"a unique whose cost is written with a thousands point", []overlay.OcrLine{
			line(612, 228, 138, 20, "363 TRIBUTE"),
			line(998, 10, 160, 17, "TORCHOAK STEP"),
			line(987, 34, 184, 17, "REEFSTEEL GREAVES"),
			line(1021, 96, 115, 16, "ARMOUR: 310"),
			line(1056, 434, 45, 14, "COST:"),
			line(999, 460, 158, 15, "1.020X TRIBUTE"),
			line(982, 1076, 38, 21, "363"),
		}, Reading{Cost: 1020, Available: 363}},
		{"defer mode, the tooltip over the header and the counter misread", []overlay.OcrLine{
			line(773, 10, 122, 17, "DUSKBLIGHT"),
			line(755, 34, 156, 17, "BOLD SABATONS"),
			line(774, 96, 115, 16, "ARMOUR: 292"),
			line(743, 120, 180, 15, "EVASION RATING: 267"),
			line(679, 402, 309, 14, "FUTURE DISCOUNT: 118X TRIBUTE"),
			line(705, 426, 257, 15, "DEFERRAL FEE: 77X TRIBUTE"),
			line(662, 448, 340, 16, "TOTAL DEFERRAL COST: 195X TRIBUTE"),
			line(600, 913, 107, 14, "DEFER ITEM"),
			line(972, 1076, 56, 21, "I .462"),
		}, Reading{Discount: 118, Fee: 77, DeferTotal: 195, Available: 1462}},
		{"defer mode on an omen", []overlay.OcrLine{
			line(575, 226, 186, 33, "'1.462 TRIBUTE"),
			line(224, 471, 247, 17, "OMEN OF AMELIORATION"),
			line(382, 510, 34, 20, "1110"),
			line(198, 700, 299, 15, "FUTURE DISCOUNT: 47X TRIBUTE"),
			line(219, 723, 257, 15, "DEFERRAL FEE: 30X TRIBUTE"),
			line(182, 746, 330, 16, "TOTAL DEFERRAL COST: 77X TRIBUTE"),
			line(972, 1076, 56, 21, "1.462"),
			line(600, 913, 107, 14, "DEFER ITEM"),
		}, Reading{Discount: 47, Fee: 30, DeferTotal: 77, Available: 1462}},
		{"the window with no favour under the cursor", []overlay.OcrLine{
			line(575, 226, 186, 33, "1.462 TRIBUTE"),
			line(972, 1076, 56, 21, "1.462"),
		}, Reading{Available: 1462}},
	}
	for _, c := range cases {
		got := Read(append(append([]overlay.OcrLine{}, c.lines...), around...), screen)
		if got != c.want {
			t.Errorf("%s:\n got  %+v\n want %+v", c.name, got, c.want)
		}
	}
}

func TestAmount(t *testing.T) {
	for text, want := range map[string]int{
		"723": 723, "1.020": 1020, "1,020": 1020, "1 020": 1020, "12.158": 12158,
		"0363":     363,  // the icon read as a zero
		"l.O2O":    1020, // capitals read for digits, beside a real digit
		"I .462":   1462,
		"IO":       0, // a word
		"0":        0,
		"12.5k":    0, // not a number of Tribute
		"99999999": 0,
	} {
		if got, ok := amount(text); got != want || ok != (want > 0) {
			t.Errorf("amount(%q) = %d, %v; want %d", text, got, ok, want)
		}
	}
}

// A favour's own text must not pass for a price: only an amount with an "x"
// on a line that names Tribute is one.
func TestReadTakesNoModifierForAPrice(t *testing.T) {
	lines := []overlay.OcrLine{
		line(300, 100, 200, 16, "+2 TO LEVEL OF ALL MINION SKILLS"),
		line(300, 120, 200, 16, "25% INCREASED COST EFFICIENCY"),
		line(300, 140, 200, 16, "GAIN 10X STACKS OF TRIBUTE-LESS RAGE"), // an "x" amount and the word, but under a label that is no price's
		line(300, 160, 200, 16, "+15 TO ALL ATTRIBUTES"),
		line(300, 180, 200, 16, "OFFER TRIBUTE TO THE KING"),
	}
	if got := Read(lines, screen); got != (Reading{}) {
		t.Errorf("read %+v from a tooltip with no price", got)
	}
}

// Two of the deferral lines give the third; the header and the counter
// settle what the player has between them.
func TestReadFillsWhatALineLost(t *testing.T) {
	got := Read([]overlay.OcrLine{
		line(198, 700, 299, 15, "FUTURE DISCOUNT: 47X TRIBUTE"),
		line(182, 746, 330, 16, "TOTAL DEFERRAL COST: 77X TRIBUTE"),
	}, screen)
	if got.Fee != 30 {
		t.Errorf("fee = %d, want 30 (77 - 47)", got.Fee)
	}
	// The header's icon read as a digit that is no zero: the counter reads
	// clean and wins.
	got = Read([]overlay.OcrLine{
		line(575, 218, 176, 42, "8363 TRIBUTE"),
		line(982, 1076, 38, 21, "363"),
	}, screen)
	if got.Available != 363 {
		t.Errorf("available = %d, want the counter's 363", got.Available)
	}
	// A bare number elsewhere on the screen (gold, a stack) is no counter.
	got = Read([]overlay.OcrLine{line(1365, 912, 61, 13, "3.196.095"), line(382, 510, 34, 20, "1110")}, screen)
	if got.Available != 0 {
		t.Errorf("available = %d from numbers that are not the counter", got.Available)
	}
}
