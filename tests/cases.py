#!/usr/bin/env python3
"""Print the reference cases, one per line: NAME ARGS...
NAME is the output base name (max 8 chars, DOS)."""
import itertools
cases = []
def add(args):
    cases.append(("C%03d" % (len(cases) + 1), args))

# options omitted: MAZEY/STUFF/ACTORS come from the seed
for seed in range(1, 21):
    add("SEED=%d NUMLEVELS=2" % seed)
# only some omitted
add("SEED=7 NUMLEVELS=2 MAZEY=low")
add("SEED=7 NUMLEVELS=2 STUFF=high")
add("SEED=7 NUMLEVELS=2 ACTORS=many")
add("SEED=7 NUMLEVELS=2 MAZEY=high ACTORS=few")
# every MAZEY x STUFF x ACTORS, game
for i, (m, s, a) in enumerate(itertools.product(("low", "med", "high"), ("low", "med", "high"), ("few", "normal", "many"))):
    add("TYPE=game SEED=%d NUMLEVELS=2 MAZEY=%s STUFF=%s ACTORS=%s" % (100 + i, m, s, a))
# comm-bat
for seed in (1, 2, 3, 4, 5):
    add("TYPE=comm SEED=%d NUMLEVELS=2" % seed)
for i, (m, s) in enumerate(itertools.product(("low", "med", "high"), ("low", "med", "high"))):
    add("TYPE=comm SEED=%d NUMLEVELS=2 MAZEY=%s STUFF=%s" % (200 + i, m, s))
add("type=comm seed=31 numlevels=3 actors=many")
# seed edge values, lower case, switch prefixes
add("SEED=0 NUMLEVELS=2")
add("SEED=2147483647 NUMLEVELS=2")
add("SEED=-5 NUMLEVELS=2")
add("SEED=4000000000 NUMLEVELS=2")
add("seed=12345 numlevels=3 type=game mazey=med stuff=med actors=normal")
add("-SEED=77 /NUMLEVELS=1 -MAZEY=low")
# default NUMLEVELS (10) and longer runs
add("SEED=42")
add("SEED=1995 NUMLEVELS=25 MAZEY=med STUFF=med ACTORS=normal")
add("SEED=5 NUMLEVELS=100")
add("TYPE=comm SEED=6 NUMLEVELS=30")
# DEBUG makes the original print a trace of its decisions; comparing it checks
# the internals, not just the result
add("SEED=3 NUMLEVELS=2 DEBUG")
add("SEED=11 NUMLEVELS=2 MAZEY=low STUFF=high ACTORS=many DEBUG")
add("TYPE=comm SEED=8 NUMLEVELS=2 DEBUG")
add("SEED=900 NUMLEVELS=3 MAZEY=high STUFF=low ACTORS=few DEBUG")
# bulk: 100 levels per run, options cycling
lmh = ("low", "med", "high"); fnm = ("few", "normal", "many")
for i in range(12):
    t = "comm" if i % 4 == 3 else "game"
    add("TYPE=%s SEED=%d NUMLEVELS=100 MAZEY=%s STUFF=%s ACTORS=%s"
        % (t, 1000 + 37 * i, lmh[i % 3], lmh[(i // 3) % 3], fnm[(i + 1) % 3]))
# damaged template libraries (tests/mutate.py): maps get discarded and retried
for m in "ABC":
    for seed in range(1, 7):
        for t in ("game", "comm"):
            add("TYPE=%s SEED=%d NUMLEVELS=4 TEMPLATE=MUT%s" % (t, seed, m))
for name, args in cases:
    print(name, args)
