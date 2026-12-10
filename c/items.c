/* RANDROTT port - everything that happens after the walls of a map exist:
 * keys, actors, player starts, weapons/health/powerups, and the sanity checks.
 */
#include "randrott.h"

const char msg_no_actor_spots[] =
    "No actors locations found on map!  Each 16x16 block on the\n"
    "template should contain at least 1 actor.\n";
const char msg_no_starts[] =
    "\nNot enough player start locations found on map!  Each 16x16 block on the\n"
    "template should contain at least 1 player start object.\n";

/* ---- tables from the original's data ---- */

/* percentage of template item spots that get used, by STUFF  @1003c */
static const int stuff_pct[3] = { 35, 50, 65 };
/* floor tiles per actor, by ACTORS  @21e98 */
static const int actor_div[3] = { 20, 16, 10 };
/* sprite codes of the "other" weapons and of the powerups  @1005c @1007c */
static const int weapon_tab[8]  = { 46, 50, 51, 52, 53, 54, 55, 56 };
static const int powerup_tab[8] = { 252, 253, 254, 260, 261, 270, 271, 255 };

/* Actor codes that may appear in an actor palette (template map 3).
 * id = sprite code in the palette row, kind = 0/2 stationary, 1 path,
 * actor = row of actor_sprite[] below.                           @2173c */
static const struct { int actor, id, kind; } palette_tab[56] = {
    {0,108,0},{0,112,1},{0,116,2},{1,126,0},{1,130,1},{1,134,2},{2,144,0},{2,148,1},
    {2,152,2},{3,162,0},{3,166,1},{3,170,2},{4,180,0},{4,184,1},{4,188,2},{5,198,0},
    {5,202,1},{5,206,2},{6,216,0},{6,220,1},{6,224,2},{7,234,0},{7,238,1},{7,242,2},
    {8,288,0},{8,292,1},{8,296,2},{9,306,0},{9,310,1},{9,314,2},{10,324,0},{10,328,1},
    {10,332,2},{11,342,0},{11,346,1},{11,350,2},{12,360,0},{12,364,1},{12,368,2},{13,378,0},
    {13,346,1},{13,350,2},{14,396,0},{14,400,1},{14,404,2},{15,414,0},{15,418,1},{15,422,2},
    {16,120,2},{17,138,2},{18,122,0},{19,158,1},{20,176,1},{21,158,1},{22,408,1},{23,426,1},
};
/* sprite code to write for [actor][kind][direction]; 0 = not available  @219dc */
static const int actor_sprite[24][3][4] = {
    {{108,109,110,111},{112,113,114,115},{116,117,118,119}},
    {{126,127,128,129},{130,131,132,133},{134,135,136,137}},
    {{144,145,146,147},{148,149,150,151},{152,153,154,155}},
    {{162,163,164,165},{166,167,168,169},{170,171,172,173}},
    {{180,181,182,183},{184,185,186,187},{188,189,190,191}},
    {{198,199,200,201},{202,203,204,205},{206,207,208,209}},
    {{216,217,218,219},{220,221,222,223},{224,225,226,227}},
    {{234,235,236,237},{238,239,240,241},{242,243,244,245}},
    {{288,289,290,291},{292,293,294,295},{296,297,298,299}},
    {{306,307,308,309},{310,311,312,313},{314,315,316,317}},
    {{324,325,326,327},{328,329,330,331},{332,333,334,335}},
    {{342,343,344,345},{346,347,348,349},{350,351,352,353}},
    {{360,361,362,363},{364,365,366,367},{368,369,370,371}},
    {{378,379,344,345},{346,347,348,349},{350,351,352,353}},
    {{396,397,398,399},{400,401,402,403},{404,405,406,407}},
    {{414,415,416,417},{418,419,420,421},{422,423,424,425}},
    {{120,120,120,120},{0,0,0,0},{120,120,120,120}},
    {{138,138,138,138},{0,0,0,0},{138,138,138,138}},
    {{122,123,124,125},{0,0,0,0},{0,0,0,0}},
    {{0,0,0,0},{158,159,160,161},{0,0,0,0}},
    {{0,0,0,0},{176,177,178,179},{0,0,0,0}},
    {{0,0,0,0},{158,159,160,161},{0,0,0,0}},
    {{0,0,0,0},{408,409,410,411},{0,0,0,0}},
    {{0,0,0,0},{426,427,428,429},{0,0,0,0}},
};

int g_numpalettes, g_palette;      /* @25d0c @25d28 */
static int stat_pal[129], n_stat;  /* stationary actors of the chosen palette @23eec @25d10 */
static int path_pal[129], n_path;  /* path actors                             @240ec @25d14 */
static int scan_ebx;               /* see place_actors */

static int is_area(int w)      { return w >= 0x6c && w < 0x97; }   /* walkable area tile */
static int is_key(int s)       { return s >= 0x1d && s <= 0x20; }
static int is_actor_spot(int s){ return s >= 0x6c && s <= 0x77; }  /* template placeholder */
static int is_door(int w)
{
    return (w >= 0x5a && w <= 0x68) || (w >= 0x21 && w <= 0x23) || (w >= 0x9a && w <= 0x9c);
}

static int palette_index(int id)   /* @10cfc (inlined everywhere) */
{
    for (int k = 0; k < 56; k++)
        if (palette_tab[k].id == id) return k;
    return -1;
}

/* @10c8c: palettes are the rows of the Actors template's sprite plane; the
 * list ends at the first row that does not start with a known actor code.    */
int count_actor_palettes(void)
{
    int n = 0;
    for (int row = 0; row < 128; row++) {
        if (palette_index(tpl[3].p[1][AT(0, row)]) == -1) break;
        n++;
    }
    dbg("Num actor palettes = %d.\n", n);
    return n;
}

/* @10d34 */
void load_actor_palette(int pal)
{
    g_palette = pal;
    n_stat = n_path = 0;
    for (int i = 0; i < 128; i++) {
        int id = tpl[3].p[1][AT(i, pal)];
        int k = palette_index(id);
        dbg("Actor = %d, index = %d", id, k);
        if (k == -1) break;
        switch (palette_tab[k].kind) {
        case 0: case 2:
            dbg(" added to stationary palette.\n");
            stat_pal[n_stat++] = palette_tab[k].actor;
            break;
        case 1:
            dbg(" added to path palette.\n");
            path_pal[n_path++] = palette_tab[k].actor;
            break;
        }
    }
    if (g_debug) {
        printf("\nUsing Actor palette %d\n", pal);
        printf("Num actors in stationary palette %d\n", n_stat);
        for (int i = 0; i < n_stat; i++) printf("%d ", stat_pal[i]);
        printf("\nNum actors in path palette %d\n", n_path);
        for (int i = 0; i < n_path; i++) printf("%d ", path_pal[i]);
        printf("\n");
    }
}

/* @12148: list every tile of plane `p` (inside the used rectangle) equal to val */
static int collect(const uint16_t *p, int val)
{
    int n = 0;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (p[AT(x, y)] == val) { listx[n] = x; listy[n] = y; n++; }
    return n;
}

/* @12210 */
int count_doors(void)
{
    int n = 0;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (is_door(W[AT(x, y)])) { listx[n] = x; listy[n] = y; n++; }
    dbg("Found %d Doors.\n", n);
    return n;
}

/* @1239c */
int is_masked_wall(int x, int y)
{
    int i = I[AT(x, y)], w = W[AT(x, y)];
    if (i >= 4 && i <= 9) return 1;
    if (w >= 0x9d && w <= 0xa0) return 1;
    if (w >= 0xa2 && w <= 0xb3) return 1;
    return 0;
}

/* @12310 */
int count_masked_walls(void)
{
    int n = 0;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (is_masked_wall(x, y)) { listx[n] = x; listy[n] = y; n++; }
    dbg("Found %d masked walls.\n", n);
    return n;
}

/* @11214: key placeholders inside room (gx,gy) */
static int count_keys(int gx, int gy)
{
    int x0 = ROOM_X0(gx), y0 = ROOM_Y0(gy), n = 0;
    for (int j = 1; j < 16; j++)
        for (int i = 1; i < 16; i++)
            if (is_key(S[AT(x0 + i, y0 + j)]) && is_area(W[AT(x0 + i, y0 + j)])) n++;
    return n;
}

/* @112b0: one key per locked area.  Key k goes somewhere in the region that
 * is reachable before door k (region 0 = start, region 0x1d+k = behind door k). */
void place_keys(void)
{
    int keyx[4], keyy[4];
    int region = 0;

    for (int k = 0; k < 4; k++) {
        int rx, ry, i = 0, j = 0;
        keyx[k] = keyy[k] = -1;
        if (!lock_used_a[k] && !lock_used_b[k]) continue;

        int n = 0;
        for (int gy = 0; gy < g_gh; gy++)
            for (int gx = 0; gx < g_gw; gx++)
                if (rooms[gx][gy].region == region) n += count_keys(gx, gy);
        dbg("Found %d keys in area %d on map.\n", n, k);

        if (n == 0) {
            /* no placeholder: turn an actor spot or a health item into the key */
            do {
                rx = rr_rand() % g_gw;
                ry = rr_rand() % g_gh;
            } while (rooms[rx][ry].region != region || rooms[rx][ry].type == 0x80);
            int found = 0;
            for (j = 1; j < 16 && !found; j++) {
                for (i = 1; i < 16; i++) {
                    int x = ROOM_X0(rx) + i, y = ROOM_Y0(ry) + j;
                    int s = S[AT(x, y)];
                    if (is_actor_spot(s)) {
                        dbg("Actor at %d,%d changed to key %d.\n", x, y, k);
                        found = 1; break;
                    }
                    if (s == 0x24) {
                        dbg("Health at %d,%d changed to key %d.\n", x, y, k);
                        found = 1; break;
                    }
                }
                if (found) break;
            }
            if (!found) {
                printf("Couldn't find key on room.  Starting new map.\n");
                g_valid = 0;
                return;
            }
        } else {
            int cnt;
            do {
                rx = rr_rand() % g_gw;
                ry = rr_rand() % g_gh;
                cnt = count_keys(rx, ry);
            } while (rooms[rx][ry].type == 0x80 || rooms[rx][ry].region != region || cnt <= 0);
            int pick = rr_rand() % cnt + 1, c = 0, x = 0, y = 0;
            for (j = 1; j < 16; j++) {
                y = ROOM_Y0(ry) + j;
                for (i = 1; i < 16; i++) {
                    x = ROOM_X0(rx) + i;
                    if (is_key(S[AT(x, y)]) && is_area(W[AT(x, y)]) && ++c == pick) break;
                }
                if (c == pick) break;
            }
            dbg("Placing key %d at %d,%d.\n", k, x, y);
        }
        keyx[k] = ROOM_X0(rx) + i;
        keyy[k] = ROOM_Y0(ry) + j;
        region = 0x1d + k;
    }

    /* drop every placeholder, then write the chosen keys */
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (is_key(S[AT(x, y)]) && is_area(W[AT(x, y)])) S[AT(x, y)] = 0;
    int placed = 0;
    for (int k = 0; k < 4; k++)
        if (keyx[k] > -1) { S[AT(keyx[k], keyy[k])] = 0x1d + k; placed++; }
    dbg("%d keys placed.\n", placed);
}

/* @1240c: (game maps) fill each sound area with actors from the palette.
 * Template sprites 0x6c..0x77 are placeholders: (code-0x6c)/4 = kind
 * (0,2 stationary / 1 path), (code-0x6c)%4 = facing.                         */
void place_actors(void)
{
    int placed = 0;
    scan_ebx = g_numpalettes;      /* what the register holds on entry (set @11184) */
    for (int a = 0; a < g_numareas; a++) {
        int areatile = 0x6c + a, n = 0, tiles = 0;
        for (int y = 4; y <= g_maxy; y++)
            for (int x = 3; x <= g_maxx; x++) {
                if (W[AT(x, y)] != areatile) continue;
                tiles++;
                int s = S[AT(x, y)];
                if (!is_actor_spot(s)) continue;
                listx[n] = x; listy[n] = y; listz[n] = (uint8_t)s;
                S[AT(x, y)] = 0;
                /* ORIGINAL BUG, kept: the kind is read from listz[ebx] where
                 * ebx is not the current entry but a leftover register (the
                 * palette count on the first area, later the last index the
                 * loop below looked at).  It only matters when one of the two
                 * palettes is empty.                                          */
                int kind = (listz[scan_ebx] - 0x6c) / 4;
                if (kind == 1) { if (n_path > 0) n++; }
                else           { if (n_stat > 0) n++; }
            }
        int toplace = tiles / actor_div[g_actors];
        if (n < toplace) toplace = n;
        if (placed + toplace > 400) toplace = 400 - placed;
        dbg("\n\nTilesInArea   = %d\n", tiles);
        dbg("NumActors     = %d\n", n);
        dbg("ActorsToPlace = %d\n", toplace);

        while (toplace > 0) {
            int b = rr_rand() % n, start = b;
            int x, y, z;
            for (;;) {
                x = listx[b]; y = listy[b]; z = listz[b];
                if (z != 0 && S[AT(x, y)] == 0) break;
                if (++b >= n) b = 0;
                if (b == start) {
                    /* went all the way round.  x,y keep the coordinates of the
                     * entry before `start`, as in the original.               */
                    dbg("No more placeable actors.\n");
                    toplace = 0;
                    break;
                }
            }
            scan_ebx = b;
            z = listz[b];
            if (z == 0) break;
            int kind = (z - 0x6c) / 4, dir = (z - 0x6c) % 4, actor = -1;
            if (kind == 0 || kind == 2) {
                if (n_stat > 0) {
                    int r = rr_rand() % n_stat;
                    actor = stat_pal[r];
                    dbg("Choosing actor %d from Stationary palette: %d.\n", r, actor);
                }
            } else if (kind == 1) {
                if (n_path > 0) {
                    int r = rr_rand() % n_path;
                    actor = path_pal[r];
                    dbg("Choosing actor %d from Path palette: %d.\n", r, actor);
                }
            }
            dbg("actor = %d, type = %d, dir = %d\n", actor, kind, dir);
            if (actor == -1) {
                dbg("Actor not found.\n");
                listz[b] = 0;
                toplace--;
            } else if (actor_sprite[actor][kind][dir] != 0) {
                S[AT(x, y)] = (uint16_t)actor_sprite[actor][kind][dir];
                dbg("Placing actor %d at %d,%d.\n", S[AT(x, y)], x, y);
                toplace--;
                placed++;
            } else {
                dbg("Actor off\n");
                listz[b] = 0;
                toplace--;
            }
        }
    }
    dbg("ActorsPlaced = %d\n", placed);
    if (placed < 1) {
        g_valid = 0;
        printf("%s", msg_no_actor_spots);
    }
}

/* @128a8: player starts.  Template sprites 0x112..0x115 mark candidates;
 * at most 12 are kept.                                                        */
void place_starts(void)
{
    int n = 0;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++) {
            int s = S[AT(x, y)];
            if (s >= 0x112 && s <= 0x115) {
                listx[n] = x; listy[n] = y; listz[n] = (uint8_t)(s - 0x112);
                n++;
                S[AT(x, y)] = 0;
            }
        }
    dbg("Found %d start locations\n", n);
    if (n < 1) {
        printf("%s", msg_no_starts);
        g_valid = 0;
        return;
    }
    if (n <= 12) {
        dbg("Placing all %d start locations\n", n);
        for (int i = 0; i < n; i++) {
            S[AT(listx[i], listy[i])] = listz[i] + 0x112;
            dbg("Player start at %d,%d.\n", listx[i], listy[i]);
        }
    } else {
        dbg("Placing 12 start locations\n");
        for (int c = 0; c < 12;) {
            int r = rr_rand() % n;
            int x = listx[r], y = listy[r];
            if (S[AT(x, y)] == 0) {
                S[AT(x, y)] = listz[r] + 0x112;
                c++;
                dbg("Player start at %d,%d.\n", x, y);
            }
        }
    }
}

/* pick a random listed spot whose sprite is `want` */
static int pick_spot(int n, int want)
{
    int r;
    do r = rr_rand() % n; while (S[AT(listx[r], listy[r])] != want);
    return r;
}

static void clear_listed(int n)
{
    for (int i = 0; i < n; i++) S[AT(listx[i], listy[i])] = 0;
}

/* @11b30: some pistol spots become armour */
void place_protection(void)
{
    int n = collect(S, 0x30);
    int num = rr_rand() % (stuff_pct[g_stuff] * 5 / 100);
    dbg("Found %d weapons.  Placing %d protection.\n", n, num);
    for (int i = 0; i < num; i++) {
        int r, x, y, s;
        do {
            r = rr_rand() % n;
            x = listx[r]; y = listy[r];
            s = S[AT(x, y)];
        } while (s == 0x10f || s == 0x10e);
        if (rr_rand() % 100 < 50) {
            dbg("Heat vest placed at %d,%d.\n", x, y);
            S[AT(x, y)] = 0x10f;
        } else {
            dbg("Bullet-proof vest placed at %d,%d.\n", x, y);
            S[AT(x, y)] = 0x10e;
        }
    }
}

/* @11c80: template pistols (0x30) mark weapon spots */
void place_weapons(void)
{
    int n = collect(S, 0x30);
    int num = stuff_pct[g_stuff] * n / 100;
    dbg("Found %d weapons.  Placing %d weapons.\n", n, num);
    clear_listed(n);
    for (int i = 0; i < num; i++) {
        int r = pick_spot(n, 0);
        int x = listx[r], y = listy[r];
        int roll = rr_rand() % 100;
        if (roll < 50) {
            S[AT(x, y)] = 0x30;
            dbg("Pistol placed at %d,%d.\n", x, y);
        } else if (roll < 70) {
            S[AT(x, y)] = 0x31;
            dbg("MP40 placed at %d,%d.\n", x, y);
        } else {
            S[AT(x, y)] = (uint16_t)weapon_tab[rnd(8)];
            dbg("Weapon %d placed at %d,%d.\n", S[AT(x, y)], x, y);
        }
    }
}

/* @11e1c: template sprite 0x24 marks health spots */
void place_health(void)
{
    int n = collect(S, 0x24);
    int num = stuff_pct[g_stuff] * n / 100;
    dbg("Found %d health.  Placing %d health.\n", n, num);
    clear_listed(n);
    for (int i = 0; i < num; i++) {
        int r = pick_spot(n, 0);
        int x = listx[r], y = listy[r];
        S[AT(x, y)] = (uint16_t)(rnd(4) + 0x24);
        dbg("Health %d placed at %d,%d.\n", S[AT(x, y)], x, y);
    }
}

/* @11f4c: some barrels (0x10d) become bonus barrels (0x3e) */
void place_bonus_barrels(void)
{
    int n = collect(S, 0x10d);
    int num = stuff_pct[g_stuff] * n / 100;
    dbg("Found %d barrels.  Placing %d Bonus Barrels.\n", n, num);
    for (int i = 0; i < num; i++) {
        int r = pick_spot(n, 0x10d);
        S[AT(listx[r], listy[r])] = 0x3e;
        dbg("Bonus barrel placed at %d,%d.\n", listx[r], listy[r]);
    }
}

/* @12020: template sprite 0xff marks powerup spots */
void place_powerups(void)
{
    int n = collect(S, 0xff);
    int num = stuff_pct[g_stuff] * n / 100;
    dbg("Found %d powerups.  Placing %d powerups.\n", n, num);
    clear_listed(n);
    for (int i = 0; i < num; i++) {
        int r = pick_spot(n, 0);
        int x = listx[r], y = listy[r];
        S[AT(x, y)] = (uint16_t)powerup_tab[rnd(8)];
        dbg("Powerup %d placed at %d,%d.\n", S[AT(x, y)], x, y);
    }
}

/* replace every sprite `from` by `to` inside the used rectangle */
static void replace_sprite(int from, int to)
{
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (S[AT(x, y)] == from) S[AT(x, y)] = (uint16_t)to;
}

void strip_comm_only(void)  { if (g_type == 0) replace_sprite(0x11c, 0); } /* @11768 */
void convert_game_only(void){ replace_sprite(0x107, 0x39); }               /* @117ec */
void strip_c1(void)         { replace_sprite(0xc1, 0); }                   /* @12ac8 */

/* @12be8 */
void strip_info_4_9(void)
{
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (I[AT(x, y)] >= 4 && I[AT(x, y)] <= 9) I[AT(x, y)] = 0;
}

/* @11a58: info value 0xb000 is rewritten from g_level_b (@25cd8) */
void fix_info_b000(void)
{
    int lv = g_level_b;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++) {
            if (I[AT(x, y)] != 0xb000) continue;
            int s = S[AT(x, y)], v = 0;
            if (s >= 0x1cd && s <= 0x1d2) { if (lv >= 2) v = ((lv - 2) << 4) + 0xb000; }
            else                          { if (lv >= 3) v = ((lv - 1) << 4) + 0xb000; }
            I[AT(x, y)] = (uint16_t)v;
        }
}

/* @11868: the exit tile (wall 0xac under sprite 0x6b) gets the number of the
 * next level in its info word; 0xff on the last level.                        */
void set_exit(int next)
{
    if (g_type == 0) return;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++)
            if (W[AT(x, y)] == 0xac && S[AT(x, y)] == 0x6b) {
                I[AT(x, y)] = (uint16_t)((next & 0xff) | 0xe200);
                dbg("Placing exit %x.\n", I[AT(x, y)]);
                return;
            }
    printf("No exit placed!\n");
    g_valid = 0;
}

/* @119d0 (whole map, not just the used rectangle) */
int count_exits(void)
{
    int n = 0;
    for (int i = 0; i < MAPCELLS; i++)
        if (W[i] == 0xac && S[i] == 0x6b) n++;
    return n;
}

/* @1194c */
int count_starts(void)
{
    int n = 0;
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++) {
            int s = S[AT(x, y)];
            if (s >= 0x13 && s <= 0x16) {
                dbg("Start found (%d, %d) = %d\n", x, y, s);
                n++;
            }
        }
    return n;
}

/* @109ec: reject maps with unreachable/odd open areas or misplaced things */
void check_map(void)
{
    int bad = 0;
    for (int gy = 0; gy < g_gh; gy++)
        for (int gx = 0; gx < g_gw; gx++) {
            struct room *r = &rooms[gx][gy];
            if (r->type == 0x80 && r->explored) {
                dbg("Open Area at %x,%x was explored.\n", gx, gy);
                bad = 1;
            }
            if (r->type == 0x80 && r->doors) {
                dbg("Open Area at %x,%x has door val of %xh.\n", gx, gy, r->doors);
                bad = 1;
            }
        }
    for (int y = 4; y <= g_maxy; y++)
        for (int x = 3; x <= g_maxx; x++) {
            int w = W[AT(x, y)], s = S[AT(x, y)];
            if (is_actor_spot(s) && !is_area(w)) {
                dbg("Actor %d on illegal sound area %d at %d,%d\n", s, w, x, y);
                bad = 1;
            }
            if (is_key(s) && !(is_area(w) || is_door(w) || w == 0x66)) {
                dbg("Key %d on illegal tile %d at %d,%d\n", s, w, x, y);
                bad = 1;
            }
        }
    if (bad) {
        printf("Discarding map.\n");
        g_valid = 0;
        /* with DEBUG the original waits for a key here and shows the map */
    }
}
