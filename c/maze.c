/* RANDROTT port - the room grid: maze, sound zones, extra openings, and the
 * map-wide settings stored in the first tiles of each plane.                */
#include "randrott.h"

/* direction d: 0 = up, 1 = right, 2 = down, 3 = left   @10010 @10020 */
const int dir_dx[4] = { 0, 1, 0, -1 };
const int dir_dy[4] = { -1, 0, 1, 0 };
/* percentage of the remaining inner walls that get opened, by MAZEY  @10030 */
static const int mazey_pct[3] = { 60, 40, 20 };

static int in_grid(int gx, int gy)
{
    return gx >= 0 && gx < g_gw && gy >= 0 && gy < g_gh;
}

/* @1414c: depth-first maze.  A passage is only dug towards a room whose
 * lock region is not lower than ours, so locked regions hang off the maze.  */
void make_maze(int gx, int gy)
{
    struct room *r = &rooms[gx][gy];
    r->explored = 1;
    int d0 = rr_rand() % 4, d = d0;
    do {
        int nx = gx + dir_dx[d], ny = gy + dir_dy[d];
        if (in_grid(nx, ny)) {
            struct room *nb = &rooms[nx][ny];
            if (!nb->explored && nb->type != 0x80 && r->region <= nb->region) {
                r->doors  |= 1 << d;
                nb->doors |= 1 << ((d + 2) & 3);
                make_maze(nx, ny);
            }
        }
        d = (d + 1) & 3;
    } while (d != d0);
}

/* @13fe8: flood the grid assigning sound-zone numbers; a zone is closed
 * after a random 1..5 rooms (big rooms count 3).                            */
void make_sound_zones(int gx, int gy)
{
    struct room *r = &rooms[gx][gy];
    r->zone = g_zone;
    if (r->type == 3 || r->type == 4) g_zone_left -= 3;
    else                              g_zone_left--;
    if (g_zone_left <= 0) {
        if (g_zone < 42) g_zone++;
        g_zone_left = rr_rand() % 5 + 1;
    }
    int d0 = rr_rand() % 4, d = d0;
    do {
        int nx = gx + dir_dx[d], ny = gy + dir_dy[d];
        if (in_grid(nx, ny) && rooms[nx][ny].zone == -1) make_sound_zones(nx, ny);
        d = (d + 1) & 3;
    } while (d != d0);
    if (g_zone < 42) g_zone++;
    g_zone_left = rr_rand() % 5 + 1;
}

/* @13eb4: closed sides between two real rooms (each counted from both rooms) */
static int count_inner_walls(void)
{
    int n = 0;
    for (int gy = 0; gy < g_gh; gy++)
        for (int gx = 0; gx < g_gw; gx++) {
            if (rooms[gx][gy].type == 0x80) continue;
            for (int d = 0; d < 4; d++) {
                int nx = gx + dir_dx[d], ny = gy + dir_dy[d];
                if (in_grid(nx, ny) && !(rooms[gx][gy].doors & (1 << d)) &&
                    rooms[nx][ny].type != 0x80)
                    n++;
            }
        }
    return n;
}

/* @13d38: open random extra walls so the maze has loops */
void remove_walls(void)
{
    int target = mazey_pct[g_mazey] * (count_inner_walls() / 2) / 100;
    int removed = 0;
    while (removed < target) {
        int gx = rr_rand() % g_gw;
        int gy = rr_rand() % g_gh;
        int d  = rr_rand() % 4;
        int nx = gx + dir_dx[d], ny = gy + dir_dy[d];
        if (!in_grid(nx, ny)) continue;
        struct room *r = &rooms[gx][gy], *nb = &rooms[nx][ny];
        if ((r->doors & (1 << d)) || r->type == 0x80 || nb->type == 0x80) continue;
        r->doors  |= 1 << d;
        nb->doors |= 1 << ((d + 2) & 3);
        removed += 2;
    }
}

/* @13a2c: floor, wall height, sky/ceiling, fog, light and song.  ROTT keeps
 * these in the top-left tiles of the planes.                                */
void pick_map_settings(void)
{
    int r;
    W[0] = (uint16_t)(rnd(16) + 0xb4);                       /* floor */
    if (rnd(100) + 1 <= 4) {
        r = rr_rand() % 8 + 1;
        S[0] = (uint16_t)(r + 0x1c1);
        g_wallheight = r + 8;
        dbg("High walls selected.  WallHeight = %d\n", g_wallheight);
    } else {
        r = rr_rand() % 8 + 1;
        if (r < 3) r = 3;
        g_wallheight = r;
        S[0] = (uint16_t)(r + 0x59);
        dbg("Normal walls selected.  WallHeight = %d\n", g_wallheight);
    }
    if (rnd(100) + 1 <= 50) {
        r = rr_rand() % 5;
        W[1] = (uint16_t)(r + 0xea);
        dbg("Sky %d selected.\n", r);
        S[1] = 0x61;
        g_outdoor = 1;
    } else {
        r = rr_rand() % 16;
        W[1] = (uint16_t)(r + 0xc6);
        g_outdoor = 0;
        dbg("Ceiling %d selected.\n", r);
    }
    if (g_outdoor && chance(15)) {
        S[2] = 0x69;
        dbg("Fog chosen.\n");
        r = rr_rand() % 6;
        W[2] = (uint16_t)(r + 0xda);
        dbg("Fog Light level %d selected.\n", r);
        r = rr_rand() % 4;
        W[3] = (uint16_t)(r + 0x100);
        dbg("Fog Light diminishing %d.\n", r);
    } else {
        S[2] = 0x68;
        dbg("No fog.\n");
        S[3] = 0x8b;
        r = rr_rand() % 4;
        W[2] = (uint16_t)(r + 0xdc);
        dbg("Light level %d selected.\n", r);
        r = rr_rand() % 6;
        W[3] = (uint16_t)(r + 0x100);
        dbg("Light diminishing %d.\n", r);
    }
    r = rr_rand() % 19;
    I[4] = (uint16_t)(r + 0xba00);
    dbg("Song %d selected.\n", r);
}

/* @138d8: template walls 1..4 are placeholders for the room's wall set */
void autodecorate(void)
{
    for (int gx = 0; gx < g_gw; gx++)
        for (int gy = 0; gy < g_gh; gy++) {
            int set = rooms[gx][gy].wallset;
            for (int y = ROOM_Y0(gy); y < ROOM_Y0(gy) + 16; y++)
                for (int x = ROOM_X0(gx); x < ROOM_X0(gx) + 16; x++) {
                    int w = W[AT(x, y)];
                    if (w >= 1 && w <= 4) W[AT(x, y)] = tpl[0].p[0][set + w - 1];
                }
        }
}
