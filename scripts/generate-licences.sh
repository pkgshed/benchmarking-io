#!/usr/bin/env bash
# Collects the licence texts of the Go code that is compiled into
# diskbench: every module that the diskbench command depends on, and the
# Go standard library and runtime. It writes them into the file that the
# licences package embeds, so "diskbench licences" can print them.
#
# The file is committed, because a plain "go install" must find it. Run
# "just generate-licences" after a dependency changes. "just check" fails
# when the committed file is out of date.
set -euo pipefail

output=internal/licences/go-modules.txt
separator=$(printf '%.0s-' {1..72})

# Names of the files in which a module keeps its licence terms.
licence_files='^(licen[cs]e|copying|notice|patents)(\.(md|txt))?$'

# section HEADING DIR prints the licence files of a directory below a
# heading. A directory without any stops the script, so that a module
# never ships without its licence.
section() {
  local heading=$1 directory=$2
  local files
  files=$(find "${directory}" -maxdepth 1 -type f -printf '%f\n' | grep -iE "${licence_files}" | LC_ALL=C sort || true)
  if [[ -z "${files}" ]]; then
    echo "generate-licences: no licence file in ${directory}" >&2
    exit 1
  fi

  printf '%s\n\n' "${heading}"
  local file
  while IFS= read -r file; do
    # Strip trailing blank lines, so every text ends the same way.
    sed -e ':trim' -e '/^\n*$/{$d;N;b trim' -e '}' "${directory}/${file}"
    printf '\n'
  done <<<"${files}"
  printf '%s\n\n' "${separator}"
}

{
  # The modules are the same with and without the viewer build tag: the
  # tag only adds files that the standard library embeds and serves.
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/diskbench \
    | LC_ALL=C sort -u \
    | while read -r path version directory; do
        section "${path} ${version}" "${directory}"
      done

  # The heading names no Go version: the text is the same for all of
  # them, and the file must not change with the toolchain that builds.
  section "Go standard library and runtime" "$(go env GOROOT)"
} >"${output}"

echo "wrote ${output}"
