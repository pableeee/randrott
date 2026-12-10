# The C translation

This is the first port: RANDROTT.EXE translated routine by routine from its
disassembly into C99. C was chosen for that step because the original is
Watcom C, so each routine could be copied almost literally (same integer
widths, same truncating division, same indexing) and checked against the
machine code side by side.

It is kept as a second, independent reference for the Go version in the
repository root, which was ported from it. Both produce identical files.

    make
    ./randrott SEED=5 NUMLEVELS=20 NAME=mylevels     # RANDROTT.RTR in the current folder

To run the comparison against the original's reference files with this build:

    RANDROTT_BIN=$PWD/randrott ../tests/run_tests.sh <ref dir> <path to RANDROTT.RTR>
