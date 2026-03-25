package fishbowl

import (
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Config holds the fishbowl settings.
type Config struct {
	FPS        int
	FishCount  int  // 0 = auto
	NoBubbles  bool
	NoSeaweed  bool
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
		// Auto: roughly 1 fish per 200 cells, minimum 3
		fishCount = (screen.Width * screen.Height) / 200
		if fishCount < 3 {
			fishCount = 3
		}
		if fishCount > 25 {
			fishCount = 25
		}
	}

	// Initialize entities
	var fish []*Fish
	for i := 0; i < fishCount; i++ {
		f := SpawnFish(screen.Width, screen.Height, bottomRows)
		// Scatter initial positions across screen rather than all at edges
		if i < fishCount/2 {
			f.X = float64(rand.Intn(screen.Width))
		}
		fish = append(fish, f)
	}

	var bubbles []*Bubble
	var weeds []Seaweed
	var decos []Decoration
	var floorLine string

	if !cfg.NoSeaweed {
		weeds, decos, floorLine = GenerateFloor(screen.Width, screen.Height)
	}

	// Input and signal channels
	inputCh := make(chan string, 1)
	go ReadInput(inputCh)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(time.Second / time.Duration(cfg.FPS))
	defer ticker.Stop()

	// Bubble spawn timer
	bubbleTimer := 0

	for {
		select {
		case <-ticker.C:
			// Resize check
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
				// Spawn a new bubble every ~15-30 frames
				if bubbleTimer >= 15+rand.Intn(16) {
					bubbleTimer = 0
					bubbles = append(bubbles, SpawnBubble(screen.Width, screen.Height, bottomRows))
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

			// Render frame
			screen.BeginFrame()

			// Clear screen content area (draw spaces would be slow,
			// so we just clear and redraw)
			screen.Write(1, 1, "\033[2J\033[H")

			// Draw floor first (bottom layer)
			if !cfg.NoSeaweed {
				RenderFloor(screen, weeds, decos, floorLine)
			}

			// Draw bubbles
			for _, b := range bubbles {
				b.Render(screen)
			}

			// Draw fish (top layer)
			for _, f := range fish {
				f.Render(screen)
			}

			screen.EndFrame()

		case <-inputCh:
			return nil

		case <-sigCh:
			return nil
		}
	}
}
