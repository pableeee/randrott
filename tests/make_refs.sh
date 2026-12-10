#!/bin/sh
# Create the reference files by running the ORIGINAL RANDROTT.EXE in DOSBox.
#   tests/make_refs.sh <dir with RANDROTT.EXE and RANDROTT.RTR> <output dir>
# The output directory receives <case>.RTL/.RTC, <case>.TXT (the program's
# screen output) and the damaged template libraries MUT?.RTR used by some cases.
# Both the inputs and the references are game data: keep them out of any
# repository.
#
# DOSBox occasionally stalls when run headless, so the cases are run in passes:
# each pass runs what is still missing, under a time limit, until all are done.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
src=$(cd "$1" && pwd); mkdir -p "$2"; dst=$(cd "$2" && pwd)
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
cp "$src/RANDROTT.EXE" "$src/RANDROTT.RTR" "$work/"
for m in A B C; do python3 "$here/mutate.py" "$src/RANDROTT.RTR" "$work/MUT$m.RTR" $m; done
python3 "$here/cases.py" > "$work/cases.txt"
cat > "$work/run.conf" <<CONF
[sdl]
fullscreen=false
[cpu]
core=dynamic
cycles=max
[dosbox]
memsize=16
[mixer]
nosound=true
CONF
finished() {   # the program's last line of output is its exit hint
    grep -a -q "for help" "$work/$1.TXT" 2>/dev/null
}
pass=0
while :; do
    : > "$work/RUN.BAT"; missing=0
    while read -r name args; do
        finished "$name" && continue
        missing=$((missing + 1))
        rm -f "$work/$name.TXT" "$work/$name.RTL" "$work/$name.RTC"
        printf 'RANDROTT %s NAME=%s > %s.TXT\r\n' "$args" "$name" "$name" >> "$work/RUN.BAT"
    done < "$work/cases.txt"
    [ $missing = 0 ] && break
    pass=$((pass + 1))
    if [ $pass -gt 8 ]; then echo "giving up: $missing cases still unfinished" >&2; exit 1; fi
    echo "pass $pass: $missing cases to run"
    ( cd "$work" && SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy \
        timeout 240 dosbox -conf run.conf -c "mount c ." -c "c:" -c "call RUN.BAT" -c "exit" > dosbox.log 2>&1 ) || true
done
for f in "$work"/C*.TXT "$work"/C*.RT[LC] "$work"/MUT?.RTR "$work/cases.txt"; do mv "$f" "$dst/"; done
echo "references written to $dst: $(ls "$dst" | grep -c -E '^C.*\.RT[LC]$') level files"
