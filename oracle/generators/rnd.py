"""rnd(n) = rand() % n. n is never 0 or negative in the program."""
SEEDS = [0, 1, 5, 12345, 0x7fffffff, 0x80000000, 0xffffffff]
NS = [1, 2, 3, 4, 5, 8, 16, 19, 24, 32, 100, 0x7fff, 0x8000, 0x7fffffff]

def cases(rng, n):
    for i in range(n):
        yield {"seed": SEEDS[i] if i < len(SEEDS) else rng.randrange(1 << 32),
               "n": NS[i % len(NS)] if i < 4 * len(NS) else rng.randint(1, 200)}

def apply(mem, case):
    mem.set("seed", case["seed"])
