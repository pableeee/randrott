"""make_maze(gx, gy): the recursive depth-first maze, started from a cell that
holds a room, on a 7x7 grid with holes and lock regions (0, or 0x1d..0x20).
A passage is only dug towards a room whose region is not lower than ours."""
import os, sys
sys.path.insert(0, os.path.dirname(__file__))
from grid import blank, random_types, TYPE, REGION, ZONE

def cases(rng, n):
    for _ in range(n):
        types = random_types(rng)
        locks = rng.choice([[0], [0, 0x1d], [0, 0x1d, 0x1e], [0, 0x1d, 0x1e, 0x1f, 0x20]])
        regions = [[rng.choice(locks) for _ in range(8)] for _ in range(8)]
        gx, gy = rng.randrange(7), rng.randrange(7)
        types[gx][gy] = 1
        yield {"seed": rng.randrange(1 << 32), "gx": gx, "gy": gy, "types": types, "regions": regions}

def apply(mem, case):
    rooms = blank()
    for gx in range(8):
        for gy in range(8):
            rooms[gx][gy][TYPE] = case["types"][gx][gy]
            rooms[gx][gy][REGION] = case["regions"][gx][gy]
            rooms[gx][gy][ZONE] = -1
    mem.set("rooms", rooms)
    mem.set("grid_w", 7); mem.set("grid_h", 7)
    mem.set("seed", case["seed"])
