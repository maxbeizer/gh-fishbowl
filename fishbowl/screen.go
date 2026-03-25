package fishbowl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// Screen handles raw terminal mode and ANSI rendering.
type Screen struct {
	Width    int
	Height   int
	oldState *term.State
	buf      strings.Builder
}

// NewScreen enters raw mode, hides the cursor, and clears the screen.
func NewScreen() (*Screen, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return nil, err
	}

	s := &Screen{oldState: oldState}
	s.Resize()

	// Hide cursor + clear
	fmt.Print("\033[?25l")
	s.Clear()

	return s, nil
}

// Resize re-reads terminal dimensions.
func (s *Screen) Resize() {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w == 0 || h == 0 {
		w, h = 80, 24
	}
	s.Width = w
	s.Height = h
}

// Restore returns the terminal to its original state.
func (s *Screen) Restore() {
	fmt.Print("\033[?25h") // show cursor
	s.Clear()
	if s.oldState != nil {
		_ = term.Restore(int(os.Stdin.Fd()), s.oldState)
	}
}

// Clear wipes the screen.
func (s *Screen) Clear() {
	fmt.Print("\033[2J\033[H")
}

// MoveCursor positions at (row, col), 1-based.
func MoveCursor(row, col int) string {
	return fmt.Sprintf("\033[%d;%dH", row, col)
}

// BeginFrame resets the write buffer.
func (s *Screen) BeginFrame() {
	s.buf.Reset()
}

// Write queues a string at (row, col) into the frame buffer.
func (s *Screen) Write(row, col int, text string) {
	if row < 1 || row > s.Height || col < 1 {
		return
	}
	s.buf.WriteString(MoveCursor(row, col))
	s.buf.WriteString(text)
}

// EndFrame flushes the buffer to stdout.
func (s *Screen) EndFrame() {
	fmt.Print(s.buf.String())
}

// ReadInput reads keypresses and sends them on ch.
func ReadInput(ch chan<- string) {
	reader := bufio.NewReader(os.Stdin)
	for {
		b, err := reader.ReadByte()
		if err != nil {
			return
		}
		switch b {
		case 3: // Ctrl+C
			ch <- "quit"
		case 'q', 'Q':
			ch <- "quit"
		case 'i', 'I':
			ch <- "interactive"
		case 27: // ESC sequence
			next, err := reader.ReadByte()
			if err != nil {
				ch <- "quit"
				continue
			}
			if next == '[' {
				code, err := reader.ReadByte()
				if err != nil {
					continue
				}
				switch code {
				case 'A':
					ch <- "up"
				case 'B':
					ch <- "down"
				case 'C':
					ch <- "right"
				case 'D':
					ch <- "left"
				default:
					// unknown escape sequence, ignore
				}
			} else {
				ch <- "quit"
			}
		default:
			ch <- "key"
		}
	}
}
