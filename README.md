# randrott

[![CI](https://github.com/pableeee/randrott/actions/workflows/ci.yml/badge.svg)](https://github.com/pableeee/randrott/actions/workflows/ci.yml)

**RANDROTT 1.3, the random level generator for *Rise of the Triad* (Apogee, 1995),
as a native Go program.**

The original is a DOS program whose source was never released. This is a
translation of its machine code, routine by routine, that you can build, read
and change. Given the same parameters, seed and template library it writes the
same level file as the original, **byte for byte**: 128 runs covering 1,663
generated levels compare equal, including the text it prints.

```
$ ./randrott SEED=5 NUMLEVELS=20 NAME=mylevels

RANDROTT 1.3 Copyright (c) 1995 Apogee Software, Ltd.
...
Creating map 20...Done.
```

## What you need

- Go 1.21 or later. No dependencies outside the standard library.
- **`RANDROTT.RTR` from your own copy of the game.** It is the template library
  the generator cuts its rooms from, it ships with the game next to
  `RANDROTT.EXE`, and it is not in this repository. Nothing that belongs to
  the game is.

## Build and run

    go build -o randrott .          # or: make build
    ./randrott SEED=5 NUMLEVELS=20 NAME=mylevels

`RANDROTT.RTR` is looked for in the current folder, then next to the program.
The parameters are the original's:

| Parameter | Values | When omitted |
|---|---|---|
| `TYPE=` | `game` (writes `.RTL`), `comm` (comm-bat, writes `.RTC`) | `game` |
| `MAZEY=` | `low`, `med`, `high`: how many extra openings between rooms | drawn from the seed |
| `STUFF=` | `low`, `med`, `high`: weapons, health, powerups | drawn from the seed |
| `ACTORS=` | `few`, `normal`, `many` (ignored for `comm`) | drawn from the seed |
| `NUMLEVELS=` | 1 to 100 | 10 |
| `NAME=` | output file | first free `RANDnnnn` |
| `SEED=` | integer | the clock |
| `TEMPLATE=` | another template library (`.RTR`) | `RANDROTT.RTR` |
| `DEBUG` | traces every decision | off |
| `CLEAN` | not in the original, see [Leftover bytes](#leftover-bytes) | off |

`TEMPLATE` and `DEBUG` exist in the original but are missing from its help
text. Switches are case-insensitive and may start with `-` or `/`.

Binaries for Linux, macOS and Windows are built by CI for every commit on
`main` and attached to the workflow run as an artifact.

## How a level is made

A map is a 7x7 grid of 16x16-tile rooms. For each level, `generate` in
[`main.go`](main.go) runs these steps in order:

| Step | File |
|---|---|
| Pick a room plan (which cells are rooms, lock regions, entry, exit) and rotate/mirror it | [`layout.go`](layout.go) |
| Place elevator pairs, then give every cell a template block: single, two cells tall, two cells wide | [`rooms.go`](rooms.go) |
| Dig a depth-first maze from the entry room, assign sound zones, open extra walls (`MAZEY`) | [`maze.go`](maze.go) |
| Copy the blocks into the map; pick floor, sky or ceiling, wall height, light, fog, song | [`rooms.go`](rooms.go), [`maze.go`](maze.go) |
| Build what sits between rooms (wall, opening, doorway, door, locked door) and the outer walls | [`walls.go`](walls.go) |
| Flood-fill sound areas | [`areas.go`](areas.go) |
| Place keys, actors (`ACTORS`), player starts, armour, weapons, health, barrels, powerups (`STUFF`) | [`items.go`](items.go) |
| Check the map; discard it and start over if it is broken | [`items.go`](items.go) |
| Compress and write it | [`rtlfile.go`](rtlfile.go) |

Templates mark their spots with placeholder tiles (a pistol where a weapon may
go, an actor where an actor may go), and the generator decides which are used.
The comments at the top of each file describe the template sheets it reads.

Every function carries the address of the routine it was translated from
(`@1240c`), so it can be re-checked against the original at any time.
The code keeps the original's global state on purpose: it is a literal port.

## Verifying against the original

Two layers.

**Unit tests and recorded fixtures** need no game data and run in CI:

    make test                 # go test -tags oracle ./...

They replay 4,000 executions of seven routines of the original, recorded with
[binoracle](https://github.com/pableeee/binoracle) from the original machine
code ([`oracle/fixtures/`](oracle/fixtures/)): the random number generator,
the maze, the checksum and others. With the game at hand, `make oracle` diffs
those routines live against the original over 5,000 fresh cases each.
**[How binoracle was used](docs/binoracle.md)** has the details.

**The whole program** is compared with the original run in DOSBox. This needs
your copy of the game and `dosbox` installed, and stays on your machine:

    make refs  GAME=/path/to/folder/with/RANDROTT.EXE   # runs the original, about 30 s
    make check RTR=/path/to/RANDROTT.RTR                # compares this build
    make check-c RTR=/path/to/RANDROTT.RTR              # compares the C translation

    128 cases identical, 0 differ (1663 levels generated)

`make refs` works on a temporary copy and writes to `ref/`, which is ignored
by git. The cases ([`tests/cases.py`](tests/cases.py)):

- 20 seeds with `MAZEY`, `STUFF` and `ACTORS` omitted, and partial omissions
- all 27 combinations of `MAZEY` x `STUFF` x `ACTORS`
- comm-bat levels
- seeds 0, 2147483647, -5 and 4000000000
- runs of 10, 25, 30 and 100 levels
- four full `DEBUG` traces, compared line by line
- 36 runs on deliberately damaged template libraries
  ([`tests/mutate.py`](tests/mutate.py)): the stock library never produces a
  discarded map, so these are what exercise the retry paths

Each case compares the level file byte for byte and the printed text.

## How it was ported

1. **Reading the binary.** `RANDROTT.EXE` is Watcom C bound to DOS/4GW. The
   program itself is a linear executable inside it.
   [binoracle](https://github.com/pableeee/binoracle) loads that image, and
   [`tools/an.py`](tools/an.py) disassembles it with string references
   annotated.
2. **Pinning the random number generator.** Everything depends on `rand()`, so
   it went first: binoracle ran the original routine in an emulator over 2,000
   seeds and the reimplementation matched on all of them
   ([`oracle/`](oracle/)). binoracle calls single functions and has no DOS file
   I/O, so it was used for this and not for the generator as a whole.
3. **Translating to C.** The generation code was read from the disassembly and
   rewritten in C ([`c/`](c/)). C came first because the original is C: each
   routine could be copied almost literally, with the same integer widths and
   the same truncating division, which leaves few places for a mistake to hide
   while there is still nothing to test against.
4. **References.** The original was run headless in DOSBox with fixed
   parameters and seeds. The first level the C version produced was identical
   to the original's; the comparison then grew to the 128 cases above.
5. **Porting to Go.** With readable source and a byte-exact test, moving from C
   to Go was mechanical. The Go version is the one to use and to modify; the C
   version stays as a second reference.
6. **Back to binoracle.** Six more routines of the original were put under
   binoracle and the Go code diffed against them live. The first run of that
   diff exposed a wrong assumption about the original's room record that
   whole-program output could never have shown.

The binoracle side of this, with the configuration, real output and what it
caught, is written up in **[docs/binoracle.md](docs/binoracle.md)**.

The git history follows the same order.

## Kept from the original on purpose

- **A bug in actor placement.** The kind of an actor spot is read through a
  stale register instead of from the current entry (see `placeActors`). It
  only shows when an actor palette has no path actors or no stationary ones.
- Both `.RTL` and `.RTC` files start with the tag `RTC`.
- A missing `MAZEY`, `STUFF` or `ACTORS` takes a value from the seed, but the
  generator is reseeded before the first level, so the levels' own random
  sequence does not shift.
- <a name="leftover-bytes"></a>**Leftover bytes.** The original never clears
  the unused level headers or the tail of each level name, so its files carry
  stale heap memory: pieces of the template library and 12 bytes of heap
  bookkeeping. The game does not read them. `dosHeapLeftovers` reproduces
  what the original writes under DOSBox so that files compare equal; `CLEAN`
  writes zeros instead.

## Not ported, not verified

Not ported:

- `SHOW` (draws each map on the VGA screen) is accepted and ignored.
- ESC to cancel, and the `APOGEECD` environment variable.
- With `DEBUG`, the original waits for a key after rejecting a map.

Translated from the disassembly but never reached by any test, so unverified:

- two branches of actor placement ("No more placeable actors", "Actor off")
- the "no actor locations" rejection
- the four sanity checks in `checkMap`
- the error exits for malformed template libraries

Also unverified: the 12 heap-bookkeeping bytes were observed under DOSBox
0.74-3 only, and the leftover bytes were only studied for the stock template
library. With another library or on a real DOS machine the original may leave
different garbage there. The levels themselves are not affected.

## Repository layout

    *.go            the Go port
    c/              the C translation it was ported from
    tests/          comparison against the original (needs the game and DOSBox)
    oracle/         binoracle configuration, input generators and recorded fixtures
    oracle_shim.go  the port's side of `binoracle diff` (built with -tags oracle)
    docs/           how binoracle was used
    tools/an.py     disassembler used while reading the original
    .github/        CI: format, vet, tests, and binaries for every commit on main

## License and legal

*Rise of the Triad* and RANDROTT are the work of Apogee Software. This is an
unofficial reimplementation made for interoperability and study; it is not
affiliated with or endorsed by Apogee. It contains none of the game's files
and is of no use without a copy of the game.

The original work in this repository is released under the
[MIT License](LICENSE): the tests, the tools, the binoracle configuration,
generators and shim, the documentation, and the port's code to the extent it
is this project's own contribution. The generator's logic, its messages and
its data tables come from Apogee's program; the MIT License grants no rights
over Apogee's material, and none are claimed here.
