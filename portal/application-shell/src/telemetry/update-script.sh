#!/usr/bin/env bash
# Takes VAuthenticator's telemetry script into public/telemetry (docs/adr/0003), and writes down which one it is.
#
# usage: update-script.sh <release>      a released version, 0.11 or later, with its checksum checked
#        update-script.sh <folder>       a VAuthenticator working tree, built before, for a version not released yet
set -euo pipefail
FROM="${1:?a VAuthenticator release, or the folder of a working tree}"
FILE=vauthenticator-telemetry.js
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

if [[ -d "$FROM" ]]; then
  cp "$FROM/platform/platform-browser-telemetry/dist/$FILE" "$work/"
  version="not released, commit $(git -C "$FROM" rev-parse --short HEAD)"
else
  for file in $FILE $FILE.sha256; do
    curl -fsSL -o "$work/$file" "https://github.com/mrFlick72/vauthenticator/releases/download/$FROM/$file"
  done
  (cd "$work" && sha256sum --check --quiet $FILE.sha256)
  version="$FROM"
fi
mkdir -p "$HERE/../public/telemetry"
cp "$work/$FILE" "$HERE/../public/telemetry/$FILE"
echo "$version" > "$HERE/script-version.txt"
echo "telemetry script: $version"
