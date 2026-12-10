HARD = [0, 1, 5, 12345, 0x7fffffff, 0x80000000, 0xffffffff]
def cases(rng, n):
    for i in range(n):
        yield {"seed": HARD[i] if i < len(HARD) else rng.randrange(1 << 32)}
