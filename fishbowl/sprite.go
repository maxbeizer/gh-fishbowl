package fishbowl

import "strings"

// Sprite is a set of equally sized animation frames. A zero rune is
// transparent. Spaces to the left and right of a line's art are transparent;
// spaces inside it are opaque, so a body hides whatever swims behind it.
type Sprite struct {
	W, H   int
	frames [][]rune // frames[f][y*W+x]
}

// NewSprite parses frames written as multi-line strings. A leading newline is
// ignored so art can start on its own line in a raw string.
func NewSprite(frames ...string) *Sprite {
	s := &Sprite{}
	parsed := make([][][]rune, len(frames))
	for i, f := range frames {
		lines := strings.Split(strings.TrimPrefix(f, "\n"), "\n")
		for _, line := range lines {
			runes := []rune(strings.TrimRight(line, " "))
			parsed[i] = append(parsed[i], runes)
			if len(runes) > s.W {
				s.W = len(runes)
			}
		}
		if len(lines) > s.H {
			s.H = len(lines)
		}
	}
	for _, lines := range parsed {
		cells := make([]rune, s.W*s.H)
		for y, line := range lines {
			inside := false
			for x, ch := range line {
				if ch != ' ' {
					inside = true
				}
				if inside {
					cells[y*s.W+x] = ch
				}
			}
		}
		s.frames = append(s.frames, cells)
	}
	return s
}

func (s *Sprite) Frames() int { return len(s.frames) }

var mirrorPairs = map[rune]rune{
	'<': '>', '>': '<',
	'(': ')', ')': '(',
	'{': '}', '}': '{',
	'[': ']', ']': '[',
	'/': '\\', '\\': '/',
}

// Mirror returns the sprite facing the other way, so art is only ever drawn
// once and the two directions cannot drift apart.
func (s *Sprite) Mirror() *Sprite {
	m := &Sprite{W: s.W, H: s.H}
	for _, cells := range s.frames {
		out := make([]rune, len(cells))
		for y := 0; y < s.H; y++ {
			for x := 0; x < s.W; x++ {
				ch := cells[y*s.W+x]
				if swapped, ok := mirrorPairs[ch]; ok {
					ch = swapped
				}
				out[y*s.W+(s.W-1-x)] = ch
			}
		}
		m.frames = append(m.frames, out)
	}
	return m
}
