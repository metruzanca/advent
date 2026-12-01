# Demo recordings

The GIFs in `docs/gifs/` are generated from the tapes here with
[vhs](https://github.com/charmbracelet/vhs).

| Tape | Output | Shows |
|---|---|---|
| `getting-started.tape` | `docs/gifs/getting-started.gif` | `init`, `new`, `run`, `run --save`, and the saved-answer assertion on rerun |
| `browse.tape` | `docs/gifs/browse.gif` | filtering the catalog, `show`, `similar`, and the interactive picker |

## Regenerate

From the repository root, with `advent` on `PATH`:

```sh
vhs vhs/getting-started.tape
vhs vhs/browse.tape
```

`getting-started.tape` additionally needs the Go toolchain, since it records a
real `advent init go`. Both tapes run against scratch directories in `/tmp`, so
they never touch a project of yours. The tapes delete and recreate those
directories, so a rerun is always clean.

Sizes, themes, and timings are set inside each tape. Keep the width at 1200 and
the font at 16 or smaller: `advent browse` tables are wide, and wider recordings
get scaled down to unreadable text on GitHub. The tapes ask for FiraCode Nerd
Font; vhs falls back to the default mono font when it is not installed, so the
layout stays the same but the glyphs differ.

## How the getting-started demo solves the puzzle

`advent new` scaffolds a file full of `panic("not implemented")`, which would
make `advent run` fail on camera. The tape instead seeds a solved 2015 day 1
from `demo/` in a hidden block, so `advent new` reports `kept` and the rest of
the recording is the real workflow. `demo/2015-01.go.txt` is renamed on copy so
it stays out of the Go module.
