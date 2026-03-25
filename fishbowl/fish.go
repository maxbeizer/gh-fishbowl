package fishbowl

import "math/rand"

// Fish represents a swimming fish entity.
type Fish struct {
	X, Y      float64
	VX, VY    float64
	Species   *FishSpecies
	GoingLeft bool
}

// FishSpecies defines the ASCII art for a type of fish.
type FishSpecies struct {
	Name      string
	Right     []string // lines when swimming right
	Left      []string // lines when swimming left
	Width     int
	Height    int
}

var allSpecies = []*FishSpecies{
	{
		Name:   "minnow",
		Right:  []string{"><>"},
		Left:   []string{"<><"},
		Width:  3,
		Height: 1,
	},
	{
		Name:   "fish",
		Right:  []string{"><))°>"},
		Left:   []string{"<°((<>"},
		Width:  6,
		Height: 1,
	},
	{
		Name:   "angelfish",
		Right:  []string{"}°)))><"},
		Left:   []string{"<(((°{"},
		Width:  7,
		Height: 1,
	},
	{
		Name:   "pufferfish",
		Right:  []string{"<('O')>"},
		Left:   []string{"<('O')>"},
		Width:  7,
		Height: 1,
	},
	{
		Name:  "bigfish",
		Right: []string{
			`  __`,
			`><°_)>`,
		},
		Left: []string{
			`__`,
			`<(_°><`,
		},
		Width:  6,
		Height: 2,
	},
	{
		Name:  "whale",
		Right: []string{
			`   .------.`,
			`>=(_°___  /`,
			`   '------'`,
		},
		Left: []string{
			`.------.`,
			`\  ___°_)=<`,
			`'------'`,
		},
		Width:  11,
		Height: 3,
	},
	{
		Name:   "shrimp",
		Right:  []string{`~>°)}`},
		Left:   []string{`{(°<~`},
		Width:  5,
		Height: 1,
	},
	{
		Name:  "jellyfish",
		Right: []string{
			` .---.`,
			`( °_° )`,
			` )/ \(`,
		},
		Left: []string{
			` .---.`,
			`( °_° )`,
			` )/ \(`,
		},
		Width:  7,
		Height: 3,
	},
	{
		Name:   "crab",
		Right:  []string{`V(°_°)V`},
		Left:   []string{`V(°_°)V`},
		Width:  7,
		Height: 1,
	},
	{
		Name:  "squid",
		Right: []string{
			` <°_>===`,
		},
		Left: []string{
			`===<_°>`,
		},
		Width:  8,
		Height: 1,
	},
}

// SpawnFish creates a fish at a random position.
func SpawnFish(screenW, screenH, bottomReserved int) *Fish {
	species := allSpecies[rand.Intn(len(allSpecies))]
	goingLeft := rand.Intn(2) == 0

	// Horizontal speed between 0.3 and 1.2 cells per frame
	speed := 0.3 + rand.Float64()*0.9

	vx := speed
	if goingLeft {
		vx = -speed
	}

	// Slight vertical drift
	vy := (rand.Float64() - 0.5) * 0.15

	// Spawn in the swimmable area (rows 2 to screenH - bottomReserved - species height)
	maxY := screenH - bottomReserved - species.Height
	if maxY < 3 {
		maxY = 3
	}
	y := float64(2 + rand.Intn(maxY-2))

	// Spawn from edge or random position
	var x float64
	if goingLeft {
		x = float64(screenW + rand.Intn(10))
	} else {
		x = float64(-species.Width - rand.Intn(10))
	}

	return &Fish{
		X:         x,
		Y:         y,
		VX:        vx,
		VY:        vy,
		Species:   species,
		GoingLeft: goingLeft,
	}
}

// Update moves the fish one frame.
func (f *Fish) Update(screenW, screenH, bottomReserved int) {
	f.X += f.VX
	f.Y += f.VY

	// Vertical bounds (keep fish in swimmable area)
	minY := 2.0
	maxY := float64(screenH - bottomReserved - f.Species.Height)
	if f.Y < minY {
		f.Y = minY
		f.VY = abs(f.VY)
	}
	if f.Y > maxY {
		f.Y = maxY
		f.VY = -abs(f.VY)
	}

	// Small random vertical perturbation
	if rand.Intn(30) == 0 {
		f.VY = (rand.Float64() - 0.5) * 0.2
	}

	// Rare direction change
	if rand.Intn(500) == 0 {
		f.GoingLeft = !f.GoingLeft
		f.VX = -f.VX
	}
}

// IsOffscreen returns true if the fish has fully left the screen.
func (f *Fish) IsOffscreen(screenW int) bool {
	if f.GoingLeft {
		return f.X < float64(-f.Species.Width-5)
	}
	return f.X > float64(screenW+5)
}

// Render writes the fish sprite to the screen buffer.
func (f *Fish) Render(s *Screen) {
	var lines []string
	if f.GoingLeft {
		lines = f.Species.Left
	} else {
		lines = f.Species.Right
	}

	row := int(f.Y)
	col := int(f.X)

	for i, line := range lines {
		r := row + i
		if r < 1 || r > s.Height {
			continue
		}
		// Clip to screen bounds
		for j, ch := range line {
			c := col + j
			if c >= 1 && c <= s.Width && ch != ' ' {
				s.Write(r, c, string(ch))
			}
		}
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
