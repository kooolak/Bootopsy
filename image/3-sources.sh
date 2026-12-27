#!/bin/bash
# Collects the source code of every Ubuntu package in the ISO, to publish next to it.
# The GPL asks for this from whoever distributes the ISO. With --list, only shows the total size.
# Author: Kooolak
set -euo pipefail
WORK=${WORK:-$(cd "$(dirname "$0")/.." && pwd)/work}; B=$WORK/rootfs; OUT=$WORK/sources; mkdir -p "$OUT"
cp /etc/resolv.conf "$B/etc/resolv.conf"
sed 's/^deb /deb-src /' "$B/etc/apt/sources.list" > "$B/etc/apt/sources.list.d/src.list"
trap 'rm -f "$B/etc/apt/sources.list.d/src.list"' EXIT
chroot "$B" apt-get update -q >/dev/null
sed 's/.* source://' "$WORK/packages.txt" | sort -u > "$WORK/source-packages.txt"
: > "$WORK/uris.txt"; : > "$WORK/missing.txt"
while read -r p; do
  chroot "$B" apt-get source --download-only --only-source --print-uris "$p" 2>/dev/null | grep "^'" >> "$WORK/uris.txt" || echo "$p" >> "$WORK/missing.txt"
done < "$WORK/source-packages.txt"
sort -u -o "$WORK/uris.txt" "$WORK/uris.txt"
awk '{s+=$3} END {printf "%d files, %.1f GB\n", NR, s/1e9}' "$WORK/uris.txt"
[ -s "$WORK/missing.txt" ] && { echo "No source found for:"; cat "$WORK/missing.txt"; }
[ "${1:-}" = --list ] && exit 0
awk -F"[' ]+" '{print $2}' "$WORK/uris.txt" | (cd "$OUT" && xargs -n1 -P4 curl -fsSLO)
echo "Saved in $OUT"
