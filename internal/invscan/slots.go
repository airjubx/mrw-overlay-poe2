package invscan

import (
	"image"
	"sort"
)

// patch is a connected patch of the blue ground: the box around it and how
// many of the box's pixels are ground.
type patch struct {
	box image.Rectangle
	n   int
}

// patches finds the connected patches of the blue ground in area of pic.
func patches(pic Img, area image.Rectangle) []patch {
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
	var out []patch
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
		out = append(out, patch{box: image.Rect(x0, y0, x1+1, y1+1).Add(area.Min), n: n})
	}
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

// Kind is the kind of stash tab looked for, by the size of its slots.
type Kind int

const (
	// Plain tabs have slots about a twentieth of the game's height: the
	// plain tab's grid and every special tab's slots (96 to 107 pixels of
	// ground at 2160).
	Plain Kind = iota
	// Quad tabs have slots half that size.
	Quad
)

// sides is the range of slot sides of a kind of tab, in pixels, in a game
// client area height pixels high.
func (k Kind) sides(height int) (lo, hi int) {
	h := float64(height)
	if k == Quad {
		return int(0.020 * h), int(0.029 * h)
	}
	return int(0.040 * h), int(0.058 * h)
}

// StashSlots finds the slots of the stash tab shown in pic (the StashArea
// of a game client area height pixels high) that may hold a listed item, as
// squares of one size, taking the tab for one of the given kind. The first
// sure of them were found by their blue ground. The rest are guesses: an
// item that glows (a Perfect essence) covers its ground, so the places the
// found slots' rows and columns point at, one step past them included, come
// along when they are lit like a filled slot. What a slot holds is the
// matcher's to say; a tab of the other kind gives slots that hold nothing.
func StashSlots(pic Img, height int, kind Kind) (slots []image.Rectangle, sure int) {
	area := image.Rect(0, 0, pic.W, pic.H)
	lo, hi := kind.sides(height)
	lo = max(lo, minSlotSide)
	// A slot is a patch about as wide as it is high. Slots side by side or
	// one above the other may run together where the line between them is
	// as blue as their ground: such a patch is a whole number of slots long.
	var found []patch
	for _, p := range patches(pic, area) {
		if min(p.box.Dx(), p.box.Dy()) >= lo && float64(p.n) >= minGroundShare*float64(p.box.Dx()*p.box.Dy()) {
			found = append(found, p)
		}
	}
	whole := func(length, side int) (int, bool) {
		k := (length + side/2) / side
		return k, k >= 1 && abs(length-k*side)*50 <= 6*side+length
	}
	// The tab's slots are of one size: the one most patches are as narrow
	// as, each a slot or a line of them. Only sizes a tab of this kind has
	// are counted: the panel's stone is flecked with patches of the ground's
	// blue, smaller ones mostly, which would outnumber a tab's one item.
	best, bestN := 0, 0
	for _, p := range found {
		side := min(p.box.Dx(), p.box.Dy())
		if side > hi {
			continue
		}
		n := 0
		for _, o := range found {
			short, long := min(o.box.Dx(), o.box.Dy()), max(o.box.Dx(), o.box.Dy())
			if _, ok := whole(long, short); ok && abs(short-side)*12 <= side {
				n++
			}
		}
		if n > bestN || (n == bestN && side > best) {
			best, bestN = side, n
		}
	}
	if bestN == 0 {
		// Nothing but blocks of slots run together in both directions: a
		// plain tab's slots are a set share of the height, a quad tab's half.
		side := int(plainSlot*float64(height) + 0.5)
		if kind == Quad {
			side = int(plainSlot*float64(height)/2 + 0.5)
		}
		for _, o := range found {
			_, okW := whole(o.box.Dx(), side)
			_, okH := whole(o.box.Dy(), side)
			if okW && okH && side >= minSlotSide {
				best, bestN = side, bestN+1
			}
		}
	}
	if bestN == 0 {
		return nil, 0
	}
	// Every patch a whole number of slots wide and high is cut into them: a
	// slot, a line of slots, or a block (an item of several slots too, whose
	// cells then show no listed item). Each slot stays where its own ground
	// is: a tab may hold several grids, a little off one another.
	var sides, xs, ys []int
	for _, p := range found {
		cols, okW := whole(p.box.Dx(), best)
		rows, okH := whole(p.box.Dy(), best)
		if !okW || !okH || cols*rows > maxCells {
			continue
		}
		// A slot alone may have lost an edge to its picture: its longer
		// side is the slot's. A run is as wide as one slot.
		side := max(p.box.Dx(), p.box.Dy())
		if cols*rows > 1 {
			side = min(p.box.Dx()/cols, p.box.Dy()/rows)
		}
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				sides = append(sides, side)
				xs = append(xs, p.box.Min.X+(2*c+1)*p.box.Dx()/(2*cols))
				ys = append(ys, p.box.Min.Y+(2*r+1)*p.box.Dy()/(2*rows))
			}
		}
	}
	sort.Ints(sides)
	s := sides[len(sides)/2]
	square := func(cx, cy int) image.Rectangle {
		return image.Rect(cx-s/2, cy-s/2, cx-s/2+s, cy-s/2+s)
	}
	dimmest := 255.0
	for i := range xs {
		sq := square(xs[i], ys[i])
		slots = append(slots, sq)
		dimmest = min(dimmest, light(pic, sq))
	}
	sure = len(slots)
	// The guesses go by the grids' own rows and columns: lines a few pixels
	// apart are one grid's, lines further apart another's.
	cols, rows := lines(xs, s/4), lines(ys, s/4)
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

// maxCells is how many slots one patch may be cut into: a quad tab filled
// from edge to edge.
const maxCells = 24 * 24

// plainSlot is the side of a plain stash tab's slot, in heights of the
// game's client area (104 pixels at 2160).
const plainSlot = 0.0481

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

// lines groups positions closer than reach into lines (a row's or a
// column's middle), each at its members' median, in order.
func lines(at []int, reach int) []int {
	v := append([]int(nil), at...)
	sort.Ints(v)
	var out []int
	for i := 0; i < len(v); {
		j := i + 1
		for j < len(v) && v[j]-v[j-1] <= reach {
			j++
		}
		out = append(out, v[(i+j)/2])
		i = j
	}
	return out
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
