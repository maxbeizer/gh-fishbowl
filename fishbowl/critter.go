package fishbowl

import "math"

// Depth layers. Scenery is drawn between LayerBack and LayerMid, so distant
// fish pass behind the castle and near ones in front of it.
const (
	LayerBack = iota
	LayerMid
	LayerFront
)

// layerFog is how far each layer's colours fade into the water.
var layerFog = [...]float64{LayerBack: 0.5, LayerMid: 0.14, LayerFront: 0}

// Critter is one animal. Its species decides how it moves.
type Critter struct {
	Sp           *Species
	X, Y, VX, VY float64 // cells and cells per second; (X, Y) is the sprite's top-left
	Dir          float64 // heading it wants: -1, 1, or 0 for a resting player
	Facing       int
	Speed        float64
	Color        Color
	Layer        int
	HomeY        float64 // depth it bobs around
	Label        string  // trailing tag, used for pull request fish
	Resident     bool    // turns at the glass instead of leaving

	bobPhase, bobAmp float64
	think            float64 // seconds until its next decision
	panic            float64 // seconds of fright left
	fleeY            float64
	animT            float64
	frame            int
	paused           bool
	timer            float64 // behaviour-specific countdown
	targetX          float64
	hops             int
	ghost            bool // a school's invisible leader: steers, never drawn, never eats
}

func (c *Critter) maxY(w *World) float64 {
	return math.Max(1, float64(w.H-1-c.Sp.H()))
}

// cruiseFloor is the deepest a critter chooses to cruise. It stays a little
// above the sand so the scenery isn't buried in traffic; it will still dive
// to the bottom for food.
func (c *Critter) cruiseFloor(w *World) float64 {
	return math.Max(1, c.maxY(w)-2)
}

func (c *Critter) onScreen(w *World) bool {
	return c.X >= 0 && c.X+float64(c.Sp.W()) <= float64(w.W)
}

func (c *Critter) mouth() (x, y float64) {
	x = c.X
	if c.Facing > 0 {
		x += float64(c.Sp.W() - 1)
	}
	return x, c.Y + float64(c.Sp.H()-1)/2
}

func (c *Critter) center() (x, y float64) {
	return c.X + float64(c.Sp.W())/2, c.Y + float64(c.Sp.H())/2
}

// gone reports whether the critter has swum out of the tank for good.
func (c *Critter) gone(w *World) bool {
	if c.Resident {
		return false
	}
	margin := 3.0
	if c.ghost {
		margin = 12 // let the whole school clear the glass
	}
	return (c.Dir < 0 && c.X < -float64(c.Sp.W())-margin) ||
		(c.Dir > 0 && c.X > float64(w.W)+margin)
}

func (c *Critter) Step(w *World, dt float64) {
	switch c.Sp.Kind {
	case Drift:
		c.drift(w, dt)
	case Walk:
		c.walk(w, dt)
	case Hover:
		c.hover(w, dt)
	default:
		c.swim(w, dt)
	}
	c.animate(dt)

	if c.Sp.Spout {
		c.timer -= dt
		if c.timer <= 0 {
			c.timer = w.rr(6, 14)
			x, _ := c.center()
			for i := 0; i < 5; i++ {
				w.addBubble(x+w.rr(-1, 1), c.Y-float64(i)*0.4, w.rr(4, 6), false)
			}
		}
	}
	if c.Sp.Kind != Walk && c.onScreen(w) && w.rf() < 0.06*dt {
		x, y := c.mouth()
		w.addBubble(x+float64(c.Facing), y, w.rr(2, 3), true)
	}
}

func (c *Critter) swim(w *World, dt float64) {
	c.think -= dt
	if c.think <= 0 {
		c.think = w.rr(2, 7)
		c.HomeY = clamp(c.HomeY+w.rr(-4, 4), 1, c.cruiseFloor(w))
		if !c.Resident && c.onScreen(w) && w.rf() < 0.06 {
			c.Dir = -c.Dir
		}
	}

	wantX := c.Dir * c.Speed
	wantY := (c.HomeY + math.Sin(w.T*0.9+c.bobPhase)*c.bobAmp - c.Y) * 1.2

	mx, my := c.mouth()
	if i := w.nearestFlake(mx, my, 22); i >= 0 {
		dx, dy := w.flakes[i].X-mx, w.flakes[i].Y-my
		if !c.ghost && math.Abs(dx) < 1.3 && math.Abs(dy) < 0.8 {
			w.eat(i)
		} else {
			if math.Abs(dx) > 1.5 {
				c.Dir = sign(dx)
			}
			wantX = clamp(dx*2, -c.Speed*1.5, c.Speed*1.5)
			wantY = clamp(dy*2, -4, 4)
		}
	}

	if !c.Sp.Fearless {
		cx, cy := c.center()
		if fx, fy, ok := w.fear(cx, cy, c.Sp.W() <= 4); ok {
			c.panic, c.Dir, c.fleeY = 1.2, fx, fy
		}
	}
	if c.panic > 0 {
		c.panic -= dt
		wantX = c.Dir * c.Speed * 2.4
		wantY = c.fleeY * 3.5
	}

	if c.Resident {
		if c.X < 2 {
			c.Dir = 1
		} else if c.X > float64(w.W-c.Sp.W()-2) {
			c.Dir = -1
		}
	}

	c.VX += (wantX - c.VX) * math.Min(1, 3*dt)
	c.VY += (wantY - c.VY) * math.Min(1, 4*dt)
	c.move(w, dt)
}

// drift is the jellyfish cycle: a sharp pulse upward, then a slow sink.
func (c *Critter) drift(w *World, dt float64) {
	c.timer -= dt
	tooDeep := c.Y > c.maxY(w)-1
	if c.timer <= 0 || tooDeep {
		if c.Y > 3 || tooDeep {
			c.VY = -w.rr(2.5, 4)
		}
		c.timer = w.rr(1.8, 4.5)
	}
	c.VY += (0.7 - c.VY) * math.Min(1, 1.6*dt)
	c.VX += (c.Dir*c.Speed - c.VX) * math.Min(1, 2*dt)
	c.move(w, dt)
	c.frame = 0
	if c.VY < -0.9 {
		c.frame = 1
	}
}

// walk keeps the critter on the sand, stopping and turning now and then.
func (c *Critter) walk(w *World, dt float64) {
	c.Y, c.VY = c.maxY(w), 0
	c.think -= dt
	if c.think <= 0 {
		c.think = w.rr(1, 4)
		switch r := w.rf(); {
		case r < 0.3:
			c.paused = true
		case r < 0.42 && c.onScreen(w):
			c.Dir, c.paused = -c.Dir, false
		default:
			c.paused = false
		}
	}
	want := c.Dir * c.Speed
	if c.paused && c.onScreen(w) {
		want = 0
	}
	c.VX += (want - c.VX) * math.Min(1, 6*dt)
	c.move(w, dt)
}

// hover drifts from one seaweed perch to the next, then leaves.
func (c *Critter) hover(w *World, dt float64) {
	c.timer -= dt
	if c.timer <= 0 {
		c.timer = w.rr(7, 14)
		c.hops++
		if c.hops > 3 {
			c.Dir = sign(c.X - float64(w.W)/2)
			c.targetX = c.X + c.Dir*float64(w.W+20)
		} else {
			c.targetX, c.HomeY = w.perch(c)
			c.Dir = sign(c.targetX - c.X)
		}
	}
	wantX := clamp((c.targetX-c.X)*0.8, -c.Speed, c.Speed)
	wantY := (c.HomeY + math.Sin(w.T*1.3+c.bobPhase)*0.6 - c.Y) * 1.2
	c.VX += (wantX - c.VX) * math.Min(1, 2*dt)
	c.VY += (wantY - c.VY) * math.Min(1, 3*dt)
	c.move(w, dt)
}

// steer moves the player's fish: it keeps swimming the way it was last
// pointed and eases to the depth the arrow keys picked, so motion stays
// smooth whatever the keyboard's repeat rate.
func (c *Critter) steer(w *World, dt float64) {
	if c.panic > 0 {
		c.panic -= dt
	}
	wantX := c.Dir * c.Speed
	if c.panic > 0 {
		wantX *= 1.8
	}
	wantY := (c.HomeY + math.Sin(w.T*1.5)*0.3 - c.Y) * 3
	c.VX += (wantX - c.VX) * math.Min(1, 4*dt)
	c.VY += (wantY - c.VY) * math.Min(1, 5*dt)
	c.move(w, dt)
	maxX := math.Max(0, float64(w.W-c.Sp.W()))
	if c.X < 0 || c.X > maxX {
		c.X, c.VX, c.Dir = clamp(c.X, 0, maxX), 0, 0
	}
	mx, my := c.mouth()
	if i := w.nearestFlake(mx, my, 1.5); i >= 0 {
		w.eat(i)
	}
	c.animate(dt)
}

func (c *Critter) move(w *World, dt float64) {
	c.X += c.VX * dt
	c.Y += c.VY * dt
	if hi := c.maxY(w); c.Y > hi {
		c.Y, c.VY = hi, math.Min(c.VY, 0)
	}
	if c.Y < 1 {
		c.Y, c.VY = 1, math.Max(c.VY, 0)
	}
	// Hysteresis, so a fish hanging near zero speed doesn't flap about.
	if c.VX > 0.3 {
		c.Facing = 1
	} else if c.VX < -0.3 {
		c.Facing = -1
	}
}

func (c *Critter) animate(dt float64) {
	n := c.Sp.right.Frames()
	if n < 2 || c.Sp.Kind == Drift {
		return
	}
	rate := clamp(math.Abs(c.VX)/c.Sp.MaxSpeed, 0, 2)
	if c.Sp.Kind != Walk {
		rate = math.Max(rate, 0.35)
	}
	c.animT += dt * rate
	if c.animT >= c.Sp.FrameTime {
		c.animT = 0
		c.frame = (c.frame + 1) % n
	}
}

func (c *Critter) Draw(w *World, cv *Canvas) {
	if c.ghost {
		return
	}
	sprite := c.Sp.right
	if c.Facing < 0 {
		sprite = c.Sp.left
	}
	x, y := floor(c.X), floor(c.Y)
	water := w.rowColor(y + c.Sp.H()/2)
	fog := layerFog[c.Layer]
	fg := Mix(c.Color, water, fog)
	cv.DrawSprite(sprite, c.frame, x, y, fg, Mix(white, water, fog), c.Layer == LayerFront)

	if c.Label != "" {
		lx := x - len(c.Label) - 1
		if c.Facing < 0 {
			lx = x + c.Sp.W() + 1
		}
		cv.Text(lx, y+c.Sp.H()/2, c.Label, Mix(fg, water, 0.35), false)
	}
}

// School is a group of small fish following an invisible leader. Each fish
// is pulled toward its own slot beside the leader and pushed off its
// neighbours, which keeps the group loose without any per-frame noise.
type School struct {
	Leader *Critter
	Fish   []*Critter
	slots  []slot
}

type slot struct{ dx, dy, phase, rate float64 }

func (s *School) Step(w *World, dt float64) {
	lead := s.Leader
	lead.swim(w, dt)

	feedX, feedY, feeding := 0.0, 0.0, false
	if i := w.nearestFlake(lead.X, lead.Y, 22); i >= 0 {
		feedX, feedY, feeding = w.flakes[i].X, w.flakes[i].Y, true
	}

	for i, f := range s.Fish {
		sl := s.slots[i]
		tx := lead.X + sl.dx + math.Sin(w.T*sl.rate+sl.phase)*1.2
		ty := lead.Y + sl.dy + math.Cos(w.T*sl.rate*0.8+sl.phase)*0.5
		if feeding {
			tx, ty = feedX+sl.dx*0.3, feedY+sl.dy*0.3
		}
		ax := 2.2*(tx-f.X) + 2.6*(lead.VX-f.VX)
		ay := 2.2*(ty-f.Y) + 2.6*(lead.VY-f.VY)

		for j, g := range s.Fish {
			if i == j {
				continue
			}
			dx, dy := f.X-g.X, f.Y-g.Y
			if math.Abs(dx) < float64(f.Sp.W())+1 && math.Abs(dy) < 0.9 {
				push := 1.0
				if dx < 0 || (dx == 0 && i < j) {
					push = -1
				}
				ax += push * 6
				ay += sign(dy) * 1.5
			}
		}

		if fx, fy, ok := w.fear(f.X, f.Y, true); ok {
			ax += fx * 30
			ay += fy * 10
		}

		f.VX = clamp(f.VX+ax*dt, -16, 16)
		f.VY = clamp(f.VY+ay*dt, -5, 5)
		f.move(w, dt)
		f.animate(dt)

		mx, my := f.mouth()
		if k := w.nearestFlake(mx, my, 1.4); k >= 0 {
			w.eat(k)
		}
	}
}

func (s *School) Draw(w *World, cv *Canvas) {
	for _, f := range s.Fish {
		f.Draw(w, cv)
	}
}
