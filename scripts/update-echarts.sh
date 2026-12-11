#!/usr/bin/env bash
# Vendors the minified browser build of an Apache ECharts release into
# the report assets, with its licence files.
#
# Usage: scripts/update-echarts.sh VERSION
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: $0 VERSION" >&2
  exit 2
fi
version="$1"
destination="internal/report/assets/echarts"

download="$(mktemp -d)"
trap 'rm -rf "${download}"' EXIT

npm pack "echarts@${version}" --pack-destination "${download}" >/dev/null
tar -xzf "${download}/echarts-${version}.tgz" -C "${download}"

cp "${download}/package/dist/echarts.min.js" "${destination}/echarts.min.js"
cp "${download}/package/LICENSE" "${destination}/LICENSE"
cp "${download}/package/NOTICE" "${destination}/NOTICE"
cp "${download}/package/licenses/LICENSE-d3" "${destination}/LICENSE-d3"

echo "Vendored ECharts ${version}. Update ${destination}/README.md with:"
echo "  npm tarball SHA-1:      $(sha1sum "${download}/echarts-${version}.tgz" | cut -d' ' -f1)"
echo "  echarts.min.js SHA-256: $(sha256sum "${destination}/echarts.min.js" | cut -d' ' -f1)"
