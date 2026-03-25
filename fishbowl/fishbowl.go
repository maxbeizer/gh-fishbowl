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

	// Initialize entities
	var fish []*Fish
	for i := 0; i < fishCount; i++ {
		f := SpawnFish(screen.Width, screen.Height, bottomRows)
		// Scatter initial positions across screen
		if i < fishCount/2 {
			f.X = float64(rand.Intn(screen.Width))
		}
		fish = append(fish, f)
	}

	var bubbles []*Bubble
	var weeds []Seaweed
	var decos []Decoration
	var structures []Structure
	var floorLine string

	if !cfg.NoSeaweed {
		weeds, decos, structures, floorLine = GenerateFloor(screen.Width, screen.Height)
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

	for {
		select {
		case <-ticker.C:
			frameCount++
			screen.Resize()

			// Update fish
			for _, f := range fish {
				f.Update(screen.Width, screen.Height, bottomRows)
			}

			// Respawn offscreen fish
			for i, f := range fish {
				if f.IsOffscreen(screen.Width) {
					fish[i] = SpawnFish(screen.Width, screen.Height, bottomRows)
				}
			}

			// Update bubbles
			if !cfg.NoBubbles {
				bubbleTimer++
				if bubbleTimer >= 10+rand.Intn(12) {
					bubbleTimer = 0
					bubbles = append(bubbles, SpawnBubble(screen.Width, screen.Height, bottomRows))
				}

				// Fish occasionally blow tiny bubbles
				for _, f := range fish {
					if rand.Intn(80) == 0 {
						bubbles = append(bubbles, SpawnFishBubble(f.X, f.Y, f.GoingLeft, f.Species.Width))
					}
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
			}

			screen.EndFrame()

		case <-inputCh:
			return nil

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
	if len(runes) > s.Width {
		runes = runes[:s.Width]
	}
	s.Write(1, 1, string(runes))
}
