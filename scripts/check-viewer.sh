#!/usr/bin/env bash
# Checks that a diskbench binary includes a working viewer page. It
# starts "diskbench serve", fetches the page, one of its routes, and
# every script and style that the page names, and checks that the server
# takes no data. It also
# checks that "diskbench licences" prints the licences of the viewer
# packages. The release rehearsal runs it on the binary that GoReleaser
# built, so a release never ships without the viewer.
#
# Usage: check-viewer.sh DISKBENCH [PORT]
#
# PORT is the local port that the server listens on. It defaults to 18080.
set -euo pipefail

usage="usage: check-viewer.sh DISKBENCH [PORT]"
diskbench="${1:?${usage}}"
port="${2:-18080}"
address="http://127.0.0.1:${port}"

fail() {
  echo "check-viewer: $1" >&2
  exit 1
}

# The output is read in full first: a search that stops at its first
# match would close the pipe while diskbench still writes.
licences="$("${diskbench}" licences)"
if ! grep --quiet '^echarts ' <<<"${licences}"; then
  fail "\"diskbench licences\" lists no packages of the viewer page"
fi

"${diskbench}" serve --listen "127.0.0.1:${port}" >/dev/null 2>&1 &
server=$!
trap 'kill "${server}" 2>/dev/null || true' EXIT

# The server needs a moment to listen. A build without the viewer page
# exits at once, which the loop notices.
page=""
for _ in $(seq 1 50); do
  if page="$(curl --silent --fail "${address}/")"; then
    break
  fi
  if ! kill -0 "${server}" 2>/dev/null; then
    fail "\"diskbench serve\" exited; the build has no viewer page"
  fi
  sleep 0.1
done

if [[ "${page}" != *"<title>Disk benchmark viewer</title>"* ]]; then
  fail "${address}/ is not the viewer page"
fi

# A route of the page gets the page too, so a reload of it works.
if [[ "$(curl --silent --fail "${address}/about")" != "${page}" ]]; then
  fail "${address}/about is not the viewer page"
fi

assets="$(grep --only-matching --extended-regexp '/assets/[^"]+' <<<"${page}" || true)"
if [[ -z "${assets}" ]]; then
  fail "the viewer page names no script or style"
fi
while IFS= read -r asset; do
  status="$(curl --silent --output /dev/null --write-out '%{http_code}' "${address}${asset}")"
  if [[ "${status}" != "200" ]]; then
    fail "${asset} answers with status ${status}"
  fi
  echo "served ${asset}"
done <<<"${assets}"

status="$(curl --silent --output /dev/null --write-out '%{http_code}' --request POST "${address}/")"
if [[ "${status}" != "405" ]]; then
  fail "the server answers a POST with status ${status}, want 405"
fi

echo "the viewer page is included and served"
