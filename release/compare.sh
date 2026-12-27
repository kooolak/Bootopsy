#!/bin/bash
# Compares an ISO, file by file, with the list of the build that was tested by hand.
# Stops with an error at any difference except in the files named in release/varies.txt.
# usage: compare.sh FILE.iso
# Author: Kooolak
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/../brand.env"; W=${WORK:-$HERE/../work}
export LC_ALL=C TMPDIR=$W; BASE=$HERE/files-$APP_VERSION.txt.gz
"$HERE/manifest.sh" "$1" | sort > "$W/files.txt"
gzip -dc "$BASE" | sort > "$W/files-tested.txt"
comm -3 "$W/files-tested.txt" "$W/files.txt" | awk '{print $3}' | sort -u > "$W/changed.txt"
grep -v '^#' "$HERE/varies.txt" | grep . > "$W/varies.txt"
if grep -vxE -f "$W/varies.txt" "$W/changed.txt" > "$W/unexpected.txt"; then
  echo "These files differ from the tested build:"; cat "$W/unexpected.txt"; exit 1
fi
echo "Same as the tested $APP_NAME $APP_VERSION: $(wc -l < "$W/files.txt") files compared, $(wc -l < "$W/changed.txt") differ as expected."
