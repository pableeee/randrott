# RTR  = path to the game's RANDROTT.RTR        (needed by `make check`)
# GAME = folder with RANDROTT.EXE and RANDROTT.RTR (needed by `make refs`)
# REF  = where the original's reference files live (never committed)
REF ?= ref
RTR ?= RANDROTT.RTR

# binoracle (https://github.com/pableeee/binoracle), for `make oracle` and
# `make fixtures`; both need oracle/RANDROTT_LE.EXE, see docs/binoracle.md
BINORACLE ?= binoracle
N ?= 5000
ORACLE_FNS = rand rnd chance crc16 pick_template count_inner_walls make_maze

.PHONY: build test c refs check check-c oracle fixtures clean

build:
	go build -o randrott .

test:            ## unit tests and recorded fixtures; no game data needed
	go vet ./...
	go vet -tags oracle ./...
	go test -tags oracle -count=1 ./...

c:
	$(MAKE) -C c

refs:            ## run the ORIGINAL in DOSBox to (re)create the reference files
	tests/make_refs.sh "$(GAME)" "$(REF)"

check: build     ## compare the Go build with the original, byte for byte
	tests/run_tests.sh "$(REF)" "$(RTR)"

check-c: c       ## same, for the C translation
	RANDROTT_BIN=$(CURDIR)/c/randrott tests/run_tests.sh "$(REF)" "$(RTR)"

oracle:          ## binoracle: diff single routines against the original machine code
	go build -tags oracle -o randrott-oracle .
	@cd oracle && for f in $(ORACLE_FNS); do \
		printf '%-18s ' $$f; \
		$(BINORACLE) diff $$f -n $(N) --shim '../randrott-oracle oracle-shim' | tail -1 || exit 1; \
	done

fixtures:        ## binoracle: re-record oracle/fixtures from the original
	@cd oracle && for spec in rand:2000 rnd:500 chance:500 crc16:200 pick_template:500 count_inner_walls:200 make_maze:100; do \
		f=$${spec%%:*}; \
		$(BINORACLE) emit $$f -n $${spec##*:} --seed 1 --format jsonl \
			| sed '1s|"image":"[^"]*RANDROTT_LE.EXE"|"image":"RANDROTT_LE.EXE"|' > fixtures/$$f.jsonl; \
	done

clean:
	$(RM) randrott randrott-oracle
	$(MAKE) -C c clean
