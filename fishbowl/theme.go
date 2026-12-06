package fishbowl

import "time"

// Theme defines seasonal overrides for the fishbowl. Every glyph must be one
// cell wide in every terminal, so nothing here may have an emoji form.
type Theme struct {
	Name         string
	ExtraSpecies []*Species
	BubbleChars  []rune // nil = bubbles grow as they rise
	DecoChars    []rune // nil = default shells and pebbles
	SandChars    []rune // nil = default sand
}

var halloweenTheme = &Theme{
	Name: "halloween",
	ExtraSpecies: []*Species{
		species("ghost", Swim, 1.5, 3, 6, []Color{white, silver}, `~(°o°)~`),
		species("bat", Swim, 4, 7, 5, []Color{purple, grey},
			`>/°\<`,
			`>|°|<`).frameTime(0.15),
		species("bonefish", Swim, 3, 6, 5, []Color{white, silver}, `>-+++°>`),
	},
	BubbleChars: []rune{'°', '·', '~', '+'},
	DecoChars:   []rune{'†', '‡', '∴', 'x', '+'},
	SandChars:   []rune{'.', ':', '~', '†', '.', '.'},
}

var winterTheme = &Theme{
	Name: "winter",
	ExtraSpecies: []*Species{
		species("penguin", Swim, 5, 9, 5, []Color{silver, white}, `
 (°>
/( )
 ^^`),
		species("narwhal", Swim, 3, 6, 4, []Color{silver, cyan},
			`>=(  °)==--`,
			`}=(  °)==--`).frameTime(0.3),
		species("snowfish", Swim, 3, 6, 5, []Color{white, cyan}, `>o°o>`),
	},
	BubbleChars: []rune{'*', '+', '·', '°'},
	DecoChars:   []rune{'*', '+', '·', '°', '^'},
	SandChars:   []rune{'.', '*', '·', '.', ':', '.'},
}

var springTheme = &Theme{
	Name: "spring",
	ExtraSpecies: []*Species{
		species("butterfly", Swim, 2, 4, 5, []Color{pink, gold, purple},
			`}°{`,
			`>°<`).frameTime(0.2),
		species("frog", Swim, 2, 4, 3, []Color{green}, `
@..@
(  )
 )(`, `
@..@
(°°)
 )(`).frameTime(0.6),
		species("tadpole", Swim, 3, 6, 5, []Color{green, grey},
			`~~~o`,
			`-~~o`).frameTime(0.18),
	},
	DecoChars: []rune{'✿', '❀', '@', '°', '*'},
	SandChars: []rune{'.', ',', '~', '.', ':', '.'},
}

var summerTheme = &Theme{
	Name: "summer",
	ExtraSpecies: []*Species{
		species("sunfish", Swim, 1.5, 3, 4, []Color{gold, orange}, `
 .--.
(  °)>
 '--'`),
		species("clownfish", Swim, 3, 6, 6, []Color{orange},
			`>|)°>`,
			`>)|°>`),
	},
}

var themesByName = map[string]*Theme{
	"halloween": halloweenTheme,
	"winter":    winterTheme,
	"spring":    springTheme,
	"summer":    summerTheme,
}

// DetectTheme picks a theme based on the month.
func DetectTheme(now time.Time) *Theme {
	switch now.Month() {
	case time.October:
		return halloweenTheme
	case time.December, time.January, time.February:
		return winterTheme
	case time.March, time.April, time.May:
		return springTheme
	default:
		return summerTheme
	}
}

// ResolveTheme returns a theme by name, or picks by date for "auto" and
// unknown names.
func ResolveTheme(name string, now time.Time) *Theme {
	if t, ok := themesByName[name]; ok {
		return t
	}
	return DetectTheme(now)
}
