/* RANDROTT port - command line, the per-level loop and the generation pass.
 *
 *   randrott TYPE=<comm,game> MAZEY=<low,med,high> NAME=<filename>
 *            NUMLEVELS=<1-100> STUFF=<low,med,high> ACTORS=<few,normal,many>
 *            SEED=<n> [TEMPLATE=<file.RTR>] [DEBUG] [CLEAN]
 */
#include "randrott.h"
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <time.h>
#include <unistd.h>

int g_type, g_mazey, g_stuff, g_actors, g_numlevels, g_debug, g_show;
int g_valid, g_key;
uint8_t *listx, *listy, *listz;
int g_gw, g_gh, g_maxx, g_maxy;
int g_entry_x, g_entry_y, g_exit_x, g_exit_y, g_plan_x, g_plan_y, g_free_rooms;
int region_style[5], lock_door_placed[4], lock_used_b[4];
int g_zone, g_zone_left, g_wallheight, g_outdoor, g_numareas;

/* ---- Watcom C rand()  @16ae5 @16b09 ---- */
static uint32_t rand_state = 1;
void rr_srand(uint32_t seed) { rand_state = seed; }
int rr_rand(void)
{
    rand_state = rand_state * 1103515245u + 12345u;
    return (int)((rand_state >> 16) & 0x7fff);
}
int rnd(int n)      { return rr_rand() % n; }
int chance(int pct) { return rr_rand() % 100 + 1 <= pct; }

/* ---- command line  @15794 @157f4 @1587c ---- */
static int    g_argc;
static char **g_argv;

static const char *strip_switch(const char *a) { return (*a == '-' || *a == '/') ? a + 1 : a; }

static int check_parm(const char *name)
{
    for (int i = 1; i < g_argc; i++)
        if (strcasecmp(name, strip_switch(g_argv[i])) == 0) return 1;
    return 0;
}

static const char *parm_value(const char *name)
{
    size_t n = strlen(name);
    for (int i = 1; i < g_argc; i++) {
        const char *a = strip_switch(g_argv[i]);
        if (strncasecmp(name, a, n) == 0 && a[n] == '=') return a + n + 1;
    }
    return NULL;
}

static int lookup(const char *v, const char *const *table, int n)
{
    for (int i = 0; i < n; i++)
        if (strcasecmp(v, table[i]) == 0) return i;
    return -1;
}

/* @100e4, registered with atexit: every exit except the usage screen ends
 * with this hint                                                            */
static int show_hint = 1;
static void exit_hint(void)
{
    if (show_hint) printf("\nType 'RANDROTT ?' for help.\n");
}

static void usage(void)
{
    show_hint = 0;
    printf("\nUSAGE: randrott TYPE=<comm,game> MAZEY=<low,med,high>\n"
           "                NAME=<filename> NUMLEVELS=<1-100> STUFF=<low,med,high>\n"
           "                ACTORS=<few,normal,many> SEED=<0-2147483648>\n"
           "                SHOW-displays each map as they are created.\n\n"
           "Example: RANDROTT type=game mazey=med name=mylevels seed=5 numlevels=20 show\n");
    exit(0);
}

static void bad(const char *what)
{
    printf("Invalid value for %s.\n", what);
    usage();
}

/* @15f3c: add ext unless the last path component already has a dot */
static void default_ext(char *path, const char *ext)
{
    for (char *p = path + strlen(path) - 1;; p--) {
        if (*p == '\\' || *p == '/' || p <= path) { strcat(path, ext); return; }
        if (*p == '.') return;
    }
}

/* @10f28: build one map.  Loops until the wall pass yields a map that is not
 * too crowded with masked walls and doors; later failures are reported
 * through g_valid and handled by the caller.                                */
static void generate(int w, int h)
{
    for (int i = 0; i < 5; i++) region_style[i] = rnd(32) << 2;

    for (;;) {
        dbg("\n****************\n");
        init_map(w, h);
        place_elevators();
        select_rooms();

        g_zone = 0;
        g_zone_left = rr_rand() % 5 + 1;
        dbg("Creating maze.\n");
        make_maze(g_entry_x, g_entry_y);
        for (int gy = 0; gy < g_gh; gy++)
            for (int gx = 0; gx < g_gw; gx++)
                if (rooms[gx][gy].type != 0x80 && !rooms[gx][gy].explored) {
                    dbg("Creating secondary maze.\n");
                    make_maze(gx, gy);
                }

        g_zone_left = rr_rand() % 5 + 1;
        dbg("Creating sound zones.\n");
        make_sound_zones(g_entry_x, g_entry_y);
        dbg("Removing walls.\n");
        remove_walls();
        dbg("Creating map.\n");
        build_map();
        pick_map_settings();
        if (g_wallheight < 3) { strip_info_4_9(); strip_c1(); }   /* never true: height >= 3 */
        dbg("Replacing walls.\n");
        replace_walls();
        dbg("Autodecorating.\n");
        autodecorate();

        int masked = count_masked_walls();
        int doors  = count_doors();
        if (masked < 300 && doors < 150) break;
    }

    place_keys();
    create_sound_areas();
    load_actor_palette(rr_rand() % g_numpalettes);
    if (g_type == 1) place_actors();
    /* SHOW would draw the map on the VGA screen here; not ported */
    place_starts();
    place_protection();
    place_weapons();
    place_health();
    place_bonus_barrels();
    place_powerups();
    if (g_type == 1) convert_game_only();
    else             strip_comm_only();
    fix_info_b000();
}

int main(int argc, char **argv)
{
    static const char *const types[]   = { "COMM", "GAME" };
    static const char *const typestr[] = { "Comm (Comm-bat)", "Game (Standard)" };
    static const char *const lmh[]     = { "low", "med", "high" };
    static const char *const fnm[]     = { "few", "normal", "many" };
    static char text[4096], outname[512], tplname[512];
    const char *v, *ext = ".RTL";
    uint32_t seed;

    g_argc = argc; g_argv = argv;
    setvbuf(stdout, NULL, _IONBF, 0);
    atexit(exit_hint);

    /* \x82 is e-acute in the DOS code page; the same bytes go into the level file */
    sprintf(text, "\nRANDROTT %s Copyright (c) 1995 Apogee Software, Ltd.\n"
                  "Programmed by Jim Dos\x82.  Templates by Joe Selinske and Tom Hall.\n\n", "1.3");
    printf("%s", text);

    if (check_parm("?")) usage();
    if (check_parm("DEBUG")) g_debug = 1;
    if (check_parm("SHOW"))  g_show = 1;
    if (check_parm("CLEAN")) g_clean_headers = 1;

    if ((v = parm_value("TYPE")) != NULL) { if ((g_type = lookup(v, types, 2)) == -1) bad("TYPE"); }
    else g_type = 1;
    if (g_type == 0) ext = ".RTC";

    seed = (v = parm_value("SEED")) != NULL ? (uint32_t)atoi(v) : (uint32_t)time(NULL);
    rr_srand(seed);

    /* each missing option costs one rand() - the generator is reseeded later,
     * so this only decides the option's value                               */
    if ((v = parm_value("MAZEY")) != NULL) { if ((g_mazey = lookup(v, lmh, 3)) == -1) bad("MAZEY"); }
    else g_mazey = rr_rand() % 3;
    if ((v = parm_value("STUFF")) != NULL) { if ((g_stuff = lookup(v, lmh, 3)) == -1) bad("STUFF"); }
    else g_stuff = rr_rand() % 3;
    if ((v = parm_value("NUMLEVELS")) != NULL) {
        g_numlevels = atoi(v);
        if (g_numlevels < 1 || g_numlevels > 100) bad("NUMLEVELS");
    } else g_numlevels = 10;
    if ((v = parm_value("ACTORS")) != NULL) { if ((g_actors = lookup(v, fnm, 3)) == -1) bad("ACTORS"); }
    else g_actors = rr_rand() % 3;
    if (g_type == 0) g_actors = 3;     /* sic: out of range, only shown as text (see below) */

    if ((v = parm_value("NAME")) != NULL) {
        snprintf(outname, sizeof outname - 8, "%s", v);
        default_ext(outname, ext);
    } else {
        /* first RANDnnnn that does not exist yet (@161f0) */
        for (int n = 1; n <= 9999; n++) {
            sprintf(outname, "RAND%04d%s", n, ext);
            if (access(outname, F_OK) != 0) break;
        }
    }

    if ((v = parm_value("TEMPLATE")) != NULL) {
        snprintf(tplname, sizeof tplname - 8, "%s", v);
        default_ext(tplname, ".RTR");
    } else {
        strcpy(tplname, "RANDROTT.RTR");
        if (access(tplname, F_OK) != 0) {          /* else look next to the program */
            char *slash = strrchr(argv[0], '/');
            if (slash) snprintf(tplname, sizeof tplname, "%.*s/RANDROTT.RTR", (int)(slash - argv[0]), argv[0]);
        }
    }

    sprintf(text + strlen(text),
            "Parameters:\n-----------\n"
            "Filename         : %s\nTemplate         : %s\nType             : %s\n"
            "Mazeyness        : %s\nStuff            : %s\nActors           : %s\n"
            "Number of levels : %d\nSeed             : %d\n\n",
            outname, tplname, typestr[g_type], lmh[g_mazey], lmh[g_stuff],
            /* comm-bat sets ACTORS to 3 and the original then prints the string
             * that follows its table, "n/a"                                   */
            g_actors == 3 ? "n/a" : fnm[g_actors], g_numlevels, (int)seed);
    printf("%s", strstr(text, "Parameters:"));

    listx = calloc(1, 0x10000);
    listy = calloc(1, 0x10000);
    listz = calloc(1, 0x10000);
    areabuf = calloc(1, 0x4000);

    rtr_load(tplname);
    g_numpalettes = count_actor_palettes();
    if (g_numpalettes < 1) {
        printf("Could not find any valid Actor palettes in RTR file.\n"
               "Please add some to your RTR files or use the defaults.\n");
        return 1;
    }
    rtl_create(outname);
    rr_srand(seed);

    printf("Press ESC to stop.\n");
    for (int m = 0; m < g_numlevels; m++) {
        dbg("#######################\nCreating map %d.\n", m + 1);
        printf("\rCreating map %d...", m + 1);
        do {
            g_valid = 1;
            generate(112, 112);
            check_map();
            set_exit(m + 1 == g_numlevels ? 0xff : m + 1);
            if (g_valid && g_type == 1) {
                int exits = count_exits(), starts = count_starts();
                if (exits != 1) {
                    dbg("Found %d exits.  Discarding map.\n", exits);
                    g_valid = 0;
                }
                if (starts != 1) {
                    dbg("Found %d start locations.  Discarding map.\n", starts);
                    g_valid = 0;
                }
            }
            if (!g_valid) dbg("----------------\nDiscarding map.\n");
        } while (!g_valid);
        rtl_write_map();
    }
    rtl_close(text);

    printf("\rDone.                        \n\n"
           "To play the new map, type SETUP to run the setup program and select\n"
           "'Use Modified Stuff'.  Then select 'Choose Alternate %s Levels'.\n"
           "Select '%s' from the list of levels by pressing the\n"
           "spacebar.  Press 'ESC' twice to return to the main menu\n"
           "and select 'Save and Run ROTT' to run the game.\n",
           g_type == 0 ? "Battle" : "Game", outname);
    return 0;
}
