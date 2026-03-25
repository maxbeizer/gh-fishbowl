package fishbowl

import "math/rand"

// Bubble represents a rising bubble.
type Bubble struct {
	X, Y   float64
	VY     float64
	Drift  float64
	Char   rune
}

var bubbleChars = []rune{'°', '○', 'o', '◦', '·'}
var smallBubbles = []rune{'·', '°', '◦'}

// SpawnBubble creates a bubble at a random bottom position.
func SpawnBubble(screenW, screenH, bottomReserved int, chars ...[]rune) *Bubble {
	x := float64(1 + rand.Intn(screenW-2))
	y := float64(screenH - bottomReserved)

	bc := bubbleChars
	if len(chars) > 0 && len(chars[0]) > 0 {
		bc = chars[0]
	}

	return &Bubble{
		X:     x,
		Y:     y,
		VY:    -(0.2 + rand.Float64()*0.4),
		Drift: (rand.Float64() - 0.5) * 0.3,
		Char:  bc[rand.Intn(len(bc))],
	}
}

// SpawnFishBubble creates a tiny bubble near a fish's mouth.
func SpawnFishBubble(fishX, fishY float64, goingLeft bool, fishWidth int) *Bubble {
	x := fishX + float64(fishWidth)
	if goingLeft {
		x = fishX - 1
	}
	return &Bubble{
		X:     x,
		Y:     fishY,
		VY:    -(0.3 + rand.Float64()*0.3),
		Drift: (rand.Float64() - 0.5) * 0.2,
		Char:  smallBubbles[rand.Intn(len(smallBubbles))],
	}
}

// Update moves the bubble one frame.
func (b *Bubble) Update() {
	b.Y += b.VY
	b.X += b.Drift

	// Slight random drift change
	if rand.Intn(10) == 0 {
		b.Drift = (rand.Float64() - 0.5) * 0.3
	}
}

// IsOffscreen returns true if the bubble has left the top.
func (b *Bubble) IsOffscreen() bool {
	return b.Y < 1
}

// Render writes the bubble to the screen buffer.
func (b *Bubble) Render(s *Screen) {
	row := int(b.Y)
	col := int(b.X)
	if row >= 1 && row <= s.Height && col >= 1 && col <= s.Width {
		s.Write(row, col, string(b.Char))
	}
}
