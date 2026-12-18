package invscan

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// stashPicture draws a stash tab: dark stone, and slots of side pixels a
// step apart. '#' is an item on its blue ground, '*' one that glows over the
// whole slot, '.' an empty slot.
func stashPicture(rows []string, side, step int) Img {
	pic := newImg(40+len(rows[0])*step, 40+len(rows)*step)
	fill := func(r image.Rectangle, red, green, blue float32) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				i := (y*pic.W + x) * 3
				pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2] = red, green, blue
			}
		}
	}
	fill(image.Rect(0, 0, pic.W, pic.H), 22, 22, 24)
	for r, row := range rows {
		for c, kind := range row {
			slot := image.Rect(20+c*step, 20+r*step, 20+c*step+side, 20+r*step+side)
			switch kind {
			case '#':
				fill(slot, 5, 5, 32)
				fill(slot.Inset(side/4), 200, 120, 60)
			case '*':
				fill(slot, 230, 150, 80)
			case '.':
				fill(slot, 8, 8, 8)
			}
		}
	}
	return pic
}

func TestStashSlots(t *testing.T) {
	const side, step = 48, 54
	pic := stashPicture([]string{
		"#.#*",
		"..#.",
		"#.#.",
	}, side, step)
	// A patch of the ground's blue of another size is not a slot.
	for y := 180; y < 200; y++ {
		for x := 100; x < 120; x++ {
			i := (y*pic.W + x) * 3
			pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2] = 5, 5, 32
		}
	}
	slots, sure := StashSlots(pic, 20*side, Plain)
	if sure != 5 {
		t.Fatalf("%d slots found by their ground, want 5: %v", sure, slots)
	}
	at := map[image.Point]bool{}
	for _, s := range slots {
		if s.Dx() != side || s.Dy() != side {
			t.Errorf("slot %v is not %d pixels square", s, side)
		}
		at[image.Pt((s.Min.X-20+step/2)/step, (s.Min.Y-20+step/2)/step)] = true
	}
	// The glowing item has no ground to find; its row and column give it away.
	if !at[image.Pt(3, 0)] {
		t.Errorf("the glowing slot was not guessed: %v", slots)
	}
	for _, empty := range []image.Point{{1, 0}, {0, 1}, {1, 1}, {3, 1}, {1, 2}, {3, 2}} {
		if at[empty] {
			t.Errorf("empty slot %v came back", empty)
		}
	}
	for i, s := range slots[sure:] {
		if light(pic, s) < 100 {
			t.Errorf("guess %d (%v) is a dark slot", i, s)
		}
	}
}

func TestStashSlotsWithoutATab(t *testing.T) {
	pic := stashPicture([]string{"....", "...."}, 48, 54)
	if slots, _ := StashSlots(pic, 20*48, Plain); len(slots) != 0 {
		t.Errorf("slots in an empty tab: %v", slots)
	}
}

// Slots one above the other may share their ground across the line between
// them: the patch they make together is cut back into slots, however long
// the run and whether or not a slot stands alone anywhere.
func TestStashSlotsRunTogether(t *testing.T) {
	// The line between two slots is a pixel or two wide.
	const side, step = 48, 50
	join := func(pic Img, col, row int, down bool) {
		r := image.Rect(20+col*step+10, 20+row*step+side, 20+col*step+30, 20+(row+1)*step)
		if !down {
			r = image.Rect(20+col*step+side, 20+row*step+10, 20+(col+1)*step, 20+row*step+30)
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				i := (y*pic.W + x) * 3
				pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2] = 5, 5, 32
			}
		}
	}
	count := func(pic Img) int {
		slots, sure := StashSlots(pic, 20*side, Plain)
		for _, s := range slots {
			off := func(at int) bool { m := (at - 20 + step) % step; return m > 3 && m < step-3 }
			if s.Dx() != side || s.Dy() != side || off(s.Min.X) || off(s.Min.Y) {
				t.Errorf("slot %v is off the grid", s)
			}
		}
		return sure
	}
	// A column of five: the first two and the last two run together.
	column := stashPicture([]string{"#..", "#..", "#..", "#..", "#.."}, side, step)
	join(column, 0, 0, true)
	join(column, 0, 3, true)
	if got := count(column); got != 5 {
		t.Errorf("a column with two pairs run together: %d slots, want 5", got)
	}
	// Nothing stands alone: a run of three down, a pair across.
	runs := stashPicture([]string{"#.##", "#...", "#..."}, side, step)
	join(runs, 0, 0, true)
	join(runs, 0, 1, true)
	join(runs, 2, 0, false)
	if got := count(runs); got != 5 {
		t.Errorf("runs only: %d slots, want 5", got)
	}
	// A block run together both ways, and nothing else on the tab: the
	// height (998 pixels) tells a plain tab's slots are 48 pixels.
	block := stashPicture([]string{"##..", "##.."}, side, step)
	join(block, 0, 0, true)
	join(block, 1, 0, true)
	join(block, 0, 0, false)
	join(block, 0, 1, false)
	if slots, sure := StashSlots(block, 998, Plain); sure != 4 {
		t.Errorf("a block alone: %d slots, want 4: %v", sure, slots)
	}
}

// The panel's stone is flecked with the ground's blue: a tab's one item is
// still found, and a slot keeps its own place though another grid's column
// stands a few pixels beside it.
func TestStashSlotsAmongFlecks(t *testing.T) {
	const side, step = 48, 54
	pic := stashPicture([]string{"....", "....", "..#."}, side, step)
	fill := func(r image.Rectangle) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				i := (y*pic.W + x) * 3
				pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2] = 5, 5, 32
			}
		}
	}
	for i := 0; i < 5; i++ {
		fill(image.Rect(22+i*40, 24, 22+i*40+34, 24+34))
	}
	slots, sure := StashSlots(pic, 20*side, Plain)
	want := image.Rect(20+2*step, 20+2*step, 20+2*step+side, 20+2*step+side)
	if sure != 1 || len(slots) != 1 || slots[0] != want {
		t.Fatalf("one item among flecks: %v (%d by their ground), want %v", slots, sure, want)
	}
	// A second grid, its column 11 pixels off the first one's.
	pic = stashPicture([]string{"#...", "#...", "...."}, side, step)
	off := image.Rect(20+11, 20+2*step+6, 20+11+side, 20+2*step+6+side)
	fill(off)
	for y := off.Min.Y + 12; y < off.Max.Y-12; y++ {
		for x := off.Min.X + 12; x < off.Max.X-12; x++ {
			i := (y*pic.W + x) * 3
			pic.Pix[i], pic.Pix[i+1], pic.Pix[i+2] = 200, 120, 60
		}
	}
	slots, sure = StashSlots(pic, 20*side, Plain)
	kept := false
	for _, s := range slots[:sure] {
		kept = kept || s == off
	}
	if sure != 3 || !kept {
		t.Errorf("a slot of another grid moved: %v, want %v among them", slots[:sure], off)
	}
}

// A glowing item leaves less of its ground to see than a slot's item
// should: read as an inventory cell it is refused, in a stash slot it is
// taken when its picture matches well. A jewel with an icon's look in its
// middle stays refused.
func TestReadSlotsTakesAGlowingItem(t *testing.T) {
	icons := []Icon{
		{Key: "red", Entries: []Entry{{Name: "Red"}}, Image: blob(64, color.NRGBA{220, 40, 30, 255}, 1)},
		{Key: "blue", Entries: []Entry{{Name: "Blue"}}, Image: blob(64, color.NRGBA{60, 90, 230, 255}, 7)},
	}
	const cell = 105
	pad := Pad(cell)
	m := NewMatcher(icons, cell)
	side := cell + 2*pad
	outside := func(c Img, x, y int) bool {
		dx, dy := float64(x)-float64(c.W)/2, float64(y)-float64(c.H)/2
		return math.Sqrt(dx*dx+dy*dy) > 0.41*cell
	}
	// The glow covers the ground left of the picture's middle.
	glowing := inCell(icons[0].Image, side, float64(cell)*0.95/float64(side), 0, 0)
	for y := 0; y < glowing.H; y++ {
		for x := 0; x < glowing.W*48/100; x++ {
			if outside(glowing, x, y) {
				copy(glowing.Pix[(y*glowing.W+x)*3:], []float32{240, 150, 70})
			}
		}
	}
	ringed := inCell(icons[1].Image, side, float64(cell)*0.95/float64(side), 0, 0)
	for y := 0; y < ringed.H; y++ {
		for x := 0; x < ringed.W; x++ {
			dx, dy := float64(x)-float64(ringed.W)/2, float64(y)-float64(ringed.H)/2
			if d := math.Sqrt(dx*dx + dy*dy); d > 0.41*cell && d < 0.56*cell {
				copy(ringed.Pix[(y*ringed.W+x)*3:], []float32{150, 120, 60})
			}
		}
	}
	if r := m.Classify(glowing); r.Icon != -1 || r.Around >= minAround || r.Around < glowAround || r.Score < glowScore {
		t.Fatalf("the glowing cell as an inventory cell: icon %d, shape %.3f, around %.3f", r.Icon, r.Score, r.Around)
	}
	pic := solid(3*side, side, 10, 10, 10)
	paste := func(c Img, at int) image.Rectangle {
		for y := 0; y < c.H; y++ {
			copy(pic.Pix[(y*pic.W+at)*3:], c.Pix[y*c.W*3:(y+1)*c.W*3])
		}
		return image.Rect(at+pad, pad, at+pad+cell, pad+cell)
	}
	slots := []image.Rectangle{paste(glowing, 0), paste(ringed, side)}
	read := m.ReadSlots(pic, slots, len(slots))
	if len(read) != 1 || read[0].Rect != slots[0] || read[0].Entries[0].Name != "Red" {
		t.Errorf("slots read: %+v, want the glowing Red alone", read)
	}
}
