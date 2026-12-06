package fishbowl

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// Options configure a World. The zero value is a usable default.
type Options struct {
	FishCount int // solo fish; 0 = scale with the tank
	NoBubbles bool
	NoSeaweed bool
	Theme     *Theme
	Seed      int64
	Now       func() time.Time // wall clock for time-of-day lighting
	Rays      bool             // shafts of light; needs a truecolor terminal
}

// Action is something the viewer can do to the tank.
type Action int

const (
	ActFeed Action = iota
	ActShark
	ActSwim // toggle the player's fish
	ActUp
	ActDown
	ActLeft
	ActRight
)

type Bubble struct {
	X0, Y, Rise, Phase, Age float64
	Ch                      rune // 0 = grows with age
	Small                   bool
}

type Flake struct {
	X0, X, Y, Sink, Phase float64
	Ch                    rune
	rest                  float64 // seconds spent lying on the sand
}

type Shark struct {
	X, Y, VX float64
	animT    float64
	frame    int
}

// World is the whole simulation. It advances in fixed steps and draws into a
// Canvas, and never touches the terminal or the wall clock directly, so a
// seeded World replays identically.
type World struct {
	W, H int
	T    float64 // seconds simulated

	opt  Options
	rng  *rand.Rand
	pool []*Species

	critters []*Critter
	schools  []*School
	bubbles  []Bubble
	flakes   []Flake
	shark    *Shark
	player   *Critter
	scene    Scene
	repo     *RepoInfo

	rows     []Color // water colour per row
	skyLight float64
	skyAge   float64

	spawnWait, schoolWait float64
	nextShark, nextFeed   float64
	toast                 string
	toastLeft             float64
}

func NewWorld(width, height int, opt Options) *World {
	if opt.Theme == nil {
		opt.Theme = summerTheme
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	w := &World{opt: opt, rng: rand.New(rand.NewSource(opt.Seed))}
	w.pool = append(append([]*Species{}, allSpecies...), opt.Theme.ExtraSpecies...)
	w.nextShark = w.rr(40, 90)
	w.nextFeed = w.rr(20, 45)
	w.Resize(width, height)

	if !w.tiny() {
		solo, schools := w.targets()
		for i := 0; i < solo; i++ {
			if sp := w.pickSpecies(); sp != nil {
				w.critters = append(w.critters, w.newCritter(sp, true))
			}
		}
		for i := 0; i < schools; i++ {
			w.schools = append(w.schools, w.newSchool(true))
		}
	}
	w.Say("f feed · s shark · arrows swim · q quit", 7)
	return w
}

func (w *World) rf() float64 { return w.rng.Float64() }

func (w *World) rr(lo, hi float64) float64 {
	if hi <= lo {
		return lo
	}
	return lo + w.rng.Float64()*(hi-lo)
}

// ri is rand.Intn that returns 0 rather than panicking when n <= 0.
func (w *World) ri(n int) int {
	if n <= 0 {
		return 0
	}
	return w.rng.Intn(n)
}

// tiny reports a tank too small to hold anything.
func (w *World) tiny() bool { return w.W < 24 || w.H < 8 }

// HasPlayer reports whether the viewer is steering a fish.
func (w *World) HasPlayer() bool { return w.player != nil }

// Say shows a line of text near the surface for a few seconds.
func (w *World) Say(text string, seconds float64) {
	w.toast, w.toastLeft = text, seconds
}

// Resize refits the tank. Animals stay; the floor is rebuilt to fit.
func (w *World) Resize(width, height int) {
	w.W, w.H = max(width, 0), max(height, 0)
	w.refreshSky()
	w.buildScene()
	if w.player != nil {
		w.player.HomeY = clamp(w.player.HomeY, 1, w.player.maxY(w))
	}
}

// SetRepo adds a repository's sign to the floor and its open pull requests
// to the water.
func (w *World) SetRepo(info *RepoInfo) {
	w.repo = info
	kept := w.critters[:0]
	for _, c := range w.critters {
		if c.Label == "" {
			kept = append(kept, c)
		}
	}
	w.critters = kept
	w.buildScene()
	if info == nil || w.tiny() {
		return
	}
	prs := info.PRs
	if len(prs) > 12 {
		prs = prs[:12]
	}
	for _, pr := range prs {
		look := prLooks[pr.State]
		c := w.newCritter(speciesNamed(look.species), true)
		c.Color, c.Resident = look.color, true
		c.Label = fmt.Sprintf("#%d", pr.Number)
		if c.Layer == LayerBack {
			c.Layer = LayerMid
		}
		w.critters = append(w.critters, c)
	}
	w.Say(fmt.Sprintf("%s · %d open pull requests", info.Name, len(info.PRs)), 6)
}

func (w *World) targets() (solo, schools int) {
	if n := w.opt.FishCount; n > 0 {
		return n, min(n/6, 4)
	}
	solo = clampInt(w.W*w.H/240, 4, 28)
	return solo, clampInt(solo/7, 1, 4)
}

func (w *World) pickSpecies() *Species {
	alive := map[*Species]int{}
	for _, c := range w.critters {
		alive[c.Sp]++
	}
	total := 0
	for _, sp := range w.pool {
		if sp.Max == 0 || alive[sp] < sp.Max {
			total += sp.Weight
		}
	}
	if total == 0 {
		return nil
	}
	n := w.ri(total)
	for _, sp := range w.pool {
		if sp.Max != 0 && alive[sp] >= sp.Max {
			continue
		}
		if n -= sp.Weight; n < 0 {
			return sp
		}
	}
	return nil
}

// newCritter makes an animal either scattered inside the tank or just
// outside the glass, swimming in.
func (w *World) newCritter(sp *Species, scatter bool) *Critter {
	c := &Critter{
		Sp:       sp,
		Dir:      sign(w.rf() - 0.5),
		Speed:    w.rr(sp.MinSpeed, sp.MaxSpeed),
		Color:    sp.Colors[w.ri(len(sp.Colors))],
		Layer:    LayerMid,
		bobPhase: w.rr(0, 2*math.Pi),
		bobAmp:   w.rr(0.3, 1.2),
		think:    w.rr(1, 5),
	}
	if sp.Kind != Walk {
		switch r := w.rf(); {
		case r < 0.2:
			c.Layer, c.Speed = LayerBack, c.Speed*0.7
		case r > 0.8:
			c.Layer, c.Speed = LayerFront, c.Speed*1.2
		}
	}
	if sp.Kind != Hover {
		c.timer = w.rr(2, 8)
	}
	c.Facing = int(c.Dir)
	c.VX = c.Dir * c.Speed
	switch {
	case scatter:
		c.X = w.rr(0, float64(w.W-sp.W()))
	case c.Dir > 0:
		c.X = float64(-sp.W() - 1)
	default:
		c.X = float64(w.W + 1)
	}
	c.Y = w.rr(1, c.cruiseFloor(w))
	c.HomeY = c.Y
	return c
}

func (w *World) newSchool(scatter bool) *School {
	sp := schoolSpecies[w.ri(len(schoolSpecies))]
	lead := w.newCritter(sp, scatter)
	lead.ghost, lead.Layer = true, LayerMid
	lead.Speed = w.rr(sp.MinSpeed, sp.MaxSpeed)
	lead.VX = lead.Dir * lead.Speed
	lead.Y = clamp(lead.Y, 3, math.Max(3, lead.maxY(w)-2))
	lead.HomeY = lead.Y
	if !scatter {
		lead.X -= lead.Dir * 8
	}

	n := 5 + w.ri(5)
	color := sp.Colors[w.ri(len(sp.Colors))]
	s := &School{Leader: lead}
	for i := 0; i < n; i++ {
		sl := slot{
			dx:    w.rr(-1, 1) * (3 + float64(n)*0.6),
			dy:    w.rr(-1, 1) * (1.2 + float64(n)*0.15),
			phase: w.rr(0, 2*math.Pi),
			rate:  w.rr(0.3, 0.8),
		}
		f := &Critter{
			Sp: sp, Layer: LayerMid, Facing: lead.Facing,
			Color: Mix(color, white, w.rf()*0.3),
			X:     lead.X + sl.dx, VX: lead.VX,
		}
		f.Y = clamp(lead.Y+sl.dy, 1, f.maxY(w))
		s.Fish = append(s.Fish, f)
		s.slots = append(s.slots, sl)
	}
	return s
}

// perch picks a spot above a strand of seaweed for a hovering critter.
func (w *World) perch(c *Critter) (x, y float64) {
	if len(w.scene.Weeds) == 0 {
		return w.rr(2, float64(w.W-c.Sp.W()-2)), w.rr(1, c.maxY(w))
	}
	wd := w.scene.Weeds[w.ri(len(w.scene.Weeds))]
	y = float64(w.H-1-wd.H-c.Sp.H()) + w.rr(0, 2)
	x = clamp(float64(wd.X)+w.rr(-2, 1), 0, float64(w.W-c.Sp.W()))
	return x, clamp(y, 1, c.maxY(w))
}

// fear returns the direction to flee if something frightening is close.
// Only small fish are afraid of the player.
func (w *World) fear(x, y float64, small bool) (fx, fy float64, ok bool) {
	if s := w.shark; s != nil {
		dx := x - (s.X + float64(sharkSprite.W)/2)
		dy := y - (s.Y + float64(sharkSprite.H)/2)
		if math.Abs(dx) < 24 && math.Abs(dy) < 7 {
			return sign(dx), sign(dy), true
		}
	}
	if p := w.player; p != nil && small {
		px, py := p.center()
		if dx, dy := x-px, y-py; math.Abs(dx) < 6 && math.Abs(dy) < 2.5 {
			return sign(dx), sign(dy), true
		}
	}
	return 0, 0, false
}

func (w *World) addBubble(x, y, rise float64, small bool) {
	if w.opt.NoBubbles || len(w.bubbles) >= 400 {
		return
	}
	b := Bubble{X0: x, Y: y, Rise: rise, Phase: w.rr(0, 2*math.Pi), Small: small}
	if chars := w.opt.Theme.BubbleChars; len(chars) > 0 {
		b.Ch = chars[w.ri(len(chars))]
	}
	w.bubbles = append(w.bubbles, b)
}

// Feed scatters fish food at the surface around column x (anywhere if x < 0).
func (w *World) Feed(x float64) {
	if w.tiny() || len(w.flakes) > 60 {
		return
	}
	if x < 0 {
		x = w.rr(8, float64(w.W-8))
	}
	chars := []rune{'.', ',', '\'', ':'}
	for i, n := 0, 8+w.ri(7); i < n; i++ {
		x0 := clamp(x+w.rr(-6, 6), 1, float64(w.W-2))
		w.flakes = append(w.flakes, Flake{
			X0: x0, X: x0, Y: w.rr(-3, 1),
			Sink: w.rr(1, 1.6), Phase: w.rr(0, 2*math.Pi),
			Ch: chars[w.ri(len(chars))],
		})
	}
}

// nearestFlake returns the index of the closest visible flake within reach,
// or -1. Rows count double because cells are about twice as tall as wide.
func (w *World) nearestFlake(x, y, reach float64) int {
	best, bestD := -1, reach*reach
	for i, f := range w.flakes {
		if f.Y < 1 {
			continue
		}
		dx, dy := f.X-x, (f.Y-y)*2
		if d := dx*dx + dy*dy; d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

func (w *World) eat(i int) {
	w.flakes[i] = w.flakes[len(w.flakes)-1]
	w.flakes = w.flakes[:len(w.flakes)-1]
}

func (w *World) releaseShark() {
	if w.shark != nil || w.tiny() || w.H < 12 {
		return
	}
	s := &Shark{VX: 15, X: float64(-sharkSprite.W - 2)}
	if w.rf() < 0.5 {
		s.VX, s.X = -15, float64(w.W+2)
	}
	s.Y = w.rr(2, float64(w.H-3-sharkSprite.H))
	w.shark = s
}

// Act applies a viewer's action.
func (w *World) Act(a Action) {
	if w.tiny() {
		return
	}
	switch a {
	case ActFeed:
		x := -1.0
		if w.player != nil {
			x, _ = w.player.center()
		}
		w.Feed(x)
		return
	case ActShark:
		w.releaseShark()
		return
	case ActSwim:
		if w.player != nil {
			w.player = nil
			return
		}
	}

	if w.player == nil {
		sp := playerSpecies
		w.player = &Critter{
			Sp: sp, Speed: sp.MaxSpeed, Color: sp.Colors[0], Layer: LayerFront,
			Facing: 1, Resident: true,
			X: float64(w.W-sp.W()) / 2, Y: float64(w.H) / 2, HomeY: float64(w.H) / 2,
		}
		w.Say("arrows steer · f feed · i leave", 5)
	}
	p := w.player
	turn := func(dir float64) {
		if p.Dir == dir {
			p.panic = 0.7 // a second tap is a burst of speed
		}
		p.Dir = dir
	}
	switch a {
	case ActLeft:
		turn(-1)
	case ActRight:
		turn(1)
	case ActUp:
		p.HomeY = clamp(p.HomeY-2, 1, p.maxY(w))
	case ActDown:
		p.HomeY = clamp(p.HomeY+2, 1, p.maxY(w))
	}
}

// Step advances the simulation by dt seconds.
func (w *World) Step(dt float64) {
	if w.tiny() {
		return
	}
	w.T += dt

	if w.skyAge += dt; w.skyAge > 20 {
		w.refreshSky()
	}

	live := w.critters[:0]
	for _, c := range w.critters {
		c.Step(w, dt)
		if !c.gone(w) {
			live = append(live, c)
		}
	}
	w.critters = live

	schools := w.schools[:0]
	for _, s := range w.schools {
		s.Step(w, dt)
		if !s.Leader.gone(w) {
			schools = append(schools, s)
		}
	}
	w.schools = schools

	if w.player != nil {
		w.player.steer(w, dt)
	}

	if s := w.shark; s != nil {
		s.X += s.VX * dt
		if s.animT += dt; s.animT > 0.3 {
			s.animT, s.frame = 0, 1-s.frame
		}
		if s.X < float64(-sharkSprite.W-4) || s.X > float64(w.W+4) {
			w.shark = nil
		}
	}

	bubbles := w.bubbles[:0]
	for _, b := range w.bubbles {
		b.Age += dt
		b.Y -= b.Rise * dt
		if b.Y >= 1 {
			bubbles = append(bubbles, b)
		}
	}
	w.bubbles = bubbles

	bed := float64(w.H - 2)
	flakes := w.flakes[:0]
	for _, f := range w.flakes {
		if f.Y < bed {
			f.Y = math.Min(f.Y+f.Sink*dt, bed)
			f.X = f.X0 + math.Sin(w.T*1.5+f.Phase)*0.8
		} else if f.rest += dt; f.rest > 5 {
			continue
		}
		flakes = append(flakes, f)
	}
	w.flakes = flakes

	w.stepScene(dt)

	if w.nextShark -= dt; w.nextShark <= 0 {
		w.nextShark = w.rr(70, 160)
		w.releaseShark()
	}
	if w.nextFeed -= dt; w.nextFeed <= 0 {
		w.nextFeed = w.rr(60, 120)
		w.Feed(-1)
	}

	// Newcomers swim in one at a time rather than all at once.
	solo, schoolTarget := w.targets()
	w.spawnWait -= dt
	if w.spawnWait <= 0 && w.soloCount() < solo {
		w.spawnWait = w.rr(0.4, 1.6)
		if sp := w.pickSpecies(); sp != nil {
			w.critters = append(w.critters, w.newCritter(sp, false))
		}
	}
	w.schoolWait -= dt
	if w.schoolWait <= 0 && len(w.schools) < schoolTarget {
		w.schoolWait = w.rr(2, 6)
		w.schools = append(w.schools, w.newSchool(false))
	}

	if w.toastLeft > 0 {
		w.toastLeft -= dt
	}
}

func (w *World) soloCount() int {
	n := 0
	for _, c := range w.critters {
		if c.Label == "" {
			n++
		}
	}
	return n
}

type skyKey struct {
	hour        float64
	top, bottom Color
	light       float64
}

var (
	nightSky = skyKey{top: RGB(6, 12, 34), bottom: RGB(2, 4, 14), light: 0.25}
	duskSky  = skyKey{top: RGB(10, 18, 46), bottom: RGB(3, 6, 18), light: 0.3}
	daySky   = skyKey{top: RGB(24, 104, 160), bottom: RGB(4, 22, 58), light: 1}

	skyKeys = []skyKey{
		{0, nightSky.top, nightSky.bottom, nightSky.light},
		{5, duskSky.top, duskSky.bottom, duskSky.light},
		{6.5, RGB(92, 70, 110), RGB(10, 16, 44), 0.6},
		{9, daySky.top, daySky.bottom, daySky.light},
		{16.5, daySky.top, daySky.bottom, daySky.light},
		{19, RGB(120, 70, 80), RGB(12, 14, 40), 0.6},
		{21, duskSky.top, duskSky.bottom, duskSky.light},
		{24, nightSky.top, nightSky.bottom, nightSky.light},
	}
)

// refreshSky recomputes the water gradient from the time of day, so a tank
// left running moves through dawn, day, dusk and night.
func (w *World) refreshSky() {
	w.skyAge = 0
	now := w.opt.Now()
	hour := float64(now.Hour()) + float64(now.Minute())/60

	a, b := skyKeys[0], skyKeys[len(skyKeys)-1]
	for i := 1; i < len(skyKeys); i++ {
		if hour <= skyKeys[i].hour {
			a, b = skyKeys[i-1], skyKeys[i]
			break
		}
	}
	t := (hour - a.hour) / (b.hour - a.hour)
	top, bottom := Mix(a.top, b.top, t), Mix(a.bottom, b.bottom, t)
	w.skyLight = a.light + (b.light-a.light)*t

	w.rows = make([]Color, w.H)
	for y := range w.rows {
		depth := float64(y) / math.Max(1, float64(w.H-1))
		w.rows[y] = Mix(top, bottom, math.Pow(depth, 0.8))
	}
}

// rowColor is the water colour at row y.
func (w *World) rowColor(y int) Color {
	if len(w.rows) == 0 {
		return NoColor
	}
	return w.rows[clampInt(y, 0, len(w.rows)-1)]
}

// ray is how much a slanted shaft of light brightens the water at (x, y).
// It is quantised so that only the edges of a shaft change between frames.
func (w *World) ray(x, y int) int {
	u := float64(x) - float64(y)*1.6
	v := math.Sin(u*0.11+w.T*0.12) * math.Sin(u*0.037-w.T*0.05+1.3)
	if v <= 0.25 {
		return 0
	}
	shallow := 1 - float64(y)/float64(w.H)
	strength := (v - 0.25) / 0.75 * shallow * math.Sqrt(shallow) * w.skyLight
	return int(strength*4) * 5
}

// Draw paints the current state, back to front.
func (w *World) Draw(cv *Canvas) {
	if cv.W != w.W || cv.H != w.H {
		cv.Resize(w.W, w.H)
	}
	for y := 0; y < cv.H; y++ {
		base := w.rowColor(y)
		for x := 0; x < cv.W; x++ {
			bg := base
			if w.opt.Rays {
				bg = base.Lighten(w.ray(x, y))
			}
			*cv.At(x, y) = Cell{Ch: ' ', Fg: NoColor, Bg: bg}
		}
	}
	if w.tiny() {
		cv.Text(0, 0, "><>", silver, false)
		return
	}

	foam := RGB(210, 235, 255)
	for x := 0; x < cv.W; x++ {
		fx := float64(x)
		v := math.Sin(fx*0.45+w.T*1.6) + math.Sin(fx*0.17-w.T*0.9)
		switch {
		case v > 0.6:
			cv.Put(x, 0, '~', foam, true)
		case v > -0.4:
			cv.Put(x, 0, '~', Mix(foam, w.rowColor(0), 0.3), false)
		case v > -1.2:
			cv.Put(x, 0, '-', Mix(foam, w.rowColor(0), 0.45), false)
		default:
			cv.Put(x, 0, '.', Mix(foam, w.rowColor(0), 0.55), false)
		}
	}

	w.drawLayer(cv, LayerBack)
	w.drawScene(cv)
	for _, s := range w.schools {
		s.Draw(w, cv)
	}
	w.drawLayer(cv, LayerMid)

	for _, b := range w.bubbles {
		x := floor(b.X0 + math.Sin(b.Age*3+b.Phase)*0.6*math.Min(1, b.Age))
		y := floor(b.Y)
		ch := b.Ch
		switch {
		case ch != 0:
		case b.Small:
			ch = '°'
		case b.Age < 0.4:
			ch = '.'
		case b.Age < 3:
			ch = 'o'
		default:
			ch = 'O'
		}
		cv.Put(x, y, ch, Mix(RGB(200, 240, 255), w.rowColor(y), 0.3), false)
	}
	for _, f := range w.flakes {
		if f.Y >= 1 {
			cv.Put(floor(f.X), floor(f.Y), f.Ch, RGB(240, 190, 110), false)
		}
	}

	w.drawLayer(cv, LayerFront)

	if s := w.shark; s != nil {
		sprite := sharkSprite
		if s.VX < 0 {
			sprite = sharkSpriteLeft
		}
		cv.DrawSprite(sprite, s.frame, floor(s.X), floor(s.Y), RGB(160, 175, 195), white, true)
	}
	if w.player != nil {
		w.player.Draw(w, cv)
	}

	if w.toastLeft > 0 {
		text := []rune(w.toast)
		if len(text) <= cv.W-2 {
			fade := 1 - clamp(w.toastLeft, 0, 1)
			cv.Text((cv.W-len(text))/2, 1, w.toast, Mix(white, w.rowColor(1), fade), false)
		}
	}
}

func (w *World) drawLayer(cv *Canvas, layer int) {
	for _, c := range w.critters {
		if c.Layer == layer {
			c.Draw(w, cv)
		}
	}
}
