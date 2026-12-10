"""pick_template(t, gx, gy, w, h): which template sheet a room of w x h cells
at (gx, gy) uses. Game maps send the entry cell to sheet 1 and the exit cell
to sheet 2; comm-bat maps never do."""
def cases(rng, n):
    for _ in range(n):
        w, h = rng.choice([(1, 1), (1, 1), (2, 1), (1, 2)])
        c = {"type": rng.choice([0, 1, 1, 1]),
             "entry_x": rng.randrange(7), "entry_y": rng.randrange(7),
             "exit_x": rng.randrange(7), "exit_y": rng.randrange(7),
             "t": rng.randint(4, 7), "gx": rng.randrange(8 - w), "gy": rng.randrange(8 - h),
             "w": w, "h": h}
        # steer half of the cases onto the entry or the exit, either end of the room
        roll = rng.random()
        if roll < 0.25:
            c["entry_x"], c["entry_y"] = c["gx"] + rng.choice([0, w - 1]), c["gy"] + rng.choice([0, h - 1])
        elif roll < 0.5:
            c["exit_x"], c["exit_y"] = c["gx"] + rng.choice([0, w - 1]), c["gy"] + rng.choice([0, h - 1])
        yield c

def apply(mem, case):
    for k in ("type", "entry_x", "entry_y", "exit_x", "exit_y"):
        mem.set(k, case[k])
