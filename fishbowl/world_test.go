package fishbowl

import (
	"flag"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rivo/uniseg"
)

var update = flag.Bool("update", false, "rewrite golden frames")

func noon() time.Time { return time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC) }

func testWorld(width, height int, seed int64) *World {
	return NewWorld(width, height, Options{Seed: seed, Now: noon, Theme: summerTheme})
}

func run(w *World, seconds float64) {
	for i := 0; i < int(seconds/simStep); i++ {
		w.Step(simStep)
	}
}

func frame(w *World) string {
	cv := NewCanvas(w.W, w.H)
	w.Draw(cv)
	return cv.String()
}

// The golden frame pins the whole pipeline: spawning, movement, layering and
// drawing. Regenerate it with `go test ./fishbowl -update` after an
// intentional change, and read the diff.
func TestGoldenFrame(t *testing.T) {
	w := testWorld(80, 24, 1)
	run(w, 12)
	got := frame(w)

	path := filepath.Join("testdata", "golden_80x24.txt")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("frame differs from %s\n--- got ---\n%s--- want ---\n%s", path, got, want)
	}
}

func TestSameSeedReplaysIdentically(t *testing.T) {
	a, b := testWorld(100, 30, 7), testWorld(100, 30, 7)
	a.Act(ActFeed)
	b.Act(ActFeed)
	run(a, 20)
	run(b, 20)
	if frame(a) != frame(b) {
		t.Error("two worlds with the same seed drew different frames")
	}
}

func TestSurvivesAnySizeAndEveryEvent(t *testing.T) {
	sizes := [][2]int{{0, 0}, {1, 1}, {10, 5}, {24, 8}, {30, 9}, {40, 12}, {80, 24}, {200, 60}, {300, 12}, {25, 80}}
	for _, theme := range []*Theme{summerTheme, winterTheme, springTheme, halloweenTheme} {
		w := NewWorld(80, 24, Options{Seed: 3, Now: noon, Theme: theme})
		w.SetRepo(&RepoInfo{Name: "octo/tank", Stars: 1234, Forks: 56, PRs: []PR{
			{1, PROpen}, {2, PRDraft}, {3, PRFailing}, {4, PRPending}, {5, PRApproved}, {6, PRChangesRequested},
		}})
		for _, size := range sizes {
			w.Resize(size[0], size[1])
			for _, a := range []Action{ActFeed, ActShark, ActSwim, ActLeft, ActLeft, ActUp, ActDown, ActRight, ActSwim} {
				w.Act(a)
				run(w, 4)
				frame(w)
			}
			w.Act(ActShark)
			run(w, 30)
			frame(w)
		}
	}
}

func TestPopulationStaysMixed(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}, {200, 50}} {
		w := testWorld(size[0], size[1], 5)
		run(w, 120)
		solo, wantSchools := w.targets()
		schooling := 0
		for _, s := range w.schools {
			schooling += len(s.Fish)
		}
		if len(w.schools) > wantSchools {
			t.Errorf("%v: %d schools, want at most %d", size, len(w.schools), wantSchools)
		}
		if got := w.soloCount(); got < solo/2 || got > solo {
			t.Errorf("%v: %d solo fish, want about %d", size, got, solo)
		}
		if schooling > w.soloCount()*3 {
			t.Errorf("%v: %d schooling fish swamp %d solo fish", size, schooling, w.soloCount())
		}
	}
}

func TestCrittersStayInTheWater(t *testing.T) {
	w := testWorld(120, 40, 9)
	for i := 0; i < 3000; i++ {
		w.Step(simStep)
		if i == 600 {
			w.Act(ActShark)
		}
		all := append([]*Critter{}, w.critters...)
		for _, s := range w.schools {
			all = append(all, s.Fish...)
		}
		for _, c := range all {
			if c.Y < 1 || c.Y > c.maxY(w) {
				t.Fatalf("step %d: %s at row %.2f, outside 1..%.0f", i, c.Sp.Name, c.Y, c.maxY(w))
			}
		}
	}
}

// Schooling fish used to twitch between rows on consecutive frames. A fish
// that changes row and is back on the old one within two frames is a twitch.
func TestSchoolsDoNotTwitch(t *testing.T) {
	w := testWorld(160, 40, 11)
	type history struct{ prev, prev2 int }
	seen := map[*Critter]*history{}
	changes, twitches := 0, 0
	for i := 0; i < 3600; i++ {
		w.Step(simStep)
		for _, s := range w.schools {
			for _, f := range s.Fish {
				row := floor(f.Y)
				h, ok := seen[f]
				if !ok {
					seen[f] = &history{row, row}
					continue
				}
				if row != h.prev {
					changes++
					if row == h.prev2 {
						twitches++
					}
				}
				h.prev2, h.prev = h.prev, row
			}
		}
	}
	if changes == 0 {
		t.Fatal("no schooling fish ever changed row; the test saw nothing")
	}
	if float64(twitches) > 0.005*float64(changes) {
		t.Errorf("%d of %d row changes were immediately reversed", twitches, changes)
	}
}

func TestSceneryFitsAndNeverOverlaps(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		width := 30 + int(seed)*7
		w := testWorld(width, 30, seed)
		w.SetRepo(&RepoInfo{Name: "octo/tank", Stars: 9, Forks: 1})
		used := make([]string, width)
		claim := func(x int, what string) {
			if x < 0 || x >= width {
				t.Fatalf("seed %d: %s at column %d is outside a %d-wide tank", seed, what, x, width)
			}
			if used[x] != "" {
				t.Fatalf("seed %d: %s overlaps %s at column %d", seed, what, used[x], x)
			}
			used[x] = what
		}
		for _, st := range w.scene.Structures {
			for x := st.X; x < st.X+st.Sprite.W; x++ {
				claim(x, "structure")
			}
		}
		for _, wd := range w.scene.Weeds {
			claim(wd.X, "weed")
			claim(wd.X+1, "weed")
		}
		for _, d := range w.scene.Decos {
			claim(d.X, "decoration")
		}
	}
}

func TestSharkScattersFish(t *testing.T) {
	w := testWorld(120, 40, 2)
	run(w, 5)
	w.Act(ActShark)
	panicked := false
	for i := 0; i < 600 && w.shark != nil; i++ {
		w.Step(simStep)
		for _, c := range w.critters {
			if c.panic > 0 {
				panicked = true
			}
		}
	}
	if w.shark != nil {
		t.Error("shark never left the tank")
	}
	if !panicked {
		t.Error("no fish fled from the shark")
	}
}

func TestFoodGetsEaten(t *testing.T) {
	w := testWorld(120, 40, 4)
	w.Feed(60)
	dropped := len(w.flakes)
	// Flakes that reach the sand uneaten lie there for 5s, so look before
	// any could have expired: whatever is missing was eaten.
	run(w, 15)
	if len(w.flakes) >= dropped {
		t.Errorf("%d flakes dropped, %d left: nothing ate", dropped, len(w.flakes))
	}
}

func TestMirrorFlipsArtAndRoundTrips(t *testing.T) {
	right := NewSprite(`>==(°>--`)
	if got := string(right.Mirror().frames[0]); got != `--<°)==<` {
		t.Errorf("mirror = %q", got)
	}
	for _, sp := range allSpecies {
		back := sp.left.Mirror()
		for f := range sp.right.frames {
			if string(back.frames[f]) != string(sp.right.frames[f]) {
				t.Errorf("%s frame %d does not survive mirroring twice", sp.Name, f)
			}
		}
	}
}

func TestSpriteInteriorIsOpaque(t *testing.T) {
	s := NewSprite(" (  ) ")
	want := []rune{0, '(', ' ', ' ', ')'}
	if string(s.frames[0]) != string(want) {
		t.Errorf("cells = %q, want %q", s.frames[0], want)
	}
}

// Every glyph must be exactly one cell wide, or it shoves its neighbours.
func TestEveryGlyphIsOneCellWide(t *testing.T) {
	check := func(where string, runes []rune) {
		for _, r := range runes {
			if r != 0 && uniseg.StringWidth(string(r)) != 1 {
				t.Errorf("%s: %q is %d cells wide", where, r, uniseg.StringWidth(string(r)))
			}
		}
	}
	sprites := map[string]*Sprite{
		"shark": sharkSprite, "chest": chestSprite, "castle": castleSprite,
		"anchor": anchorSprite, "rock": rockSprite, "player": playerSpecies.right,
	}
	for _, sp := range allSpecies {
		sprites[sp.Name] = sp.right
	}
	for name, th := range themesByName {
		for _, sp := range th.ExtraSpecies {
			sprites[sp.Name] = sp.right
		}
		check(name+" bubbles", th.BubbleChars)
		check(name+" decorations", th.DecoChars)
		check(name+" sand", th.SandChars)
	}
	for i, s := range coralSprites {
		sprites["coral"+string(rune('0'+i))] = s
	}
	for name, s := range sprites {
		for _, cells := range s.frames {
			check(name, cells)
		}
	}
	check("defaults", append(append([]rune{}, defaultDecos...), defaultSand...))
}

func TestSkyFollowsTheClock(t *testing.T) {
	at := func(hour int) *World {
		return NewWorld(80, 24, Options{Seed: 1, Now: func() time.Time {
			return time.Date(2026, 7, 1, hour, 0, 0, 0, time.UTC)
		}})
	}
	brightness := func(c Color) int { r, g, b := c.parts(); return r + g + b }
	day, night := at(12), at(2)
	if brightness(day.rowColor(0)) <= brightness(night.rowColor(0)) {
		t.Error("noon water is not brighter than 2am water")
	}
	if day.skyLight <= night.skyLight {
		t.Error("noon light is not stronger than 2am light")
	}
	if math.IsNaN(at(0).skyLight) || math.IsNaN(at(23).skyLight) {
		t.Error("sky light is NaN at the ends of the day")
	}
}
