/* RANDROTT port - start of a new map: blank planes and the 7x7 room plan. */
#include "randrott.h"
#include <stdlib.h>
#include <string.h>

/* @150cc: pick a room plan.
 * Plans live in the RTR maps from slot 50 on ("ROTT Random n").  Such a map
 * is a sheet of 8x8-tile cells; a cell whose top-left wall tile is 0x48
 * holds a plan in the 7x7 tiles at (+1,+1):
 *   wall plane   0 = no room here (solid), anything else = room
 *   sprite plane lock region of the room (0, or key sprite 0x1d..0x20)
 *   info plane   10 = entry room, 13 = exit room
 * The plan is then randomly transposed and mirrored.                        */
static void plan_layout(void)
{
    uint16_t a[3][7][7], t[3][7][7];
    memset(a, 0, sizeof a);

    int first = rr_rand() % g_nlayouts, cur = first, count;
    const uint16_t *p;
    do {
        p = tpl[cur + 50].p[0];
        count = 0;
        for (int cx = 0; cx < 16; cx++)
            for (int cy = 0; cy < 16; cy++)
                if (p[AT(cx * 8, cy * 8)] == 0x48) count++;
        if (count == 0) {
            if (++cur >= g_nlayouts) cur = 0;
            if (cur == first) {
                printf("\n\nNo map templates found.\n");
                exit(1);
            }
        }
    } while (count == 0);

    int pick = rr_rand() % count, seen = 0, found = 0;
    g_plan_x = g_plan_y = 1;
    for (int cx = 0; cx < 16 && !found; cx++)
        for (int cy = 0; cy < 16; cy++) {
            if (p[AT(cx * 8, cy * 8)] != 0x48) continue;
            if (seen == pick) {
                g_plan_x = cx * 8 + 1;
                g_plan_y = cy * 8 + 1;
                found = 1;
                break;
            }
            seen++;
        }
    cur += 50;
    dbg("Using map at %d,%d on template %d.\n", g_plan_x, g_plan_y, cur);

    for (int k = 0; k < 3; k++)
        for (int x = 0; x < 7; x++)
            for (int y = 0; y < 7; y++)
                a[k][x][y] = tpl[cur].p[k][AT(g_plan_x + x, g_plan_y + y)];

    if (rnd(100) + 1 <= 50) {
        dbg("Rotate 90 degrees.\n");
        memcpy(t, a, sizeof a);
        for (int k = 0; k < 3; k++)
            for (int x = 0; x < 7; x++)
                for (int y = 0; y < 7; y++) a[k][x][y] = t[k][y][x];
    }
    if (rnd(100) + 1 <= 50) {
        dbg("Flip horizontal.\n");
        memcpy(t, a, sizeof a);
        for (int k = 0; k < 3; k++)
            for (int x = 0; x < 7; x++)
                for (int y = 0; y < 7; y++) a[k][x][y] = t[k][6 - x][y];
    }
    if (rnd(100) + 1 <= 50) {
        dbg("Flip vertical.\n");
        memcpy(t, a, sizeof a);
        for (int k = 0; k < 3; k++)
            for (int x = 0; x < 7; x++)
                for (int y = 0; y < 7; y++) a[k][x][y] = t[k][x][6 - y];
    }

    g_free_rooms = g_gw * g_gh;
    for (int x = 0; x < 7; x++)
        for (int y = 0; y < 7; y++) {
            struct room *r = &rooms[x][y];
            r->region = a[1][x][y];
            if (a[0][x][y] == 0) {
                r->zone = -(x + 0x40 + 8 * y);
                r->type = 0x80;
                g_free_rooms--;
            }
            if (a[2][x][y] == 10) {
                dbg("Found start room at %d,%d.\n", x, y);
                g_entry_x = x; g_entry_y = y;
            }
            if (a[2][x][y] == 13) {
                dbg("Found exit room at %d,%d.\n", x, y);
                g_exit_x = x; g_exit_y = y;
            }
        }
}

/* @14f60: w,h in tiles (always 112x112 -> a 7x7 grid) */
void init_map(int w, int h)
{
    alloc_planes();
    for (int i = 0; i < MAPCELLS; i++) { W[i] = 1; S[i] = 0; I[i] = 0; }
    g_gw = w / 16;
    g_gh = h / 16;
    g_maxx = g_gw * 16 + 2;
    g_maxy = g_gh * 16 + 3;
    for (int x = 0; x < 8; x++)
        for (int y = 0; y < 8; y++) {
            struct room *r = &rooms[x][y];
            int region = r->region;        /* the original does not reset this field */
            memset(r, 0, sizeof *r);
            r->region = region;
            r->zone = -1;
        }
    plan_layout();
    memset(areabuf, 0, 0x4000);
    g_outdoor = 0;
    g_numareas = 0;
    for (int k = 0; k < 4; k++) lock_door_placed[k] = lock_used_b[k] = 0;
}
