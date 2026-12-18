package invscan

import (
	"image"
	"sort"
)

// Slots finds the filled item slots of a stash tab in area of pic: the game
// draws an item's cell on a dark blue ground, in every kind of tab, and an
// empty slot (a special tab's dimmed picture included) has none of it. A
// slot is a patch of that ground about as wide as it is high, between
// minSide and maxSide pixels; larger patches hold gear, which is not read.
// The slots come row by row.
func Slots(pic Img, area image.Rectangle, minSide, maxSide int) []image.Rectangle {
	area = area.Intersect(image.Rect(0, 0, pic.W, pic.H))
	w, h := area.Dx(), area.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	blue := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := ((y+area.Min.Y)*pic.W + x + area.Min.X) * 3
			blue[y*w+x] = ground(pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2])
		}
	}
	var out []image.Rectangle
	var stack []int
	for start := range blue {
		if !blue[start] {
			continue
		}
		blue[start] = false
		stack = append(stack[:0], start)
		x0, y0, x1, y1, n := w, h, 0, 0, 0
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := p%w, p/w
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			n++
			for _, q := range [4]int{p - 1, p + 1, p - w, p + w} {
				if q < 0 || q >= len(blue) || !blue[q] {
					continue
				}
				// No wrapping from one row's end to the next row's start.
				if (q == p-1 && x == 0) || (q == p+1 && x == w-1) {
					continue
				}
				blue[q] = false
				stack = append(stack, q)
			}
		}
		bw, bh := x1-x0+1, y1-y0+1
		if bw < minSide || bh < minSide || bw > maxSide || bh > maxSide {
			continue
		}
		if d := bw - bh; d*8 > bw || -d*8 > bw {
			continue
		}
		if float64(n) < minGroundShare*float64(bw*bh) {
			continue
		}
		out = append(out, image.Rect(x0, y0, x1+1, y1+1).Add(area.Min))
	}
	sort.Slice(out, func(a, b int) bool {
		if d := out[a].Min.Y - out[b].Min.Y; d > out[a].Dy()/2 || -d > out[a].Dy()/2 {
			return d < 0
		}
		return out[a].Min.X < out[b].Min.X
	})
	return out
}

// minSlotSide is the smallest slot read, in pixels: below it the pictures
// are too small to tell apart (a quad tab at 1080p has 26 pixel cells).
const minSlotSide = 30

// StashArea is where the stash panel's slots are in a game client area
// h pixels high: the panel keeps to the left edge and its size goes by the
// height (at 4K the tab's frame is x 29–1302, y 250–1517).
func StashArea(h int) image.Rectangle {
	H := float64(h)
	return image.Rect(0, int(0.115*H), int(0.61*H), int(0.705*H))
}

// StashRest is a point on the stash panel's title, where the pointer shows
// no item's tooltip.
func StashRest(h int) image.Point {
	H := float64(h)
	return image.Pt(int(0.30*H), int(0.062*H))
}

// StashSlots finds the slots of the stash tab shown in pic (the StashArea
// of a game client area height pixels high) that may hold a listed item, as
// squares of one size. The first sure of them were found by
// their blue ground (Slots). The rest are guesses: an item that glows (a
// Perfect essence) covers its ground, so the places the found slots' rows
// and columns point at, one step past them included, come along when they
// are lit like a filled slot. What a slot holds is the matcher's to say.
func StashSlots(pic Img, height int) (slots []image.Rectangle, sure int) {
	area := image.Rect(0, 0, pic.W, pic.H)
	raw := Slots(pic, area, minSlotSide, max(minSlotSide, height/14))
	if len(raw) == 0 {
		return nil, 0
	}
	// The tab's slots are of one size; patches of another are the panel's
	// stone or the world behind it.
	side := func(r image.Rectangle) int { return max(r.Dx(), r.Dy()) }
	best, bestN := 0, 0
	for _, r := range raw {
		n := 0
		for _, o := range raw {
			if d := side(o) - side(r); d*12 <= side(r) && -d*12 <= side(r) {
				n++
			}
		}
		if n > bestN || (n == bestN && side(r) > best) {
			best, bestN = side(r), n
		}
	}
	var sides, xs, ys []int
	var kept []image.Rectangle
	for _, r := range raw {
		if d := side(r) - best; d*12 <= best && -d*12 <= best {
			kept = append(kept, r)
			sides = append(sides, side(r))
			xs = append(xs, (r.Min.X+r.Max.X)/2)
			ys = append(ys, (r.Min.Y+r.Max.Y)/2)
		}
	}
	sort.Ints(sides)
	s := sides[len(sides)/2]
	cols, rows := lines(xs, s), lines(ys, s)
	square := func(cx, cy int) image.Rectangle {
		return image.Rect(cx-s/2, cy-s/2, cx-s/2+s, cy-s/2+s)
	}
	taken := map[[2]int]bool{}
	dimmest := 255.0
	for i := range kept {
		c, r := nearest(cols, xs[i]), nearest(rows, ys[i])
		if taken[[2]int{c, r}] {
			continue
		}
		taken[[2]int{c, r}] = true
		sq := square(cols[c], rows[r])
		slots = append(slots, sq)
		dimmest = min(dimmest, light(pic, sq))
	}
	sure = len(slots)
	colStep, rowStep := stepOf(cols, s), stepOf(rows, s)
	allCols := stepped(cols, s, wholeStep(colStep, rowStep), area.Min.X, area.Max.X)
	allRows := stepped(rows, s, wholeStep(rowStep, colStep), area.Min.Y, area.Max.Y)
	for _, y := range allRows {
		for _, x := range allCols {
			sq := square(x, y)
			free := true
			for _, o := range slots {
				if in := sq.Intersect(o); in.Dx()*in.Dy()*4 > s*s {
					free = false
					break
				}
			}
			if free && sq.In(area) && light(pic, sq) >= litShare*dimmest {
				slots = append(slots, sq)
			}
		}
	}
	return slots, sure
}

// litShare is how bright a guessed slot is at the least, against the dimmest
// slot found: an empty slot is dark, a special tab's with its faint picture
// too.
const litShare = 0.8

// light is the mean of r's brightest channel.
func light(pic Img, r image.Rectangle) float64 {
	r = r.Intersect(image.Rect(0, 0, pic.W, pic.H))
	sum, n := 0.0, 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i := (y*pic.W + x) * 3
			sum += float64(max(pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2]))
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// lines groups positions closer than a third of a slot into lines (a row's
// or a column's middle), each at its members' median, in order.
func lines(at []int, side int) []int {
	v := append([]int(nil), at...)
	sort.Ints(v)
	var out []int
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && v[j]-v[j-1] <= side/3 {
			j++
		}
		out = append(out, v[(i+j)/2])
		i = j
	}
	return out
}

func nearest(lines []int, at int) int {
	best := 0
	for i, l := range lines {
		if abs(l-at) < abs(lines[best]-at) {
			best = i
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// stepOf is the smallest distance between two of the lines, 0 with fewer
// than two.
func stepOf(found []int, side int) int {
	step := 0
	for i := 1; i < len(found); i++ {
		if d := found[i] - found[i-1]; d >= side && (step == 0 || d < step) {
			step = d
		}
	}
	return step
}

// wholeStep divides a step that spans several slots (a tab filled here and
// there has no two columns side by side) by the number of the other
// direction's steps it holds, when it holds a whole number of them: slots
// are about as far apart down as across.
func wholeStep(step, other int) int {
	if step == 0 || other == 0 {
		return step
	}
	k := (step + other/2) / other
	if k < 2 || abs(step-k*other)*5 > other {
		return step
	}
	return (step + k/2) / k
}

// stepped adds to the lines those a whole step away that are missing: the
// gaps between lines several steps apart are filled, and one more line is
// put before the first and after the last and next to every line that has
// no neighbour a step away, within [lo, hi).
func stepped(found []int, side, step, lo, hi int) []int {
	if step == 0 {
		return found
	}
	out := append([]int(nil), found...)
	add := func(v int) {
		if v-side/2 < lo || v+side/2 >= hi {
			return
		}
		for _, o := range out {
			if abs(o-v) <= side/3 {
				return
			}
		}
		out = append(out, v)
	}
	for i := 1; i < len(found); i++ {
		gap := found[i] - found[i-1]
		k := (gap + step/2) / step
		if k >= 2 && abs(gap-k*step)*8 <= step {
			for n := 1; n < k; n++ {
				add(found[i-1] + n*gap/k)
			}
		}
	}
	for _, v := range found {
		add(v - step)
		add(v + step)
	}
	sort.Ints(out)
	return out
}
