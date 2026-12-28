#!/bin/bash
# Author: Kooolak
# Builds the base Ubuntu root filesystem in $WORK/rootfs (slow, cached).
set -euo pipefail
WORK=${WORK:-$(cd "$(dirname "$0")/.." && pwd)/work}; mkdir -p "$WORK"; R=$WORK/rootfs
MIRROR=${MIRROR:-http://archive.ubuntu.com/ubuntu}
cleanup(){ for m in dev/pts dev proc sys; do umount -l "$R/$m" 2>/dev/null || true; done; }
trap cleanup EXIT
if [ ! -e "$R/etc/os-release" ]; then
  debootstrap --variant=minbase --components=main,restricted,universe,multiverse \
    --include=ca-certificates,systemd,systemd-sysv,udev,dbus,kmod noble "$R" "$MIRROR"
fi
cat > "$R/etc/apt/sources.list" <<S
deb $MIRROR noble main restricted universe multiverse
deb $MIRROR noble-updates main restricted universe multiverse
deb $MIRROR noble-security main restricted universe multiverse
S
[ -f /etc/apt/apt.conf.d/proxy.conf ] && cp /etc/apt/apt.conf.d/proxy.conf "$R/etc/apt/apt.conf.d/99build-proxy" || true
cp /etc/resolv.conf "$R/etc/resolv.conf"
printf '#!/bin/sh\nexit 101\n' > "$R/usr/sbin/policy-rc.d"; chmod +x "$R/usr/sbin/policy-rc.d"
# keep image small: no docs, man pages or translations
cat > "$R/etc/dpkg/dpkg.cfg.d/01-nodoc" <<S
path-exclude /usr/share/doc/*
path-include /usr/share/doc/*/copyright
path-exclude /usr/share/man/*
path-exclude /usr/share/locale/*
S
mount --bind /dev "$R/dev"; mount -t devpts devpts "$R/dev/pts"; mount -t proc proc "$R/proc"; mount -t sysfs sysfs "$R/sys"
export DEBIAN_FRONTEND=noninteractive LC_ALL=C
echo 'do_initrd = yes' > "$R/etc/kernel-img.conf"
chroot "$R" apt-get update -q
chroot "$R" apt-get install -y -q --no-install-recommends \
  initramfs-tools zstd linux-image-generic-hwe-24.04 linux-firmware firmware-sof-signed intel-microcode amd64-microcode casper \
  xserver-xorg-core xserver-xorg-input-libinput xserver-xorg-video-fbdev xserver-xorg-video-vesa xserver-xorg-legacy \
  xinit x11-xserver-utils xinput xauth libgl1-mesa-dri mesa-vulkan-drivers libegl1 libgles2 \
  libnss3 libnspr4 libatk1.0-0t64 libatk-bridge2.0-0t64 libcups2t64 libdrm2 libxkbcommon0 libxcomposite1 libxdamage1 \
  libxfixes3 libxrandr2 libgbm1 libpango-1.0-0 libcairo2 libasound2t64 libatspi2.0-0t64 libxshmfence1 fontconfig fonts-dejavu-core \
  alsa-utils alsa-ucm-conf alsa-topology-conf smartmontools nvme-cli hdparm dmidecode pciutils usbutils lm-sensors stress-ng \
  iw ethtool rfkill iproute2 systemd-resolved network-manager wpasupplicant bluez edid-decode \
  exfatprogs dosfstools ntfs-3g procps less nano util-linux memtest86+
rm -f "$R/usr/sbin/policy-rc.d" "$R/etc/apt/apt.conf.d/99build-proxy"
chroot "$R" apt-get clean
echo "Base system ready"
