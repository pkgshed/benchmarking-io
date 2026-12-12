#!/usr/bin/env bash
# Collects the licence texts of the Go code that is compiled into
# diskbench: every module that the diskbench command depends on, and the
# Go standard library and runtime. It writes them as JSON into the file
# that the licences package embeds, so "diskbench licences" can print
# them. The build of the viewer page reads the same file for its About
# page.
#
# The file is committed, because a plain "go install" must find it. Run
# "just generate-licences" after a dependency changes. "just check" fails
# when the committed file is out of date. The script needs jq.
set -euo pipefail

output=internal/licences/go-modules.json

# Names of the files in which a module keeps its licence terms.
licence_files='^(licen[cs]e|copying|notice|patents)(\.(md|txt))?$'

# licence_text DIR prints the licence files of a directory, one after
# the other. A directory without any stops the script, so that a module
# never ships without its licence.
licence_text() {
  local directory=$1
  local files
  files=$(find "${directory}" -maxdepth 1 -type f -printf '%f\n' | grep -iE "${licence_files}" | LC_ALL=C sort || true)
  if [[ -z "${files}" ]]; then
    echo "generate-licences: no licence file in ${directory}" >&2
    exit 1
  fi

  local file
  while IFS= read -r file; do
    cat "${directory}/${file}"
    printf '\n'
  done <<<"${files}"
}

# entry NAME VERSION DIR prints one JSON object. The text loses the
# blank lines at its ends, so every entry ends the same way.
entry() {
  local name=$1 version=$2 directory=$3
  local text
  text=$(licence_text "${directory}")
  jq --null-input --arg name "${name}" --arg version "${version}" --arg text "${text}" \
    '{name: $name, version: $version, text: ($text | sub("^\\s+"; "") | sub("\\s+$"; ""))}'
}

{
  # The modules are the same with and without the viewer build tag: the
  # tag only adds files that the standard library embeds and serves.
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/diskbench \
    | LC_ALL=C sort -u \
    | while read -r path version directory; do
        entry "${path}" "${version}" "${directory}"
      done

  # The entry names no Go version: the text is the same for all of them,
  # and the file must not change with the toolchain that builds.
  entry "Go standard library and runtime" "" "$(go env GOROOT)"
} | jq --slurp . >"${output}"

echo "wrote ${output}"
