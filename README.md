# gh-fishbowl 🐟

A peaceful ASCII fishbowl screensaver for your terminal.

Watch fish swim, bubbles rise, and seaweed sway — right in your terminal.

```
   °    o        °
        ><>            °
   ><))°>                <°((<>
             °
          <><       ><))°>
   ° o
   ~/~  |  ~/~   *  ~/~  |  ~/~
   ─═──·──═─────♦──═──────═────
```

## Install

```bash
gh extension install maxbeizer/gh-fishbowl
```

## Usage

```bash
gh fishbowl
```

Press **any key** or **Ctrl+C** to exit.

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--fps` | `10` | Animation frames per second |
| `--fish` | auto | Number of fish (auto-scales to terminal size) |
| `--no-bubbles` | `false` | Disable rising bubbles |
| `--no-seaweed` | `false` | Disable seaweed and bottom decorations |

## What's swimming

- **10 fish species** — minnows, angelfish, pufferfish, whales, jellyfish, crabs, squid, and more
- **Bubbles** — rising with gentle lateral drift
- **Seaweed** — swaying at the bottom with starfish and shell decorations
- **Sandy floor** — a procedurally generated bottom border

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
