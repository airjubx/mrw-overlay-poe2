package overlay

import (
	"image"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Experience is what the game's experience bar says with the pointer on it:
// the character's total experience and the total the next level takes.
type Experience struct {
	Current, Next int64
}

// readoutNumber is a number as the game writes it, whatever the Windows
// region's separator: "3.937.469.451", "3,937,469,451", "3 937 469 451". The
// recognizer may lose a separator ("72978.464") and read the slash between
// the two experience figures as a lone 1, so groups are not held to three
// figures except across a space.
var readoutNumber = regexp.MustCompile(`\d+(?:[.,'\x{00A0}\x{202F}]\d+|\s\d{3}\b)*`)

func readoutNumbers(text string) []int64 {
	var out []int64
	for _, m := range readoutNumber.FindAllString(text, -1) {
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, m)
		if n, err := strconv.ParseInt(digits, 10, 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// readoutRows joins the lines standing at the same height (the recognizer
// may cut one row in two), top to bottom.
func readoutRows(lines []OcrLine) []string {
	sorted := append([]OcrLine(nil), lines...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Y < sorted[j].Y })
	var rows [][]OcrLine
	for _, l := range sorted {
		mid := l.Y + l.H/2
		if n := len(rows); n > 0 {
			last := rows[n-1][0]
			if mid >= last.Y && mid <= last.Y+last.H {
				rows[n-1] = append(rows[n-1], l)
				continue
			}
		}
		rows = append(rows, []OcrLine{l})
	}
	out := make([]string, len(rows))
	for i, row := range rows {
		sort.Slice(row, func(a, b int) bool { return row[a].X < row[b].X })
		parts := make([]string, len(row))
		for j, l := range row {
			parts[j] = l.Text
		}
		out[i] = strings.Join(parts, " ")
	}
	return out
}

// ParseExperience finds the experience figures in the lines read off the
// bar's tooltip ("Current Exp: A / Next Level: B", in any of the game's
// languages): B is what a level takes in the game's table and A lies within
// the level below it. Nothing else on the row counts: the slash read as a
// lone 1, the key written on a skill beside the tooltip, a number in the chat
// behind it. The row above ("Level 99 (1%)", the one with a percent sign)
// is never taken for them, and the level it names must be the one the
// figures belong to. A row whose figures fail this is a misread (a figure cut
// short, a group of digits read wrong) and gives nothing.
func ParseExperience(lines []OcrLine) (Experience, bool) {
	rows := readoutRows(lines)
	shown := 0
	for _, row := range rows {
		if !strings.Contains(row, "%") {
			continue
		}
		if nums := readoutNumbers(row); len(nums) > 0 && nums[0] >= 1 && nums[0] <= int64(len(expLevels)) {
			shown = int(nums[0])
		}
	}
	for i := len(rows) - 1; i >= 0; i-- {
		if strings.Contains(rows[i], "%") {
			continue
		}
		if e, level, ok := experienceIn(readoutNumbers(rows[i])); ok {
			if shown != 0 && shown != level {
				return Experience{}, false
			}
			return e, true
		}
	}
	return Experience{}, false
}

// experienceIn picks the two experience figures out of a row's numbers: the
// first that a level takes, and the one number before it that lies within
// the level below. Two different numbers that do leave it unsaid.
func experienceIn(nums []int64) (Experience, int, bool) {
	for j := 1; j < len(nums); j++ {
		level, from := levelBelow(nums[j])
		if level == 0 {
			continue
		}
		var cur int64 = -1
		for _, n := range nums[:j] {
			if n < from || n >= nums[j] {
				continue
			}
			if cur >= 0 && cur != n {
				return Experience{}, 0, false
			}
			cur = n
		}
		if cur < 0 {
			return Experience{}, 0, false
		}
		return Experience{Current: cur, Next: nums[j]}, level, true
	}
	return Experience{}, 0, false
}

// ParseGold finds the gold figure in the lines read off the box under the
// inventory: a row with a single number.
func ParseGold(lines []OcrLine) (int64, bool) {
	for _, row := range readoutRows(lines) {
		if nums := readoutNumbers(row); len(nums) == 1 {
			return nums[0], true
		}
	}
	return 0, false
}

// readoutScales are the sizes a part of a picture of the given height is
// read at: small text reads better enlarged.
func readoutScales(height int) []int {
	f := 1
	if height > 0 {
		f = (2160 + height - 1) / height
	}
	return []int{f, f + 1}
}

// enlarge is the part r of img at f times its size, smoothly.
func enlarge(img *image.RGBA, r image.Rectangle, f int) *image.RGBA {
	r = r.Intersect(img.Bounds())
	out := image.NewRGBA(image.Rect(0, 0, r.Dx()*f, r.Dy()*f))
	if r.Empty() {
		return out
	}
	at := func(x, y, c int) int {
		x, y = min(max(x, r.Min.X), r.Max.X-1), min(max(y, r.Min.Y), r.Max.Y-1)
		return int(img.Pix[img.PixOffset(x, y)+c])
	}
	for y := 0; y < out.Rect.Dy(); y++ {
		// In f-ths of a source pixel, from its centre.
		sy := y*2 + 1 - f
		y0, fy := r.Min.Y+floorDiv(sy, 2*f), floorMod(sy, 2*f)
		for x := 0; x < out.Rect.Dx(); x++ {
			sx := x*2 + 1 - f
			x0, fx := r.Min.X+floorDiv(sx, 2*f), floorMod(sx, 2*f)
			o := out.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				top := at(x0, y0, c)*(2*f-fx) + at(x0+1, y0, c)*fx
				bottom := at(x0, y0+1, c)*(2*f-fx) + at(x0+1, y0+1, c)*fx
				out.Pix[o+c] = uint8((top*(2*f-fy) + bottom*fy) / (4 * f * f))
			}
			out.Pix[o+3] = 255
		}
	}
	return out
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

func floorMod(a, b int) int { return a - floorDiv(a, b)*b }

// readoutOf reads the part r of img at each scale with parse; every read
// that finds something must find the same, and one must.
func readoutOf[T comparable](img *image.RGBA, r image.Rectangle, height int, parse func([]OcrLine) (T, bool)) (T, bool) {
	var found, zero T
	seen := false
	for _, f := range readoutScales(height) {
		lines, err := recognizeRGBA(enlarge(img, r, f))
		if err != nil {
			return zero, false
		}
		v, ok := parse(lines)
		if !ok {
			continue
		}
		if seen && v != found {
			return zero, false
		}
		found, seen = v, true
	}
	return found, seen
}

// A tooltip lets what is behind it show through at about a quarter of its
// brightness, and its own text is far brighter than that: inkFloor is above
// anything behind it (white comes out near 70), inkFull below its text
// (labels near 200, figures near 210).
const (
	inkFloor = 90
	inkFull  = 190
)

// tooltipInk is the part r of img with only a tooltip's own text left, light
// on black: the labels of a panel under the tooltip show through its text
// and the recognizer reads them into the figures (a 7 with a stroke behind
// it reads as a 9).
func tooltipInk(img *image.RGBA, r image.Rectangle) *image.RGBA {
	r = r.Intersect(img.Bounds())
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		from := img.PixOffset(r.Min.X, r.Min.Y+y)
		to := out.PixOffset(0, y)
		for x := 0; x < r.Dx(); x++ {
			p := img.Pix[from+x*4 : from+x*4+3]
			v := (int(max(p[0], p[1], p[2])) - inkFloor) * 255 / (inkFull - inkFloor)
			c := uint8(min(max(v, 0), 255))
			o := out.Pix[to+x*4 : to+x*4+4]
			o[0], o[1], o[2], o[3] = c, c, c, 255
		}
	}
	return out
}

// ReadExperience reads the experience figures off the part r of img, a
// picture of a game client height pixels high.
func ReadExperience(img *image.RGBA, r image.Rectangle, height int) (Experience, bool) {
	ink := tooltipInk(img, r)
	return readoutOf(ink, ink.Bounds(), height, ParseExperience)
}

// ReadExperienceOnce reads them at one of the sizes ReadExperience reads at
// (turn picks which), for a caller that holds the reads of several pictures
// against each other itself.
func ReadExperienceOnce(img *image.RGBA, r image.Rectangle, height, turn int) (Experience, bool) {
	scales := readoutScales(height)
	ink := tooltipInk(img, r)
	lines, err := recognizeRGBA(enlarge(ink, ink.Bounds(), scales[turn%len(scales)]))
	if err != nil {
		return Experience{}, false
	}
	return ParseExperience(lines)
}

// PictureChanged tells whether b differs from a, a picture of the same size,
// by more than a flicker: a tooltip coming up over it does.
func PictureChanged(a, b *image.RGBA) bool {
	if a == nil || b == nil || a.Rect.Dx() != b.Rect.Dx() || a.Rect.Dy() != b.Rect.Dy() {
		return true
	}
	changed, enough := 0, a.Rect.Dx()*a.Rect.Dy()/200
	for y := 0; y < a.Rect.Dy(); y++ {
		pa := a.Pix[a.PixOffset(a.Rect.Min.X, a.Rect.Min.Y+y):]
		pb := b.Pix[b.PixOffset(b.Rect.Min.X, b.Rect.Min.Y+y):]
		for x := 0; x < a.Rect.Dx(); x++ {
			if d := int(pa[x*4+1]) - int(pb[x*4+1]); d > 40 || d < -40 {
				changed++
			}
		}
		if changed > enough {
			return true
		}
	}
	return false
}

// ReadGold reads the gold figure off the part r of img, a picture of a game
// client height pixels high.
func ReadGold(img *image.RGBA, r image.Rectangle, height int) (int64, bool) {
	return readoutOf(img, r, height, ParseGold)
}
