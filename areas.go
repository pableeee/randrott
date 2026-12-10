// RANDROTT port - sound areas.
package main

func isArea(w int) bool { return w >= 0x6c && w < 0x97 } // walkable area tile

// isOpen reports tiles sound travels through.
func isOpen(x, y int) bool {
	w, s := int(W[at(x, y)]), int(S[at(x, y)])
	return isArea(w) || isMaskedWall(x, y) || (w >= 0x112 && w <= 0x115) ||
		(s >= 0x100 && s <= 0x103) || w == 0x66
}

// createSoundAreas renumbers the area tiles (@158b4). Every connected open
// region gets its own area code 0x6c, 0x6d, ... (the last code, 0x6c+42, is
// reused when there are more regions). The flood fill is an explicit
// depth-first walk using the shared lists as its stack, and it marks a tile
// visited before testing it, exactly as the original does.
func createSoundAreas() {
	dbg("Creating sound areas.\n")
	area, tile := 0, 0x6c
	for y := 4; y <= gMaxY; y++ {
		for x := 3; x <= gMaxX; x++ {
			if areabuf[at(x, y)] != 0 || !isOpen(x, y) {
				continue
			}
			cx, cy, d := x, y, 0
			listx[0], listy[0], listz[0] = uint8(cx), uint8(cy), 0
			n := 1
			if isArea(int(W[at(x, y)])) {
				W[at(x, y)] = uint16(tile)
			}
			areabuf[at(x, y)] = 1
			for n > 0 {
				n--
				cx, cy, d = int(listx[n]), int(listy[n]), int(listz[n])
				for d < 4 {
					nx, ny := cx+dirDX[d&3], cy+dirDY[d&3]
					d++
					if nx < 3 || nx > gMaxX || ny < 4 || ny > gMaxY {
						continue
					}
					if areabuf[at(nx, ny)] != 0 {
						continue
					}
					areabuf[at(nx, ny)] = 1
					if !isOpen(nx, ny) {
						continue
					}
					if isArea(int(W[at(nx, ny)])) {
						W[at(nx, ny)] = uint16(tile)
					}
					listx[n], listy[n], listz[n] = uint8(cx), uint8(cy), uint8(d)
					n++
					cx, cy, d = nx, ny, 0
				}
			}
			if area < 42 {
				tile++
				area++
			}
		}
	}
	gNumAreas = area
}
