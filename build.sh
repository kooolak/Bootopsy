#!/bin/bash
# Builds the ISO from nothing. Run as root on Ubuntu 24.04; needs about 15 GB and a network connection.
# Author: Kooolak
set -euo pipefail
ROOT=$(cd "$(dirname "$0")" && pwd); export WORK=${WORK:-$ROOT/work}; mkdir -p "$WORK"
CHROMIUM=1782628   # snapshot from https://commondatastorage.googleapis.com/chromium-browser-snapshots/index.html
CHROMIUM_SHA256=2055a21925825865685ac73ec640ae67509e8b538b8adc9ef26d607a20f450f6
for c in debootstrap mksquashfs xorriso mkfs.vfat mcopy grub-mkimage rsync strip unzip curl go npm; do
  command -v $c >/dev/null || { echo "missing: $c (see README.md)" >&2; exit 1; }
done
[ -e "$WORK/rootfs/.complete" ] || { "$ROOT/image/1-rootfs.sh"; touch "$WORK/rootfs/.complete"; }
if [ "$(cat "$WORK/chromium/REV" 2>/dev/null)" != "$CHROMIUM" ]; then
  curl -fsSL -o "$WORK/chromium.zip" "https://storage.googleapis.com/chromium-browser-snapshots/Linux_x64/$CHROMIUM/chrome-linux.zip"
  echo "$CHROMIUM_SHA256  $WORK/chromium.zip" | sha256sum -c -
  mkdir -p "$WORK/chromium"; unzip -q -o "$WORK/chromium.zip" -d "$WORK/chromium"; echo $CHROMIUM > "$WORK/chromium/REV"
fi
(cd "$ROOT/app/ui" && npm ci --no-audit --no-fund && ./build.sh)
(cd "$ROOT/app" && go vet . && go test .)
"$ROOT/image/2-image.sh"
