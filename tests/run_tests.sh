#!/bin/sh
# Compare the port with the reference files made by tests/make_refs.sh.
#   tests/run_tests.sh <reference dir> <path to RANDROTT.RTR>
# For every case: the level file must be byte-identical, and the text the
# program prints must match (carriage returns aside).
set -u
here=$(cd "$(dirname "$0")" && pwd)
ref=$(cd "$1" && pwd)
rtr=$(cd "$(dirname "$2")" && pwd)/$(basename "$2")
bin=${RANDROTT_BIN:-$here/../randrott}
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
ln -s "$rtr" "$work/RANDROTT.RTR"
for f in "$ref"/MUT?.RTR; do [ -e "$f" ] && ln -s "$f" "$work/"; done
cd "$work"
pass=0; fail=0; levels=0
while read -r name args; do
    # shellcheck disable=SC2086
    "$bin" $args NAME=$name > "$name.TXT" 2>&1
    f=$(ls "$ref/$name".RT[LC] 2>/dev/null | head -1)
    ok=1
    if [ -z "$f" ] || ! cmp -s "$f" "$(basename "$f")"; then ok=0; echo "FAIL $name ($args): level file differs"; fi
    tr -d '\r' < "$name.TXT" > "$name.OUT"
    if ! tr -d '\r' < "$ref/$name.TXT" | cmp -s - "$name.OUT"; then ok=0; echo "FAIL $name ($args): screen text differs"; fi
    if [ $ok = 1 ]; then pass=$((pass+1)); else fail=$((fail+1)); fi
    n=$(sed -n 's/^Number of levels : //p' "$name.TXT"); levels=$((levels + ${n:-0}))
    rm -f "$name".RT? 
done < "$ref/cases.txt"
echo "$pass cases identical, $fail differ ($levels levels generated)"
[ $fail = 0 ]
