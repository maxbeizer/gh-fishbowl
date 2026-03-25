package fishbowl

import (
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// TimeOfDay represents the ambient lighting period.
type TimeOfDay int

const (
	DayTime   TimeOfDay = iota
	DawnTime
	DuskTime
	NightTime
)

func detectTimeOfDay() TimeOfDay {
	h := time.Now().Hour()
	switch {
	case h >= 5 && h < 8:
		return DawnTime
	case h >= 8 && h < 18:
		return DayTime
	case h >= 18 && h < 21:
		return DuskTime
	default:
		return NightTime
	}
}

// Config holds the fishbowl settings.
type Config struct {
	FPS       int
	FishCount int // 0 = auto
	NoBubbles bool
	NoSeaweed bool
	Theme     string // auto|halloween|winter|spring|summer
	Repo      string // GitHub repo for stats decorations
}

// Run starts the fishbowl screensaver and blocks until exit.
func Run(cfg Config) error {
	screen, err := NewScreen()
	if err != nil {
		return err
	}
	defer screen.Restore()

	if cfg.FPS <= 0 {
		cfg.FPS = 10
	}

	fishCount := cfg.FishCount
	if fishCount <= 0 {
		fishCount = (screen.Width * screen.Height) / 200
		if fishCount < 4 {
			fishCount = 4
		}
		if fishCount > 30 {
			fishCount = 30
		}
	}

	// Resolve seasonal theme
	theme := ResolveTheme(cfg.Theme)

	// Build species pool: copy allSpecies + theme extras (don't mutate global)
	speciesPool := make([]*FishSpecies, len(allSpecies))
	copy(speciesPool, allSpecies)
	if len(theme.ExtraSpecies) > 0 {
		speciesPool = append(speciesPool, theme.ExtraSpecies...)
	}

	// Initialize entities — replace ~30% of solo fish with schools.
	schoolCount := fishCount * 3 / 10
	if schoolCount < 1 && fishCount >= 4 {
		schoolCount = 1
	}
	soloCount := fishCount - schoolCount*3 // each school has ~3 fish worth
	if soloCount < 0 {
		soloCount = 0
	}

	var fish []*Fish
	for i := 0; i < soloCount; i++ {
		f := SpawnFish(screen.Width, screen.Height, bottomRows, speciesPool)
		// Scatter initial positions across screen
		if i < soloCount/2 {
			f.X = float64(rand.Intn(screen.Width))
		}
		fish = append(fish, f)
	}

	var schools []*School
	for i := 0; i < schoolCount; i++ {
		s := SpawnSchool(screen.Width, screen.Height, bottomRows)
		// Scatter initial school positions
		s.Leader.X = float64(rand.Intn(screen.Width))
		for j, f := range s.Followers {
			f.X = s.Leader.X + s.offsets[j].dx
		}
		schools = append(schools, s)
	}

	var bubbles []*Bubble
	var weeds []Seaweed
	var decos []Decoration
	var structures []Structure
	var floorLine string

	if !cfg.NoSeaweed {
		weeds, decos, structures, floorLine = GenerateFloor(screen.Width, screen.Height, theme.DecoChars, theme.FloorChars)
	}

	// Fetch repo stats for decorations (non-blocking, best-effort)
	if cfg.Repo != "" {
		if stats := FetchRepoStats(cfg.Repo); stats != nil {
			decos = append(decos, StatsDecorations(stats, screen.Width)...)
		}
	}

	// Water surface ripple
	surfacePhase := 0
	tod := detectTimeOfDay()

	// Input and signal channels
	inputCh := make(chan string, 1)
	go ReadInput(inputCh)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(time.Second / time.Duration(cfg.FPS))
	defer ticker.Stop()

	bubbleTimer := 0
	frameCount := 0

	// Interactive mode state
	interactive := false
	var player *Fish

	for {
		select {
		case <-ticker.C:
			frameCount++
			screen.Resize()

			// Update player fish
			if interactive && player != nil {
				player.Update(screen.Width, screen.Height, bottomRows)
				if player.X < 1 {
					player.X = 1
				}
				if player.X > float64(screen.Width-player.Species.Width) {
					player.X = float64(screen.Width - player.Species.Width)
				}
				player.VX *= 0.92
				player.VY *= 0.92
			}

			// Update fish
			for _, f := range fish {
				f.Update(screen.Width, screen.Height, bottomRows)
			}

			// Respawn offscreen fish
			for i, f := range fish {
				if f.IsOffscreen(screen.Width) {
					fish[i] = SpawnFish(screen.Width, screen.Height, bottomRows, speciesPool)
				}
			}

			// Update schools
			for i, sc := range schools {
				sc.Update(screen.Width, screen.Height, bottomRows)
				if sc.IsOffscreen(screen.Width) {
					schools[i] = SpawnSchool(screen.Width, screen.Height, bottomRows)
				}
			}

			// Update bubbles
			if !cfg.NoBubbles {
				bubbleTimer++
				if bubbleTimer >= 10+rand.Intn(12) {
					bubbleTimer = 0
					bubbles = append(bubbles, SpawnBubble(screen.Width, screen.Height, bottomRows, theme.BubbleChars))
				}

				// Fish occasionally blow tiny bubbles
				for _, f := range fish {
					if rand.Intn(80) == 0 {
						bubbles = append(bubbles, SpawnFishBubble(f.X, f.Y, f.GoingLeft, f.Species.Width))
					}
				}
				for _, sc := range schools {
					for _, f := range sc.AllFish() {
						if rand.Intn(80) == 0 {
							bubbles = append(bubbles, SpawnFishBubble(f.X, f.Y, f.GoingLeft, f.Species.Width))
						}
					}
				}
				if interactive && player != nil && rand.Intn(20) == 0 {
					bubbles = append(bubbles, SpawnFishBubble(player.X, player.Y, player.GoingLeft, player.Species.Width))
				}

				alive := bubbles[:0]
				for _, b := range bubbles {
					b.Update()
					if !b.IsOffscreen() {
						alive = append(alive, b)
					}
				}
				bubbles = alive
			}

			// Update seaweed
			if !cfg.NoSeaweed {
				for i := range weeds {
					weeds[i].Update()
				}
			}

			// Animate water surface
			if frameCount%6 == 0 {
				surfacePhase = (surfacePhase + 1) % 4
			}

			// Render frame
			screen.BeginFrame()
			screen.Write(1, 1, "\033[2J\033[H")

			// Draw water surface ripple (row 1)
			renderSurface(screen, surfacePhase, tod)

			// Draw floor
			if !cfg.NoSeaweed {
				RenderFloor(screen, weeds, decos, structures, floorLine)
			}

			// Draw bubbles
			for _, b := range bubbles {
				b.Render(screen)
			}

			// Draw fish in depth order (background → midground → foreground)
			for depth := 0; depth <= 2; depth++ {
				for _, f := range fish {
					if f.Depth == depth {
						f.Render(screen)
					}
				}
				// School fish are always midground (depth 1)
				if depth == 1 {
					for _, sc := range schools {
						for _, f := range sc.AllFish() {
							f.Render(screen)
						}
					}
				}
			}

			// Player fish on top
			if interactive && player != nil {
				player.Render(screen)
			}

			// Mode indicator
			if interactive {
				hint := "[i] exit swim mode  |  arrows to swim"
				screen.Write(2, (screen.Width-len(hint))/2, hint)
			}

			screen.EndFrame()

		case key := <-inputCh:
			switch key {
			case "quit":
				return nil
			case "interactive":
				interactive = !interactive
				if interactive {
					player = &Fish{
						X:         float64(screen.Width / 2),
						Y:         float64(screen.Height / 2),
						Species:   playerSpecies,
						GoingLeft: false,
						Color:     "\033[93m",
						Depth:     2,
					}
				} else {
					player = nil
				}
			case "up":
				if interactive && player != nil {
					player.VY = -1.0
				}
			case "down":
				if interactive && player != nil {
					player.VY = 1.0
				}
			case "left":
				if interactive && player != nil {
					player.VX = -1.2
					player.GoingLeft = true
				}
			case "right":
				if interactive && player != nil {
					player.VX = 1.2
					player.GoingLeft = false
				}
			case "key":
				if !interactive {
					return nil
				}
			}

		case <-sigCh:
			return nil
		}
	}
}

// renderSurface draws an animated water surface line at the top.
func renderSurface(s *Screen, phase int, tod TimeOfDay) {
	var patterns [4]string

	switch tod {
	case DawnTime:
		patterns = [4]string{
			`~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.`,
			`·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~`,
			`.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~`,
			`~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·~.~·`,
		}
	case NightTime:
		patterns = [4]string{
			`·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·`,
			`:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:`,
			`·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·`,
			`.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.·:·.`,
		}
	case DuskTime:
		patterns = [4]string{
			`~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.`,
			`-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~`,
			`.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~`,
			`~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-~.~-`,
		}
	default: // Day
		patterns = [4]string{
			`~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'`,
			`'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~`,
			`.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~`,
			`~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.~'~.`,
		}
	}

	pat := patterns[phase%4]
	runes := []rune(pat)
	// Tile the pattern to fill the full terminal width
	for len(runes) < s.Width {
		runes = append(runes, []rune(pat)...)
	}
	runes = runes[:s.Width]
	s.Write(1, 1, string(runes))
}

// playerSpecies is the special sprite for the player-controlled fish.
var playerSpecies = &FishSpecies{
	Name: "player",
	Right: [][]string{
		{`>●))°>`},
		{`>●})°>`},
	},
	Left: [][]string{
		{`<°((●<`},
		{`<°({●<`},
	},
	Width:  6,
	Height: 1,
}
