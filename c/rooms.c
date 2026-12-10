/* RANDROTT port - choosing a template block for every cell of the room grid
 * and copying the blocks into the map.
 *
 * Room templates are the RTR maps from slot 4 on.  Each is an 8x8 sheet of
 * 16x16 blocks:   rows 0-2  single rooms
 *                 row  3    elevator rooms
 *                 rows 4-5  rooms two cells tall (upper half / lower half)
 *                 rows 6-7  rooms two cells wide (even column / odd column)
 * In game maps the entry cell always uses template 1 and the exit cell
 * template 2, at the same block coordinates.                                */
#include "randrott.h"

struct room rooms[8][8];

/* @149ac: template to use for a room of w x h cells at (gx,gy) */
static int pick_template(int t, int gx, int gy, int w, int h)
{
    if (g_type == 0) return t;
    if ((gx == g_entry_x && gy == g_entry_y) ||
        (gx + w - 1 == g_entry_x && gy + h - 1 == g_entry_y)) return 1;
    if ((gx == g_exit_x && gy == g_exit_y) ||
        (gx + w - 1 == g_exit_x && gy + h - 1 == g_exit_y)) return 2;
    return t;
}

static int random_template(void) { return rr_rand() % (g_ntemplates - 4) + 4; }

/* wall set: usually the one of the room's lock region, sometimes random */
static int region_wallset(const struct room *r)
{
    return region_style[r->region ? r->region - 0x1c : 0];
}

/* @14a2c */
static void place_single(int gx, int gy)
{
    struct room *r = &rooms[gx][gy];
    r->tpl = pick_template(random_template(), gx, gy, 1, 1);
    int v = rr_rand() % 24;
    r->tx = v % 8;
    r->ty = v / 8;
    r->special = 0;
    r->type = 1;
    r->wallset = chance(80) ? region_wallset(r) : rnd(32) << 2;
}

/* @14b24: elevator room; n = elevator pair number */
static void place_elevator(int gx, int gy, int n)
{
    struct room *r = &rooms[gx][gy];
    r->tpl = pick_template(random_template(), gx, gy, 1, 1);
    int v = rr_rand() % 8;
    r->tx = v % 8;
    r->ty = v / 8 + 3;
    r->special = n + 0x5a;
    r->type = 2;
    r->wallset = chance(80) ? region_wallset(r) : rnd(32) << 2;
}

/* @14c30: (gx,gy) and (gx,gy+1) */
static void place_tall(int gx, int gy)
{
    struct room *a = &rooms[gx][gy], *b = &rooms[gx][gy + 1];
    a->tpl = b->tpl = pick_template(random_template(), gx, gy, 1, 2);
    int v = rr_rand() % 8;
    a->tx = b->tx = v % 8;
    a->ty = v / 8 + 4;
    b->ty = v / 8 + 5;
    a->type = b->type = 3;
    a->special = b->special = 0;
    a->wallset = b->wallset = (rnd(100) + 1 <= 80) ? region_wallset(a) : rnd(32) * 4;
    a->doors |= 4;
    b->doors |= 1;
}

/* @14dc8: (gx,gy) and (gx+1,gy) */
static void place_wide(int gx, int gy)
{
    struct room *a = &rooms[gx][gy], *b = &rooms[gx + 1][gy];
    a->tpl = b->tpl = pick_template(random_template(), gx, gy, 2, 1);
    int v = rr_rand() % 8;
    a->tx = (v % 4) * 2;
    b->tx = (v % 4) * 2 + 1;
    a->ty = b->ty = v / 4 + 6;
    a->type = b->type = 4;
    a->special = b->special = 0;
    a->wallset = b->wallset = (rnd(100) + 1 <= 80) ? region_wallset(a) : rnd(32) * 4;
    a->doors |= 2;
    b->doors |= 8;
}

/* @146c4: pairs of elevator rooms, at most 4 pairs.  An elevator joining two
 * lock regions acts as that lock's door (the key sprite goes on tile 0x66). */
void place_elevators(void)
{
    int n = 0;
    for (int need = 2; need <= g_free_rooms && n < 4; need += 2) {
        int ax, ay, bx, by, lock, stop;
        for (;;) {
            stop = (rnd(100) + 1 <= 50);
            if (stop) break;
            do {
                ax = rr_rand() % g_gw;
                ay = rr_rand() % g_gh;
            } while (rooms[ax][ay].type != 0);
            do {
                bx = rr_rand() % g_gw;
                by = rr_rand() % g_gh;
            } while (rooms[bx][by].type != 0 || (ax == bx && ay == by));
            int ra = rooms[ax][ay].region, rb = rooms[bx][by].region;
            lock = ra > rb ? ra : rb;
            if (ra == rb) lock = 0;
            if (lock == 0 || !lock_used_b[lock - 0x1d]) break;
        }
        if (stop) break;
        place_elevator(ax, ay, n);
        place_elevator(bx, by, n);
        rooms[ax][ay].locksprite = lock;
        rooms[bx][by].locksprite = lock;
        if (lock > 0) lock_used_b[lock - 0x1d] = 1;
        n++;
    }
    dbg("Placed %d elevators.\n", n);
}

/* @14880 */
void select_rooms(void)
{
    dbg("Selecting rooms.\n");
    for (int gy = 0; gy < g_gh; gy++)
        for (int gx = 0; gx < g_gw; gx++) {
            struct room *r = &rooms[gx][gy];
            if (r->type != 0) continue;
            int roll = rr_rand() % 100;
            if (roll < 20) {
                if (gx + 1 < g_gw && rooms[gx + 1][gy].type == 0 &&
                    rooms[gx + 1][gy].region == r->region) {
                    place_wide(gx, gy);
                    continue;
                }
            } else if (roll < 40) {
                if (gy + 1 < g_gh && rooms[gx][gy + 1].type == 0 &&
                    rooms[gx][gy + 1].region == r->region) {
                    place_tall(gx, gy);
                    continue;
                }
            }
            place_single(gx, gy);
        }
}

/* @14354 */
static void copy_room(int gx, int gy)
{
    const struct room *r = &rooms[gx][gy];
    const struct tplmap *t = &tpl[r->tpl];
    for (int j = 0; j < 16; j++)
        for (int i = 0; i < 16; i++) {
            int src = AT(r->tx * 16 + i, r->ty * 16 + j);
            int dst = AT(ROOM_X0(gx) + i, ROOM_Y0(gy) + j);
            W[dst] = t->p[0][src];
            S[dst] = t->p[1][src];
            I[dst] = t->p[2][src];
        }
}

/* @144e8: elevator room.  Sprite 0x5a becomes the elevator's pair number,
 * and the sprite on wall 0x66 becomes the lock (key) number.                */
static void copy_elevator_room(int gx, int gy)
{
    const struct room *r = &rooms[gx][gy];
    const struct tplmap *t = &tpl[r->tpl];
    for (int j = 0; j < 16; j++)
        for (int i = 0; i < 16; i++) {
            int src = AT(r->tx * 16 + i, r->ty * 16 + j);
            int dst = AT(ROOM_X0(gx) + i, ROOM_Y0(gy) + j);
            int s = t->p[1][src];
            W[dst] = t->p[0][src];
            if (s == 0x5a) s = r->special;
            if (t->p[0][src] == 0x66) s = r->locksprite;
            S[dst] = (uint16_t)s;
            I[dst] = t->p[2][src];
        }
}

/* @14474 */
static void fill_solid(int gx, int gy)
{
    for (int j = 0; j < 16; j++)
        for (int i = 0; i < 16; i++) {
            int dst = AT(ROOM_X0(gx) + i, ROOM_Y0(gy) + j);
            W[dst] = 1; S[dst] = 0; I[dst] = 0;
        }
}

/* @142cc */
void build_map(void)
{
    for (int gy = 0; gy < g_gh; gy++)
        for (int gx = 0; gx < g_gw; gx++) {
            int t = rooms[gx][gy].type;
            if (t == 2)                       copy_elevator_room(gx, gy);
            else if (t >= 0x80 && t <= 0x82)  fill_solid(gx, gy);
            else                              copy_room(gx, gy);
        }
}
