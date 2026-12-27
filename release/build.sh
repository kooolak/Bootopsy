#!/bin/bash
# Builds a release from pinned inputs and compares it, file by file, with the build that was
# tested. Run as root in a fresh Ubuntu 24.04 container or chroot; see .github/workflows/release.yml.
# Author: Kooolak
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd); . "$ROOT/brand.env"; . "$ROOT/release/pinned.env"
export WORK=${WORK:-$ROOT/work} DEBIAN_FRONTEND=noninteractive LC_ALL=C; mkdir -p "$WORK"
# A commit made on Windows can lose the execute bits.
find "$ROOT" -path "$WORK" -prune -o -name '*.sh' -exec chmod 755 {} +
SNAP=https://snapshot.ubuntu.com/ubuntu/$SNAPSHOT

# The snapshot service needs HTTPS, so its certificates come first.
apt-get update -q; apt-get install -y -q --no-install-recommends ca-certificates
rm -f /etc/apt/sources.list.d/*
printf "deb $SNAP %s main restricted universe multiverse\n" noble noble-updates noble-security > /etc/apt/sources.list
apt-get update -q
apt-get install -y -q --no-install-recommends --allow-downgrades curl xz-utils unzip debootstrap squashfs-tools xorriso mtools \
  dosfstools grub-common grub-pc-bin grub-efi-amd64-bin rsync binutils golang-go initramfs-tools-core cpio zstd

# Ubuntu's Go fetches the pinned version and checks it against Go's public checksum database.
export GOTOOLCHAIN=go$GO_VERSION; (cd / && go version)
N=node-v$NODE_VERSION-linux-x64; mkdir -p /opt/tools
curl -fsSL -o /opt/tools/node.tar.xz "https://nodejs.org/dist/v$NODE_VERSION/$N.tar.xz"
echo "$NODE_SHA256  /opt/tools/node.tar.xz" | sha256sum -c -
tar xJf /opt/tools/node.tar.xz -C /opt/tools; export PATH=/opt/tools/$N/bin:$PATH

cd "$ROOT"; MIRROR=$SNAP ./build.sh
"$ROOT/release/compare.sh" "$WORK/$APP_ID-$APP_VERSION.iso"

# What goes on the release page: the ISO, and the source code that the GPL asks for.
D=$WORK/dist; rm -rf "$D"; mkdir "$D"
mv "$WORK/$APP_ID-$APP_VERSION.iso" "$D/"
rm -rf "$WORK/live" "$WORK/iso" "$WORK/chromium" "$WORK/chromium.zip"
"$ROOT/image/3-sources.sh"
[ ! -s "$WORK/missing.txt" ] || { echo "Some source packages are missing"; exit 1; }
# GitHub takes files of up to 2 GiB.
tar -C "$WORK" -cf - sources | split -b 1900M -d -a 1 --numeric-suffixes=1 - "$D/$APP_ID-$APP_VERSION-sources.tar.part"
[ -e "$D/$APP_ID-$APP_VERSION-sources.tar.part2" ] || mv "$D/$APP_ID-$APP_VERSION-sources.tar.part1" "$D/$APP_ID-$APP_VERSION-sources.tar"
rm -rf "$WORK/sources"
cp "$WORK/packages.txt" "$D/$APP_ID-$APP_VERSION-packages.txt"
(cd "$D" && sha256sum * > SHA256SUMS.txt)
{ awk -v v="$APP_VERSION" '/^## /{on=($2==v); next} on' "$ROOT/CHANGELOG.md"
  cat <<N
## Which file do I need?

**Only \`$APP_ID-$APP_VERSION.iso\`.** That one file is the whole app. [How to put it on a USB stick](https://github.com/kooolak/Bootopsy#make-the-stick)

You do not need the other files to use the app. The large \`sources\` file is the source code of the Ubuntu packages in the ISO, published because their licenses ask for it. \`SHA256SUMS.txt\` lets you check the downloads.
N
} > "$D/notes.md"
ls -la "$D"
