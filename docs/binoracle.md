# How binoracle was used in this port

[binoracle](https://github.com/pableeee/binoracle) does differential testing
for binaries you have no source for: it loads the original machine code into
an emulator, calls one routine with inputs you control, and reads back what
the routine did. The original binary is the specification, so you execute it.

RANDROTT was ported with two kinds of evidence, and they cover different
ground:

| | What it runs | What it proves |
|---|---|---|
| **Whole program** (`tests/`, DOSBox) | `RANDROTT.EXE` start to finish | The level files are byte-identical for the parameters and seeds tried |
| **Single routines** (`oracle/`, binoracle) | One function of the original, thousands of inputs | That function behaves like its Go replacement over its input domain, including inputs a whole run rarely produces |

The whole-program comparison says *that* something differs. binoracle says
*where*, in a function small enough to read. This page is about the second
kind.

## Where it sits in the story

1. **Before any code was written**, binoracle loaded the program image and its
   loader fed the disassembler used to read it ([`tools/an.py`](../tools/an.py)).
2. **The random number generator came first.** Every decision the generator
   makes goes through `rand()`, so a wrong multiplier or shift would have made
   everything after it unverifiable. binoracle swept the original `rand()` over
   2,000 seeds; the reimplementation matched all of them. That result was in
   hand before the first room-placement routine was translated.
3. **The generator itself** was translated from the disassembly and checked
   with whole-program references, because binoracle has no DOS file I/O and
   RANDROTT reads its template library from disk.
4. **After the Go port passed**, six more routines of the original were put
   under binoracle and the Go code was diffed against them live, 5,000 cases
   each. That is what `make oracle` runs today.

Honest scope: seven routines are under binoracle, out of a few dozen. They are
the ones that are pure or that work on state small enough to describe. The
rest are covered by the whole-program comparison only.

## Setup

binoracle works on the program image, not on the DOS executable you launch.
`RANDROTT.EXE` is a DOS/4GW stub followed by the real program (a linear
executable); cut it out once:

    tail -c +$((0x26654 + 1)) RANDROTT.EXE > oracle/RANDROTT_LE.EXE

    sha256: 06d3b7029c35eb7080f1d1603ac62c23a71f6646558a222ff9f2567f72bfc027

That file is game data. It is ignored by git and is not in this repository;
everything below that needs it runs on your machine only.

    git clone https://github.com/pableeee/binoracle
    cd binoracle && python3 -m venv .venv && .venv/bin/pip install -e .

## 1. The facts: `oracle.toml`

[`oracle/oracle.toml`](../oracle/oracle.toml) says what the binary is, where
state lives and where each function starts. Nothing in it is code:

```toml
[target]
image  = "RANDROTT_LE.EXE"
loader = "le"                        # DOS/4GW linear executable
arch   = "x86-32"

[words]
seed    = "lin:0x22904:u32"          # state of the C runtime's rand()
grid_w  = "lin:0x25cdc:u32"
rooms   = "lin:0x232ec:i32[8][8][12]"   # the room grid, 12 words per room

[fn.rnd]                             # rand() % n
addr = "0x14684"
call = "watcall32"                   # Watcom register convention
generator = "generators/rnd.py"
args = ["n"]
in  = ["seed", "n"]
out = ["ax:i32", "seed"]
```

Two commands helped get these facts right instead of assuming them.

`binoracle disas` shows a function and what it calls:

```
$ binoracle disas rnd
rnd  (FUN_0000_14684)
  1 block(s), 11 instruction(s). '>' marks a block leader.
  calls: FUN_0000_6ae5

  > 0000:14684  push ebx
    0000:14685  push edx
    0000:14686  mov ebx, eax
    0000:14688  call 0x16ae5
    0000:1468d  mov edx, eax
    0000:1468f  sar edx, 0x1f
    0000:14692  idiv ebx
    0000:14694  mov eax, edx
    ...
```

`binoracle abi` determines the calling convention from the code rather than
from a guess. A wrong convention does not crash: the callee reads whatever was
in the register and returns a plausible number.

```
$ binoracle abi rnd -n 50
rnd — 50 case(s), 1/1 blocks reached
  register arguments (read before written): eax
  saved and restored (not arguments): ebx, edx

  declared: watcall32
  evidence: watcall32
```

## 2. The domain knowledge: generators

A generator is a small Python module that knows what a plausible input looks
like. This is the one thing no tool can know. For the maze routine
([`oracle/generators/maze.py`](../oracle/generators/maze.py)) that means a 7x7
grid with holes, lock regions drawn from the values the program uses, and a
start cell that actually holds a room:

```python
def cases(rng, n):
    for _ in range(n):
        types = random_types(rng)
        locks = rng.choice([[0], [0, 0x1d], [0, 0x1d, 0x1e], [0, 0x1d, 0x1e, 0x1f, 0x20]])
        regions = [[rng.choice(locks) for _ in range(8)] for _ in range(8)]
        gx, gy = rng.randrange(7), rng.randrange(7)
        types[gx][gy] = 1
        yield {"seed": rng.randrange(1 << 32), "gx": gx, "gy": gy,
               "types": types, "regions": regions}
```

`apply` then writes the case into the emulator's memory by name
(`mem.set("rooms", rooms)`), never by address.

`binoracle cov` reports whether the cases reach the whole function, which is
the check that the generator is not quietly skipping a branch:

```
$ binoracle cov make_maze -n 2000
make_maze (FUN_0000_1414c) — 2000 cases
  blocks:       20/20 (100%)
  instructions: 111/111 (100%)

Every discovered block was reached.
```

All four non-trivial routines here (`make_maze`, `count_inner_walls`,
`pick_template`, `crc16`) are at 100% of blocks.

## 3. The port's side: a shim

`binoracle diff` runs the original and the port side by side. The port's half
is a shim: a process that reads a case as a JSON line, runs the reimplemented
function and answers with the resulting state.

Here it is [`oracle_shim.go`](../oracle_shim.go), about 170 lines, compiled
only with `-tags oracle` so the normal binary does not carry it. It lives in
the same package as the generator, so it calls the real, unexported functions:

```go
"make_maze": func(c shimCase) map[string]any {
    resetGrid(-1)
    types, regions := c.grid("types"), c.grid("regions")
    for gx := range rooms {
        for gy := range rooms[gx] {
            rooms[gx][gy].typ, rooms[gx][gy].region = types[gx][gy], regions[gx][gy]
        }
    }
    rrSrand(uint32(c.num("seed")))
    makeMaze(c.num("gx"), c.num("gy"))
    return map[string]any{"seed": randState, "rooms": roomWords()}
},
```

## 4. Diff against the original

```
$ make oracle
rand               5000/5000 cases match
rnd                5000/5000 cases match
chance             5000/5000 cases match
crc16              5000/5000 cases match
pick_template      5000/5000 cases match
count_inner_walls  5000/5000 cases match
make_maze          5000/5000 cases match
```

For `make_maze` each case compares the RNG state after the call and all 768
words of the room grid: which rooms were visited and which sides were opened,
for a recursive routine that draws from the RNG at every step.

| Routine | Original | What it does | Compared |
|---|---|---|---|
| `rand` | `0x16ae5` | C runtime `rand()` | return value, seed |
| `rnd` | `0x14684` | `rand() % n` | return value, seed |
| `chance` | `0x1469c` | `rand() % 100 + 1 <= pct` | return value, seed |
| `crc16` | `0x1691c` | checksum stored in each level header (table-driven in the original, bitwise in Go) | return value |
| `pick_template` | `0x149ac` | entry and exit rooms use their own template sheets | return value |
| `count_inner_walls` | `0x13eb4` | closed sides between two real rooms | return value |
| `make_maze` | `0x1414c` | recursive depth-first maze over the room grid | seed, whole grid |

### What a failure looks like

To see it catch something, the maze condition "dig only towards a room whose
lock region is not lower than ours" was changed in the Go code from `<=` to
`<`, a one-character slip, and the diff run again. This is the real output,
long lines cut:

```
$ binoracle diff make_maze -n 500 --shim '../randrott-oracle oracle-shim' --stop-after 1 --shrink
case #0:
  seed: oracle=881064537 port=2208964256
  rooms: oracle=[0, 0, 0, 3, 0, 0, 0, 0, -1, 0, 30, 0, 0, 0, 0, 1, ...
  in: {'seed': 4199717795, 'gx': 3, 'gy': 0, 'types': [[3, 1, 1, 1, 1, 128, 1, 128], ...
0/1 cases match — 1 divergent
divergences by column:
  rooms: 1/1
  seed: 1/1

shrinking the first divergence...
minimized in 2 round(s), 7 evaluations:
  * seed: 4199717795 -> 0
  * gx: 3 -> 2
    gy: 0
    ...
```

Caught on the first case. The change was reverted.

### What it caught for real

The first live run of the two grid routines did not match:

```
count_inner_walls    ax: 4997/5000
make_maze            seed: 3329/5000
```

The port was right; the test setup was wrong. The room record had been
written down with its fields in the right order but without an unused word in
the middle, so the generator was writing "lock region" where the original
keeps "open sides". The Go code never depended on that layout, which is why
1,663 whole-program levels matched while the description of the original's
memory was off by four bytes. The diff output showed it directly: door bits
appearing in the column declared as the region.

It is a fair example of what the tool is for. Whole-program output cannot tell
you that your model of the original's data is wrong, only that the bytes at
the end agree. Calling the original's own code against your description does.
`oracle.toml`, the comment on the `room` type and the C header now carry the
layout the binary actually uses.

## 5. Fixtures for CI

The live diff needs the game. CI does not have it, so the same sweeps are also
recorded as fixtures:

    make fixtures        # binoracle emit ... --format jsonl > oracle/fixtures/<fn>.jsonl

Each line is one case: the inputs, and what the original did with them.

```json
{"in":{"seed":1,"n":2},"out":{"ax":0,"seed":1103527590}}
```

[`oracle_shim_test.go`](../oracle_shim_test.go) replays every fixture through
the Go functions, so `go test -tags oracle ./...` checks the port against
4,000 recorded executions of the original with no game data present. Sweeps
are deterministic: re-recording produces the same files byte for byte.

## Summary of commands

| Command | Used here for |
|---|---|
| `binoracle disas <fn>` | reading a routine and its callees |
| `binoracle abi <fn>` | confirming the Watcom register convention |
| `binoracle run <fn>` | a first sweep while writing the generator |
| `binoracle cov <fn>` | checking the cases reach every block |
| `binoracle emit <fn> --format jsonl` | recording fixtures for CI |
| `binoracle diff <fn> --shim CMD [--shrink]` | live comparison with the Go port |

## What it was not used for

- **Anything that reads the template library.** Room selection, wall building,
  item placement and the file writer work on the planes loaded from
  `RANDROTT.RTR` through pointers set up at run time. Those would need the
  library mapped into the emulator's memory first; that was not done.
- **The whole program.** binoracle has no DOS file I/O by design. That is what
  DOSBox and `tests/` are for.
