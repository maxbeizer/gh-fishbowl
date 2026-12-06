package fishbowl

import (
	"math"
	"strings"
)

// Color is a 24-bit 0xRRGGBB colour, or NoColor for the terminal default.
type Color int32

const NoColor Color = -1

func RGB(r, g, b int) Color {
	return Color(clampInt(r, 0, 255)<<16 | clampInt(g, 0, 255)<<8 | clampInt(b, 0, 255))
}

func (c Color) parts() (r, g, b int) {
	return int(c>>16) & 0xff, int(c>>8) & 0xff, int(c) & 0xff
}

// Mix blends a toward b by t (0 = a, 1 = b).
func Mix(a, b Color, t float64) Color {
	if a == NoColor || b == NoColor {
		return a
	}
	t = clamp(t, 0, 1)
	ar, ag, ab := a.parts()
	br, bg, bb := b.parts()
	lerp := func(x, y int) int { return int(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return RGB(lerp(ar, br), lerp(ag, bg), lerp(ab, bb))
}

// Lighten adds n to every channel.
func (c Color) Lighten(n int) Color {
	if c == NoColor {
		return c
	}
	r, g, b := c.parts()
	return RGB(r+n, g+n, b+n)
}

// Cell is one character position of a frame.
type Cell struct {
	Ch     rune
	Fg, Bg Color
	Bold   bool
}

// Canvas is the frame the world draws into. It knows nothing about terminals,
// which keeps the simulation testable; the terminal layer copies it out.
type Canvas struct {
	W, H  int
	cells []Cell
}

func NewCanvas(w, h int) *Canvas {
	c := &Canvas{}
	c.Resize(w, h)
	return c
}

func (c *Canvas) Resize(w, h int) {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	c.W, c.H = w, h
	c.cells = make([]Cell, w*h)
}

func (c *Canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.W && y < c.H }

// At returns the cell at (x, y). The coordinates must be in bounds.
func (c *Canvas) At(x, y int) *Cell { return &c.cells[y*c.W+x] }

// Put draws one character, keeping the cell's background.
func (c *Canvas) Put(x, y int, ch rune, fg Color, bold bool) {
	if !c.in(x, y) {
		return
	}
	cell := c.At(x, y)
	cell.Ch, cell.Fg, cell.Bold = ch, fg, bold
}

func (c *Canvas) Text(x, y int, s string, fg Color, bold bool) {
	for _, ch := range s {
		c.Put(x, y, ch, fg, bold)
		x++
	}
}

// DrawSprite draws one frame with its top-left corner at (x, y). Eye glyphs
// are drawn in eye so they stay bright on dark fish.
func (c *Canvas) DrawSprite(s *Sprite, frame, x, y int, fg, eye Color, bold bool) {
	cells := s.frames[frame%len(s.frames)]
	for row := 0; row < s.H; row++ {
		for col := 0; col < s.W; col++ {
			ch := cells[row*s.W+col]
			if ch == 0 {
				continue
			}
			color := fg
			if ch == '°' && eye != NoColor {
				color = eye
			}
			c.Put(x+col, y+row, ch, color, bold)
		}
	}
}

// String renders the characters only, one line per row, for tests.
func (c *Canvas) String() string {
	var b strings.Builder
	line := make([]rune, c.W)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			ch := c.At(x, y).Ch
			if ch == 0 {
				ch = ' '
			}
			line[x] = ch
		}
		b.WriteString(strings.TrimRight(string(line), " "))
		b.WriteByte('\n')
	}
	return b.String()
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func floor(v float64) int { return int(math.Floor(v)) }
