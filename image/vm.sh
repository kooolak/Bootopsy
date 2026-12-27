#!/bin/bash
# Boots the ISO as a USB stick in an emulator. usage: vm.sh NAME bios|uefi|secure [extra qemu args]
NAME=$1; FW=$2; shift 2
ROOT=$(cd "$(dirname "$0")/.." && pwd); . "$ROOT/brand.env"; WORK=${WORK:-$ROOT/work}
W=$WORK/vm-$NAME; mkdir -p "$W"
cp --sparse=always "${ISO_FILE:-$WORK/$APP_ID-$APP_VERSION.iso}" "$W/stick.img"
[ -f "$W/disk.img" ] || { truncate -s 2G "$W/disk.img"; }
A=()
case $FW in
  uefi) cp /usr/share/OVMF/OVMF_VARS_4M.fd "$W/vars.fd"; A=(-drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd -drive if=pflash,format=raw,file="$W/vars.fd");;
  secure) cp /usr/share/OVMF/OVMF_VARS_4M.ms.fd "$W/vars.fd"; A=(-machine smm=on -global driver=cfi.pflash01,property=secure,value=on -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.ms.fd -drive if=pflash,format=raw,file="$W/vars.fd");;
esac
exec qemu-system-x86_64 -machine q35 -accel tcg,thread=multi -cpu max -smp "${CPUS:-4}" -m "${MEM:-4096}" "${A[@]}" \
  -device qemu-xhci -drive if=none,id=stick,format=raw,file="$W/stick.img" -device usb-storage,id=stickdev,drive=stick,removable=on,bootindex=1 \
  -device usb-tablet -drive if=none,id=hd,format=raw,file="$W/disk.img" -device nvme,serial=TESTNVME,drive=hd \
  -vga none -device VGA,xres=1280,yres=800 -audiodev none,id=a -device intel-hda -device hda-duplex,audiodev=a -display none -serial file:"$W/serial.log" -monitor unix:"$W/mon",server,nowait "$@"
