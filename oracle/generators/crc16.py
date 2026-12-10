"""crc16(ptr, len) over a buffer of up to 256 bytes."""
BUF = 0x23eec          # where oracle.toml declares `buf`

def cases(rng, n):
    yield {"ptr": BUF, "data": list(b"123456789") + [0] * 247, "len": 9}   # the CRC-16/ARC check string
    yield {"ptr": BUF, "data": [0] * 256, "len": 0}
    for _ in range(n - 2):
        ln = rng.choice([1, 2, 3, 16, 255, 256, rng.randint(0, 256)])
        yield {"ptr": BUF, "data": [rng.randrange(256) for _ in range(256)], "len": ln}

def apply(mem, case):
    mem.set("buf", case["data"])
