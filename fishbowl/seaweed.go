package fishbowl

import "math/rand"

const bottomRows = 3 // rows reserved for seaweed + floor

// Seaweed represents a swaying strand of seaweed.
type Seaweed struct {
	X      int
	Height int
	Phase  int
	Speed  int // frames between sway changes
	tick   int
}

// SpawnSeaweed creates seaweed at a given x position.
func SpawnSeaweed(x, height int) *Seaweed {
	return &Seaweed{
		X:      x,
		Height: height,
		Phase:  rand.Intn(4),
		Speed:  8 + rand.Intn(8),
	}
}

// Update advances the seaweed sway animation.
func (sw *Seaweed) Update() {
	sw.tick++
	if sw.tick >= sw.Speed {
		sw.tick = 0
		sw.Phase = (sw.Phase + 1) % 4
	}
}

// Render draws the seaweed on screen.
func (sw *Seaweed) Render(s *Screen, floorRow int) {
	// Sway patterns for different phases
	patterns := [4][]rune{
		{'|', '/', '|'},
		{'/', '|', '\\'},
		{'|', '\\', '|'},
		{'\\', '|', '/'},
	}

	pat := patterns[sw.Phase%4]
	for i := 0; i < sw.Height && i < len(pat); i++ {
		row := floorRow - i - 1
		if row >= 1 && row <= s.Height && sw.X >= 1 && sw.X <= s.Width {
			s.Write(row, sw.X, string(pat[i]))
		}
	}
	// Draw the base tilde
	if floorRow >= 1 && floorRow <= s.Height && sw.X >= 1 && sw.X <= s.Width {
		s.Write(floorRow, sw.X, "~")
	}
}

// Decoration is a static bottom element.
type Decoration struct {
	X    int
	Char string
}

var decorationChars = []string{"*", "☆", "♦", "⚬", "∘", ".", ",", "'", "^"}

// GenerateFloor creates the seaweed, decorations, and sandy bottom for a given width.
func GenerateFloor(screenW, screenH int) ([]Seaweed, []Decoration, string) {
	floorRow := screenH

	// Seaweed: place every 5-9 columns
	var weeds []Seaweed
	x := 3
	for x < screenW-2 {
		h := 2 + rand.Intn(3) // height 2-4
		weeds = append(weeds, *SpawnSeaweed(x, h))
		x += 5 + rand.Intn(5)
	}

	// Decorations scattered between seaweed
	var decos []Decoration
	for i := 0; i < screenW/8; i++ {
		dx := 2 + rand.Intn(screenW-4)
		decos = append(decos, Decoration{
			X:    dx,
			Char: decorationChars[rand.Intn(len(decorationChars))],
		})
	}

	// Sandy bottom line
	floor := buildFloorLine(screenW)

	_ = floorRow // used by callers
	return weeds, decos, floor
}

func buildFloorLine(width int) string {
	chars := []rune{'═', '─', '╌', '~', '·', '.', ','}
	line := make([]rune, width)
	for i := range line {
		if rand.Intn(5) == 0 {
			line[i] = chars[rand.Intn(len(chars))]
		} else {
			line[i] = '─'
		}
	}
	return string(line)
}

// RenderFloor draws the bottom environment.
func RenderFloor(s *Screen, weeds []Seaweed, decos []Decoration, floorLine string) {
	floorRow := s.Height

	// Seaweed
	for i := range weeds {
		weeds[i].Render(s, floorRow-1)
	}

	// Decorations on the row above the floor
	decoRow := floorRow - 1
	for _, d := range decos {
		if d.X >= 1 && d.X <= s.Width {
			s.Write(decoRow, d.X, d.Char)
		}
	}

	// Floor line at bottom
	if floorRow >= 1 && floorRow <= s.Height {
		// Truncate or pad to screen width
		runes := []rune(floorLine)
		if len(runes) > s.Width {
			runes = runes[:s.Width]
		}
		s.Write(floorRow, 1, string(runes))
	}
}
