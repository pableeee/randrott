// RANDROTT port - choosing a template block for every cell of the room grid
// and copying the blocks into the map.
//
// Room templates are the RTR maps from slot 4 on. Each is an 8x8 sheet of
// 16x16 blocks:
//
//	rows 0-2  single rooms
//	row  3    elevator rooms
//	rows 4-5  rooms two cells tall (upper half / lower half)
//	rows 6-7  rooms two cells wide (even column / odd column)
//
// In game maps the entry cell always uses template 1 and the exit cell
// template 2, at the same block coordinates.
package main

// pickTemplate returns the template to use for a room of w x h cells at (gx,gy) (@149ac).
func pickTemplate(t, gx, gy, w, h int) int {
	if gType == 0 {
		return t
	}
	if (gx == gEntryX && gy == gEntryY) || (gx+w-1 == gEntryX && gy+h-1 == gEntryY) {
		return 1
	}
	if (gx == gExitX && gy == gExitY) || (gx+w-1 == gExitX && gy+h-1 == gExitY) {
		return 2
	}
	return t
}

func randomTemplate() int { return rrRand()%(gNTemplates-4) + 4 }

// regionWallset is the wall set of the room's lock region.
func regionWallset(r *room) int {
	if r.region != 0 {
		return regionStyle[r.region-0x1c]
	}
	return regionStyle[0]
}

// @14a2c
func placeSingle(gx, gy int) {
	r := &rooms[gx][gy]
	r.tpl = pickTemplate(randomTemplate(), gx, gy, 1, 1)
	v := rrRand() % 24
	r.tx = v % 8
	r.ty = v / 8
	r.special = 0
	r.typ = 1
	if chance(80) {
		r.wallset = regionWallset(r)
	} else {
		r.wallset = rnd(32) << 2
	}
}

// placeElevator makes an elevator room; n is the elevator pair number (@14b24).
func placeElevator(gx, gy, n int) {
	r := &rooms[gx][gy]
	r.tpl = pickTemplate(randomTemplate(), gx, gy, 1, 1)
	v := rrRand() % 8
	r.tx = v % 8
	r.ty = v/8 + 3
	r.special = n + 0x5a
	r.typ = 2
	if chance(80) {
		r.wallset = regionWallset(r)
	} else {
		r.wallset = rnd(32) << 2
	}
}

// placeTall covers (gx,gy) and (gx,gy+1) (@14c30).
func placeTall(gx, gy int) {
	a, b := &rooms[gx][gy], &rooms[gx][gy+1]
	a.tpl = pickTemplate(randomTemplate(), gx, gy, 1, 2)
	b.tpl = a.tpl
	v := rrRand() % 8
	a.tx, b.tx = v%8, v%8
	a.ty = v/8 + 4
	b.ty = v/8 + 5
	a.typ, b.typ = 3, 3
	a.special, b.special = 0, 0
	if rnd(100)+1 <= 80 {
		a.wallset = regionWallset(a)
	} else {
		a.wallset = rnd(32) * 4
	}
	b.wallset = a.wallset
	a.doors |= 4
	b.doors |= 1
}

// placeWide covers (gx,gy) and (gx+1,gy) (@14dc8).
func placeWide(gx, gy int) {
	a, b := &rooms[gx][gy], &rooms[gx+1][gy]
	a.tpl = pickTemplate(randomTemplate(), gx, gy, 2, 1)
	b.tpl = a.tpl
	v := rrRand() % 8
	a.tx = (v % 4) * 2
	b.tx = (v%4)*2 + 1
	a.ty = v/4 + 6
	b.ty = a.ty
	a.typ, b.typ = 4, 4
	a.special, b.special = 0, 0
	if rnd(100)+1 <= 80 {
		a.wallset = regionWallset(a)
	} else {
		a.wallset = rnd(32) * 4
	}
	b.wallset = a.wallset
	a.doors |= 2
	b.doors |= 8
}

// placeElevators places pairs of elevator rooms, at most 4 pairs (@146c4).
// An elevator joining two lock regions acts as that lock's door (the key
// sprite goes on tile 0x66).
func placeElevators() {
	n := 0
	for need := 2; need <= gFreeRooms && n < 4; need += 2 {
		var ax, ay, bx, by, lock int
		stop := false
		for {
			stop = rnd(100)+1 <= 50
			if stop {
				break
			}
			for {
				ax = rrRand() % gGW
				ay = rrRand() % gGH
				if rooms[ax][ay].typ == 0 {
					break
				}
			}
			for {
				bx = rrRand() % gGW
				by = rrRand() % gGH
				if rooms[bx][by].typ == 0 && !(ax == bx && ay == by) {
					break
				}
			}
			ra, rb := rooms[ax][ay].region, rooms[bx][by].region
			lock = max(ra, rb)
			if ra == rb {
				lock = 0
			}
			if lock == 0 || lockUsedB[lock-0x1d] == 0 {
				break
			}
		}
		if stop {
			break
		}
		placeElevator(ax, ay, n)
		placeElevator(bx, by, n)
		rooms[ax][ay].locksprite = lock
		rooms[bx][by].locksprite = lock
		if lock > 0 {
			lockUsedB[lock-0x1d] = 1
		}
		n++
	}
	dbg("Placed %d elevators.\n", n)
}

// @14880
func selectRooms() {
	dbg("Selecting rooms.\n")
	for gy := 0; gy < gGH; gy++ {
		for gx := 0; gx < gGW; gx++ {
			r := &rooms[gx][gy]
			if r.typ != 0 {
				continue
			}
			roll := rrRand() % 100
			if roll < 20 {
				if gx+1 < gGW && rooms[gx+1][gy].typ == 0 && rooms[gx+1][gy].region == r.region {
					placeWide(gx, gy)
					continue
				}
			} else if roll < 40 {
				if gy+1 < gGH && rooms[gx][gy+1].typ == 0 && rooms[gx][gy+1].region == r.region {
					placeTall(gx, gy)
					continue
				}
			}
			placeSingle(gx, gy)
		}
	}
}

// @14354
func copyRoom(gx, gy int) {
	r := &rooms[gx][gy]
	t := &tpl[r.tpl]
	for j := 0; j < 16; j++ {
		for i := 0; i < 16; i++ {
			src := at(r.tx*16+i, r.ty*16+j)
			dst := at(roomX0(gx)+i, roomY0(gy)+j)
			W[dst] = t.p[0][src]
			S[dst] = t.p[1][src]
			I[dst] = t.p[2][src]
		}
	}
}

// copyElevatorRoom copies an elevator room (@144e8). Sprite 0x5a becomes the
// elevator's pair number, and the sprite on wall 0x66 becomes the lock (key) number.
func copyElevatorRoom(gx, gy int) {
	r := &rooms[gx][gy]
	t := &tpl[r.tpl]
	for j := 0; j < 16; j++ {
		for i := 0; i < 16; i++ {
			src := at(r.tx*16+i, r.ty*16+j)
			dst := at(roomX0(gx)+i, roomY0(gy)+j)
			s := int(t.p[1][src])
			W[dst] = t.p[0][src]
			if s == 0x5a {
				s = r.special
			}
			if t.p[0][src] == 0x66 {
				s = r.locksprite
			}
			S[dst] = uint16(s)
			I[dst] = t.p[2][src]
		}
	}
}

// @14474
func fillSolid(gx, gy int) {
	for j := 0; j < 16; j++ {
		for i := 0; i < 16; i++ {
			dst := at(roomX0(gx)+i, roomY0(gy)+j)
			W[dst], S[dst], I[dst] = 1, 0, 0
		}
	}
}

// @142cc
func buildMap() {
	for gy := 0; gy < gGH; gy++ {
		for gx := 0; gx < gGW; gx++ {
			t := rooms[gx][gy].typ
			switch {
			case t == 2:
				copyElevatorRoom(gx, gy)
			case t >= 0x80 && t <= 0x82:
				fillSolid(gx, gy)
			default:
				copyRoom(gx, gy)
			}
		}
	}
}
