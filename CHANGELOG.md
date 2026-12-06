# Changelog

## v0.2.0 - 2026-12-06

A new engine. The tank no longer flickers or twitches, the animals behave like
themselves, and your repository's pull requests can swim in it.

### Added

- Behaviours per species: fish cruise and bob, jellyfish and octopuses pulse
  upward and sink, crabs and starfish keep to the sand, seahorses hover from
  one strand of seaweed to the next, and the whale spouts.
- Feeding: press `f` or space to drop fish food, and everything nearby goes
  for it. Food also falls on its own now and then.
- Sharks: press `s` to send one through and watch the fish scatter. One also
  passes by on its own occasionally.
- A treasure chest that opens and releases bubbles, and vents on the floor
  that release bubble streams.
- Painted water: a colour gradient that follows your local time through dawn,
  day, dusk and night, with slow shafts of light on truecolor terminals.
- Pull requests as fish: with `--repo`, each open pull request (up to 12)
  swims around wearing its number, coloured by its check and review state. A
  signpost on the floor shows the repository's stars and forks.
- `--seed` replays the same tank.
- `--no-color` draws characters only. The `NO_COLOR` environment variable
  does the same.
- `hjkl` steer in swim mode, alongside the arrow keys.

### Changed

- Rendering only sends the cells that changed, on the alternate screen, so
  the tank no longer flickers and your terminal contents come back on exit.
- `--fps` defaults to 30 (was 10) and no longer changes how fast anything
  swims.
- `--fish` counts solo fish. Schools are added on top, one for every six
  fish, up to four.
- Swim mode: pressing an arrow key takes control of a fish. Left and right
  set its heading, up and down change its depth, and tapping the way it is
  already going gives a burst of speed. `i` still takes and releases control.
- Minnow schools move as a loose group that follows a leader, replacing the
  fixed V formation.
- Distant fish fade into the water and pass behind the scenery; near fish
  pass in front. Fish bodies are opaque.
- Stars and forks are shown on a signpost, with a few markers on the sand,
  replacing the scattered star and trident glyphs.
- The `--repo` lookup no longer delays startup.
- The floor is rebuilt when the terminal is resized.
- Some seasonal glyphs that could render two cells wide were replaced with
  single-width ones. The Halloween skull-fish is now a bonefish.

### Fixed

- The tank was almost entirely minnow schools: only three solo fish spawned
  whatever the terminal size.
- Schooling fish twitched between rows from frame to frame.
- The castle, anchor and corals were drawn upside down, and the floor line,
  seaweed and decorations were drawn over them.
- The player's fish reversed direction and changed depth at random.
- Star and fork counts of 10,000 or more were shown as garbage.
- A lone Esc did not exit until another key was pressed, and Ctrl+arrow keys
  exited.
- Very narrow terminals (under about 13 columns) could crash on startup.
- Left-facing swordfish, narwhal and penguin sprites did not match their
  right-facing ones.

## v0.1.0 - 2026-03-25

Initial release: swimming fish, bubbles, seaweed, a treasure chest and castle,
minnow schools, swim mode, seasonal themes, time-of-day surface patterns, and
repository stats as decorations.
