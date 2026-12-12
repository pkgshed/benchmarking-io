#!/usr/bin/env bash
# Checks a container image of diskbench: it must report the expected
# version, hold fio and smartctl, include the viewer page, and complete a
# short run on a filesystem target. The release rehearsal runs it on the image that
# GoReleaser builds for the architecture of the runner.
#
# Usage: check-image.sh IMAGE VERSION WORK_DIR
#
# VERSION is what "diskbench --version" prints after the name, such as
# v1.2.0. WORK_DIR receives the target and the results of the run, which
# writes about 64 MiB there. The script leaves them in place, so pass a
# directory that gets cleaned up, such as one below RUNNER_TEMP.
#
# CONTAINER_ENGINE names the command that runs containers. It defaults to
# docker, and podman works as well.
set -euo pipefail

usage="usage: check-image.sh IMAGE VERSION WORK_DIR"
image="${1:?${usage}}"
version="${2:?${usage}}"
work="${3:?${usage}}"
engine="${CONTAINER_ENGINE:-docker}"

reported="$("${engine}" run --rm "${image}" --version)"
if [[ "${reported}" != "diskbench ${version}" ]]; then
  echo "check-image: the image reports \"${reported}\", want \"diskbench ${version}\"" >&2
  exit 1
fi
echo "${reported}"

"${engine}" run --rm --entrypoint fio "${image}" --version
# sed reads all the output, so smartctl never writes to a closed pipe.
"${engine}" run --rm --entrypoint smartctl "${image}" --version | sed -n 1p

# The licences command lists the packages of the viewer page only when
# the binary of the image includes the page. The output is read in full
# first: a search that stops at its first match would close the pipe
# while the container still writes.
licences="$("${engine}" run --rm "${image}" licences)"
if ! grep --quiet '^echarts ' <<<"${licences}"; then
  echo "check-image: the diskbench of the image has no viewer page" >&2
  exit 1
fi
echo "the image includes the viewer page"

# A short run of three jobs: the fill, a queue depth test, which needs the
# asynchronous engine of fio, and a flush test.
mkdir -p "${work}/target" "${work}/results"
"${engine}" run --rm \
  --volume "${work}/target:/target" \
  --volume "${work}/results:/work/results" \
  "${image}" run \
  --target /target \
  --name "image check" \
  --profile quick \
  --only prepare/fill,random/randread-4k-qd32,durability/write-4k-fdatasync \
  --size 64MiB \
  --ramp-time 1s \
  --runtime standard=3s

if ! compgen -G "${work}/results/*.diskbench.zip" >/dev/null; then
  echo "check-image: the run left no archive in ${work}/results" >&2
  exit 1
fi
