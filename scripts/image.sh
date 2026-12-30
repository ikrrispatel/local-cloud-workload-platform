#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -f "$tmp/service" "$tmp/Dockerfile" "$tmp/id"; rmdir "$tmp"' EXIT
CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$tmp/service" ./fixture
cp fixture/Dockerfile "$tmp/"
docker build --network none --label io.keelsprig.fixture=v1 --iidfile "$tmp/id" "$tmp" >&2
docker image inspect "$(cat "$tmp/id")" --format '{{.Id}}'
