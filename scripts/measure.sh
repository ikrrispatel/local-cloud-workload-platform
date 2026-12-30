#!/bin/sh
set -eu
export KS_MEASURE=1
go test -count=1 -run '^TestCorpus$' .
go test -count=3 -run '^TestProfile$' -v .
