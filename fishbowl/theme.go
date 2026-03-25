package fishbowl

import "time"

// Theme defines seasonal overrides for the fishbowl.
type Theme struct {
	Name         string
	ExtraSpecies []*FishSpecies // additional species for this theme
	BubbleChars  []rune         // override bubble characters (nil = use default)
	DecoChars    []string       // override decoration characters (nil = use default)
	FloorChars   []rune         // override floor characters (nil = use default)
}

// ── Halloween (October) ──

var halloweenTheme = &Theme{
	Name: "halloween",
	ExtraSpecies: []*FishSpecies{
		// Ghost fish — symmetrical, no left/right variants
		{
			Name:   "ghost",
			Right:  [][]string{{`~(°o°)~`}},
			Left:   [][]string{{`~(°o°)~`}},
			Width:  7,
			Height: 1,
		},
		// Bat
		animated("bat",
			[][]string{
				{`>/°\<`},
				{`>|°|<`},
			},
			[][]string{
				{`>/°\<`},
				{`>|°|<`},
			}, 5, 1),
		// Spooky skull fish
		static("skull-fish",
			[]string{`=-{☠>>`}, []string{`<<☠}-=`}, 6, 1),
	},
	BubbleChars: []rune{'◦', '·', '°', '☆', '~'},
	DecoChars:   []string{"🎃", "☠", "†", "‡", "∴", "◌", "⚰"},
	FloorChars:  []rune{'▓', '░', '▒', '~', '·', '†', '─'},
}

// ── Winter (December–February) ──

var winterTheme = &Theme{
	Name: "winter",
	ExtraSpecies: []*FishSpecies{
		// Penguin
		static("penguin",
			[]string{
				` (°>  `,
				` / |  `,
				`(__|) `,
			},
			[]string{
				`  <°) `,
				`  | \ `,
				` (|__) `,
			}, 7, 3),
		// Narwhal
		animated("narwhal",
			[][]string{
				{`---==>(°>>`},
				{` --==>(°>>`},
			},
			[][]string{
				{`<<°)<==---`},
				{`<<°)<=-- `},
			}, 10, 1),
		// Snowman fish
		static("snowfish",
			[]string{`>o°o>`}, []string{`<o°o<`}, 5, 1),
	},
	BubbleChars: []rune{'❄', '*', '+', '·', '°'},
	DecoChars:   []string{"❄", "*", "+", "·", "°", "☃", "♦"},
	FloorChars:  []rune{'═', '╪', '╫', '─', '·', '*', '░'},
}

// ── Spring (March–May) ──

var springTheme = &Theme{
	Name: "spring",
	ExtraSpecies: []*FishSpecies{
		// Butterfly fish — symmetrical
		{
			Name:   "butterfly",
			Right:  [][]string{{`}°{`}},
			Left:   [][]string{{`}°{`}},
			Width:  3,
			Height: 1,
		},
		// Frog
		animated("frog",
			[][]string{
				{`@..@`, `(  )`, ` )( `},
				{`@..@`, `(°°)`, ` )( `},
			},
			[][]string{
				{`@..@`, `(  )`, ` )( `},
				{`@..@`, `(°°)`, ` )( `},
			}, 4, 3),
		// Tadpole
		static("tadpole",
			[]string{`o~~~`}, []string{`~~~o`}, 4, 1),
	},
	BubbleChars: []rune{'°', '○', 'o', '◦', '·', '*'},
	DecoChars:   []string{"❀", "✿", "@", "♣", "❁", "⌘", "°"},
	FloorChars:  []rune{'─', '~', '·', '.', ',', '♣', '░'},
}

// ── Summer (June–August) ──

var summerTheme = &Theme{
	Name: "summer",
	ExtraSpecies: []*FishSpecies{
		// Sunfish
		static("sunfish",
			[]string{
				` .--. `,
				`(°  )>`,
				` '--' `,
			},
			[]string{
				` .--. `,
				`<(  °)`,
				` '--' `,
			}, 6, 3),
		// Clownfish
		animated("clownfish",
			[][]string{
				{`>|°)>`},
				{`>)°|>`},
			},
			[][]string{
				{`<(°|<`},
				{`<|°(<`},
			}, 5, 1),
	},
	// Summer uses defaults — nil means "keep default"
	BubbleChars: nil,
	DecoChars:   nil,
	FloorChars:  nil,
}

var themesByName = map[string]*Theme{
	"halloween": halloweenTheme,
	"winter":    winterTheme,
	"spring":    springTheme,
	"summer":    summerTheme,
}

// DetectTheme picks a theme based on the current month.
func DetectTheme() *Theme {
	switch time.Now().Month() {
	case time.October:
		return halloweenTheme
	case time.December, time.January, time.February:
		return winterTheme
	case time.March, time.April, time.May:
		return springTheme
	case time.June, time.July, time.August:
		return summerTheme
	default:
		// September, November — no special theme
		return summerTheme
	}
}

// ResolveTheme returns a theme by name, or auto-detects if name is "auto".
func ResolveTheme(name string) *Theme {
	if name == "auto" || name == "" {
		return DetectTheme()
	}
	if t, ok := themesByName[name]; ok {
		return t
	}
	return DetectTheme()
}
