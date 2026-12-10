// RANDROTT port - shared state.
//
// A function-by-function translation of RANDROTT.EXE 1.3 (Apogee, 1995).
// Comments of the form "@1240c" give the address of the original routine
// (as loaded by an.py: code at 0x10000) so any function can be re-checked
// against the disassembly. Names are ours; the original source is not public.
//
// This is a literal port: it keeps the original's global state so that it
// can be compared line by line with the C translation in c/.
package main

import (
	"fmt"
	"os"
)

const (
	mapW     = 128 // a ROTT map is 128x128 tiles, 3 planes
	mapCells = mapW * mapW
)

// at is the index of tile (x,y) inside a plane.
func at(x, y int) int { return y*mapW + x }

// The generated map is a grid of 16x16-tile rooms. Room (gx,gy) covers
// tiles x = 3+16*gx .. , y = 4+16*gy ..
func roomX0(gx int) int { return gx*16 + 3 }
func roomY0(gy int) int { return gy*16 + 4 }

// ---- parameters (set by main) ----
var (
	gType                   int  // 0 = comm-bat (.RTC), 1 = game (.RTL)   @25d18
	gMazey, gStuff, gActors int  // 0..2                    @25d1c @25d08 @25d04
	gNumLevels              int  //                                         @25d20
	gDebug                  bool // DEBUG switch: trace on stdout           @21f24
	gShow                   bool // SHOW switch (the map display is not ported)
)

// ---- the map being built ----
var (
	planes  [3][]uint16 // walls, sprites, info
	W, S, I []uint16    // @25cc0 @25cc4 @25cc8
	gValid  bool        // cleared when the map must be discarded  @25d31
)

// Scratch coordinate lists shared by many routines (never cleared by the
// original: stale contents are occasionally read, see placeActors).
var listx, listy, listz []uint8 // @25c94 @25c90 @25c8c, 0x10000 bytes each

// ---- templates (RANDROTT.RTR) ----

// tplMap holds the expanded planes of one template slot; nil when empty.
type tplMap struct{ p [3][]uint16 }

var (
	tpl          [100]tplMap // @22e3c
	gNTemplates  int         // used slots from 0 up to the first gap   @25cbc
	gNLayouts    int         // used slots from 50 up to the first gap  @25d00
	gNumPalettes int         // @25d0c
	gPalette     int         // actor palette of this map               @25d28
)

// ---- the room grid ----

// room is one cell of the grid. In the original a room is 12 words (0x30
// bytes) at 0x232ec, in this order but with one unused word before zone.
type room struct {
	tpl, tx, ty int // template slot and block inside it (16x16 units)
	typ         int // 0 free, 1 single, 2 elevator, 3 tall, 4 wide, 0x80 no room
	special     int // elevator rooms: sprite that replaces 0x5a
	explored    int // maze visited flag
	wallset     int // index into the Connections sheet for walls 1..4
	zone        int // sound zone, -1 = none yet
	doors       int // open sides: bit d for direction d (0 up,1 right,2 down,3 left)
	region      int // lock region: 0, or key sprite 0x1d..0x20
	locksprite  int // elevator rooms: sprite to put on wall 0x66
}

var (
	rooms                            [8][8]room // [gx][gy]
	gGW, gGH                         int        // grid size in rooms (7x7)   @25cdc @25ce0
	gMaxX, gMaxY                     int        // last used tile column/row  @25cfc @25cf8
	gEntryX, gEntryY, gExitX, gExitY int        // @25ce8 @25cec @25cd0 @25cd4
	gPlanX, gPlanY                   int        // @25cb8 @25cb4
	gFreeRooms                       int        // cells that hold a room     @25cac
	regionStyle                      [5]int     // wall style of each lock region  @25c98
	lockDoorPlaced                   [4]int     // lock k already has its door     @22e2c
	lockUsedB                        [4]int     // lock k is used by an elevator pair @22e1c
	gZone, gZoneLeft                 int        // @25ce4 @25cf4
	gWallHeight                      int        // @25cd8
	gOutdoor                         int        // map has a sky              @25cf0
	gNumAreas                        int        // @25ccc
	areabuf                          []uint8    // visited flags, one byte per tile  @25c80
)

// ---- Watcom C rand()  @16ae5 @16b09 ----
var randState uint32 = 1

func rrSrand(seed uint32) { randState = seed }

// rrRand returns 0..32767.
func rrRand() int {
	randState = randState*1103515245 + 12345
	return int((randState >> 16) & 0x7fff)
}

// rnd is rand() % n  (@14684).
func rnd(n int) int { return rrRand() % n }

// chance is rand() % 100 + 1 <= pct  (@1469c).
func chance(pct int) bool { return rrRand()%100+1 <= pct }

// ---- output ----

func say(format string, a ...any) { fmt.Fprintf(os.Stdout, format, a...) }

func dbg(format string, a ...any) {
	if gDebug {
		say(format, a...)
	}
}

// @100e4, registered with atexit in the original: every exit except the usage
// screen ends with this hint.
var showHint = true

func exit(code int) {
	if showHint {
		say("\nType 'RANDROTT ?' for help.\n")
	}
	os.Exit(code)
}
