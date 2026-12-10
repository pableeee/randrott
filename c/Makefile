CC      ?= cc
CFLAGS  ?= -O2 -std=c99 -Wall -Wextra -D_DEFAULT_SOURCE
SRC      = main.c layout.c rooms.c maze.c walls.c areas.c items.c rtlfile.c

randrott: $(SRC) randrott.h
	$(CC) $(CFLAGS) -o $@ $(SRC)

clean:
	rm -f randrott
