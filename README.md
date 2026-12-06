# gh-fishbowl 🐟

A peaceful ASCII fishbowl screensaver for your terminal.

Watch fish swim, bubbles rise, and seaweed sway — right in your terminal.

```
~~~~~~~~--..---~~~~---...--~~~~~~~~~~~~~~~~~~~~~--.....--~~~~~~----~~~~~~~~~~~~
      o          <>< <><  <><
      o             <><  <><          .--.                    ,
                                     ( °° )                  /°>
   #102 }  °)>                        }  {                    '
                        ><))°> #104   /  \       >==(°>----

       )              (    /\                        /   )
       )        .     (   /__\  /\     _______       /  (        .---------.
   {  (    \ | /       )  |[]| /__\   ( $*$*$ )   )  |  (        | cli/cli  |
   )  (     \|/        )  |  |_|[]|   |=======|   )  \  (        | * 47k    |
   (  (    \_|_/    )  )  |  _    |   |_______|  (   \   )       '----+-----'
 @ (  (      |   *  )  )o |_|_|___|  V('.')V    ,(  ,/   )  *         |
,._.:.:_.....,........,.._...,..:.......,.,_:...........,,_.:.:....,.._._..::..
```

## Install

```bash
gh extension install maxbeizer/gh-fishbowl
```

## Usage

```bash
gh fishbowl                    # just vibes
gh fishbowl --theme halloween  # spooky season
gh fishbowl --repo owner/name  # a repo's pull requests join the tank
gh fishbowl -R auto            # same, for the repo you're standing in
```

| Key | What it does |
|-----|--------------|
| `f` or space | Drop fish food |
| `s` | Call a shark |
| arrows or `hjkl` | Take control of a fish |
| `i` | Take or release control |
| `q`, Esc, Ctrl+C | Exit |

It is a screensaver, so any other key exits too, unless you are steering a fish.

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--fps` | `30` | Frames drawn per second (1-60). Swim speed is unaffected |
| `--fish` | auto | Number of solo fish (auto-scales to terminal size) |
| `--no-bubbles` | `false` | Disable bubbles |
| `--no-seaweed` | `false` | Disable seaweed and bottom decorations |
| `--no-color` | `false` | Characters only. `NO_COLOR` does the same |
| `--theme` | `auto` | Seasonal theme: `auto\|halloween\|winter\|spring\|summer` |
| `--repo`, `-R` | | GitHub repo (`owner/name` or `auto`) to bring into the tank |
| `--seed` | random | Replay the same tank |

## What's in the tank

### Animals that behave like themselves
Fish cruise and bob, swordfish streak past, turtles amble, and a whale occasionally spouts. Jellyfish and octopuses pulse upward and sink. Crabs and starfish keep to the sand. Seahorses hover from one strand of seaweed to the next. Minnows travel in loose schools.

### Things happen
- Food falls from the surface every so often, or when you press `f`, and everything nearby goes for it.
- A shark crosses now and then, or when you press `s`, and the fish scatter.
- The treasure chest opens and lets out a burst of bubbles.
- Vents on the floor release bubble streams.

### Swim mode
Press an arrow key to take over a bright yellow fish. Left and right set its heading, up and down change its depth, and tapping the way you're already going gives a burst of speed. Small fish keep their distance.

### Depth and light
Distant fish fade into the water and pass behind the scenery; near ones are bold and pass in front. The water is a gradient that follows your local time through dawn, day, dusk and night, with slow shafts of light on truecolor terminals. On 16-colour terminals the water is left unpainted.

### Your repo, as fish
With `--repo`, a signpost shows the repo's stars and forks, and each open pull request (up to 12) swims around wearing its number:

| Pull request | Fish |
|--------------|------|
| Checks failing | Red pufferfish |
| Checks running | Gold fish |
| Approved | Green angelfish |
| Changes requested | Orange tropical fish |
| Draft | Small grey fish |
| Anything else | Blue fish |

### Seasonal themes
- **Halloween** (Oct): ghosts, bats and bonefish
- **Winter** (Dec–Feb): penguins, narwhals and snowy bubbles
- **Spring** (Mar–May): butterflies, frogs and tadpoles
- **Summer** (the rest): sunfish and clownfish

## How it's built

- `fishbowl/world.go` is the simulation. It advances in fixed 1/30 s steps from a seeded random source and draws into a plain `Canvas`, so it never touches the terminal.
- `fishbowl/run.go` is the only terminal code. It copies the canvas to [tcell](https://github.com/gdamore/tcell), which sends just the cells that changed.
- `fishbowl/species.go` and `fishbowl/theme.go` hold the art. Sprites are drawn facing right only; the left-facing version is generated.

Tests run the simulation headless. `go test ./fishbowl -update` regenerates the golden frame in `fishbowl/testdata` after an intentional visual change.

## Development

```bash
make help          # see all targets
make build         # build binary
make ci            # build + vet + test-race
make install-local # install from checkout
make relink-local  # reinstall after changes
```

## Releasing

```bash
git tag v0.1.0
git push origin v0.1.0
```

## License

MIT
