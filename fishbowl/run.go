package fishbowl

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Config holds the fishbowl settings.
type Config struct {
	FPS       int
	FishCount int // 0 = auto
	NoBubbles bool
	NoSeaweed bool
	NoColor   bool
	Theme     string // auto|halloween|winter|spring|summer
	Repo      string // owner/name or "auto": show its stats and pull requests
	Seed      int64  // 0 = different every run
}

// simStep is the fixed simulation step. Rendering speed never changes how
// fast anything swims.
const simStep = 1.0 / 30

// colorMode is how much colour the terminal can show.
type colorMode int

const (
	colorNone  colorMode = iota // characters only
	colorBasic                  // coloured fish on the terminal's own background
	colorFull                   // painted water as well
)

// Run starts the fishbowl and blocks until the viewer leaves.
func Run(cfg Config) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.HideCursor()

	mode := colorFull
	switch _, noColor := os.LookupEnv("NO_COLOR"); {
	case cfg.NoColor || noColor || screen.Colors() < 8:
		mode = colorNone
	case screen.Colors() < 256:
		mode = colorBasic
	}

	seed := cfg.Seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	width, height := screen.Size()
	world := NewWorld(width, height, Options{
		FishCount: cfg.FishCount,
		NoBubbles: cfg.NoBubbles,
		NoSeaweed: cfg.NoSeaweed,
		Theme:     ResolveTheme(cfg.Theme, time.Now()),
		Seed:      seed,
		Rays:      mode == colorFull && screen.Colors() > 256,
	})
	canvas := NewCanvas(width, height)

	events := make(chan tcell.Event, 16)
	quit := make(chan struct{})
	defer close(quit)
	go screen.ChannelEvents(events, quit)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	// The tank is already swimming while gh is asked about the repository.
	repoInfo := make(chan *RepoInfo, 1)
	if cfg.Repo != "" {
		go func() {
			if info, err := FetchRepoInfo(cfg.Repo); err == nil {
				repoInfo <- info
			}
		}()
	}

	fps := cfg.FPS
	if fps <= 0 {
		fps = 30
	}
	ticker := time.NewTicker(time.Second / time.Duration(clampInt(fps, 1, 60)))
	defer ticker.Stop()

	last := time.Now()
	owed := 0.0
	for {
		select {
		case now := <-ticker.C:
			// Catch up on real time in fixed steps, but never by more than a
			// quarter second, so a suspended terminal doesn't fast-forward.
			owed = min(owed+now.Sub(last).Seconds(), 0.25)
			last = now
			for ; owed >= simStep; owed -= simStep {
				world.Step(simStep)
			}
			world.Draw(canvas)
			present(screen, canvas, mode)

		case ev, ok := <-events:
			if !ok {
				return nil
			}
			switch ev := ev.(type) {
			case *tcell.EventResize:
				world.Resize(ev.Size())
				screen.Sync()
			case *tcell.EventKey:
				action, leave := keyAction(ev, world.HasPlayer())
				if leave {
					return nil
				}
				if action >= 0 {
					world.Act(action)
				}
			}

		case info := <-repoInfo:
			world.SetRepo(info)

		case <-signals:
			return nil
		}
	}
}

// keyAction maps a key to an action (or -1) and whether to exit. As a
// screensaver, any key that isn't a control exits, unless the viewer is
// steering a fish.
func keyAction(ev *tcell.EventKey, swimming bool) (action Action, leave bool) {
	switch ev.Key() {
	case tcell.KeyCtrlC, tcell.KeyEscape:
		return -1, true
	case tcell.KeyUp:
		return ActUp, false
	case tcell.KeyDown:
		return ActDown, false
	case tcell.KeyLeft:
		return ActLeft, false
	case tcell.KeyRight:
		return ActRight, false
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q', 'Q':
			return -1, true
		case 'i', 'I':
			return ActSwim, false
		case 'f', 'F', ' ':
			return ActFeed, false
		case 's', 'S':
			return ActShark, false
		case 'k':
			return ActUp, false
		case 'j':
			return ActDown, false
		case 'h':
			return ActLeft, false
		case 'l':
			return ActRight, false
		}
	}
	return -1, !swimming
}

// present copies the canvas to the terminal. tcell only sends the cells that
// changed since the last frame.
func present(screen tcell.Screen, cv *Canvas, mode colorMode) {
	for y := 0; y < cv.H; y++ {
		for x := 0; x < cv.W; x++ {
			cell := cv.At(x, y)
			style := tcell.StyleDefault
			if mode != colorNone && cell.Fg != NoColor {
				style = style.Foreground(tcell.NewHexColor(int32(cell.Fg)))
			}
			if mode == colorFull && cell.Bg != NoColor {
				style = style.Background(tcell.NewHexColor(int32(cell.Bg)))
			}
			if cell.Bold {
				style = style.Bold(true)
			}
			ch := cell.Ch
			if ch == 0 {
				ch = ' '
			}
			screen.SetContent(x, y, ch, nil, style)
		}
	}
	screen.Show()
}
