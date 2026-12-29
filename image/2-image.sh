#!/bin/bash
# Author: Kooolak
# Adds the app to the base system and packs the bootable ISO.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/../brand.env"
WORK=${WORK:-$(cd "$HERE/.." && pwd)/work}; BASE=$WORK/rootfs; R=$WORK/live; ISO=$WORK/iso
VERSION=${VERSION:-$APP_VERSION}; OUT=${OUT:-$WORK/$APP_ID-$VERSION.iso}
LABEL=$(echo "$APP_ID" | tr a-z A-Z)_LIVE
# zstd unpacks several times faster than xz, so the system boots and the app opens
# much quicker from a USB stick, for a small increase in size.
COMP=${COMP:-"-comp zstd -Xcompression-level 19"}
KVER=$(ls "$BASE/usr/lib/modules" | head -1)

# --- app binary ---------------------------------------------------------
(cd "$HERE/../app" && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$VERSION" -o "$WORK/bench" .
  CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w" -o "$WORK/gputest" ./gputest)

# --- live root filesystem -----------------------------------------------
if mountpoint -q "$R/dev" || mountpoint -q "$BASE/dev"; then echo "still mounted: $R or $BASE" >&2; exit 1; fi
rsync -a --delete --exclude='/proc/*' --exclude='/sys/*' --exclude='/dev/*' --exclude='/run/*' --exclude='/tmp/*' "$BASE/" "$R/"
rsync -rlp --chmod=D755,F644 "$HERE/files/" "$R/"; chmod 755 "$R/opt/bench/session"
install -Dm755 "$WORK/bench" "$R/opt/bench/bench"; install -m755 "$WORK/gputest" "$R/opt/bench/gputest"
install -m644 "$HERE/../LICENSE" "$HERE/../THIRD_PARTY_NOTICES.md" "$R/opt/bench/"
rsync -a --delete --chown=root:root "$WORK/chromium/chrome-linux/" "$R/opt/chromium/"
find "$R/opt/chromium/locales" -type f ! -name 'en-US*' ! -name 'fa*' -delete
chmod 4755 "$R/opt/chromium/chrome_sandbox"

# Firmware for servers, phones and ARM boards is not needed on PCs.
for f in mrvl mellanox qcom netronome dpaa2 cxgb4 cxgb3 bnx2x qed liquidio asihpi meson rockchip imx cadence; do
  rm -rf "${R:?}/usr/lib/firmware/$f"
done
# Wi-Fi: keep the two newest versions for each Intel chip; the driver wants a recent one.
(cd "${R:?}/usr/lib/firmware/intel/iwlwifi" && ls *.ucode.zst | grep -E -- '-[0-9]+\.ucode\.zst$' | sed -E 's/-[0-9]+\.ucode\.zst$//' | sort -u | while read -r chip; do
  ls "$chip"-*.ucode.zst | grep -E "^$chip-[0-9]+\.ucode" | sort -V | head -n -2 | xargs -r rm --
done)
# NVIDIA: PC cards only, and of the two large firmware files the one this kernel tries first.
# The small ones of the older release stay, because the newer release links to them.
(cd "${R:?}/usr/lib/firmware/nvidia" && rm -rf tegra* gk20a gm20b gp10b gh100 gb100 gb102 && find . -name 'gsp-535.*' -delete)
find "${R:?}/usr/lib/firmware" -xtype l -delete
modinfo -F firmware "$R"/usr/lib/modules/*/kernel/drivers/gpu/drm/nouveau/nouveau.ko.zst | grep -vE 'gsp-535|tegra|/(gk20a|gm20b|gp10b|gh100|gb100|gb102)/' | while read -r f; do
  [ -e "$R/usr/lib/firmware/$f.zst" ] || { echo "NVIDIA firmware is missing: $f" >&2; exit 1; }
done
# Of the Vulkan drivers only NVIDIA's free one: OpenGL runs on top of it from the GTX 16 on.
find "${R:?}/usr/lib/x86_64-linux-gnu" -maxdepth 1 -name 'libvulkan_*.so' ! -name libvulkan_nouveau.so -delete
find "${R:?}/usr/share/vulkan/icd.d" -type f ! -name 'nouveau_icd*' -delete
# The interface is drawn on the CPU. The 3D drivers are only there for the graphics test.
rm -f "${R:?}"/opt/chromium/libvk_swiftshader.so
strip --strip-unneeded "$R/opt/chromium/chrome"

mount --bind /dev "$R/dev"; mount -t proc proc "$R/proc"
trap 'umount -l "$R/dev" "$R/proc" 2>/dev/null || true' EXIT
in_root(){ chroot "$R" env DEBIAN_FRONTEND=noninteractive LC_ALL=C PATH=/usr/sbin:/usr/bin:/sbin:/bin "$@"; }
# The app works offline: no network manager, resolver or Bluetooth daemon.
in_root apt-get purge -y -q network-manager wpasupplicant systemd-resolved bluez xserver-xorg-video-vesa >/dev/null
in_root apt-get autoremove -y -q >/dev/null
in_root id -u kiosk >/dev/null 2>&1 || in_root useradd -m -s /bin/bash -G video,audio,input,render kiosk
in_root systemctl enable bench.service bench-ui.service >/dev/null
in_root systemctl set-default multi-user.target >/dev/null
for u in apt-daily.timer apt-daily-upgrade.timer dpkg-db-backup.timer fstrim.timer e2scrub_all.timer motd-news.timer \
  systemd-networkd-wait-online.service getty@tty1.service ldconfig.service smartmontools.service \
  nvmf-autoconnect.service sleep.target suspend.target hibernate.target hybrid-sleep.target \
  emergency.service rescue.service debug-shell.service serial-getty@ttyS0.service console-getty.service \
  autovt@.service ctrl-alt-del.target smartd.service casper-md5check.service; do
  in_root systemctl mask "$u" >/dev/null 2>&1 || true
done
# The live-boot scripts set up a desktop and use swap found on internal disks.
# Only the one that carries the boot stick's mount over is wanted here.
find "${R:?}/usr/share/initramfs-tools/scripts/casper-bottom" -type f ! -name 05mountpoints -delete
# They take the first live system found on any drive, internal ones first. This build
# has its own fixed ID, so a recovery partition or a second stick is never started by mistake.
BUILD_ID=$(echo "$APP_ID $VERSION" | sha256sum | sed -E 's/^(.{8})(.{4})(.{4})(.{4})(.{12}).*/\1-\2-\3-\4-\5/')
printf '#!/bin/sh\n[ "$1" = prereqs ] && exit 0\nmkdir -p "$DESTDIR/conf"\necho %s > "$DESTDIR/conf/uuid.conf"\n' "$BUILD_ID" > "$R/etc/initramfs-tools/hooks/build-id"
chmod 755 "$R/etc/initramfs-tools/hooks/build-id"
# Mounting a drive that was not shut down cleanly writes to it even when read-only, unless
# the journal is left alone. And a drive without partitions is never taken as the system.
C=$R/usr/share/initramfs-tools/scripts/casper
# shellcheck disable=SC2016
sed -i -e 's/mount -t ${fstype} -o ro,noatime /mount -t ${fstype} -o ro,noatime$(untouched ${fstype}) /' -e 's/elif \[ "${fstype}" = "squashfs" -o/elif false \&\& [ "${fstype}" = "squashfs" -o/' \
  -e 's/^check_dev ()$/untouched() { case $1 in ext3|ext4) echo ,noload;; xfs) echo ,norecovery;; btrfs) echo ,rescue=nologreplay;; esac; }\n&/' "$C"
[ "$(grep -c 'untouched' "$C")" = 3 ] && grep -q 'elif false' "$C" && sh -n "$C" || { echo "The live-boot script changed; check the patch" >&2; exit 1; }
echo bench > "$R/etc/hostname"; printf '127.0.0.1 localhost bench\n' > "$R/etc/hosts"
printf 'deb http://archive.ubuntu.com/ubuntu %s main restricted universe multiverse\n' noble noble-updates noble-security > "$R/etc/apt/sources.list"
: > "$R/etc/fstab"; rm -f "$R/etc/resolv.conf"; : > "$R/etc/machine-id"
in_root update-initramfs -u -k "$KVER" 2>&1 | tail -2
umount -l "$R/dev" "$R/proc"; trap - EXIT

find "${R:?}/var/cache/apt" "${R:?}/var/lib/apt/lists" "${R:?}/var/log" -type f -delete

# --- ISO tree -------------------------------------------------------------
rm -rf "${WORK:?}/iso"; mkdir -p "$ISO"/{casper,boot/grub/{i386-pc,x86_64-efi,fonts},.disk,EFI/BOOT}
cp "$R/boot/vmlinuz-$KVER" "$ISO/casper/vmlinuz"; cp "$R/boot/initrd.img-$KVER" "$ISO/casper/initrd"
cp "$R/boot/memtest86+x64.bin" "$R/boot/memtest86+x64.efi" "$ISO/boot/"
# shellcheck disable=SC2086
mksquashfs "$R" "$ISO/casper/filesystem.squashfs" -noappend -quiet -no-progress -b 1M $COMP -wildcards -e 'boot/vmlinuz*' 'boot/initrd*' 'boot/System.map*'
echo "$APP_NAME $VERSION" > "$ISO/.disk/info"
echo "$BUILD_ID" > "$ISO/.disk/casper-uuid"
sed "s/@NAME@/$APP_NAME/" "$HERE/grub.cfg" > "$ISO/boot/grub/grub.cfg"; cp "$HERE"/art/*.png "$HERE/art/theme.txt" "$ISO/boot/grub/"
cp /usr/share/grub/unicode.pf2 "$ISO/boot/grub/fonts/"
cp /usr/lib/grub/x86_64-efi/*.{mod,lst} "$ISO/boot/grub/x86_64-efi/"; cp /usr/lib/grub/i386-pc/*.{mod,lst} "$ISO/boot/grub/i386-pc/"

# Licences and the exact list of packages, for anyone who receives the ISO.
mkdir -p "$ISO/LICENSES"; cp "$HERE/../LICENSE" "$HERE/../THIRD_PARTY_NOTICES.md" "$ISO/LICENSES/"
chroot "$R" dpkg-query -W -f='${Package} ${Version} source:${source:Package}=${source:Version}\n' > "$ISO/LICENSES/packages.txt"
cp "$ISO/LICENSES/packages.txt" "$WORK/packages.txt"

# UEFI: Microsoft-signed shim, then Canonical-signed GRUB and kernel.
S=$WORK/signed; mkdir -p "$S"
if [ ! -d "$S/usr" ]; then (cd "$S" && apt-get download shim-signed grub-efi-amd64-signed 2>/dev/null; for d in *.deb; do dpkg -x "$d" .; done); fi
cp "$S/usr/lib/shim/shimx64.efi.dualsigned" "$ISO/EFI/BOOT/BOOTX64.EFI"
cp "$S/usr/lib/shim/mmx64.efi" "$ISO/EFI/BOOT/mmx64.efi"
cp "$S/usr/lib/grub/x86_64-efi-signed/gcdx64.efi.signed" "$ISO/EFI/BOOT/grubx64.efi"
ESP=$WORK/esp.img; rm -f "$ESP"; mkfs.vfat -C -n BENCH_EFI "$ESP" 6144 >/dev/null
mmd -i "$ESP" ::/EFI ::/EFI/BOOT; mcopy -i "$ESP" "$ISO"/EFI/BOOT/* ::/EFI/BOOT/

# Legacy BIOS
grub-mkimage -O i386-pc -p /boot/grub -o "$WORK/core.img" biosdisk iso9660 search search_fs_file normal part_msdos part_gpt configfile
cat /usr/lib/grub/i386-pc/cdboot.img "$WORK/core.img" > "$ISO/boot/grub/i386-pc/eltorito.img"

# Writable area at the end of the stick for reports.
REP=$WORK/reports.img; rm -f "$REP"; mkfs.vfat -F 32 -C -n HWREPORTS "$REP" 36864 >/dev/null

rm -f "$OUT"
xorriso -as mkisofs -quiet -r -J -joliet-long -V "$LABEL" -o "$OUT" \
  --grub2-mbr /usr/lib/grub/i386-pc/boot_hybrid.img --protective-msdos-label -partition_offset 16 --mbr-force-bootable \
  -append_partition 2 28732ac11ff8d211ba4b00a0c93ec93b "$ESP" \
  -append_partition 3 a2a0d0ebe5b9334487c068b6b72699c7 "$REP" \
  -appended_part_as_gpt -iso_mbr_part_type a2a0d0ebe5b9334487c068b6b72699c7 \
  -c /boot.catalog -b /boot/grub/i386-pc/eltorito.img -no-emul-boot -boot-load-size 4 -boot-info-table --grub2-boot-info \
  -eltorito-alt-boot -e '--interval:appended_partition_2:all::' -no-emul-boot "$ISO"
ls -la "$OUT"; sha256sum "$OUT" > "$OUT.sha256"
