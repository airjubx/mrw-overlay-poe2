package invscan

import (
	"image"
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
	slots, sure := StashSlots(pic, 14*side)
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
	if slots, _ := StashSlots(pic, 14*48); len(slots) != 0 {
		t.Errorf("slots in an empty tab: %v", slots)
	}
}
