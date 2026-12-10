"""chance(pct): true with probability pct%."""
def cases(rng, n):
    for i in range(n):
        yield {"seed": rng.randrange(1 << 32),
               "pct": [0, 1, 4, 15, 50, 80, 99, 100, 101][i % 9] if i < 90 else rng.randint(0, 100)}

def apply(mem, case):
    mem.set("seed", case["seed"])
