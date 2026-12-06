package fishbowl

import (
	"math"
	"strings"
)

// Scenery art is written top-down, exactly as it appears on screen, and sits
// with its bottom line on the row above the sand.

var chestSprite = NewSprite(`

 _______
|===o===|
|_______|`, `
 _______
( $*$*$ )
|=======|
|_______|`)

var castleSprite = NewSprite(`
 /\
/__\  /\
|[]| /__\
|  |_|[]|
|  _    |
|_|_|___|`)

var anchorSprite = NewSprite(`
  O
--+--
  |
\_|_/`)

var rockSprite = NewSprite(`
  ___
 /   \_
/______\`)

var coralSprites = []*Sprite{
	NewSprite(`
 .~~~.
(~~~~~)
(~~~~~)`),
	NewSprite(`
\ | /
 \|/
\_|_/
  |`),
	NewSprite(`
()  ()
||()||
||||||`),
	NewSprite(`
\/ \/
 \Y/
  |`),
}

var (
	coralColors = []Color{RGB(255, 120, 150), RGB(255, 150, 90), RGB(200, 130, 255), RGB(255, 95, 110)}
	weedColors  = []Color{RGB(60, 170, 90), RGB(90, 200, 110), RGB(40, 150, 120)}
	chestColor  = RGB(215, 165, 70)
	stoneColor  = RGB(165, 165, 185)
	steelColor  = RGB(140, 155, 175)
	rockColor   = RGB(135, 125, 115)
	signColor   = RGB(190, 150, 100)
	sandColor   = RGB(205, 185, 125)
	sandBed     = RGB(92, 78, 48)

	defaultDecos = []rune{'*', '.', ',', 'o', '@', '^'}
	defaultSand  = []rune{'.', '.', '.', ',', ':', '.', '_', '.'}
)

type Structure struct {
	X      int
	Sprite *Sprite
	Color  Color
	Chest  bool
}

type Weed struct {
	X, H         int
	Phase, Speed float64
	Grass        bool
	Color        Color
}

type Deco struct {
	X     int
	Ch    rune
	Color Color
}

// vent is a spot on the floor that releases bubbles in bursts.
type vent struct {
	X            float64
	burst, pause float64 // seconds left of the current burst, or until the next
	next         float64 // seconds until the next bubble within a burst
}

// Scene is everything rooted to the floor. It is rebuilt whenever the tank
// changes size, so it always fits.
type Scene struct {
	Structures []Structure
	Weeds      []Weed
	Decos      []Deco
	Sand       []rune
	Vents      []vent

	chestOpen float64 // seconds the chest stays open
	chestWait float64 // seconds until it next opens
}

func (w *World) buildScene() {
	sc := Scene{chestWait: w.rr(8, 20)}
	theme := w.opt.Theme

	sandChars := defaultSand
	if len(theme.SandChars) > 0 {
		sandChars = theme.SandChars
	}
	sc.Sand = make([]rune, w.W)
	for i := range sc.Sand {
		sc.Sand[i] = sandChars[w.ri(len(sandChars))]
	}

	if w.opt.NoSeaweed || w.tiny() {
		w.scene = sc
		return
	}

	// One structure per equal slot of floor, so they can never overlap.
	maxH := w.H / 3
	var lineup []Structure
	if w.repo != nil {
		lineup = append(lineup, Structure{Sprite: signSprite(w.repo), Color: signColor})
	}
	lineup = append(lineup,
		Structure{Sprite: chestSprite, Color: chestColor, Chest: true},
		Structure{Sprite: castleSprite, Color: stoneColor},
	)
	extras := []Structure{
		{Sprite: anchorSprite, Color: steelColor},
		{Sprite: rockSprite, Color: rockColor},
	}
	for len(lineup) < 12 {
		if len(extras) > 0 && w.rf() < 0.3 {
			i := w.ri(len(extras))
			lineup = append(lineup, extras[i])
			extras = append(extras[:i], extras[i+1:]...)
			continue
		}
		lineup = append(lineup, Structure{
			Sprite: coralSprites[w.ri(len(coralSprites))],
			Color:  coralColors[w.ri(len(coralColors))],
		})
	}
	count := clampInt(w.W/26, 1, len(lineup))
	lineup = lineup[:count]
	w.rng.Shuffle(len(lineup), func(i, j int) { lineup[i], lineup[j] = lineup[j], lineup[i] })
	slotW := w.W / count
	for i, st := range lineup {
		room := slotW - st.Sprite.W - 2
		if room < 0 || st.Sprite.H > maxH {
			continue
		}
		st.X = i*slotW + 1 + w.ri(room+1)
		sc.Structures = append(sc.Structures, st)
	}

	occupied := make([]bool, w.W)
	for _, st := range sc.Structures {
		for x := st.X - 1; x <= st.X+st.Sprite.W; x++ {
			if x >= 0 && x < w.W {
				occupied[x] = true
			}
		}
	}

	maxWeed := clampInt(w.H/3, 2, 7)
	for x := 1 + w.ri(4); x < w.W-2; x += 3 + w.ri(6) {
		if occupied[x] || occupied[x+1] {
			continue
		}
		sc.Weeds = append(sc.Weeds, Weed{
			X: x, H: 2 + w.ri(maxWeed-1),
			Phase: w.rr(0, 6.28), Speed: w.rr(1.2, 2.2),
			Grass: w.rf() < 0.35,
			Color: weedColors[w.ri(len(weedColors))],
		})
		occupied[x], occupied[x+1] = true, true
	}

	decoChars := defaultDecos
	if len(theme.DecoChars) > 0 {
		decoChars = theme.DecoChars
	}
	place := func(ch rune, color Color) {
		for try := 0; try < 8; try++ {
			if x := w.ri(w.W); !occupied[x] {
				occupied[x] = true
				sc.Decos = append(sc.Decos, Deco{X: x, Ch: ch, Color: color})
				return
			}
		}
	}
	for i := 0; i < w.W/9; i++ {
		place(decoChars[w.ri(len(decoChars))], Mix(sandColor, white, w.rf()*0.5))
	}
	if w.repo != nil {
		// One gold star on the sand per order of magnitude of stargazers,
		// one trident per order of magnitude of forks.
		for i := 0; i < magnitude(w.repo.Stars); i++ {
			place('*', gold)
		}
		for i := 0; i < magnitude(w.repo.Forks); i++ {
			place('Ψ', cyan)
		}
	}

	if !w.opt.NoBubbles {
		for i := 0; i < 1+w.W/60; i++ {
			sc.Vents = append(sc.Vents, vent{X: w.rr(2, float64(w.W-2)), pause: w.rr(0, 5)})
		}
	}
	w.scene = sc
}

// magnitude is the number of decimal digits in n, 0 for none.
func magnitude(n int) int {
	d := 0
	for ; n > 0; n /= 10 {
		d++
	}
	return d
}

func signSprite(r *RepoInfo) *Sprite {
	name := r.Name
	if runes := []rune(name); len(runes) > 28 {
		name = string(runes[:27]) + "~"
	}
	stats := "* " + formatCount(r.Stars) + "  Ψ " + formatCount(r.Forks)
	width := max(len([]rune(name)), len([]rune(stats)))
	pad := func(s string) string {
		return "| " + s + strings.Repeat(" ", width-len([]rune(s))) + " |"
	}
	rule := strings.Repeat("-", width+2)
	post := strings.Repeat(" ", (width+4)/2) + "|"
	return NewSprite(strings.Join([]string{"." + rule + ".", pad(name), pad(stats), "'" + rule + "'", post}, "\n"))
}

func (w *World) stepScene(dt float64) {
	sc := &w.scene
	for i := range sc.Vents {
		v := &sc.Vents[i]
		if v.burst <= 0 {
			v.pause -= dt
			if v.pause <= 0 {
				v.burst, v.next = w.rr(1.5, 4), 0
			}
			continue
		}
		v.burst -= dt
		v.next -= dt
		if v.next <= 0 {
			v.next = w.rr(0.2, 0.45)
			w.addBubble(v.X, float64(w.H-2), w.rr(2.5, 4.5), false)
		}
		if v.burst <= 0 {
			v.pause = w.rr(3, 9)
		}
	}

	if sc.chestOpen > 0 {
		sc.chestOpen -= dt
		return
	}
	sc.chestWait -= dt
	if sc.chestWait <= 0 {
		sc.chestWait = w.rr(25, 50)
		for _, st := range sc.Structures {
			if st.Chest {
				sc.chestOpen = 3.5
				for i := 0; i < 8; i++ {
					x := float64(st.X) + w.rr(1, float64(st.Sprite.W-1))
					w.addBubble(x, float64(w.H-1-st.Sprite.H)+w.rr(0, 2), w.rr(2.5, 5), false)
				}
			}
		}
	}
}

func (w *World) drawScene(cv *Canvas) {
	sc := &w.scene
	floorY := w.H - 1
	bed := w.rowColor(floorY - 1)

	for _, st := range sc.Structures {
		frame := 0
		if st.Chest && sc.chestOpen > 0 {
			frame = 1
		}
		color := Mix(st.Color, bed, 0.2)
		cv.DrawSprite(st.Sprite, frame, st.X, floorY-st.Sprite.H, color, NoColor, false)
	}

	for _, wd := range sc.Weeds {
		for i := 0; i < wd.H; i++ {
			y := floorY - 1 - i
			sway := math.Sin(w.T*wd.Speed + float64(i)*0.8 + wd.Phase)
			color := Mix(Mix(wd.Color, w.rowColor(y), 0.25), white, 0.25*float64(i)/float64(wd.H))
			switch {
			case wd.Grass && sway > 0.35:
				cv.Put(wd.X, y, '/', color, false)
			case wd.Grass && sway < -0.35:
				cv.Put(wd.X, y, '\\', color, false)
			case wd.Grass:
				cv.Put(wd.X, y, '|', color, false)
			case sway > 0:
				cv.Put(wd.X, y, '(', color, false)
			default:
				cv.Put(wd.X+1, y, ')', color, false)
			}
		}
	}

	for _, d := range sc.Decos {
		cv.Put(d.X, floorY-1, d.Ch, Mix(d.Color, bed, 0.2), false)
	}

	if floorY < 0 || floorY >= cv.H {
		return
	}
	sandBg := Mix(w.rowColor(floorY), sandBed, 0.6)
	for x := 0; x < cv.W && x < len(sc.Sand); x++ {
		cell := cv.At(x, floorY)
		cell.Ch, cell.Fg, cell.Bg, cell.Bold = sc.Sand[x], Mix(sandColor, sandBg, 0.35), sandBg, false
	}
}
