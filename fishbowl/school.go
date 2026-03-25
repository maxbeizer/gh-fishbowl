package fishbowl

import "math/rand"

// schoolSpecies are the small species used for minnow schools.
var schoolSpecies = []*FishSpecies{}

func init() {
	for _, sp := range allSpecies {
		switch sp.Name {
		case "minnow", "minnow-wiggle", "baby":
			schoolSpecies = append(schoolSpecies, sp)
		}
	}
}

// School is a group of minnows swimming in formation.
type School struct {
	Leader    *Fish
	Followers []*Fish
	// offsets holds each follower's fixed offset relative to the leader.
	offsets []struct{ dx, dy float64 }
	// dirHistory tracks the leader's GoingLeft over recent frames so
	// followers can mirror direction changes with a short delay.
	dirHistory []bool
}

// SpawnSchool creates a school of 3-5 minnows starting at a random position.
func SpawnSchool(screenW, screenH, bottomReserved int) *School {
	count := 3 + rand.Intn(3) // 3-5 total fish

	species := schoolSpecies[rand.Intn(len(schoolSpecies))]
	goingLeft := rand.Intn(2) == 0

	speed := 0.4 + rand.Float64()*0.6
	vx := speed
	if goingLeft {
		vx = -speed
	}
	vy := (rand.Float64() - 0.5) * 0.1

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

	leader := &Fish{
		X:         x,
		Y:         y,
		VX:        vx,
		VY:        vy,
		Species:   species,
		GoingLeft: goingLeft,
		Depth:     1, // midground
	}

	s := &School{
		Leader:     leader,
		dirHistory: make([]bool, 5),
	}
	for i := range s.dirHistory {
		s.dirHistory[i] = goingLeft
	}

	// Build staggered V-formation offsets behind the leader.
	for i := 1; i < count; i++ {
		// Alternate sides: odd followers go above, even below.
		side := 1.0
		if i%2 == 0 {
			side = -1.0
		}
		rank := float64((i + 1) / 2)

		var dx, dy float64
		if goingLeft {
			dx = rank * 3 // trail to the right
		} else {
			dx = -rank * 3 // trail to the left
		}
		dy = side * rank * 1.0

		follower := &Fish{
			X:         leader.X + dx,
			Y:         leader.Y + dy,
			VX:        leader.VX,
			VY:        leader.VY,
			Species:   species,
			GoingLeft: goingLeft,
			Depth:     1,
		}
		s.Followers = append(s.Followers, follower)
		s.offsets = append(s.offsets, struct{ dx, dy float64 }{dx, dy})
	}

	return s
}

// Update moves the school one frame.
func (s *School) Update(screenW, screenH, bottomReserved int) {
	s.Leader.Update(screenW, screenH, bottomReserved)

	// Push current direction into history ring (newest at front).
	s.dirHistory = append([]bool{s.Leader.GoingLeft}, s.dirHistory[:len(s.dirHistory)-1]...)

	for i, f := range s.Followers {
		// Followers use a delayed direction (3-5 frames behind).
		delay := 3 + (i % 3) // varies per follower
		if delay >= len(s.dirHistory) {
			delay = len(s.dirHistory) - 1
		}
		delayedDir := s.dirHistory[delay]

		if f.GoingLeft != delayedDir {
			f.GoingLeft = delayedDir
			f.VX = -f.VX
			f.Frame = 0
			// Flip the trailing offset so followers stay behind the leader.
			s.offsets[i].dx = -s.offsets[i].dx
		}

		// Target position = leader + offset + tiny jitter.
		jitterX := (rand.Float64() - 0.5) * 0.4
		jitterY := (rand.Float64() - 0.5) * 0.3
		targetX := s.Leader.X + s.offsets[i].dx + jitterX
		targetY := s.Leader.Y + s.offsets[i].dy + jitterY

		// Ease toward target for smooth following.
		f.X += (targetX - f.X) * 0.3
		f.Y += (targetY - f.Y) * 0.3
		f.VX = s.Leader.VX
		f.VY = s.Leader.VY

		// Clamp vertical position.
		minY := 2.0
		maxY := float64(screenH - bottomReserved - f.Species.Height)
		if f.Y < minY {
			f.Y = minY
		}
		if f.Y > maxY {
			f.Y = maxY
		}

		// Advance animation frame.
		f.frameTick++
		if f.frameTick >= 5 {
			f.frameTick = 0
			var frames [][]string
			if f.GoingLeft {
				frames = f.Species.Left
			} else {
				frames = f.Species.Right
			}
			f.Frame = (f.Frame + 1) % len(frames)
		}
	}
}

// IsOffscreen returns true when the entire school has left the screen.
func (s *School) IsOffscreen(screenW int) bool {
	if !s.Leader.IsOffscreen(screenW) {
		return false
	}
	for _, f := range s.Followers {
		if !f.IsOffscreen(screenW) {
			return false
		}
	}
	return true
}

// AllFish returns every fish in the school (leader + followers) for rendering.
func (s *School) AllFish() []*Fish {
	out := make([]*Fish, 0, 1+len(s.Followers))
	out = append(out, s.Leader)
	out = append(out, s.Followers...)
	return out
}
