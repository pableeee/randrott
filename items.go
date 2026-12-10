// RANDROTT port - everything that happens after the walls of a map exist:
// keys, actors, player starts, weapons/health/powerups, and the sanity checks.
package main

const msgNoActorSpots = "No actors locations found on map!  Each 16x16 block on the\n" +
	"template should contain at least 1 actor.\n"
const msgNoStarts = "\nNot enough player start locations found on map!  Each 16x16 block on the\n" +
	"template should contain at least 1 player start object.\n"

// ---- tables from the original's data ----

// percentage of template item spots that get used, by STUFF  @1003c
var stuffPct = [3]int{35, 50, 65}

// floor tiles per actor, by ACTORS  @21e98
var actorDiv = [3]int{20, 16, 10}

// sprite codes of the "other" weapons and of the powerups  @1005c @1007c
var weaponTab = [8]int{46, 50, 51, 52, 53, 54, 55, 56}
var powerupTab = [8]int{252, 253, 254, 260, 261, 270, 271, 255}

// paletteTab lists the actor codes that may appear in an actor palette
// (template map 3). id = sprite code in the palette row, kind = 0/2
// stationary, 1 path, actor = row of actorSprite below.            @2173c
var paletteTab = [56]struct{ actor, id, kind int }{
	{0, 108, 0}, {0, 112, 1}, {0, 116, 2}, {1, 126, 0}, {1, 130, 1}, {1, 134, 2}, {2, 144, 0}, {2, 148, 1},
	{2, 152, 2}, {3, 162, 0}, {3, 166, 1}, {3, 170, 2}, {4, 180, 0}, {4, 184, 1}, {4, 188, 2}, {5, 198, 0},
	{5, 202, 1}, {5, 206, 2}, {6, 216, 0}, {6, 220, 1}, {6, 224, 2}, {7, 234, 0}, {7, 238, 1}, {7, 242, 2},
	{8, 288, 0}, {8, 292, 1}, {8, 296, 2}, {9, 306, 0}, {9, 310, 1}, {9, 314, 2}, {10, 324, 0}, {10, 328, 1},
	{10, 332, 2}, {11, 342, 0}, {11, 346, 1}, {11, 350, 2}, {12, 360, 0}, {12, 364, 1}, {12, 368, 2}, {13, 378, 0},
	{13, 346, 1}, {13, 350, 2}, {14, 396, 0}, {14, 400, 1}, {14, 404, 2}, {15, 414, 0}, {15, 418, 1}, {15, 422, 2},
	{16, 120, 2}, {17, 138, 2}, {18, 122, 0}, {19, 158, 1}, {20, 176, 1}, {21, 158, 1}, {22, 408, 1}, {23, 426, 1},
}

// actorSprite is the sprite code to write for [actor][kind][direction];
// 0 = not available.  @219dc
var actorSprite = [24][3][4]int{
	{{108, 109, 110, 111}, {112, 113, 114, 115}, {116, 117, 118, 119}},
	{{126, 127, 128, 129}, {130, 131, 132, 133}, {134, 135, 136, 137}},
	{{144, 145, 146, 147}, {148, 149, 150, 151}, {152, 153, 154, 155}},
	{{162, 163, 164, 165}, {166, 167, 168, 169}, {170, 171, 172, 173}},
	{{180, 181, 182, 183}, {184, 185, 186, 187}, {188, 189, 190, 191}},
	{{198, 199, 200, 201}, {202, 203, 204, 205}, {206, 207, 208, 209}},
	{{216, 217, 218, 219}, {220, 221, 222, 223}, {224, 225, 226, 227}},
	{{234, 235, 236, 237}, {238, 239, 240, 241}, {242, 243, 244, 245}},
	{{288, 289, 290, 291}, {292, 293, 294, 295}, {296, 297, 298, 299}},
	{{306, 307, 308, 309}, {310, 311, 312, 313}, {314, 315, 316, 317}},
	{{324, 325, 326, 327}, {328, 329, 330, 331}, {332, 333, 334, 335}},
	{{342, 343, 344, 345}, {346, 347, 348, 349}, {350, 351, 352, 353}},
	{{360, 361, 362, 363}, {364, 365, 366, 367}, {368, 369, 370, 371}},
	{{378, 379, 344, 345}, {346, 347, 348, 349}, {350, 351, 352, 353}},
	{{396, 397, 398, 399}, {400, 401, 402, 403}, {404, 405, 406, 407}},
	{{414, 415, 416, 417}, {418, 419, 420, 421}, {422, 423, 424, 425}},
	{{120, 120, 120, 120}, {0, 0, 0, 0}, {120, 120, 120, 120}},
	{{138, 138, 138, 138}, {0, 0, 0, 0}, {138, 138, 138, 138}},
	{{122, 123, 124, 125}, {0, 0, 0, 0}, {0, 0, 0, 0}},
	{{0, 0, 0, 0}, {158, 159, 160, 161}, {0, 0, 0, 0}},
	{{0, 0, 0, 0}, {176, 177, 178, 179}, {0, 0, 0, 0}},
	{{0, 0, 0, 0}, {158, 159, 160, 161}, {0, 0, 0, 0}},
	{{0, 0, 0, 0}, {408, 409, 410, 411}, {0, 0, 0, 0}},
	{{0, 0, 0, 0}, {426, 427, 428, 429}, {0, 0, 0, 0}},
}

var (
	statPal []int // stationary actors of the chosen palette @23eec @25d10
	pathPal []int // path actors                             @240ec @25d14
	scanEBX int   // see placeActors
)

func isKey(s int) bool       { return s >= 0x1d && s <= 0x20 }
func isActorSpot(s int) bool { return s >= 0x6c && s <= 0x77 } // template placeholder

// @10cfc (inlined everywhere in the original)
func paletteIndex(id int) int {
	for k := range paletteTab {
		if paletteTab[k].id == id {
			return k
		}
	}
	return -1
}

// countActorPalettes (@10c8c): palettes are the rows of the Actors template's
// sprite plane; the list ends at the first row that does not start with a
// known actor code.
func countActorPalettes() int {
	n := 0
	for row := 0; row < 128; row++ {
		if paletteIndex(int(tpl[3].p[1][at(0, row)])) == -1 {
			break
		}
		n++
	}
	dbg("Num actor palettes = %d.\n", n)
	return n
}

// @10d34
func loadActorPalette(pal int) {
	gPalette = pal
	statPal, pathPal = statPal[:0], pathPal[:0]
	for i := 0; i < 128; i++ {
		id := int(tpl[3].p[1][at(i, pal)])
		k := paletteIndex(id)
		dbg("Actor = %d, index = %d", id, k)
		if k == -1 {
			break
		}
		switch paletteTab[k].kind {
		case 0, 2:
			dbg(" added to stationary palette.\n")
			statPal = append(statPal, paletteTab[k].actor)
		case 1:
			dbg(" added to path palette.\n")
			pathPal = append(pathPal, paletteTab[k].actor)
		}
	}
	if gDebug {
		say("\nUsing Actor palette %d\n", pal)
		say("Num actors in stationary palette %d\n", len(statPal))
		for _, a := range statPal {
			say("%d ", a)
		}
		say("\nNum actors in path palette %d\n", len(pathPal))
		for _, a := range pathPal {
			say("%d ", a)
		}
		say("\n")
	}
}

// collect lists every tile of plane p (inside the used rectangle) equal to val (@12148).
func collect(p []uint16, val int) int {
	n := 0
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if int(p[at(x, y)]) == val {
				listx[n], listy[n] = uint8(x), uint8(y)
				n++
			}
		}
	}
	return n
}

// @12210
func countDoors() int {
	n := 0
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if isDoor(int(W[at(x, y)])) {
				listx[n], listy[n] = uint8(x), uint8(y)
				n++
			}
		}
	}
	dbg("Found %d Doors.\n", n)
	return n
}

// @1239c
func isMaskedWall(x, y int) bool {
	i, w := int(I[at(x, y)]), int(W[at(x, y)])
	return (i >= 4 && i <= 9) || (w >= 0x9d && w <= 0xa0) || (w >= 0xa2 && w <= 0xb3)
}

// @12310
func countMaskedWalls() int {
	n := 0
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if isMaskedWall(x, y) {
				listx[n], listy[n] = uint8(x), uint8(y)
				n++
			}
		}
	}
	dbg("Found %d masked walls.\n", n)
	return n
}

func isKeySpot(x, y int) bool { return isKey(int(S[at(x, y)])) && isArea(int(W[at(x, y)])) }

// countKeys counts key placeholders inside room (gx,gy) (@11214).
func countKeys(gx, gy int) int {
	x0, y0, n := roomX0(gx), roomY0(gy), 0
	for j := 1; j < 16; j++ {
		for i := 1; i < 16; i++ {
			if isKeySpot(x0+i, y0+j) {
				n++
			}
		}
	}
	return n
}

// placeKeys places one key per locked area (@112b0). Key k goes somewhere in
// the region that is reachable before door k (region 0 = start, region
// 0x1d+k = behind door k).
func placeKeys() {
	var keyx, keyy [4]int
	region := 0

	for k := 0; k < 4; k++ {
		var rx, ry, i, j int
		keyx[k], keyy[k] = -1, -1
		if lockDoorPlaced[k] == 0 && lockUsedB[k] == 0 {
			continue
		}

		n := 0
		for gy := 0; gy < gGH; gy++ {
			for gx := 0; gx < gGW; gx++ {
				if rooms[gx][gy].region == region {
					n += countKeys(gx, gy)
				}
			}
		}
		dbg("Found %d keys in area %d on map.\n", n, k)

		if n == 0 {
			// no placeholder: turn an actor spot or a health item into the key
			for {
				rx = rrRand() % gGW
				ry = rrRand() % gGH
				if rooms[rx][ry].region == region && rooms[rx][ry].typ != 0x80 {
					break
				}
			}
			found := false
		search:
			for j = 1; j < 16; j++ {
				for i = 1; i < 16; i++ {
					x, y := roomX0(rx)+i, roomY0(ry)+j
					s := int(S[at(x, y)])
					if isActorSpot(s) {
						dbg("Actor at %d,%d changed to key %d.\n", x, y, k)
						found = true
						break search
					}
					if s == 0x24 {
						dbg("Health at %d,%d changed to key %d.\n", x, y, k)
						found = true
						break search
					}
				}
			}
			if !found {
				say("Couldn't find key on room.  Starting new map.\n")
				gValid = false
				return
			}
		} else {
			var cnt int
			for {
				rx = rrRand() % gGW
				ry = rrRand() % gGH
				cnt = countKeys(rx, ry)
				if rooms[rx][ry].typ != 0x80 && rooms[rx][ry].region == region && cnt > 0 {
					break
				}
			}
			pick := rrRand()%cnt + 1
			c, x, y := 0, 0, 0
		choose:
			for j = 1; j < 16; j++ {
				y = roomY0(ry) + j
				for i = 1; i < 16; i++ {
					x = roomX0(rx) + i
					if isKeySpot(x, y) {
						c++
						if c == pick {
							break choose
						}
					}
				}
			}
			dbg("Placing key %d at %d,%d.\n", k, x, y)
		}
		keyx[k] = roomX0(rx) + i
		keyy[k] = roomY0(ry) + j
		region = 0x1d + k
	}

	// drop every placeholder, then write the chosen keys
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if isKeySpot(x, y) {
				S[at(x, y)] = 0
			}
		}
	}
	placed := 0
	for k := 0; k < 4; k++ {
		if keyx[k] > -1 {
			S[at(keyx[k], keyy[k])] = uint16(0x1d + k)
			placed++
		}
	}
	dbg("%d keys placed.\n", placed)
}

// placeActors (game maps) fills each sound area with actors from the palette
// (@1240c). Template sprites 0x6c..0x77 are placeholders: (code-0x6c)/4 =
// kind (0,2 stationary / 1 path), (code-0x6c)%4 = facing.
func placeActors() {
	placed := 0
	scanEBX = gNumPalettes // what the register holds on entry (set @11184)
	for a := 0; a < gNumAreas; a++ {
		areatile, n, tiles := 0x6c+a, 0, 0
		for y := 4; y <= gMaxY; y++ {
			for x := 3; x <= gMaxX; x++ {
				if int(W[at(x, y)]) != areatile {
					continue
				}
				tiles++
				s := int(S[at(x, y)])
				if !isActorSpot(s) {
					continue
				}
				listx[n], listy[n], listz[n] = uint8(x), uint8(y), uint8(s)
				S[at(x, y)] = 0
				// ORIGINAL BUG, kept: the kind is read from listz[ebx] where
				// ebx is not the current entry but a leftover register (the
				// palette count on the first area, later the last index the
				// loop below looked at). It only matters when one of the two
				// palettes is empty.
				kind := (int(listz[scanEBX]) - 0x6c) / 4
				if kind == 1 {
					if len(pathPal) > 0 {
						n++
					}
				} else if len(statPal) > 0 {
					n++
				}
			}
		}
		toplace := tiles / actorDiv[gActors]
		if n < toplace {
			toplace = n
		}
		if placed+toplace > 400 {
			toplace = 400 - placed
		}
		dbg("\n\nTilesInArea   = %d\n", tiles)
		dbg("NumActors     = %d\n", n)
		dbg("ActorsToPlace = %d\n", toplace)

		for toplace > 0 {
			b := rrRand() % n
			start := b
			var x, y, z int
			for {
				x, y, z = int(listx[b]), int(listy[b]), int(listz[b])
				if z != 0 && S[at(x, y)] == 0 {
					break
				}
				b++
				if b >= n {
					b = 0
				}
				if b == start {
					// went all the way round. x,y keep the coordinates of the
					// entry before start, as in the original.
					dbg("No more placeable actors.\n")
					toplace = 0
					break
				}
			}
			scanEBX = b
			z = int(listz[b])
			if z == 0 {
				break
			}
			kind, dir, actor := (z-0x6c)/4, (z-0x6c)%4, -1
			if kind == 0 || kind == 2 {
				if len(statPal) > 0 {
					r := rrRand() % len(statPal)
					actor = statPal[r]
					dbg("Choosing actor %d from Stationary palette: %d.\n", r, actor)
				}
			} else if kind == 1 {
				if len(pathPal) > 0 {
					r := rrRand() % len(pathPal)
					actor = pathPal[r]
					dbg("Choosing actor %d from Path palette: %d.\n", r, actor)
				}
			}
			dbg("actor = %d, type = %d, dir = %d\n", actor, kind, dir)
			if actor == -1 {
				dbg("Actor not found.\n")
				listz[b] = 0
				toplace--
			} else if actorSprite[actor][kind][dir] != 0 {
				S[at(x, y)] = uint16(actorSprite[actor][kind][dir])
				dbg("Placing actor %d at %d,%d.\n", S[at(x, y)], x, y)
				toplace--
				placed++
			} else {
				dbg("Actor off\n")
				listz[b] = 0
				toplace--
			}
		}
	}
	dbg("ActorsPlaced = %d\n", placed)
	if placed < 1 {
		gValid = false
		say("%s", msgNoActorSpots)
	}
}

// placeStarts places the player starts (@128a8). Template sprites
// 0x112..0x115 mark candidates; at most 12 are kept.
func placeStarts() {
	n := 0
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			s := int(S[at(x, y)])
			if s >= 0x112 && s <= 0x115 {
				listx[n], listy[n], listz[n] = uint8(x), uint8(y), uint8(s-0x112)
				n++
				S[at(x, y)] = 0
			}
		}
	}
	dbg("Found %d start locations\n", n)
	if n < 1 {
		say("%s", msgNoStarts)
		gValid = false
		return
	}
	if n <= 12 {
		dbg("Placing all %d start locations\n", n)
		for i := 0; i < n; i++ {
			S[at(int(listx[i]), int(listy[i]))] = uint16(listz[i]) + 0x112
			dbg("Player start at %d,%d.\n", listx[i], listy[i])
		}
	} else {
		dbg("Placing 12 start locations\n")
		for c := 0; c < 12; {
			r := rrRand() % n
			x, y := int(listx[r]), int(listy[r])
			if S[at(x, y)] == 0 {
				S[at(x, y)] = uint16(listz[r]) + 0x112
				c++
				dbg("Player start at %d,%d.\n", x, y)
			}
		}
	}
}

// pickSpot picks a random listed spot whose sprite is want.
func pickSpot(n, want int) (x, y int) {
	for {
		r := rrRand() % n
		x, y = int(listx[r]), int(listy[r])
		if int(S[at(x, y)]) == want {
			return
		}
	}
}

func clearListed(n int) {
	for i := 0; i < n; i++ {
		S[at(int(listx[i]), int(listy[i]))] = 0
	}
}

// placeProtection turns some pistol spots into armour (@11b30).
func placeProtection() {
	n := collect(S, 0x30)
	num := rrRand() % (stuffPct[gStuff] * 5 / 100)
	dbg("Found %d weapons.  Placing %d protection.\n", n, num)
	for i := 0; i < num; i++ {
		var x, y int
		for {
			r := rrRand() % n
			x, y = int(listx[r]), int(listy[r])
			if s := S[at(x, y)]; s != 0x10f && s != 0x10e {
				break
			}
		}
		if rrRand()%100 < 50 {
			dbg("Heat vest placed at %d,%d.\n", x, y)
			S[at(x, y)] = 0x10f
		} else {
			dbg("Bullet-proof vest placed at %d,%d.\n", x, y)
			S[at(x, y)] = 0x10e
		}
	}
}

// placeWeapons (@11c80): template pistols (0x30) mark weapon spots.
func placeWeapons() {
	n := collect(S, 0x30)
	num := stuffPct[gStuff] * n / 100
	dbg("Found %d weapons.  Placing %d weapons.\n", n, num)
	clearListed(n)
	for i := 0; i < num; i++ {
		x, y := pickSpot(n, 0)
		roll := rrRand() % 100
		switch {
		case roll < 50:
			S[at(x, y)] = 0x30
			dbg("Pistol placed at %d,%d.\n", x, y)
		case roll < 70:
			S[at(x, y)] = 0x31
			dbg("MP40 placed at %d,%d.\n", x, y)
		default:
			S[at(x, y)] = uint16(weaponTab[rnd(8)])
			dbg("Weapon %d placed at %d,%d.\n", S[at(x, y)], x, y)
		}
	}
}

// placeHealth (@11e1c): template sprite 0x24 marks health spots.
func placeHealth() {
	n := collect(S, 0x24)
	num := stuffPct[gStuff] * n / 100
	dbg("Found %d health.  Placing %d health.\n", n, num)
	clearListed(n)
	for i := 0; i < num; i++ {
		x, y := pickSpot(n, 0)
		S[at(x, y)] = uint16(rnd(4) + 0x24)
		dbg("Health %d placed at %d,%d.\n", S[at(x, y)], x, y)
	}
}

// placeBonusBarrels (@11f4c): some barrels (0x10d) become bonus barrels (0x3e).
func placeBonusBarrels() {
	n := collect(S, 0x10d)
	num := stuffPct[gStuff] * n / 100
	dbg("Found %d barrels.  Placing %d Bonus Barrels.\n", n, num)
	for i := 0; i < num; i++ {
		x, y := pickSpot(n, 0x10d)
		S[at(x, y)] = 0x3e
		dbg("Bonus barrel placed at %d,%d.\n", x, y)
	}
}

// placePowerups (@12020): template sprite 0xff marks powerup spots.
func placePowerups() {
	n := collect(S, 0xff)
	num := stuffPct[gStuff] * n / 100
	dbg("Found %d powerups.  Placing %d powerups.\n", n, num)
	clearListed(n)
	for i := 0; i < num; i++ {
		x, y := pickSpot(n, 0)
		S[at(x, y)] = uint16(powerupTab[rnd(8)])
		dbg("Powerup %d placed at %d,%d.\n", S[at(x, y)], x, y)
	}
}

// replaceSprite replaces every sprite from by to inside the used rectangle.
func replaceSprite(from, to int) {
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if int(S[at(x, y)]) == from {
				S[at(x, y)] = uint16(to)
			}
		}
	}
}

// @11768
func stripCommOnly() {
	if gType == 0 {
		replaceSprite(0x11c, 0)
	}
}
func convertGameOnly() { replaceSprite(0x107, 0x39) } // @117ec
func stripC1()         { replaceSprite(0xc1, 0) }     // @12ac8

// @12be8
func stripInfo4to9() {
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if I[at(x, y)] >= 4 && I[at(x, y)] <= 9 {
				I[at(x, y)] = 0
			}
		}
	}
}

// fixInfoB000 rewrites info value 0xb000 from the wall height (@11a58).
func fixInfoB000() {
	lv := gWallHeight
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if I[at(x, y)] != 0xb000 {
				continue
			}
			s, v := int(S[at(x, y)]), 0
			if s >= 0x1cd && s <= 0x1d2 {
				if lv >= 2 {
					v = ((lv - 2) << 4) + 0xb000
				}
			} else if lv >= 3 {
				v = ((lv - 1) << 4) + 0xb000
			}
			I[at(x, y)] = uint16(v)
		}
	}
}

// setExit (@11868): the exit tile (wall 0xac under sprite 0x6b) gets the
// number of the next level in its info word; 0xff on the last level.
func setExit(next int) {
	if gType == 0 {
		return
	}
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if W[at(x, y)] == 0xac && S[at(x, y)] == 0x6b {
				I[at(x, y)] = uint16((next & 0xff) | 0xe200)
				dbg("Placing exit %x.\n", I[at(x, y)])
				return
			}
		}
	}
	say("No exit placed!\n")
	gValid = false
}

// countExits looks at the whole map, not just the used rectangle (@119d0).
func countExits() int {
	n := 0
	for i := 0; i < mapCells; i++ {
		if W[i] == 0xac && S[i] == 0x6b {
			n++
		}
	}
	return n
}

// @1194c
func countStarts() int {
	n := 0
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			s := S[at(x, y)]
			if s >= 0x13 && s <= 0x16 {
				dbg("Start found (%d, %d) = %d\n", x, y, s)
				n++
			}
		}
	}
	return n
}

// checkMap rejects maps with unreachable/odd open areas or misplaced things (@109ec).
func checkMap() {
	bad := false
	for gy := 0; gy < gGH; gy++ {
		for gx := 0; gx < gGW; gx++ {
			r := &rooms[gx][gy]
			if r.typ == 0x80 && r.explored != 0 {
				dbg("Open Area at %x,%x was explored.\n", gx, gy)
				bad = true
			}
			if r.typ == 0x80 && r.doors != 0 {
				dbg("Open Area at %x,%x has door val of %xh.\n", gx, gy, r.doors)
				bad = true
			}
		}
	}
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			w, s := int(W[at(x, y)]), int(S[at(x, y)])
			if isActorSpot(s) && !isArea(w) {
				dbg("Actor %d on illegal sound area %d at %d,%d\n", s, w, x, y)
				bad = true
			}
			if isKey(s) && !(isArea(w) || isDoor(w) || w == 0x66) {
				dbg("Key %d on illegal tile %d at %d,%d\n", s, w, x, y)
				bad = true
			}
		}
	}
	if bad {
		say("Discarding map.\n")
		gValid = false
		// with DEBUG the original waits for a key here and shows the map
	}
}
