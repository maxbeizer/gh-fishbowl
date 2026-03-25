package fishbowl

import "math/rand"

// Fish represents a swimming fish entity.
type Fish struct {
	X, Y      float64
	VX, VY    float64
	Species   *FishSpecies
	GoingLeft bool
	Frame     int // animation frame for tail wiggle
	frameTick int
	Color     string // ANSI color code, empty = no color
	Depth     int    // 0=background, 1=midground, 2=foreground
}

// FishSpecies defines the ASCII art for a type of fish.
type FishSpecies struct {
	Name   string
	Right  [][]string // animation frames when swimming right
	Left   [][]string // animation frames when swimming left
	Width  int
	Height int
}

// helper to build a species with a single static frame in each direction
func static(name string, right, left []string, w, h int) *FishSpecies {
	return &FishSpecies{Name: name, Right: [][]string{right}, Left: [][]string{left}, Width: w, Height: h}
}

// helper for animated species (multiple frames per direction)
func animated(name string, right, left [][]string, w, h int) *FishSpecies {
	return &FishSpecies{Name: name, Right: right, Left: left, Width: w, Height: h}
}

var allSpecies = []*FishSpecies{
	// ── Tiny cuties ──
	static("minnow", []string{"><>"}, []string{"<><"}, 3, 1),

	animated("minnow-wiggle",
		[][]string{
			{`~><>`},
			{`-><>`},
		},
		[][]string{
			{`<><~`},
			{`<><-`},
		}, 4, 1),

	// ── Classic fish with animated tail ──
	animated("fish",
		[][]string{
			{`><))°>`},
			{`>}))°>`},
		},
		[][]string{
			{`<°((<>`},
			{`<°(({<`},
		}, 6, 1),

	// ── Cute angelfish ──
	animated("angelfish",
		[][]string{
			{` /\    `, `}  °)> `, ` \/    `},
			{` /|    `, `}  °)> `, ` \|    `},
		},
		[][]string{
			{`    /\ `, ` <(°  {`, `    \/ `},
			{`    |\ `, ` <(°  {`, `    |/ `},
		}, 7, 3),

	// ── Pufferfish (round and adorable) ──
	static("pufferfish",
		[]string{
			` .---. `,
			`( 'o'>)`,
			` '---' `,
		},
		[]string{
			` .---. `,
			`(<'o' )`,
			` '---' `,
		}, 7, 3),

	// ── Seahorse ──
	static("seahorse",
		[]string{
			`  /)  `,
			` (°>  `,
			`  |\  `,
			`  /j  `,
		},
		[]string{
			`  (\  `,
			`  <°) `,
			`  /|  `,
			`  j\  `,
		}, 6, 4),

	// ── Tropical fish (tall and fancy) ──
	animated("tropical",
		[][]string{
			{`  ,  `, ` /°> `, `  '  `},
			{`  .  `, ` /°> `, `  ,  `},
		},
		[][]string{
			{`  ,  `, ` <°\ `, `  '  `},
			{`  .  `, ` <°\ `, `  ,  `},
		}, 5, 3),

	// ── Whale (big and majestic) ──
	animated("whale",
		[][]string{
			{
				`    .---------.`,
				`>==( °  ___   )`,
				`    '---------'`,
			},
			{
				`    .---------.`,
				` >=( °  ___   )`,
				`    '---------'`,
			},
		},
		[][]string{
			{
				`.---------.    `,
				`(   ___  ° )==<`,
				`'---------'    `,
			},
			{
				`.---------.    `,
				`(   ___  ° )=< `,
				`'---------'    `,
			},
		}, 15, 3),

	// ── Jellyfish (bobs gently) ──
	animated("jellyfish",
		[][]string{
			{` .--.  `, `( °° ) `, ` }  {  `, ` /  \  `},
			{` .--.  `, `( °° ) `, ` {  }  `, `  \/   `},
		},
		[][]string{
			{` .--.  `, `( °° ) `, ` }  {  `, ` /  \  `},
			{` .--.  `, `( °° ) `, ` {  }  `, `  \/   `},
		}, 7, 4),

	// ── Crab (walks sideways on the bottom) ──
	animated("crab",
		[][]string{
			{`V('.')V`},
			{`\('.')/`},
		},
		[][]string{
			{`V('.')V`},
			{`\('.')/`},
		}, 7, 1),

	// ── Turtle ──
	static("turtle",
		[]string{
			`    __  `,
			`>--{°_) `,
			`   ^^   `,
		},
		[]string{
			`  __    `,
			` (_°}--<`,
			`   ^^   `,
		}, 8, 3),

	// ── Octopus ──
	animated("octopus",
		[][]string{
			{` .---.  `, `( °_° ) `, ` /|X|\  `},
			{` .---.  `, `( °_° ) `, ` \|X|/  `},
		},
		[][]string{
			{` .---.  `, `( °_° ) `, ` /|X|\  `},
			{` .---.  `, `( °_° ) `, ` \|X|/  `},
		}, 8, 3),

	// ── Swordfish (sleek and fast) ──
	animated("swordfish",
		[][]string{
			{`---==><°>>`},
			{` --==><°>>`},
		},
		[][]string{
			{`<<°><==---`},
			{`<<°><=-- `},
		}, 10, 1),

	// ── Baby fish (tiny and precious) ──
	static("baby", []string{`>°>`}, []string{`<°<`}, 3, 1),

	// ── Starfish (drifts slowly) ──
	animated("starfish",
		[][]string{
			{` _/\_ `, ` >  < `, `  \/  `},
			{`  /\  `, ` _><_ `, `  \/  `},
		},
		[][]string{
			{` _/\_ `, ` >  < `, `  \/  `},
			{`  /\  `, ` _><_ `, `  \/  `},
		}, 6, 3),
}

// ANSI color codes for rare fish
var fishColors = []string{
	"\033[33m",  // gold
	"\033[36m",  // cyan
	"\033[35m",  // magenta
	"\033[32m",  // green
	"\033[91m",  // bright red
	"\033[94m",  // bright blue
	"\033[93m",  // bright yellow
}

const colorReset = "\033[0m"
const ansiBold = "\033[1m"
const ansiDim = "\033[2m"

// SpawnFish creates a fish at a random position from the given species pool.
func SpawnFish(screenW, screenH, bottomReserved int, speciesPool ...[]*FishSpecies) *Fish {
	pool := allSpecies
	if len(speciesPool) > 0 && len(speciesPool[0]) > 0 {
		pool = speciesPool[0]
	}
	species := pool[rand.Intn(len(pool))]
	goingLeft := rand.Intn(2) == 0

	speed := 0.3 + rand.Float64()*0.9

	vx := speed
	if goingLeft {
		vx = -speed
	}

	vy := (rand.Float64() - 0.5) * 0.15

	maxY := screenH - bottomReserved - species.Height
	if maxY < 3 {
		maxY = 3
	}
	y := float64(2 + rand.Intn(maxY-2))

	var x float64
	if goingLeft {
		x = float64(screenW + rand.Intn(10))
	} else {
		x = float64(-species.Width - rand.Intn(10))
	}

	// ~5% chance of a color variant
	var color string
	if rand.Intn(7) == 0 {
		color = fishColors[rand.Intn(len(fishColors))]
	}

	// Depth: 20% background, 60% midground, 20% foreground
	depth := 1
	r := rand.Intn(10)
	if r < 2 {
		depth = 0 // background — slow and dim
		vx *= 0.5
		vy *= 0.5
	} else if r >= 8 {
		depth = 2 // foreground — fast and bold
		vx *= 1.4
	}

	return &Fish{
		X:         x,
		Y:         y,
		VX:        vx,
		VY:        vy,
		Species:   species,
		GoingLeft: goingLeft,
		Color:     color,
		Depth:     depth,
	}
}

// Update moves the fish one frame.
func (f *Fish) Update(screenW, screenH, bottomReserved int) {
	f.X += f.VX
	f.Y += f.VY

	// Advance animation frame
	f.frameTick++
	var frames [][]string
	if f.GoingLeft {
		frames = f.Species.Left
	} else {
		frames = f.Species.Right
	}
	// Animate every 4-6 ticks for a nice wiggle speed
	if f.frameTick >= 5 {
		f.frameTick = 0
		f.Frame = (f.Frame + 1) % len(frames)
	}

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
		f.Frame = 0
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
	var frames [][]string
	if f.GoingLeft {
		frames = f.Species.Left
	} else {
		frames = f.Species.Right
	}

	frame := f.Frame % len(frames)
	lines := frames[frame]

	row := int(f.Y)
	col := int(f.X)

	// Build style prefix from depth + color
	var prefix, suffix string
	switch f.Depth {
	case 0:
		prefix = ansiDim
		suffix = colorReset
	case 2:
		prefix = ansiBold
		suffix = colorReset
	}
	if f.Color != "" {
		prefix = f.Color + prefix
		suffix = colorReset
	}

	for i, line := range lines {
		r := row + i
		if r < 1 || r > s.Height {
			continue
		}
		for j, ch := range line {
			c := col + j
			if c >= 1 && c <= s.Width && ch != ' ' {
				if prefix != "" {
					s.Write(r, c, prefix+string(ch)+suffix)
				} else {
					s.Write(r, c, string(ch))
				}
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
