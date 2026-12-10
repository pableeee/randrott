// RANDROTT port - command line, the per-level loop and the generation pass.
//
//	randrott TYPE=<comm,game> MAZEY=<low,med,high> NAME=<filename>
//	         NUMLEVELS=<1-100> STUFF=<low,med,high> ACTORS=<few,normal,many>
//	         SEED=<n> [TEMPLATE=<file.RTR>] [DEBUG] [CLEAN]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---- command line  @15794 @157f4 @1587c ----

func stripSwitch(a string) string {
	if a != "" && (a[0] == '-' || a[0] == '/') {
		return a[1:]
	}
	return a
}

func checkParm(name string) bool {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(name, stripSwitch(a)) {
			return true
		}
	}
	return false
}

func parmValue(name string) (string, bool) {
	n := len(name)
	for _, a := range os.Args[1:] {
		a = stripSwitch(a)
		if len(a) > n && strings.EqualFold(name, a[:n]) && a[n] == '=' {
			return a[n+1:], true
		}
	}
	return "", false
}

func lookup(v string, table []string) int {
	for i, t := range table {
		if strings.EqualFold(v, t) {
			return i
		}
	}
	return -1
}

// atoi behaves like the C runtime's: leading blanks, optional sign, digits,
// stops at the first other character, wraps at 32 bits.
func atoi(s string) int32 {
	s = strings.TrimLeft(s, " \t")
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	var v uint32
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		v = v*10 + uint32(s[i]-'0')
	}
	if neg {
		v = -v
	}
	return int32(v)
}

func usage() {
	showHint = false
	say("\nUSAGE: randrott TYPE=<comm,game> MAZEY=<low,med,high>\n" +
		"                NAME=<filename> NUMLEVELS=<1-100> STUFF=<low,med,high>\n" +
		"                ACTORS=<few,normal,many> SEED=<0-2147483648>\n" +
		"                SHOW-displays each map as they are created.\n\n" +
		"Example: RANDROTT type=game mazey=med name=mylevels seed=5 numlevels=20 show\n")
	exit(0)
}

func bad(what string) {
	say("Invalid value for %s.\n", what)
	usage()
}

// option reads a named choice, or returns -1 when the switch is absent.
func option(name string, table []string) int {
	v, ok := parmValue(name)
	if !ok {
		return -1
	}
	i := lookup(v, table)
	if i == -1 {
		bad(name)
	}
	return i
}

// defaultExt adds ext unless the last path component already has a dot (@15f3c).
func defaultExt(path, ext string) string {
	for p := len(path) - 1; ; p-- {
		if p <= 0 || path[p] == '\\' || path[p] == '/' {
			return path + ext
		}
		if path[p] == '.' {
			return path
		}
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// generate builds one map (@10f28). It loops until the wall pass yields a map
// that is not too crowded with masked walls and doors; later failures are
// reported through gValid and handled by the caller.
func generate(w, h int) {
	for i := range regionStyle {
		regionStyle[i] = rnd(32) << 2
	}

	for {
		dbg("\n****************\n")
		initMap(w, h)
		placeElevators()
		selectRooms()

		gZone = 0
		gZoneLeft = rrRand()%5 + 1
		dbg("Creating maze.\n")
		makeMaze(gEntryX, gEntryY)
		for gy := 0; gy < gGH; gy++ {
			for gx := 0; gx < gGW; gx++ {
				if rooms[gx][gy].typ != 0x80 && rooms[gx][gy].explored == 0 {
					dbg("Creating secondary maze.\n")
					makeMaze(gx, gy)
				}
			}
		}

		gZoneLeft = rrRand()%5 + 1
		dbg("Creating sound zones.\n")
		makeSoundZones(gEntryX, gEntryY)
		dbg("Removing walls.\n")
		removeWalls()
		dbg("Creating map.\n")
		buildMap()
		pickMapSettings()
		if gWallHeight < 3 { // never true: height >= 3
			stripInfo4to9()
			stripC1()
		}
		dbg("Replacing walls.\n")
		replaceWalls()
		dbg("Autodecorating.\n")
		autodecorate()

		masked := countMaskedWalls()
		doors := countDoors()
		if masked < 300 && doors < 150 {
			break
		}
	}

	placeKeys()
	createSoundAreas()
	loadActorPalette(rrRand() % gNumPalettes)
	if gType == 1 {
		placeActors()
	}
	// SHOW would draw the map on the VGA screen here; not ported
	placeStarts()
	placeProtection()
	placeWeapons()
	placeHealth()
	placeBonusBarrels()
	placePowerups()
	if gType == 1 {
		convertGameOnly()
	} else {
		stripCommOnly()
	}
	fixInfoB000()
}

func main() {
	types := []string{"COMM", "GAME"}
	typeStr := []string{"Comm (Comm-bat)", "Game (Standard)"}
	lmh := []string{"low", "med", "high"}
	fnm := []string{"few", "normal", "many"}

	// \x82 is e-acute in the DOS code page; the same bytes go into the level file
	text := fmt.Sprintf("\nRANDROTT %s Copyright (c) 1995 Apogee Software, Ltd.\n"+
		"Programmed by Jim Dos\x82.  Templates by Joe Selinske and Tom Hall.\n\n", "1.3")
	say("%s", text)

	if checkParm("?") {
		usage()
	}
	gDebug = checkParm("DEBUG")
	gShow = checkParm("SHOW")
	gCleanHeaders = checkParm("CLEAN")

	ext := ".RTL"
	if gType = option("TYPE", types); gType == -1 {
		gType = 1
	}
	if gType == 0 {
		ext = ".RTC"
	}

	var seed uint32
	if v, ok := parmValue("SEED"); ok {
		seed = uint32(atoi(v))
	} else {
		seed = uint32(time.Now().Unix())
	}
	rrSrand(seed)

	// each missing option costs one rand() - the generator is reseeded later,
	// so this only decides the option's value
	if gMazey = option("MAZEY", lmh); gMazey == -1 {
		gMazey = rrRand() % 3
	}
	if gStuff = option("STUFF", lmh); gStuff == -1 {
		gStuff = rrRand() % 3
	}
	gNumLevels = 10
	if v, ok := parmValue("NUMLEVELS"); ok {
		gNumLevels = int(atoi(v))
		if gNumLevels < 1 || gNumLevels > 100 {
			bad("NUMLEVELS")
		}
	}
	if gActors = option("ACTORS", fnm); gActors == -1 {
		gActors = rrRand() % 3
	}
	// comm-bat forces ACTORS to an out-of-range 3 in the original, which then
	// prints the string that follows its table: "n/a"
	actorsStr := "n/a"
	if gType != 0 {
		actorsStr = fnm[gActors]
	}

	var outName string
	if v, ok := parmValue("NAME"); ok {
		outName = defaultExt(v, ext)
	} else {
		// first RANDnnnn that does not exist yet (@161f0)
		for n := 1; n <= 9999; n++ {
			outName = fmt.Sprintf("RAND%04d%s", n, ext)
			if !exists(outName) {
				break
			}
		}
	}

	var tplName string
	if v, ok := parmValue("TEMPLATE"); ok {
		tplName = defaultExt(v, ".RTR")
	} else {
		tplName = "RANDROTT.RTR"
		if !exists(tplName) && strings.ContainsRune(os.Args[0], '/') { // else look next to the program
			tplName = filepath.Dir(os.Args[0]) + "/RANDROTT.RTR"
		}
	}

	params := fmt.Sprintf("Parameters:\n-----------\n"+
		"Filename         : %s\nTemplate         : %s\nType             : %s\n"+
		"Mazeyness        : %s\nStuff            : %s\nActors           : %s\n"+
		"Number of levels : %d\nSeed             : %d\n\n",
		outName, tplName, typeStr[gType], lmh[gMazey], lmh[gStuff], actorsStr,
		gNumLevels, int32(seed))
	say("%s", params)
	text += params

	for p := range planes {
		planes[p] = make([]uint16, mapCells)
	}
	W, S, I = planes[0], planes[1], planes[2]
	listx = make([]uint8, 0x10000)
	listy = make([]uint8, 0x10000)
	listz = make([]uint8, 0x10000)
	areabuf = make([]uint8, 0x4000)

	rtrLoad(tplName)
	gNumPalettes = countActorPalettes()
	if gNumPalettes < 1 {
		say("Could not find any valid Actor palettes in RTR file.\n" +
			"Please add some to your RTR files or use the defaults.\n")
		exit(1)
	}
	rtlCreate(outName)
	rrSrand(seed)

	say("Press ESC to stop.\n")
	for m := 0; m < gNumLevels; m++ {
		dbg("#######################\nCreating map %d.\n", m+1)
		say("\rCreating map %d...", m+1)
		for {
			gValid = true
			generate(112, 112)
			checkMap()
			next := m + 1
			if next == gNumLevels {
				next = 0xff
			}
			setExit(next)
			if gValid && gType == 1 {
				exits, starts := countExits(), countStarts()
				if exits != 1 {
					dbg("Found %d exits.  Discarding map.\n", exits)
					gValid = false
				}
				if starts != 1 {
					dbg("Found %d start locations.  Discarding map.\n", starts)
					gValid = false
				}
			}
			if gValid {
				break
			}
			dbg("----------------\nDiscarding map.\n")
		}
		rtlWriteMap()
	}
	rtlClose(text)

	kind := "Game"
	if gType == 0 {
		kind = "Battle"
	}
	say("\rDone.                        \n\n"+
		"To play the new map, type SETUP to run the setup program and select\n"+
		"'Use Modified Stuff'.  Then select 'Choose Alternate %s Levels'.\n"+
		"Select '%s' from the list of levels by pressing the\n"+
		"spacebar.  Press 'ESC' twice to return to the main menu\n"+
		"and select 'Save and Run ROTT' to run the game.\n", kind, outName)
	exit(0)
}
