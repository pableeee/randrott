/* RANDROTT port - shared declarations.
 *
 * A function-by-function translation of RANDROTT.EXE 1.3 (Apogee, 1995).
 * Comments of the form "@1240c" give the address of the original routine
 * (as loaded by an.py: code at 0x10000) so any function can be re-checked
 * against the disassembly.  Names are ours; the original source is not public.
 */
#ifndef RANDROTT_H
#define RANDROTT_H
#include <stdint.h>
#include <stdio.h>

#define MAPW 128                    /* a ROTT map is 128x128 tiles, 3 planes   */
#define MAPCELLS (MAPW * MAPW)
#define AT(x, y) ((y) * MAPW + (x)) /* index of tile (x,y) inside a plane      */

/* The generated map is a grid of 16x16-tile rooms.  Room (gx,gy) covers
 * tiles x = 3+16*gx .. , y = 4+16*gy ..                                      */
#define ROOM_X0(gx) ((gx) * 16 + 3)
#define ROOM_Y0(gy) ((gy) * 16 + 4)

/* ---- random numbers (Watcom C runtime rand) ---- */
void rr_srand(uint32_t seed);
int  rr_rand(void);                 /* 0..32767 */
int  rnd(int n);                    /* @14684: rand() % n */
int  chance(int pct);               /* @1469c: rand() % 100 + 1 <= pct */

/* ---- parameters (set by main) ---- */
extern int  g_type;                 /* 0 = comm-bat (.RTC), 1 = game (.RTL)   @25d18 */
extern int  g_mazey, g_stuff, g_actors; /* 0..2                    @25d1c @25d08 @25d04 */
extern int  g_numlevels;            /*                                         @25d20 */
extern int  g_debug;                /* DEBUG switch: trace on stdout           @21f24 */
extern int  g_show;                 /* SHOW switch (the map display is not ported)    */

/* ---- the map being built ---- */
extern uint16_t *W, *S, *I;         /* walls, sprites, info planes  @25cc0 @25cc4 @25cc8 */
extern int  g_valid;                /* cleared when the map must be discarded  @25d31 */
extern int  g_key;                  /* last key read (0x1b = ESC); never set here @25cb0 */

/* scratch coordinate lists shared by many routines (never cleared by the
 * original: stale contents are occasionally read, see place_actors)          */
extern uint8_t *listx, *listy, *listz;  /* @25c94 @25c90 @25c8c, 0x10000 bytes each */

/* ---- templates (RANDROTT.RTR) ---- */
struct tplmap { uint16_t *p[3]; };  /* expanded planes; NULL when the slot is empty */
extern struct tplmap tpl[100];      /*                                         @22e3c */
extern int  g_ntemplates;           /* used slots from 0 up to the first gap   @25cbc */
extern int  g_nlayouts;             /* used slots from 50 up to the first gap  @25d00 */
extern int  g_numpalettes;          /*                                         @25d0c */
extern int  g_palette;              /* actor palette of this map               @25d28 */

/* ---- the room grid ---- */
/* In the original a room is 12 words (0x30 bytes) at 0x232ec, in this order
   but with one unused word before zone. */
struct room {
    int tpl, tx, ty;                /* template slot and block inside it (16x16 units) */
    int type;                       /* 0 free, 1 single, 2 elevator, 3 tall, 4 wide, 0x80 no room */
    int special;                    /* elevator rooms: sprite that replaces 0x5a */
    int explored;                   /* maze visited flag */
    int wallset;                    /* index into the Connections sheet for walls 1..4 */
    int zone;                       /* sound zone, -1 = none yet */
    int doors;                      /* open sides: bit d for direction d (0 up,1 right,2 down,3 left) */
    int region;                     /* lock region: 0, or key sprite 0x1d..0x20 */
    int locksprite;                 /* elevator rooms: sprite to put on wall 0x66 */
};
extern struct room rooms[8][8];     /* [gx][gy] */
extern const int dir_dx[4], dir_dy[4];
extern int  g_gw, g_gh;             /* grid size in rooms (7x7)                @25cdc @25ce0 */
extern int  g_maxx, g_maxy;         /* last used tile column/row               @25cfc @25cf8 */
extern int  g_entry_x, g_entry_y, g_exit_x, g_exit_y;   /* @25ce8 @25cec @25cd0 @25cd4 */
extern int  g_plan_x, g_plan_y;     /*                                         @25cb8 @25cb4 */
extern int  g_free_rooms;           /* cells that hold a room                  @25cac */
extern int  region_style[5];        /* wall style of each lock region          @25c98 */
extern int  lock_door_placed[4];    /* lock k already has its door             @22e2c */
extern int  lock_used_b[4];         /* lock k is used by an elevator pair      @22e1c */
#define lock_used_a lock_door_placed
extern int  g_zone, g_zone_left;    /*                                         @25ce4 @25cf4 */
extern int  g_wallheight;           /*                                         @25cd8 */
#define g_level_b g_wallheight
extern int  g_outdoor;              /* map has a sky                           @25cf0 */
extern int  g_numareas;             /*                                         @25ccc */
extern uint8_t *areabuf;
extern const char msg_no_actor_spots[], msg_no_starts[];

/* layout.c */  void init_map(int w, int h);
/* rooms.c  */  void place_elevators(void); void select_rooms(void); void build_map(void);
/* maze.c   */  void make_maze(int gx, int gy); void make_sound_zones(int gx, int gy);
                void remove_walls(void); void pick_map_settings(void); void autodecorate(void);
/* walls.c  */  void replace_walls(void);
/* areas.c  */  void create_sound_areas(void);
/* items.c  */  int  count_actor_palettes(void); void load_actor_palette(int pal);
                int  count_doors(void); int is_masked_wall(int x, int y); int count_masked_walls(void);
                void place_keys(void); void place_actors(void); void place_starts(void);
                void place_protection(void); void place_weapons(void); void place_health(void);
                void place_bonus_barrels(void); void place_powerups(void);
                void strip_comm_only(void); void convert_game_only(void); void strip_c1(void);
                void strip_info_4_9(void); void fix_info_b000(void);
                void set_exit(int next); int count_exits(void); int count_starts(void);
                void check_map(void);
/* rtlfile.c */ void rtr_load(const char *path);
                void rtl_create(const char *path);
                void rtl_write_map(void);
                void rtl_close(const char *trailer);
                void alloc_planes(void);
                extern int g_clean_headers;

#define dbg(...) do { if (g_debug) printf(__VA_ARGS__); } while (0)

#endif
