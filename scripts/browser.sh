#!/bin/sh
set -eu
export KS_HOME=$(mktemp -d)
go build -o "$KS_HOME/ks" .
"$KS_HOME/ks" init
"$KS_HOME/ks" serve &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true' EXIT
sleep 1
kill -0 "$pid"
node webtest/check.mjs
