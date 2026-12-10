// RANDROTT port - reading the template library (RTR) and writing the level
// file (RTL/RTC). Both use ROTT's level-file layout:
//
//	4 bytes tag, 4 bytes version (0x0101), 100 headers of 64 bytes, plane data.
//
// Planes are 128x128 16-bit words, RLEW-compressed: the word <tag> is followed
// by <count> <value>.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

// mapHdr is one 64-byte header, little endian:
// used, crc, rlewtag, specials, start[3], length[3], name[24].
type mapHdr struct {
	used, crc, rlewtag, specials uint32
	start, length                [3]uint32
}

var le = binary.LittleEndian

var (
	gCleanHeaders bool // CLEAN switch: zero what the original leaves uninitialised
	rtrRaw        []byte
	rtrHdr        [100]mapHdr
)

func fatal(format string, a ...any) {
	say(format, a...)
	say("\n")
	exit(1)
}

// @163b0
func rlewExpand(src []byte, count int, tag uint32) []uint16 {
	dst := make([]uint16, count)
	pos, n := 0, 0
	next := func() uint32 {
		if pos+2 > len(src) {
			pos = len(src)
			return 0
		}
		pos += 2
		return uint32(le.Uint16(src[pos-2:]))
	}
	for n < count && pos < len(src) {
		w := next()
		if w != tag {
			dst[n] = uint16(w)
			n++
			continue
		}
		run, val := next(), next()
		for ; run > 0 && n < count; run-- {
			dst[n] = uint16(val)
			n++
		}
	}
	return dst
}

// rlewCompress (@1641c): runs longer than 3 (or any run of the tag value)
// become tag,count,value.
func rlewCompress(src []uint16, tag uint16) []byte {
	var out []byte
	for i := 0; i < len(src); {
		val := src[i]
		run := 1
		for i+run < len(src) && src[i+run] == val {
			run++
		}
		i += run
		if run > 3 || val == tag {
			out = le.AppendUint16(out, tag)
			out = le.AppendUint16(out, uint16(run))
			out = le.AppendUint16(out, val)
		} else {
			for ; run > 0; run-- {
				out = le.AppendUint16(out, val)
			}
		}
	}
	return out
}

// crc16 (@1691c): CRC-16, polynomial 0xA001, initial value 0.
func crc16(p []byte) uint32 {
	var crc uint32
	for _, b := range p {
		crc ^= uint32(b)
		for k := 0; k < 8; k++ {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc & 0xffff
}

// @1659c
func loadTemplate(slot int) {
	h := &rtrHdr[slot]
	size := uint32(len(rtrRaw))
	for p := 0; p < 3; p++ {
		if h.start[p] > size || h.length[p] > size-h.start[p] {
			fatal("RTL_LoadMap: plane outside of file in %s", "template")
		}
		tpl[slot].p[p] = rlewExpand(rtrRaw[h.start[p]:h.start[p]+h.length[p]], mapCells, h.rlewtag)
	}
}

// rtrLoad is @164b8 plus the two loading loops of main (@10662, @106c5).
func rtrLoad(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		fatal("%s not found.", path)
	}
	rtrRaw = raw
	if len(raw) < 8+6400 || string(raw[:4]) != "RTR\x00" {
		fatal("RTL_OpenMap: %s is not a valid RTR map template.", path)
	}
	if le.Uint32(raw[4:]) != 0x101 {
		fatal("RTL_OpenMap: %s is not a version 1.1 map template.", path)
	}
	for n := range rtrHdr {
		b := raw[8+64*n:]
		h := &rtrHdr[n]
		h.used, h.crc, h.rlewtag, h.specials = le.Uint32(b), le.Uint32(b[4:]), le.Uint32(b[8:]), le.Uint32(b[12:])
		for p := 0; p < 3; p++ {
			h.start[p] = le.Uint32(b[16+4*p:])
			h.length[p] = le.Uint32(b[28+4*p:])
		}
	}

	// slots 0..: Connections, Entry Rooms, Exit Rooms, Actors, then room sheets
	for gNTemplates = 0; gNTemplates < 50 && rtrHdr[gNTemplates].used != 0; gNTemplates++ {
		loadTemplate(gNTemplates)
	}
	if gNTemplates <= 4 {
		say("RandRott requires that RTR files at a minimum contain\n" +
			"the following templates:\n" +
			"   1 Connection template\n   1 Entrance template\n   1 Exit template\n" +
			"   1 Actor template\n   At least 1 Room template\n\n" +
			"Please add these to your RTR files or use the defaults.\n")
		exit(1)
	}
	// slots 50..: room-plan sheets
	n := 50
	for ; n < 100 && rtrHdr[n].used != 0; n++ {
		loadTemplate(n)
	}
	gNLayouts = n - 50
	if gNLayouts == 0 {
		say("No map templates found in RTR file.\n")
		exit(1)
	}
}

// ---- output ----

const hdrBase = 0x8c // headers start here inside the original's file struct

var (
	outFile    *os.File
	outHdr     [0x1994]byte // the original's whole file struct
	outNumMaps int
	outPos     uint32
)

// dosHeapLeftovers fills outHdr with what the original's malloc'd struct held.
//
// The original only clears the `used` field of each header, so unused headers
// (and the tail of each level name) go to disk with whatever the heap held.
// With the stock RANDROTT.RTR under DOS/4GW that is, observed in every
// reference file:
//   - the raw (compressed) sprite plane of the last room-plan sheet,
//   - 12 bytes of heap bookkeeping,
//   - then the raw info plane of the last room sheet,
//
// all at the same offsets as in the struct. ROTT never reads these bytes.
// We reproduce them so the files compare equal; CLEAN writes zeros instead.
func dosHeapLeftovers() {
	heapHdr := [12]byte{0x94, 0x1e, 0, 0, 0x28, 0xd0, 0x1b, 0, 0x28, 0xd0, 0x1b, 0}
	clear(outHdr[:])
	if gCleanHeaders {
		return
	}
	a, b := &rtrHdr[50+gNLayouts-1], &rtrHdr[gNTemplates-1]
	copy(outHdr[:], rtrRaw[b.start[2]:b.start[2]+b.length[2]])
	if la := int(a.length[1]); la+12 <= len(outHdr) {
		copy(outHdr[:], rtrRaw[a.start[1]:a.start[1]+a.length[1]])
		copy(outHdr[la:], heapHdr[:])
	}
}

func outWrite(p []byte) {
	if _, err := outFile.Write(p); err != nil {
		fatal("Error writing level file: %s", err.Error())
	}
}

// rtlCreate is @167ec. The tag written is "RTC" for both game and comm-bat files.
func rtlCreate(path string) {
	dosHeapLeftovers()
	for n := 0; n < 100; n++ {
		le.PutUint32(outHdr[hdrBase+n*64:], 0)
	}
	f, err := os.Create(path)
	if err != nil {
		fatal("Error opening %s", path)
	}
	outFile = f
	outWrite([]byte{'R', 'T', 'C', 0, 1, 1, 0, 0})
	outWrite(outHdr[hdrBase : hdrBase+6400])
	outNumMaps = 0
	outPos = 0x1908
}

// @166b4
func rtlWriteMap() {
	h := outHdr[hdrBase+outNumMaps*64:]
	var buf []byte
	for p := 0; p < 3; p++ {
		c := rlewCompress(planes[p], 0xbeef)
		le.PutUint32(h[0x1c+4*p:], uint32(len(c)))
		le.PutUint32(h[0x10+4*p:], outPos+uint32(len(buf)))
		buf = append(buf, c...)
	}
	outWrite(buf)
	outPos += uint32(len(buf))
	le.PutUint32(h[0:], 1)
	le.PutUint32(h[8:], 0xbeef)
	le.PutUint32(h[12:], 0)
	le.PutUint32(h[4:], crc16(buf))
	name := fmt.Sprintf("RandROTT Level #%d", outNumMaps+1)
	copy(h[0x28:], name)
	h[0x28+len(name)] = 0 // the terminator; what follows stays as it was
	outNumMaps++
}

// rtlClose rewrites the headers, then appends the parameter text (@16894).
func rtlClose(trailer string) {
	if _, err := outFile.WriteAt(outHdr[hdrBase:hdrBase+6400], 8); err != nil {
		fatal("Error writing level file: %s", err.Error())
	}
	if _, err := outFile.Seek(0, 2); err != nil {
		fatal("Error writing level file: %s", err.Error())
	}
	outWrite([]byte(trailer))
	if err := outFile.Close(); err != nil {
		fatal("Error closing level file: %s", err.Error())
	}
}
