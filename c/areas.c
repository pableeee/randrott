/* RANDROTT port - sound areas. */
#include "randrott.h"

uint8_t *areabuf;                   /* visited flags, one byte per tile  @25c80 */

static int is_area(int w) { return w >= 0x6c && w < 0x97; }

/* tiles sound travels through */
static int is_open(int x, int y)
{
    int w = W[AT(x, y)], s = S[AT(x, y)];
    return is_area(w) || is_masked_wall(x, y) || (w >= 0x112 && w <= 0x115) ||
           (s >= 0x100 && s <= 0x103) || w == 0x66;
}

/* @158b4: renumber the area tiles.  Every connected open region gets its own
 * area code 0x6c, 0x6d, ... (the last code, 0x6c+42, is reused when there are
 * more regions).  The flood fill is an explicit depth-first walk using the
 * shared lists as its stack, and it marks a tile visited before testing it,
 * exactly as the original does.                                              */
void create_sound_areas(void)
{
    dbg("Creating sound areas.\n");
    int area = 0, tile = 0x6c;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++) {
            if (areabuf[AT(x, y)] || !is_open(x, y)) continue;

            int n = 0, cx = x, cy = y, d = 0;
            listx[0] = cx; listy[0] = cy; listz[0] = 0;
            n = 1;
            if (is_area(W[AT(x, y)])) W[AT(x, y)] = (uint16_t)tile;
            areabuf[AT(x, y)] = 1;
            do {
                n--;
                cx = listx[n]; cy = listy[n]; d = listz[n];
                while (d < 4) {
                    int nx = cx + dir_dx[d & 3], ny = cy + dir_dy[d & 3];
                    d++;
                    if (nx < 3 || nx > g_maxx || ny < 4 || ny > g_maxy) continue;
                    if (areabuf[AT(nx, ny)]) continue;
                    areabuf[AT(nx, ny)] = 1;
                    if (!is_open(nx, ny)) continue;
                    if (is_area(W[AT(nx, ny)])) W[AT(nx, ny)] = (uint16_t)tile;
                    listx[n] = cx; listy[n] = cy; listz[n] = d;
                    n++;
                    cx = nx; cy = ny; d = 0;
                }
            } while (n > 0);
            if (area < 42) { tile++; area++; }
        }
    g_numareas = area;
}
