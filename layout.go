// RANDROTT port - start of a new map: blank planes and the 7x7 room plan.
package main

// planLayout picks a room plan (@150cc).
//
// Plans live in the RTR maps from slot 50 on. Such a map is a sheet of
// 8x8-tile cells; a cell whose top-left wall tile is 0x48 holds a plan in the
// 7x7 tiles at (+1,+1):
//
//	wall plane   0 = no room here (solid), anything else = room
//	sprite plane lock region of the room (0, or key sprite 0x1d..0x20)
//	info plane   10 = entry room, 13 = exit room
//
// The plan is then randomly transposed and mirrored.
func planLayout() {
	var a, t [3][7][7]uint16

	first := rrRand() % gNLayouts
	cur := first
	var p []uint16
	count := 0
	for {
		p = tpl[cur+50].p[0]
		count = 0
		for cx := 0; cx < 16; cx++ {
			for cy := 0; cy < 16; cy++ {
				if p[at(cx*8, cy*8)] == 0x48 {
					count++
				}
			}
		}
		if count != 0 {
			break
		}
		cur++
		if cur >= gNLayouts {
			cur = 0
		}
		if cur == first {
			say("\n\nNo map templates found.\n")
			exit(1)
		}
	}

	pick := rrRand() % count
	seen := 0
	gPlanX, gPlanY = 1, 1
search:
	for cx := 0; cx < 16; cx++ {
		for cy := 0; cy < 16; cy++ {
			if p[at(cx*8, cy*8)] != 0x48 {
				continue
			}
			if seen == pick {
				gPlanX = cx*8 + 1
				gPlanY = cy*8 + 1
				break search
			}
			seen++
		}
	}
	cur += 50
	dbg("Using map at %d,%d on template %d.\n", gPlanX, gPlanY, cur)

	for k := 0; k < 3; k++ {
		for x := 0; x < 7; x++ {
			for y := 0; y < 7; y++ {
				a[k][x][y] = tpl[cur].p[k][at(gPlanX+x, gPlanY+y)]
			}
		}
	}

	if rnd(100)+1 <= 50 {
		dbg("Rotate 90 degrees.\n")
		t = a
		for k := 0; k < 3; k++ {
			for x := 0; x < 7; x++ {
				for y := 0; y < 7; y++ {
					a[k][x][y] = t[k][y][x]
				}
			}
		}
	}
	if rnd(100)+1 <= 50 {
		dbg("Flip horizontal.\n")
		t = a
		for k := 0; k < 3; k++ {
			for x := 0; x < 7; x++ {
				for y := 0; y < 7; y++ {
					a[k][x][y] = t[k][6-x][y]
				}
			}
		}
	}
	if rnd(100)+1 <= 50 {
		dbg("Flip vertical.\n")
		t = a
		for k := 0; k < 3; k++ {
			for x := 0; x < 7; x++ {
				for y := 0; y < 7; y++ {
					a[k][x][y] = t[k][x][6-y]
				}
			}
		}
	}

	gFreeRooms = gGW * gGH
	for x := 0; x < 7; x++ {
		for y := 0; y < 7; y++ {
			r := &rooms[x][y]
			r.region = int(a[1][x][y])
			if a[0][x][y] == 0 {
				r.zone = -(x + 0x40 + 8*y)
				r.typ = 0x80
				gFreeRooms--
			}
			if a[2][x][y] == 10 {
				dbg("Found start room at %d,%d.\n", x, y)
				gEntryX, gEntryY = x, y
			}
			if a[2][x][y] == 13 {
				dbg("Found exit room at %d,%d.\n", x, y)
				gExitX, gExitY = x, y
			}
		}
	}
}

// initMap starts a new map (@14f60). w,h are in tiles (always 112x112, a 7x7 grid).
func initMap(w, h int) {
	for i := 0; i < mapCells; i++ {
		W[i], S[i], I[i] = 1, 0, 0
	}
	gGW = w / 16
	gGH = h / 16
	gMaxX = gGW*16 + 2
	gMaxY = gGH*16 + 3
	for x := 0; x < 8; x++ {
		for y := 0; y < 8; y++ {
			// the original does not reset the region field
			rooms[x][y] = room{region: rooms[x][y].region, zone: -1}
		}
	}
	planLayout()
	clear(areabuf)
	gOutdoor = 0
	gNumAreas = 0
	lockDoorPlaced = [4]int{}
	lockUsedB = [4]int{}
}
