# RTR  = path to the game's RANDROTT.RTR        (needed by `make check`)
# GAME = folder with RANDROTT.EXE and RANDROTT.RTR (needed by `make refs`)
# REF  = where the original's reference files live (never committed)
REF ?= ref
RTR ?= RANDROTT.RTR

.PHONY: build test c refs check check-c clean

build:
	go build -o randrott .

test:            ## unit tests; no game data needed
	go vet ./...
	go test -count=1 ./...

c:
	$(MAKE) -C c

refs:            ## run the ORIGINAL in DOSBox to (re)create the reference files
	tests/make_refs.sh "$(GAME)" "$(REF)"

check: build     ## compare the Go build with the original, byte for byte
	tests/run_tests.sh "$(REF)" "$(RTR)"

check-c: c       ## same, for the C translation
	RANDROTT_BIN=$(CURDIR)/c/randrott tests/run_tests.sh "$(REF)" "$(RTR)"

clean:
	rm -f randrott
	$(MAKE) -C c clean
