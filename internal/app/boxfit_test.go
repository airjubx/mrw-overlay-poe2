package app

import (
	"image"
	"testing"

	"poe2filter/internal/overlay"
)

// A box reaches the game's lower edge with what it draws, not with the room
// it might need, and moves up only as far as a longer text asks.
func TestBoxReachesTheLowerEdge(t *testing.T) {
	client := image.Rect(0, 0, 3840, 2160)
	at := func(height int) image.Rectangle {
		return boxRect(client, overlay.EarningsCustom, 0.3, 0.95, 1.5, campaignBoxWidth, height)
	}
	if r := at(60); r.Min.Y != 2052 || r.Max.Y != 2142 {
		t.Errorf("short notes: %v", r)
	}
	if r := at(200); r.Max.Y != 2160 || r.Dy() != 300 {
		t.Errorf("long notes: %v", r)
	}
	s := &AppService{}
	if h := s.boxHeight("campaign"); h != boxStartHeight {
		t.Errorf("before the page told: %d", h)
	}
	s.FitBox("campaign", 48)
	if h := s.boxHeight("campaign"); h != 48 {
		t.Errorf("told 48: %d", h)
	}
	s.campaignPlacing.Store(true)
	if h := s.boxHeight("campaign"); h != boxPlaceHeight {
		t.Errorf("placing: %d", h)
	}
	s.campaignPlacing.Store(false)
	s.FitBox("campaign", 5000)
	if h := s.boxHeight("campaign"); h != campaignBoxHeight {
		t.Errorf("too tall: %d", h)
	}
	s.FitBox("loot", 10)
	if len(s.boxDrag.heights) != 1 {
		t.Errorf("a box of a fixed size was resized: %v", s.boxDrag.heights)
	}
}
