package fishbowl

import "math/rand"

const bottomRows = 5 // rows reserved for seaweed + floor + structures

// Seaweed represents a swaying strand of seaweed.
type Seaweed struct {
	X      int
	Height int
	Phase  int
	Speed  int // frames between sway changes
	tick   int
	Style  int // 0 = classic, 1 = bushy, 2 = kelp
}

// SpawnSeaweed creates seaweed at a given x position.
func SpawnSeaweed(x, height int) *Seaweed {
	return &Seaweed{
		X:      x,
		Height: height,
		Phase:  rand.Intn(4),
		Speed:  6 + rand.Intn(10),
		Style:  rand.Intn(3),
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
	switch sw.Style {
	case 1: // bushy seaweed
		bushy := [4][]string{
			{"}", ")", "}", ")"},
			{")", "}", ")", "}"},
			{"{", "(", "{", "("},
			{"(", "{", "(", "{"},
		}
		pat := bushy[sw.Phase%4]
		for i := 0; i < sw.Height && i < len(pat); i++ {
			row := floorRow - i - 1
			if row >= 1 && row <= s.Height && sw.X >= 1 && sw.X <= s.Width {
				s.Write(row, sw.X, pat[i])
			}
		}
	case 2: // kelp (double-wide)
		kelp := [4][]string{
			{"|)", "(|", "|)", "(|"},
			{"(|", "|)", "(|", "|)"},
			{"|}", "{|", "|}", "{|"},
			{"{|", "|}", "{|", "|}"},
		}
		pat := kelp[sw.Phase%4]
		for i := 0; i < sw.Height && i < len(pat); i++ {
			row := floorRow - i - 1
			if row >= 1 && row <= s.Height && sw.X >= 1 && sw.X+1 <= s.Width {
				s.Write(row, sw.X, pat[i])
			}
		}
	default: // classic
		patterns := [4][]rune{
			{'|', '/', '|', '/'},
			{'/', '|', '\\', '|'},
			{'|', '\\', '|', '\\'},
			{'\\', '|', '/', '|'},
		}
		pat := patterns[sw.Phase%4]
		for i := 0; i < sw.Height && i < len(pat); i++ {
			row := floorRow - i - 1
			if row >= 1 && row <= s.Height && sw.X >= 1 && sw.X <= s.Width {
				s.Write(row, sw.X, string(pat[i]))
			}
		}
	}
	// Draw the base
	if floorRow >= 1 && floorRow <= s.Height && sw.X >= 1 && sw.X <= s.Width {
		s.Write(floorRow, sw.X, "~")
	}
}

// Decoration is a static bottom element.
type Decoration struct {
	X    int
	Char string
}

// Structure is a multi-line bottom decoration (treasure chest, castle, etc.)
type Structure struct {
	X     int
	Lines []string // bottom-up: index 0 = floor row, 1 = above, etc.
}

var treasureChest = []string{
	`___________`,
	`|  $ $ $  |`,
	`|_________|`,
	` \°°°°°°°/ `,
}

var castle = []string{
	`  |T|  `,
	` _|_|_ `,
	`| . . |`,
	`|_____|`,
}

var coralCluster = []string{
	` ()() `,
	`()(())`,
	` \||/ `,
}

var anchor = []string{
	`  _|_  `,
	`  | |  `,
	` _/ \_ `,
	`(_   _)`,
	`  |_|  `,
}

var brainCoral = []string{
	` .~~. `,
	`(~~~~)`,
	`(~~~~)`,
	` '~~' `,
}

var fanCoral = []string{
	`  |  `,
	` \|/ `,
	`\_|_/`,
	`  |  `,
}

var tubeCoral = []string{
	` || `,
	` || `,
	`(||)`,
	`(||)`,
	` \/ `,
}

var branchingCoral = []string{
	`  /\  `,
	` /  \ `,
	`/ /\ \`,
	`|/ \| `,
	`  ||  `,
}

var tableCoral = []string{
	`________`,
	`\______/`,
	`   ||   `,
	`   ||   `,
}

var fireCoral = []string{
	` /\/\ `,
	`//\\/\\`,
	`|/\/\|`,
	` \||/ `,
}

var coralTemplates = [][]string{brainCoral, fanCoral, tubeCoral, branchingCoral, tableCoral, fireCoral}

var decorationChars = []string{"*", "☆", "♦", "⚬", "∘", ".", ",", "'", "^", "o"}

// GenerateFloor creates the seaweed, decorations, structures, and sandy bottom.
// Optional theme overrides for decoration chars and floor chars.
func GenerateFloor(screenW, screenH int, decoOverride []string, floorOverride []rune) ([]Seaweed, []Decoration, []Structure, string) {
	// Seaweed: place every 4-8 columns, more densely
	var weeds []Seaweed
	x := 2
	for x < screenW-2 {
		h := 2 + rand.Intn(4) // height 2-5
		weeds = append(weeds, *SpawnSeaweed(x, h))
		x += 4 + rand.Intn(5)
	}

	// Decorations scattered along the floor
	dc := decorationChars
	if len(decoOverride) > 0 {
		dc = decoOverride
	}
	var decos []Decoration
	for i := 0; i < screenW/6; i++ {
		dx := 2 + rand.Intn(screenW-4)
		decos = append(decos, Decoration{
			X:    dx,
			Char: dc[rand.Intn(len(dc))],
		})
	}

	// Place 2-3 structures spread across the bottom
	var structures []Structure
	allStructures := [][]string{treasureChest, castle, coralCluster, anchor}
	placed := 0
	structCount := 2
	if screenW > 100 {
		structCount = 3
	}
	sectionWidth := screenW / (structCount + 1)
	for i := 0; i < structCount && i < len(allStructures); i++ {
		sx := sectionWidth*(i+1) - len(allStructures[i][0])/2 + rand.Intn(10) - 5
		if sx < 2 {
			sx = 2
		}
		if sx+len(allStructures[i][0]) > screenW-2 {
			sx = screenW - len(allStructures[i][0]) - 2
		}
		structures = append(structures, Structure{
			X:     sx,
			Lines: allStructures[i],
		})
		placed++
	}
	_ = placed

	// Place 2-4 coral reef formations in the gaps between structures
	coralCount := 2 + rand.Intn(3)
	if screenW < 60 {
		coralCount = 2
	}
	for i := 0; i < coralCount; i++ {
		tmpl := coralTemplates[rand.Intn(len(coralTemplates))]
		tmplW := len(tmpl[0])
		cx := 3 + rand.Intn(screenW-tmplW-4)

		// Check for overlap with existing structures
		overlap := false
		for _, st := range structures {
			stW := len(st.Lines[0])
			if cx < st.X+stW+2 && cx+tmplW > st.X-2 {
				overlap = true
				break
			}
		}
		if overlap {
			continue
		}

		structures = append(structures, Structure{
			X:     cx,
			Lines: tmpl,
		})
	}

	floor := buildFloorLine(screenW, floorOverride)
	return weeds, decos, structures, floor
}

func buildFloorLine(width int, floorOverride []rune) string {
	chars := []rune{'═', '─', '╌', '~', '·', '.', ',', '░'}
	if len(floorOverride) > 0 {
		chars = floorOverride
	}
	line := make([]rune, width)
	for i := range line {
		r := rand.Intn(8)
		if r < 2 {
			line[i] = chars[rand.Intn(len(chars))]
		} else {
			line[i] = '─'
		}
	}
	return string(line)
}

// RenderFloor draws the bottom environment.
func RenderFloor(s *Screen, weeds []Seaweed, decos []Decoration, structures []Structure, floorLine string) {
	floorRow := s.Height

	// Structures (draw first so seaweed can overlap)
	for _, st := range structures {
		for i, line := range st.Lines {
			row := floorRow - i
			if row >= 1 && row <= s.Height {
				for j, ch := range line {
					c := st.X + j
					if c >= 1 && c <= s.Width && ch != ' ' {
						s.Write(row, c, string(ch))
					}
				}
			}
		}
	}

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
		runes := []rune(floorLine)
		if len(runes) > s.Width {
			runes = runes[:s.Width]
		}
		s.Write(floorRow, 1, string(runes))
	}
}
