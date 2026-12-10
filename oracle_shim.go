//go:build oracle

// The port's side of `binoracle diff`: binoracle runs a routine of the original
// RANDROTT.EXE in an emulator and, through this shim, the Go function that
// replaces it, on the same inputs, and compares what both did.
//
//	go build -tags oracle -o randrott-oracle .
//	binoracle diff make_maze -n 5000 --shim './randrott-oracle oracle-shim'
//
// Protocol: JSON lines on stdin/stdout (binoracle's docs/shim-protocol.md).
// See docs/binoracle.md.
package main

import (
	"bufio"
	"encoding/json"
	"os"
)

// word indexes inside a room, as laid out in the original (oracle.toml: rooms)
const (
	rwTpl = iota
	rwTx
	rwTy
	rwType
	rwSpecial
	rwExplored
	rwWallset
	rwUnused
	rwZone
	rwDoors
	rwRegion
	rwLockSprite
	rwWords
)

func init() {
	if len(os.Args) > 1 && os.Args[1] == "oracle-shim" {
		oracleShim()
		os.Exit(0)
	}
}

type shimCase map[string]any

func (c shimCase) num(k string) int { return int(int64(c[k].(float64))) }

// grid reads an 8x8 list indexed [gx][gy].
func (c shimCase) grid(k string) (g [8][8]int) {
	for gx, col := range c[k].([]any) {
		for gy, v := range col.([]any) {
			g[gx][gy] = int(v.(float64))
		}
	}
	return
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// resetGrid gives every case the same starting grid the generators write.
func resetGrid(zone int) {
	gGW, gGH = 7, 7
	for gx := range rooms {
		for gy := range rooms[gx] {
			rooms[gx][gy] = room{zone: zone}
		}
	}
}

func roomWords() []int {
	out := make([]int, 0, 8*8*rwWords)
	for gx := range rooms {
		for gy := range rooms[gx] {
			r := &rooms[gx][gy]
			out = append(out, r.tpl, r.tx, r.ty, r.typ, r.special, r.explored,
				r.wallset, 0, r.zone, r.doors, r.region, r.locksprite)
		}
	}
	return out
}

// shimFuncs maps a function name of oracle.toml to the Go code that replaces it.
// Each returns the values of the state it may have changed.
var shimFuncs = map[string]func(c shimCase) map[string]any{
	"rand": func(c shimCase) map[string]any {
		rrSrand(uint32(c.num("seed")))
		ax := rrRand()
		return map[string]any{"ax": ax, "seed": randState}
	},
	"rnd": func(c shimCase) map[string]any {
		rrSrand(uint32(c.num("seed")))
		ax := rnd(c.num("n"))
		return map[string]any{"ax": ax, "seed": randState}
	},
	"chance": func(c shimCase) map[string]any {
		rrSrand(uint32(c.num("seed")))
		ax := boolInt(chance(c.num("pct")))
		return map[string]any{"ax": ax, "seed": randState}
	},
	"crc16": func(c shimCase) map[string]any {
		var buf []byte
		for _, v := range c["data"].([]any) {
			buf = append(buf, byte(v.(float64)))
		}
		return map[string]any{"ax": crc16(buf[:c.num("len")])}
	},
	"pick_template": func(c shimCase) map[string]any {
		gType = c.num("type")
		gEntryX, gEntryY = c.num("entry_x"), c.num("entry_y")
		gExitX, gExitY = c.num("exit_x"), c.num("exit_y")
		return map[string]any{"ax": pickTemplate(c.num("t"), c.num("gx"), c.num("gy"), c.num("w"), c.num("h"))}
	},
	"count_inner_walls": func(c shimCase) map[string]any {
		resetGrid(0)
		types, doors := c.grid("types"), c.grid("doors")
		for gx := range rooms {
			for gy := range rooms[gx] {
				rooms[gx][gy].typ, rooms[gx][gy].doors = types[gx][gy], doors[gx][gy]
			}
		}
		return map[string]any{"ax": countInnerWalls()}
	},
	"make_maze": func(c shimCase) map[string]any {
		resetGrid(-1)
		types, regions := c.grid("types"), c.grid("regions")
		for gx := range rooms {
			for gy := range rooms[gx] {
				rooms[gx][gy].typ, rooms[gx][gy].region = types[gx][gy], regions[gx][gy]
			}
		}
		rrSrand(uint32(c.num("seed")))
		makeMaze(c.num("gx"), c.num("gy"))
		return map[string]any{"seed": randState, "rooms": roomWords()}
	},
}

func oracleShim() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := json.NewEncoder(os.Stdout)
	dec := json.NewDecoder(in)

	var hdr struct {
		Fn  string
		Out []string
	}
	if err := dec.Decode(&hdr); err != nil {
		return
	}
	fn, ok := shimFuncs[hdr.Fn]
	if !ok {
		out.Encode(map[string]any{"ok": false, "error": "unknown fn " + hdr.Fn})
		return
	}
	out.Encode(map[string]any{"ok": true})

	for {
		var msg struct{ In shimCase }
		if err := dec.Decode(&msg); err != nil {
			return // EOF: the run is over
		}
		got := fn(msg.In)
		// answer with the header's own names, so oracle.toml decides the columns
		ans := map[string]any{}
		for _, name := range hdr.Out {
			if v, ok := got[name]; ok {
				ans[name] = v
			}
		}
		out.Encode(map[string]any{"out": ans})
	}
}
