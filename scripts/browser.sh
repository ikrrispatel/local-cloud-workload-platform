#!/bin/sh
set -eu
if [ "${1:-}" != "--docker" ]; then
 unset KS_IMAGE KS_SOCKET
else
 : "${KS_IMAGE:?set KS_IMAGE}" "${KS_SOCKET:?set KS_SOCKET}"
fi
KS_HOME=$(mktemp -d)
export KS_HOME
touch "$KS_HOME/browser-test"
go build -o "$KS_HOME/ks" .
"$KS_HOME/ks" init
"$KS_HOME/ks" serve &
pid=$!
cleanup_browser() {
 kill "$pid" 2>/dev/null || true
 wait "$pid" || true
 if [ -n "${KS_IMAGE:-}" ] && [ -e "$KS_HOME/state" ]; then
   KS_BROWSER_TEARDOWN=yes go test -count=1 -run '^TestBrowserTeardown$' .
 fi
 rm -f "$KS_HOME/ks" "$KS_HOME/state" "$KS_HOME/token" "$KS_HOME/lock" "$KS_HOME/browser-test"
 rmdir "$KS_HOME"
}
trap cleanup_browser EXIT
sleep 1
kill -0 "$pid"
node webtest/check.mjs
