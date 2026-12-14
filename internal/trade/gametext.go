package trade

import (
	"fmt"
	"strings"
)

// GameText writes a listed item the way the game copies an item (Ctrl+C), so
// a listing can be read like an item copied from the game: by the build
// comparison (Path of Building reads that text). Modifier lines carry the
// game's markers ("(implicit)", "(rune)", "(fractured)"…); the item's states
// close it. Listings from another language's trade site come out in that
// language.
func GameText(it EvaluatedItem) string {
	var b strings.Builder
	const sep = "--------\n"
	rarity := it.Rarity
	if rarity == "" {
		rarity = "Rare"
	}
	fmt.Fprintf(&b, "Rarity: %s\n", rarity)
	base := it.BaseType
	switch {
	case it.Name != "" && strings.EqualFold(rarity, "magic"):
		// a magic item's name is its whole type line
		fmt.Fprintf(&b, "%s\n", it.Name)
	case it.Name != "":
		fmt.Fprintf(&b, "%s\n%s\n", it.Name, base)
	default:
		fmt.Fprintf(&b, "%s\n", base)
	}

	var granted []string
	for _, p := range it.Properties {
		name := p.Name
		if p.key != "" {
			name = p.key
		}
		switch {
		case strings.HasPrefix(name, "Quality") && p.Value != "":
			fmt.Fprintf(&b, "%sQuality: %s (augmented)\n", sep, p.Value)
		case name == "Grants Skill" && p.Value != "":
			granted = append(granted, "Grants Skill: "+p.Value)
		}
	}
	r := it.Requires
	var req []string
	if r.Level > 0 {
		req = append(req, fmt.Sprintf("Level %d", r.Level))
	}
	for _, a := range []struct {
		v    int
		name string
	}{{r.Str, "Str"}, {r.Dex, "Dex"}, {r.Int, "Int"}} {
		if a.v > 0 {
			req = append(req, fmt.Sprintf("%d %s", a.v, a.name))
		}
	}
	if len(req) > 0 {
		fmt.Fprintf(&b, "%sRequires: %s\n", sep, strings.Join(req, ", "))
	}
	if it.ItemLevel > 0 {
		fmt.Fprintf(&b, "%sItem Level: %d\n", sep, it.ItemLevel)
	}

	// Sections in the game's order: enchants and runes, the granted skills and
	// implicits, then the explicit block (fractured, desecrated and crafted
	// lines marked inside it).
	section := func(lines []string) {
		if len(lines) > 0 {
			b.WriteString(sep)
			b.WriteString(strings.Join(lines, "\n"))
			b.WriteByte('\n')
		}
	}
	lines := func(match func(string) bool, mark func(string) string) []string {
		var out []string
		for _, m := range it.Mods {
			if !match(m.Type) {
				continue
			}
			for _, l := range strings.Split(m.Description, "\n") {
				if l = strings.TrimSpace(l); l != "" {
					out = append(out, l+mark(m.Type))
				}
			}
		}
		return out
	}
	marked := func(t string) string { return " (" + t + ")" }
	is := func(kinds ...string) func(string) bool {
		return func(t string) bool {
			for _, k := range kinds {
				if t == k {
					return true
				}
			}
			return false
		}
	}
	section(lines(is("enchant", "rune"), marked))
	implicit := lines(is("implicit"), marked)
	for i := range granted {
		granted[i] += " (implicit)"
	}
	section(append(granted, implicit...))
	section(lines(is("explicit", "fractured", "desecrated", "crafted"), func(t string) string {
		if t == "explicit" {
			return ""
		}
		return marked(t)
	}))

	var states []string
	if it.Unidentified {
		states = append(states, "Unidentified")
	}
	if it.Corrupted || it.TwiceCorrupted {
		states = append(states, "Corrupted")
	}
	if it.Sanctified {
		states = append(states, "Sanctified")
	}
	if it.Mirrored {
		states = append(states, "Mirrored")
	}
	for _, s := range states {
		b.WriteString(sep + s + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// EnglishBase reports whether a base type name is the game's English one, as
// listings from the English trade site carry; another language's listing
// does not pass.
func EnglishBase(name string) bool {
	for _, b := range BaseNames() {
		if b == name {
			return true
		}
	}
	return false
}
