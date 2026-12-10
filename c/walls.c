/* RANDROTT port - walls between rooms and around the map. */
#include "randrott.h"

/* Template map 0 ("Connections"), wall plane, holds the 4-tile-wide pieces
 * that go in the middle of a room side.  Column = style*4 (32 styles), and
 * each kind of connection uses two rows (one per side of the boundary):
 *   2 / 4   outer edge of the map (plain / when g_outdoor)
 *   6, 9    open doorway variants
 *   12      opening between rooms of the same zone without a door flag
 *   15      door (gets the lock number in the sprite plane)
 *   18      solid                                                           */
#define CONN(row, col) (tpl[0].p[0][AT((col), (row))])

static int is_door(int w)
{
    return (w >= 0x5a && w <= 0x68) || (w >= 0x21 && w <= 0x23) || (w >= 0x9a && w <= 0x9c);
}

/* choose the connection between room `cur` and its neighbour `nb`
 * (`prev` is the same neighbour, addressed the other way in the original).
 * Returns the template row, or -1 when nothing is to be drawn.              */
static int pick_connection(struct room *cur, struct room *nb, struct room *prev,
                           int doorbit, int *style, int *lock_out)
{
    int a = cur->region, b = nb->region;
    int lock = a > b ? a : b;
    if (a == b) lock = 0;

    /* each lock gets only one door */
    if ((cur->doors & doorbit) && lock > 0 &&
        (lock_door_placed[lock - 0x1d] || lock_used_b[lock - 0x1d])) {
        cur->doors &= ~doorbit;
        lock = 0;
    }

    if (rnd(100) + 1 <= 80) *style = region_style[a ? a - 0x1c : 0];
    else                    *style = rnd(32) * 4;

    int kind;
    if (!(cur->doors & doorbit))
        kind = (prev->zone == cur->zone) ? 12 : 18;
    else if (prev->zone == cur->zone && lock == 0)
        kind = (rnd(100) + 1 <= 50) ? 6 : 9;
    else
        kind = 15;

    if (cur->type == 0x80 || nb->type == 0x80) {
        if (cur->type == nb->type) return -1;
        kind = 18;
    }
    if (lock > 0 && kind == 15) lock_door_placed[lock - 0x1d] = 1;
    *lock_out = lock;
    return kind;
}

static void put_conn(int x, int y, int v, int lock)
{
    W[AT(x, y)] = (uint16_t)v;
    if (is_door(v)) S[AT(x, y)] = (uint16_t)lock;
}

/* pick the piece for one outer side: rand()%32 first, then the row */
static void edge_piece(int *style, int *row)
{
    *style = (rr_rand() % 32) * 4;
    *row = (g_outdoor && chance(50)) ? 4 : 2;
}

/* @12c64 */
void replace_walls(void)
{
    int style, lock, row;

    /* boundaries between vertically adjacent rooms */
    for (int gx = 0; gx < g_gw; gx++)
        for (int gy = 1; gy < g_gh; gy++) {
            struct room *cur = &rooms[gx][gy];
            struct room *nb  = &rooms[gx + dir_dx[0]][gy + dir_dy[0]];
            int kind = pick_connection(cur, nb, &rooms[gx][gy - 1], 1, &style, &lock);
            if (kind < 0) continue;
            int x0 = 9 + 16 * gx;
            int y_up = 0x13 + 16 * (gy - 1), y_dn = y_up + 1;
            int ya, yb;
            if (rnd(100) + 1 <= 50) { ya = y_up; yb = y_dn; }
            else                    { ya = y_dn; yb = y_up; }
            for (int i = 0; i < 4; i++) {
                if (W[AT(x0 + i, ya)] == 0x48 || nb->type == 0x80)
                    put_conn(x0 + i, ya, CONN(kind, style + i), lock);
                if (W[AT(x0 + i, yb)] == 0x48 || cur->type == 0x80)
                    put_conn(x0 + i, yb, CONN(kind + 1, style + i), lock);
            }
        }

    /* boundaries between horizontally adjacent rooms */
    for (int gx = 1; gx < g_gw; gx++)
        for (int gy = 0; gy < g_gh; gy++) {
            struct room *cur = &rooms[gx][gy];
            struct room *nb  = &rooms[gx + dir_dx[3]][gy + dir_dy[3]];
            int kind = pick_connection(cur, nb, &rooms[gx - 1][gy], 8, &style, &lock);
            if (kind < 0) continue;
            int y0 = 10 + 16 * gy;
            int x_rt = 0x13 + 16 * (gx - 1), x_lf = x_rt - 1;
            int xa, xb;
            if (rnd(100) + 1 <= 50) { xa = x_lf; xb = x_rt; }
            else                    { xa = x_rt; xb = x_lf; }
            for (int i = 0; i < 4; i++) {
                if (W[AT(xa, y0 + i)] == 0x48 || nb->type == 0x80)
                    put_conn(xa, y0 + i, CONN(kind, style + i), lock);
                if (W[AT(xb, y0 + i)] == 0x48 || cur->type == 0x80)
                    put_conn(xb, y0 + i, CONN(kind + 1, style + i), lock);
            }
        }

    /* the four outer sides: top, right, bottom, left */
    for (int gx = 0; gx < g_gw; gx++) {
        if (rooms[gx][0].type == 0x80) continue;
        edge_piece(&style, &row);
        for (int i = 0; i < 4; i++) W[AT(9 + 16 * gx + i, 4)] = CONN(row, style + i);
    }
    for (int gy = 0; gy < g_gh; gy++) {
        if (rooms[g_gw - 1][gy].type == 0x80) continue;
        edge_piece(&style, &row);
        for (int i = 0; i < 4; i++)
            W[AT((g_gw - 1) * 16 + 0x12, 10 + 16 * gy + i)] = CONN(row, style + i);
    }
    for (int gx = 0; gx < g_gw; gx++) {
        if (rooms[gx][g_gh - 1].type == 0x80) continue;
        edge_piece(&style, &row);
        for (int i = 0; i < 4; i++)
            W[AT(9 + 16 * gx + i, (g_gh - 1) * 16 + 0x13)] = CONN(row, style + i);
    }
    for (int gy = 0; gy < g_gh; gy++) {
        if (rooms[0][gy].type == 0x80) continue;
        edge_piece(&style, &row);
        for (int i = 0; i < 4; i++) W[AT(3, 10 + 16 * gy + i)] = CONN(row, style + i);
    }

    /* whatever placeholder (0x48) is left becomes 0xb3 with sprite 0xd2 */
    for (int y = 5; y <= g_maxy; y++)
        for (int x = 4; x <= g_maxx; x++)
            if (W[AT(x, y)] == 0x48) { W[AT(x, y)] = 0xb3; S[AT(x, y)] = 0xd2; }

    /* a frame of wall 1 around everything */
    for (int y = 1; y <= g_maxy + 3; y++) {
        W[AT(0, y)] = 1;
        W[AT(g_maxx + 3, y)] = 1;
    }
    for (int x = 0; x <= g_maxx + 3; x++) {
        W[AT(x, 1)] = 1;
        W[AT(x, g_maxy + 3)] = 1;
    }

    /* outdoor maps: a two-tile ring (wall 0x2a, info 0xd) inside that frame */
    if (g_outdoor) {
        for (int y = 2; y <= g_maxy + 2; y++) {
            I[AT(1, y)] = I[AT(2, y)] = 0xd;
            I[AT(g_maxx + 1, y)] = I[AT(g_maxx + 2, y)] = 0xd;
            W[AT(1, y)] = W[AT(2, y)] = 0x2a;
            W[AT(g_maxx + 1, y)] = W[AT(g_maxx + 2, y)] = 0x2a;
        }
        for (int x = 1; x <= g_maxx + 2; x++) {
            I[AT(x, 2)] = I[AT(x, 3)] = 0xd;
            I[AT(x, g_maxy + 1)] = I[AT(x, g_maxy + 2)] = 0xd;
            W[AT(x, 2)] = W[AT(x, 3)] = 0x2a;
            W[AT(x, g_maxy + 1)] = W[AT(x, g_maxy + 2)] = 0x2a;
        }
    }
}
