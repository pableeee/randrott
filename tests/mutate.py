#!/usr/bin/env python3
"""Make a deliberately damaged copy of a template library, to drive the
generator into its "discard this map and try again" paths.
    mutate.py RANDROTT.RTR OUT.RTR A|B|C
A: 60% of the room blocks lose their actor spots, health and key markers
B: half of the exit blocks lose the exit, a third of the entry blocks the start
C: almost no comm-bat starts; most stationary actor spots become path spots
"""
import random, struct, sys

HDR = struct.Struct('<4I3I3I24s')   # used, CRC, RLEW tag, specials, start[3], length[3], name

def expand(data, tag, n=128 * 128):
    src = struct.unpack('<%dH' % (len(data) // 2), data); out = []; i = 0
    while len(out) < n:
        v = src[i]; i += 1
        if v != tag: out.append(v)
        else: out += [src[i + 1]] * src[i]; i += 2
    return out[:n]

def compress(words, tag):
    out = []; i = 0
    while i < len(words):
        v = words[i]; j = i
        while j < len(words) and words[j] == v: j += 1
        n = j - i
        out += [tag, n, v] if n > 3 or v == tag else [v] * n
        i = j
    return struct.pack('<%dH' % len(out), *out)

src, dst, mode = sys.argv[1:4]
d = open(src, 'rb').read()
hdrs = [list(HDR.unpack_from(d, 8 + 64 * n)) for n in range(100)]
planes = {n: [expand(d[h[4 + p]:h[4 + p] + h[7 + p]], h[2]) for p in range(3)]
          for n, h in enumerate(hdrs) if h[0]}
rng = random.Random(7)
cells = lambda bx, by: [y * 128 + x for y in range(by * 16, by * 16 + 16) for x in range(bx * 16, bx * 16 + 16)]
blocks = [(bx, by) for by in range(8) for bx in range(8)]
if mode == 'A':
    for n in (4, 5, 6, 7):
        for bx, by in blocks:
            if rng.random() < 0.6:
                for i in cells(bx, by):
                    s = planes[n][1][i]
                    if 0x6c <= s <= 0x77 or s == 0x24 or 0x1d <= s <= 0x20: planes[n][1][i] = 0
elif mode == 'B':
    for bx, by in blocks:
        kill_exit = rng.random() < 0.5; kill_start = rng.random() < 0.33
        for i in cells(bx, by):
            if kill_exit and planes[2][1][i] == 0x6b: planes[2][1][i] = 0
            if kill_start and 0x13 <= planes[1][1][i] <= 0x16: planes[1][1][i] = 0
elif mode == 'C':
    for n in (4, 5, 6, 7):
        for i, s in enumerate(planes[n][1]):
            if 0x112 <= s <= 0x115 and rng.random() < 0.97: planes[n][1][i] = 0
            if 0x6c <= s <= 0x6f and rng.random() < 0.8: planes[n][1][i] = 0x70 + (s - 0x6c)
body = b''; table = bytearray(6400)
for n, h in enumerate(hdrs):
    if not h[0]: continue
    for p in range(3):
        c = compress(planes[n][p], h[2])
        h[4 + p] = 8 + 6400 + len(body); h[7 + p] = len(c); body += c
    HDR.pack_into(table, 64 * n, *h)
open(dst, 'wb').write(d[:8] + bytes(table) + body)
