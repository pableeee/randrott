//go:build oracle

package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Every fixture in oracle/fixtures was recorded by binoracle from the
// original RANDROTT.EXE running in an emulator: inputs, and what the original
// routine did with them. The Go routine must do the same.
func TestAgainstOriginal(t *testing.T) {
	files, _ := filepath.Glob("oracle/fixtures/*.jsonl")
	if len(files) < 7 {
		t.Fatalf("found %d fixtures, want at least 7", len(files))
	}
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		t.Run(name, func(t *testing.T) {
			fn, ok := shimFuncs[name]
			if !ok {
				t.Fatalf("no Go function registered for %s", name)
			}
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			sc.Buffer(nil, 1<<22)
			sc.Scan() // header
			n := 0
			for sc.Scan() {
				var c struct {
					In  shimCase
					Out map[string]any
				}
				if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
					t.Fatal(err)
				}
				// through JSON, so both sides have the same types
				raw, _ := json.Marshal(fn(c.In))
				var got map[string]any
				json.Unmarshal(raw, &got)
				for k, want := range c.Out {
					if !reflect.DeepEqual(got[k], want) {
						t.Fatalf("case %d, %s: got %v, the original gives %v\nin: %v", n, k, got[k], want, c.In)
					}
				}
				n++
			}
			if n == 0 {
				t.Fatal("empty fixture")
			}
		})
	}
}
