// RANDROTT port - walls between rooms and around the map.
package main

// conn reads the Connections sheet (template map 0, wall plane), which holds
// the 4-tile-wide pieces that go in the middle of a room side.
// Column = style*4 (32 styles), and each kind of connection uses two rows
// (one per side of the boundary):
//
//	2 / 4   outer edge of the map (plain / when gOutdoor)
//	6, 9    open doorway variants
//	12      opening between rooms of the same zone without a door flag
//	15      door (gets the lock number in the sprite plane)
//	18      solid
func conn(row, col int) uint16 { return tpl[0].p[0][at(col, row)] }

func isDoor(w int) bool {
	return (w >= 0x5a && w <= 0x68) || (w >= 0x21 && w <= 0x23) || (w >= 0x9a && w <= 0x9c)
}

// pickConnection chooses the connection between room cur and its neighbour nb
// (prev is the same neighbour, addressed the other way in the original).
// It returns the template row, or -1 when nothing is to be drawn.
func pickConnection(cur, nb, prev *room, doorbit int) (kind, style, lock int) {
	a, b := cur.region, nb.region
	lock = max(a, b)
	if a == b {
		lock = 0
	}

	// each lock gets only one door
	if cur.doors&doorbit != 0 && lock > 0 &&
		(lockDoorPlaced[lock-0x1d] != 0 || lockUsedB[lock-0x1d] != 0) {
		cur.doors &^= doorbit
		lock = 0
	}

	if rnd(100)+1 <= 80 {
		if a != 0 {
			style = regionStyle[a-0x1c]
		} else {
			style = regionStyle[0]
		}
	} else {
		style = rnd(32) * 4
	}

	switch {
	case cur.doors&doorbit == 0:
		if prev.zone == cur.zone {
			kind = 12
		} else {
			kind = 18
		}
	case prev.zone == cur.zone && lock == 0:
		if rnd(100)+1 <= 50 {
			kind = 6
		} else {
			kind = 9
		}
	default:
		kind = 15
	}

	if cur.typ == 0x80 || nb.typ == 0x80 {
		if cur.typ == nb.typ {
			return -1, style, lock
		}
		kind = 18
	}
	if lock > 0 && kind == 15 {
		lockDoorPlaced[lock-0x1d] = 1
	}
	return kind, style, lock
}

func putConn(x, y int, v uint16, lock int) {
	W[at(x, y)] = v
	if isDoor(int(v)) {
		S[at(x, y)] = uint16(lock)
	}
}

// edgePiece picks the piece for one outer side: rand()%32 first, then the row.
func edgePiece() (style, row int) {
	style = (rrRand() % 32) * 4
	row = 2
	if gOutdoor != 0 && chance(50) {
		row = 4
	}
	return
}

// @12c64
func replaceWalls() {
	// boundaries between vertically adjacent rooms
	for gx := 0; gx < gGW; gx++ {
		for gy := 1; gy < gGH; gy++ {
			cur := &rooms[gx][gy]
			nb := &rooms[gx+dirDX[0]][gy+dirDY[0]]
			kind, style, lock := pickConnection(cur, nb, &rooms[gx][gy-1], 1)
			if kind < 0 {
				continue
			}
			x0 := 9 + 16*gx
			yUp := 0x13 + 16*(gy-1)
			yDn := yUp + 1
			ya, yb := yDn, yUp
			if rnd(100)+1 <= 50 {
				ya, yb = yUp, yDn
			}
			for i := 0; i < 4; i++ {
				if W[at(x0+i, ya)] == 0x48 || nb.typ == 0x80 {
					putConn(x0+i, ya, conn(kind, style+i), lock)
				}
				if W[at(x0+i, yb)] == 0x48 || cur.typ == 0x80 {
					putConn(x0+i, yb, conn(kind+1, style+i), lock)
				}
			}
		}
	}

	// boundaries between horizontally adjacent rooms
	for gx := 1; gx < gGW; gx++ {
		for gy := 0; gy < gGH; gy++ {
			cur := &rooms[gx][gy]
			nb := &rooms[gx+dirDX[3]][gy+dirDY[3]]
			kind, style, lock := pickConnection(cur, nb, &rooms[gx-1][gy], 8)
			if kind < 0 {
				continue
			}
			y0 := 10 + 16*gy
			xRt := 0x13 + 16*(gx-1)
			xLf := xRt - 1
			xa, xb := xRt, xLf
			if rnd(100)+1 <= 50 {
				xa, xb = xLf, xRt
			}
			for i := 0; i < 4; i++ {
				if W[at(xa, y0+i)] == 0x48 || nb.typ == 0x80 {
					putConn(xa, y0+i, conn(kind, style+i), lock)
				}
				if W[at(xb, y0+i)] == 0x48 || cur.typ == 0x80 {
					putConn(xb, y0+i, conn(kind+1, style+i), lock)
				}
			}
		}
	}

	// the four outer sides: top, right, bottom, left
	for gx := 0; gx < gGW; gx++ {
		if rooms[gx][0].typ == 0x80 {
			continue
		}
		style, row := edgePiece()
		for i := 0; i < 4; i++ {
			W[at(9+16*gx+i, 4)] = conn(row, style+i)
		}
	}
	for gy := 0; gy < gGH; gy++ {
		if rooms[gGW-1][gy].typ == 0x80 {
			continue
		}
		style, row := edgePiece()
		for i := 0; i < 4; i++ {
			W[at((gGW-1)*16+0x12, 10+16*gy+i)] = conn(row, style+i)
		}
	}
	for gx := 0; gx < gGW; gx++ {
		if rooms[gx][gGH-1].typ == 0x80 {
			continue
		}
		style, row := edgePiece()
		for i := 0; i < 4; i++ {
			W[at(9+16*gx+i, (gGH-1)*16+0x13)] = conn(row, style+i)
		}
	}
	for gy := 0; gy < gGH; gy++ {
		if rooms[0][gy].typ == 0x80 {
			continue
		}
		style, row := edgePiece()
		for i := 0; i < 4; i++ {
			W[at(3, 10+16*gy+i)] = conn(row, style+i)
		}
	}

	// whatever placeholder (0x48) is left becomes 0xb3 with sprite 0xd2
	for y := 5; y <= gMaxY; y++ {
		for x := 4; x <= gMaxX; x++ {
			if W[at(x, y)] == 0x48 {
				W[at(x, y)] = 0xb3
				S[at(x, y)] = 0xd2
			}
		}
	}

	// a frame of wall 1 around everything
	for y := 1; y <= gMaxY+3; y++ {
		W[at(0, y)] = 1
		W[at(gMaxX+3, y)] = 1
	}
	for x := 0; x <= gMaxX+3; x++ {
		W[at(x, 1)] = 1
		W[at(x, gMaxY+3)] = 1
	}

	// outdoor maps: a two-tile ring (wall 0x2a, info 0xd) inside that frame
	if gOutdoor != 0 {
		ring := func(x, y int) {
			I[at(x, y)] = 0xd
			W[at(x, y)] = 0x2a
		}
		for y := 2; y <= gMaxY+2; y++ {
			ring(1, y)
			ring(2, y)
			ring(gMaxX+1, y)
			ring(gMaxX+2, y)
		}
		for x := 1; x <= gMaxX+2; x++ {
			ring(x, 2)
			ring(x, 3)
			ring(x, gMaxY+1)
			ring(x, gMaxY+2)
		}
	}
}
