#!/usr/bin/env bash
# Builds a sample report from a short quick-profile run on tmpfs. It lets
# you check report changes without wearing a real disk. The numbers it
# produces measure memory, not storage.
#
# DEMO_DIR overrides the working directory, which must be on tmpfs with
# about 1.5 GiB free: the working set plus the reserve diskbench keeps.
set -euo pipefail

workspace="${DEMO_DIR:-/dev/shm/diskbench-demo}"
mkdir -p "${workspace}/target" "${workspace}/results"

if [[ "$(stat -f -c %T "${workspace}")" != "tmpfs" ]]; then
  echo "demo-report: ${workspace} is not on tmpfs; set DEMO_DIR to a tmpfs directory" >&2
  exit 1
fi

go build -o "${workspace}/diskbench" ./cmd/diskbench

"${workspace}/diskbench" run \
  --target "${workspace}/target" \
  --results "${workspace}/results" \
  --label "tmpfs demo" \
  --profile quick \
  --size 256MiB \
  --ramp-time 1s \
  --runtime burst=3s \
  --runtime point=2s \
  --runtime standard=4s \
  --runtime medium=10s \
  --runtime sustained=40s
