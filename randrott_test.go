package main

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

// The RNG against the original machine code: oracle/fixtures/rand.jsonl was recorded by
// binoracle, which ran RANDROTT.EXE's own rand() in an emulator for 2000 seeds.
func TestRandMatchesOriginal(t *testing.T) {
	f, err := os.Open("oracle/fixtures/rand.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan() // header line
	n := 0
	for sc.Scan() {
		var c struct {
			In  struct{ Seed uint32 }
			Out struct {
				Ax   int
				Seed uint32
			}
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		rrSrand(c.In.Seed)
		if got := rrRand(); got != c.Out.Ax || randState != c.Out.Seed {
			t.Fatalf("seed %d: got %d (state %d), original gives %d (state %d)",
				c.In.Seed, got, randState, c.Out.Ax, c.Out.Seed)
		}
		n++
	}
	if n != 2000 {
		t.Fatalf("read %d cases, want 2000", n)
	}
}

func TestCRC16(t *testing.T) {
	// CRC-16/ARC check value
	if got := crc16([]byte("123456789")); got != 0xBB3D {
		t.Fatalf("crc16 = %#x, want 0xbb3d", got)
	}
}

func TestRLEW(t *testing.T) {
	const tag = 0xbeef
	src := make([]uint16, mapCells)
	for i := range src {
		switch {
		case i%97 < 40:
			src[i] = 1 // long runs
		case i%97 < 43:
			src[i] = 7 // a run of exactly 3: stays literal
		case i%97 == 50:
			src[i] = tag // the tag itself must be escaped
		default:
			src[i] = uint16(i)
		}
	}
	packed := rlewCompress(src, tag)
	if len(packed) >= 2*len(src) {
		t.Fatalf("no compression: %d bytes", len(packed))
	}
	back := rlewExpand(packed, mapCells, tag)
	for i := range src {
		if back[i] != src[i] {
			t.Fatalf("word %d: got %#x, want %#x", i, back[i], src[i])
		}
	}

	got := rlewCompress([]uint16{5, 5, 5, 9, 9, 9, 9, tag}, tag)
	want := []byte{5, 0, 5, 0, 5, 0, 0xef, 0xbe, 4, 0, 9, 0, 0xef, 0xbe, 1, 0, 0xef, 0xbe}
	if string(got) != string(want) {
		t.Fatalf("rlewCompress = % x, want % x", got, want)
	}
}

func TestAtoi(t *testing.T) {
	for in, want := range map[string]int32{
		"5": 5, " 12x": 12, "-5": -5, "+7": 7, "": 0, "abc": 0,
		"2147483647": 2147483647, "4000000000": -294967296,
	} {
		if got := atoi(in); got != want {
			t.Errorf("atoi(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestDefaultExt(t *testing.T) {
	for _, c := range [][3]string{
		{"LEVELS", ".RTL", "LEVELS.RTL"},
		{"levels.abc", ".RTL", "levels.abc"},
		{"dir.d/levels", ".RTC", "dir.d/levels.RTC"},
		{`dir.d\levels`, ".RTC", `dir.d\levels.RTC`},
	} {
		if got := defaultExt(c[0], c[1]); got != c[2] {
			t.Errorf("defaultExt(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
