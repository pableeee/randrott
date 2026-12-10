// RANDROTT port - the room grid: maze, sound zones, extra openings, and the
// map-wide settings stored in the first tiles of each plane.
package main

// direction d: 0 = up, 1 = right, 2 = down, 3 = left   @10010 @10020
var (
	dirDX = [4]int{0, 1, 0, -1}
	dirDY = [4]int{-1, 0, 1, 0}
)

// percentage of the remaining inner walls that get opened, by MAZEY  @10030
var mazeyPct = [3]int{60, 40, 20}

func inGrid(gx, gy int) bool { return gx >= 0 && gx < gGW && gy >= 0 && gy < gGH }

// makeMaze is a depth-first maze (@1414c). A passage is only dug towards a
// room whose lock region is not lower than ours, so locked regions hang off
// the maze.
func makeMaze(gx, gy int) {
	r := &rooms[gx][gy]
	r.explored = 1
	d0 := rrRand() % 4
	d := d0
	for {
		nx, ny := gx+dirDX[d], gy+dirDY[d]
		if inGrid(nx, ny) {
			nb := &rooms[nx][ny]
			if nb.explored == 0 && nb.typ != 0x80 && r.region <= nb.region {
				r.doors |= 1 << d
				nb.doors |= 1 << ((d + 2) & 3)
				makeMaze(nx, ny)
			}
		}
		d = (d + 1) & 3
		if d == d0 {
			break
		}
	}
}

// makeSoundZones floods the grid assigning sound-zone numbers (@13fe8); a
// zone is closed after a random 1..5 rooms (big rooms count 3).
func makeSoundZones(gx, gy int) {
	r := &rooms[gx][gy]
	r.zone = gZone
	if r.typ == 3 || r.typ == 4 {
		gZoneLeft -= 3
	} else {
		gZoneLeft--
	}
	if gZoneLeft <= 0 {
		if gZone < 42 {
			gZone++
		}
		gZoneLeft = rrRand()%5 + 1
	}
	d0 := rrRand() % 4
	d := d0
	for {
		nx, ny := gx+dirDX[d], gy+dirDY[d]
		if inGrid(nx, ny) && rooms[nx][ny].zone == -1 {
			makeSoundZones(nx, ny)
		}
		d = (d + 1) & 3
		if d == d0 {
			break
		}
	}
	if gZone < 42 {
		gZone++
	}
	gZoneLeft = rrRand()%5 + 1
}

// countInnerWalls counts closed sides between two real rooms, each from both
// rooms (@13eb4).
func countInnerWalls() int {
	n := 0
	for gy := 0; gy < gGH; gy++ {
		for gx := 0; gx < gGW; gx++ {
			if rooms[gx][gy].typ == 0x80 {
				continue
			}
			for d := 0; d < 4; d++ {
				nx, ny := gx+dirDX[d], gy+dirDY[d]
				if inGrid(nx, ny) && rooms[gx][gy].doors&(1<<d) == 0 && rooms[nx][ny].typ != 0x80 {
					n++
				}
			}
		}
	}
	return n
}

// removeWalls opens random extra walls so the maze has loops (@13d38).
func removeWalls() {
	target := mazeyPct[gMazey] * (countInnerWalls() / 2) / 100
	removed := 0
	for removed < target {
		gx := rrRand() % gGW
		gy := rrRand() % gGH
		d := rrRand() % 4
		nx, ny := gx+dirDX[d], gy+dirDY[d]
		if !inGrid(nx, ny) {
			continue
		}
		r, nb := &rooms[gx][gy], &rooms[nx][ny]
		if r.doors&(1<<d) != 0 || r.typ == 0x80 || nb.typ == 0x80 {
			continue
		}
		r.doors |= 1 << d
		nb.doors |= 1 << ((d + 2) & 3)
		removed += 2
	}
}

// pickMapSettings chooses floor, wall height, sky/ceiling, fog, light and
// song (@13a2c). ROTT keeps these in the top-left tiles of the planes.
func pickMapSettings() {
	var r int
	W[0] = uint16(rnd(16) + 0xb4) // floor
	if rnd(100)+1 <= 4 {
		r = rrRand()%8 + 1
		S[0] = uint16(r + 0x1c1)
		gWallHeight = r + 8
		dbg("High walls selected.  WallHeight = %d\n", gWallHeight)
	} else {
		r = rrRand()%8 + 1
		if r < 3 {
			r = 3
		}
		gWallHeight = r
		S[0] = uint16(r + 0x59)
		dbg("Normal walls selected.  WallHeight = %d\n", gWallHeight)
	}
	if rnd(100)+1 <= 50 {
		r = rrRand() % 5
		W[1] = uint16(r + 0xea)
		dbg("Sky %d selected.\n", r)
		S[1] = 0x61
		gOutdoor = 1
	} else {
		r = rrRand() % 16
		W[1] = uint16(r + 0xc6)
		gOutdoor = 0
		dbg("Ceiling %d selected.\n", r)
	}
	if gOutdoor != 0 && chance(15) {
		S[2] = 0x69
		dbg("Fog chosen.\n")
		r = rrRand() % 6
		W[2] = uint16(r + 0xda)
		dbg("Fog Light level %d selected.\n", r)
		r = rrRand() % 4
		W[3] = uint16(r + 0x100)
		dbg("Fog Light diminishing %d.\n", r)
	} else {
		S[2] = 0x68
		dbg("No fog.\n")
		S[3] = 0x8b
		r = rrRand() % 4
		W[2] = uint16(r + 0xdc)
		dbg("Light level %d selected.\n", r)
		r = rrRand() % 6
		W[3] = uint16(r + 0x100)
		dbg("Light diminishing %d.\n", r)
	}
	r = rrRand() % 19
	I[4] = uint16(r + 0xba00)
	dbg("Song %d selected.\n", r)
}

// autodecorate replaces template walls 1..4, placeholders for the room's
// wall set (@138d8).
func autodecorate() {
	for gx := 0; gx < gGW; gx++ {
		for gy := 0; gy < gGH; gy++ {
			set := rooms[gx][gy].wallset
			for y := roomY0(gy); y < roomY0(gy)+16; y++ {
				for x := roomX0(gx); x < roomX0(gx)+16; x++ {
					w := int(W[at(x, y)])
					if w >= 1 && w <= 4 {
						W[at(x, y)] = tpl[0].p[0][set+w-1]
					}
				}
			}
		}
	}
}
