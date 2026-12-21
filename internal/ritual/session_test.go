package ritual

import (
	"testing"
	"time"

	"poe2filter/internal/overlay"
)

var known = []Known{
	{Name: "Omen of Amelioration", ValueEx: 40},
	{Name: "Omen of Greater Exaltation", ValueEx: 6.26},
	{Name: "Omen of Exaltation", ValueEx: 1},
	{Name: "Exalted Orb", ValueEx: 1},
	{Name: "Torchoak Step", Base: "Reefsteel Greaves", ValueEx: 3},
	{Name: "Torchoak Step", Base: "Other Greaves", ValueEx: 900},
}

func with(lines ...overlay.OcrLine) []overlay.OcrLine {
	return append(lines, around...)
}

func TestLookNamesTheFavourUnderTheCursor(t *testing.T) {
	// An omen, its stack line read without its stroke.
	f := Look(with(
		line(224, 107, 247, 17, "OMEN OF AMELIORATION"),
		line(280, 145, 136, 20, "STACK SIZE: 1110"),
		line(140, 186, 410, 16, "WHILE THIS ITEM IS ACTIVE IN YOUR INVENTORY"),
		line(325, 335, 45, 14, "COST:"),
		line(275, 362, 145, 16, "723X TRIBUTE"),
		line(575, 218, 176, 42, "0363 TRIBUTE"),
		line(982, 1076, 38, 21, "363"),
	), screen, known)
	if !f.Shown || !f.Hovered || f.Name != "Omen of Amelioration" || !f.Priced || f.Count != 1 || f.ValueEx != 40 || f.Cost != 723 || f.Available != 363 {
		t.Errorf("omen: %+v", f)
	}

	// A unique goes by its name, and to the base its second line names.
	f = Look(with(
		line(612, 228, 138, 20, "363 TRIBUTE"),
		line(998, 10, 160, 17, "TORCHOAK STEP"),
		line(987, 34, 184, 17, "REEFSTEEL GREAVES"),
		line(1021, 96, 115, 16, "ARMOUR: 310"),
		line(1056, 434, 45, 14, "COST:"),
		line(999, 460, 158, 15, "1.020X TRIBUTE"),
	), screen, known)
	if f.Name != "Torchoak Step" || f.ValueEx != 3 || f.Cost != 1020 {
		t.Errorf("unique: %+v", f)
	}

	// A favour the price list does not know keeps its title as read, and
	// has no worth. Defer mode: the tooltip ends in the three deferral lines.
	f = Look(with(
		line(773, 10, 122, 17, "DUSKBLIGHT"),
		line(755, 34, 156, 17, "BOLD SABATONS"),
		line(679, 402, 309, 14, "FUTURE DISCOUNT: 118X TRIBUTE"),
		line(705, 426, 257, 15, "DEFERRAL FEE: 77X TRIBUTE"),
		line(662, 448, 340, 16, "TOTAL DEFERRAL COST: 195X TRIBUTE"),
		line(600, 913, 107, 14, "DEFER ITEM"),
		line(972, 1076, 56, 21, "I .462"),
	), screen, known)
	if !f.Hovered || f.Name != "Duskblight" || f.Priced || f.ValueEx != 0 || f.DeferTotal != 195 || f.Cost != 0 {
		t.Errorf("unknown unique: %+v", f)
	}

	// A letter misread in a long name still finds it; the shorter name that
	// is part of it does not take it.
	f = Look(with(
		line(249, 427, 306, 17, "OMEN OF GREATER EXALTATI0N"),
		line(380, 610, 45, 14, "COST:"),
		line(330, 636, 144, 15, "202X TRIBUTE"),
	), screen, known)
	if f.Name != "Omen of Greater Exaltation" || f.ValueEx != 6.26 {
		t.Errorf("misread name: %+v", f)
	}

	// A stack: the worth is the whole stack's.
	f = Look(with(
		line(300, 427, 130, 17, "EXALTED ORB"),
		line(300, 470, 130, 17, "STACK SIZE: 3/20"),
		line(343, 610, 45, 14, "COST:"),
		line(293, 636, 144, 15, "150X TRIBUTE"),
	), screen, known)
	if f.Name != "Exalted Orb" || f.Count != 3 || f.ValueEx != 3 {
		t.Errorf("stack: %+v", f)
	}
}

func TestLookTellsTheWindowWithoutAFavour(t *testing.T) {
	// The window open, nothing under the cursor.
	f := Look(with(line(599, 148, 100, 22, "FAVOURS"), line(612, 228, 138, 20, "363 TRIBUTE")), screen, known)
	if !f.Shown || f.Hovered || f.Name != "" || f.Available != 363 {
		t.Errorf("open window: %+v", f)
	}
	// Its title under a tooltip: the button is enough ("around" holds it).
	if f := Look(around, screen, known); !f.Shown || f.Hovered {
		t.Errorf("button only: %+v", f)
	}
	// Another screen: no window.
	f = Look([]overlay.OcrLine{line(100, 100, 200, 16, "RUNESHAPE COMBINATIONS"), line(1365, 912, 61, 13, "3.196.095")}, screen, known)
	if f.Shown || f.Hovered {
		t.Errorf("another screen: %+v", f)
	}
}

func TestStackCount(t *testing.T) {
	for text, want := range map[string]int{
		"STACK SIZE: 1/10":  1,
		"Stack Size: 3/20":  3,
		"STACK SIZE: 1110":  1,  // the stroke read as a one: 1/10
		"STACK SIZE: 5120":  5,  // 5/20
		"STACK SIZE: 11120": 11, // 11/20, not 1/120
		"STACK SIZE: 20120": 20,
		"STACK SIZE: 7":     1, // nothing to tell a stack by
	} {
		if got, ok := stackCount(text); !ok || got != want {
			t.Errorf("stackCount(%q) = %d, %v; want %d", text, got, ok, want)
		}
	}
	if _, ok := stackCount("ARMOUR: 310"); ok {
		t.Error("a line that is no stack size was read as one")
	}
}

func favour(name string, valueEx float64, cost, available int) Favour {
	return Favour{Reading: Reading{Cost: cost, Available: available}, Shown: true, Hovered: true, Name: name, Priced: valueEx > 0, Count: 1, ValueEx: valueEx}
}

// The list is ordered by worth per 1,000 Tribute; the basket is the choice
// worth the most, which the order alone does not give.
func TestEntriesRankByWorthPerTributeAndPickTheBestBasket(t *testing.T) {
	var s Session
	now := time.Now()
	s.Add(favour("Seven", 7, 60, 100), now)  // 116.7 ex per 1,000 Tribute
	s.Add(favour("Five A", 5, 50, 100), now) // 100
	s.Add(favour("Five B", 5, 50, 100), now) // 100
	s.Add(favour("Dear", 30, 400, 100), now) // 75, beyond the Tribute
	s.Add(favour("Rare Ring", 0, 20, 100), now)
	list, sum := s.Entries()
	var names []string
	for _, e := range list {
		names = append(names, e.Name)
	}
	if want := []string{"Seven", "Five A", "Five B", "Dear", "Rare Ring"}; !equal(names, want) {
		t.Fatalf("order %v, want %v", names, want)
	}
	if got := list[0].PerK; got < 116.6 || got > 116.7 {
		t.Errorf("worth per 1,000 Tribute of 7 ex for 60 = %v, want 116.67", got)
	}
	// 100 Tribute: Seven alone is worth 7; the two fives are worth 10.
	if list[0].Basket || !list[1].Basket || !list[2].Basket || list[3].Basket || list[4].Basket {
		t.Errorf("basket: %+v", list)
	}
	if sum.BasketEx != 10 || sum.BasketCost != 100 || sum.Available != 100 {
		t.Errorf("summary %+v", sum)
	}
	if !list[0].Affordable || list[3].Affordable {
		t.Errorf("affordable: Seven %v, Dear %v", list[0].Affordable, list[3].Affordable)
	}
	// The dear one cannot be bought: deferring it takes a tenth, 40.
	if list[3].DeferTotal != 40 || !list[3].DeferGuess {
		t.Errorf("deferral of 400 = %d (guess %v), want 40", list[3].DeferTotal, list[3].DeferGuess)
	}
	// The unpriced one has no ratio and is never in the basket.
	if list[4].PerK != 0 || list[4].Priced {
		t.Errorf("unpriced: %+v", list[4])
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The Tribute falling by a favour's cost marks it bought, by its deferral
// deferred; a fall that fits none, or two, marks nothing.
func TestTheTributeTellsWhatWasBoughtOrDeferred(t *testing.T) {
	var s Session
	now := time.Now()
	s.Add(favour("Omen A", 10, 202, 1462), now)
	s.Add(favour("Boots", 5, 1950, 1462), now)
	// The boots' defer tooltip: its figures join the entry, the cost stays.
	s.Add(Favour{Reading: Reading{Discount: 118, Fee: 77, DeferTotal: 195, Available: 1462}, Shown: true, Hovered: true, Name: "Boots", Priced: true, Count: 1, ValueEx: 5}, now)
	if s.Len() != 2 {
		t.Fatalf("%d entries, want 2", s.Len())
	}
	list, _ := s.Entries()
	if boots := find(list, "Boots"); boots.Cost != 1950 || boots.DeferTotal != 195 || boots.Discount != 118 || boots.DeferGuess {
		t.Errorf("boots after both tooltips: %+v", boots)
	}

	// 1,462 -> 1,267: 195 less, the boots deferred.
	s.Add(Favour{Reading: Reading{Available: 1267}, Shown: true}, now)
	list, _ = s.Entries()
	if find(list, "Boots").State != StateDeferred || find(list, "Omen A").State != "" {
		t.Errorf("after deferring: %+v", list)
	}
	// 1,267 -> 1,065: 202 less, the omen bought. The next favour comes in
	// with the same look.
	s.Add(favour("Omen B", 3, 500, 1065), now)
	list, sum := s.Entries()
	if find(list, "Omen A").State != StateBought {
		t.Errorf("after buying: %+v", list)
	}
	// What is bought or deferred goes to the end and out of the basket.
	if list[0].Name != "Omen B" || !list[0].Basket || sum.BasketCost != 500 {
		t.Errorf("list after buying: %+v, %+v", list, sum)
	}

	// A fall that fits nothing (a reroll, a favour never looked at).
	s.Add(Favour{Reading: Reading{Available: 1000}, Shown: true}, now)
	list, _ = s.Entries()
	if find(list, "Omen B").State != "" {
		t.Error("a fall that fits no favour marked one")
	}
	// A reading with its leading digits lost is no Tribute spent.
	s.Add(Favour{Reading: Reading{Available: 0}, Shown: true}, now)
	var t2 Session
	t2.Add(favour("X", 1, 158, 12158), now)
	t2.Add(Favour{Reading: Reading{Available: 158}, Shown: true}, now)
	if t2.Available() != 12158 {
		t.Errorf("available = %d after a truncated reading, want 12158", t2.Available())
	}
	if l, _ := t2.Entries(); l[0].State != "" {
		t.Error("a truncated reading marked a favour bought")
	}

	// Two favours of the same cost: which was bought cannot be told.
	var u Session
	u.Add(favour("One", 1, 100, 500), now)
	u.Add(favour("Two", 2, 100, 500), now)
	u.Add(Favour{Reading: Reading{Available: 400}, Shown: true}, now)
	if l, _ := u.Entries(); l[0].State != "" || l[1].State != "" {
		t.Errorf("one of two alike was marked: %+v", l)
	}
}

func find(list []Entry, name string) Entry {
	for _, e := range list {
		if e.Name == name {
			return e
		}
	}
	return Entry{}
}

// A favour deferred between two looks costs less afterwards: the deferral
// read before no longer goes with the cost read after, and is let go.
func TestAStaleDeferralIsNotKeptWithANewCost(t *testing.T) {
	var s Session
	now := time.Now()
	// Defer mode, when the omen cost 770: 47 + 30 = 77.
	s.Add(Favour{Reading: Reading{Discount: 47, Fee: 30, DeferTotal: 77, Available: 1462}, Shown: true, Hovered: true, Name: "Omen", Priced: true, Count: 1, ValueEx: 40}, now)
	// Deferred since: it costs 723 now, a tenth of which is 73.
	s.Add(favour("Omen", 40, 723, 363), now)
	list, _ := s.Entries()
	if e := list[0]; e.Cost != 723 || e.DeferTotal != 73 || !e.DeferGuess || e.Discount != 0 {
		t.Errorf("after the cost changed: %+v", e)
	}
	// Read the other way round within one window, the two go together.
	var u Session
	u.Add(favour("Boots", 5, 1950, 1462), now)
	u.Add(Favour{Reading: Reading{Discount: 118, Fee: 77, DeferTotal: 195, Available: 1462}, Shown: true, Hovered: true, Name: "Boots", Priced: true, Count: 1, ValueEx: 5}, now)
	list, _ = u.Entries()
	if e := list[0]; e.Cost != 1950 || e.DeferTotal != 195 || e.DeferGuess {
		t.Errorf("cost then deferral: %+v", e)
	}
}

// With the Tribute never read nothing is called affordable and no basket is
// picked; the order still stands.
func TestEntriesWithoutTheTribute(t *testing.T) {
	var s Session
	now := time.Now()
	s.Add(favour("A", 1, 100, 0), now)
	s.Add(favour("B", 5, 100, 0), now)
	list, sum := s.Entries()
	if list[0].Name != "B" || list[0].Affordable || list[0].Basket || sum.BasketEx != 0 {
		t.Errorf("%+v %+v", list, sum)
	}
}
