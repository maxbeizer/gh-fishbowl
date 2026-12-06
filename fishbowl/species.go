package fishbowl

// Kind selects how a species moves.
type Kind int

const (
	Swim  Kind = iota // cruises across the tank
	Drift             // pulses upward and sinks, like a jellyfish
	Walk              // scuttles along the sand
	Hover             // lingers near seaweed
)

// Species is the art and temperament shared by every critter of one type.
// Art is drawn facing right; the left-facing sprite is generated.
type Species struct {
	Name               string
	Kind               Kind
	MinSpeed, MaxSpeed float64 // cells per second
	Weight             int     // relative spawn chance; 0 = never spawned at random
	Max                int     // most alive at once; 0 = no limit
	Colors             []Color
	FrameTime          float64 // seconds per animation frame at cruising speed
	Spout              bool    // blows bubbles from its back
	Fearless           bool    // ignores sharks

	right, left *Sprite
}

func (sp *Species) W() int { return sp.right.W }
func (sp *Species) H() int { return sp.right.H }

func species(name string, kind Kind, minSpeed, maxSpeed float64, weight int, colors []Color, frames ...string) *Species {
	right := NewSprite(frames...)
	return &Species{
		Name: name, Kind: kind,
		MinSpeed: minSpeed, MaxSpeed: maxSpeed,
		Weight: weight, Colors: colors, FrameTime: 0.28,
		right: right, left: right.Mirror(),
	}
}

func (sp *Species) max(n int) *Species { sp.Max = n; return sp }
func (sp *Species) spout() *Species    { sp.Spout = true; return sp }
func (sp *Species) fearless() *Species { sp.Fearless = true; return sp }
func (sp *Species) frameTime(t float64) *Species {
	sp.FrameTime = t
	return sp
}

var (
	gold   = RGB(255, 200, 70)
	orange = RGB(255, 145, 60)
	red    = RGB(255, 100, 90)
	pink   = RGB(255, 140, 195)
	cyan   = RGB(100, 225, 235)
	green  = RGB(130, 225, 140)
	blue   = RGB(120, 170, 255)
	purple = RGB(195, 150, 255)
	silver = RGB(205, 215, 230)
	white  = RGB(245, 245, 245)
	grey   = RGB(150, 160, 175)

	bright = []Color{gold, orange, red, pink, cyan, green, blue, purple}
)

var allSpecies = []*Species{
	species("fish", Swim, 3, 7, 10, bright,
		`><))°>`,
		`>}))°>`),

	species("angelfish", Swim, 2, 4, 6, []Color{gold, silver, pink, cyan}, `
 /\
}  °)>
 \/`, `
 /|
}  °)>
 \|`),

	species("tropical", Swim, 3, 6, 6, []Color{orange, pink, green, purple}, `
 ,
/°>
 '`, `
 .
/°>
 ,`),

	species("pufferfish", Swim, 1.5, 3, 4, []Color{gold, orange}, `
 .---.
( 'o'>)
 '---'`),

	species("turtle", Swim, 1.5, 3, 3, []Color{green, RGB(170, 200, 110)}, `
  _____
-(_____)°>
  ^   ^`, `
  _____
-(_____)°>
   ^ ^`).max(2).frameTime(0.5),

	species("swordfish", Swim, 9, 14, 3, []Color{silver, blue},
		`>==(°>----`,
		`}==(°>----`).frameTime(0.15),

	species("whale", Swim, 2, 3.5, 2, []Color{blue, silver}, `
    .---------.
>==(   ___  ° )
    '---------'`, `
    .---------.
 >=(   ___  ° )
    '---------'`).max(1).spout().fearless().frameTime(0.6),

	species("jellyfish", Drift, 0.5, 1.4, 4, []Color{pink, purple, cyan}, `
 .--.
( °° )
 }  {
 /  \`, `
 .--.
( °° )
 {  }
  \/`).max(3).fearless(),

	species("octopus", Drift, 0.8, 1.8, 2, []Color{red, purple, orange}, `
 .---.
( °_° )
 /|X|\`, `
 .---.
( °_° )
 \|X|/`).max(2),

	species("crab", Walk, 2, 4, 3, []Color{red, orange},
		`V('.')V`,
		`\('.')/`).max(2).fearless(),

	species("starfish", Walk, 0.3, 0.5, 2, []Color{orange, pink, gold}, `
 _/\_
 >  <
  \/`, `
  /\
 _><_
  \/`).max(2).fearless().frameTime(1.5),

	species("seahorse", Hover, 1.2, 2, 3, []Color{gold, orange, pink}, `
 /)
(°>
 |\
 /j`).max(2),

	// Schooling species: only ever spawned as part of a school.
	species("minnow", Swim, 5, 8, 0, []Color{silver, cyan, gold}, `><>`),
	species("darter", Swim, 5, 8, 0, []Color{silver, green, blue},
		`~><>`,
		`-><>`).frameTime(0.18),
	species("baby", Swim, 4, 7, 0, []Color{pink, gold, silver}, `>°>`),
}

var schoolSpecies = []*Species{speciesNamed("minnow"), speciesNamed("darter"), speciesNamed("baby")}

var playerSpecies = species("player", Swim, 9, 9, 0, []Color{RGB(255, 235, 90)},
	`><)))°>`,
	`>})))°>`).fearless().frameTime(0.16)

var sharkSprite = NewSprite(`
 |\          /|
 | \________/ |_____
 |  __   )))    ° __>
 |_/  \__________/`, `
 /\          /|
 \ \________/ |_____
 /  __   )))    ° __>
 \_/  \__________/`)

var sharkSpriteLeft = sharkSprite.Mirror()

func speciesNamed(name string) *Species {
	for _, sp := range allSpecies {
		if sp.Name == name {
			return sp
		}
	}
	panic("fishbowl: unknown species " + name)
}
