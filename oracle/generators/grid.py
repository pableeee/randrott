"""count_inner_walls(): a 7x7 grid where some cells hold no room (type 0x80)
and rooms have random open sides. `types` and `doors` are 8x8, indexed [gx][gy]."""
TYPE, EXPLORED, ZONE, DOORS, REGION = 3, 5, 8, 9, 10     # word index inside a room

def blank():
    return [[[0] * 12 for _ in range(8)] for _ in range(8)]

def random_types(rng):
    hole = rng.choice([0.0, 0.1, 0.3, 0.6])
    return [[0x80 if rng.random() < hole else rng.choice([1, 1, 2, 3, 4]) for _ in range(8)] for _ in range(8)]

def cases(rng, n):
    for _ in range(n):
        yield {"types": random_types(rng),
               "doors": [[rng.randrange(16) for _ in range(8)] for _ in range(8)]}

def apply(mem, case):
    rooms = blank()
    for gx in range(8):
        for gy in range(8):
            rooms[gx][gy][TYPE] = case["types"][gx][gy]
            rooms[gx][gy][DOORS] = case["doors"][gx][gy]
    mem.set("rooms", rooms)
    mem.set("grid_w", 7); mem.set("grid_h", 7)
