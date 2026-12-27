#!/bin/bash
# Lists every file in an ISO with its type, mode, owner and SHA-256, to compare two builds.
# usage: manifest.sh FILE.iso > list
# Author: Kooolak
set -euo pipefail
T=$(mktemp -d -p "${TMPDIR:-/tmp}"); trap 'rm -rf "$T"' EXIT
xorriso -osirrox on -indev "$1" -extract / "$T/iso" >/dev/null 2>&1
unsquashfs -no-progress -d "$T/root" "$T/iso/casper/filesystem.squashfs" >/dev/null
mkdir "$T/initrd"; unmkinitramfs "$T/iso/casper/initrd" "$T/initrd"   # compared by its contents, as packing stamps the time
rm "$T/iso/casper/filesystem.squashfs" "$T/iso/casper/initrd"; chmod -R u+rwX "$T/iso"
list(){ (cd "$T/$1" && find . -type f -print0 | sort -z | while IFS= read -r -d '' f; do printf '%s %s %s\n' "$([ "$1" = iso ] && echo - || stat -c '%a:%u:%g' "$f")" "$(sha256sum < "$f" | cut -d' ' -f1)" "$1/${f#./}"; done
  find . -type l -printf "- ->%l $1/%P\n" | sort -k3
  find . ! -type f ! -type l -printf "%m:%U:%G:%y - $1/%P\n" | sort -k3); }
list iso | sed 's/^[0-9:]*:d /- /' ; list initrd ; list root
