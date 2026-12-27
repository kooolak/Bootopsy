#!/usr/bin/env python3
"""Creates a made-up laptop under the given folder, for BENCH_FIXTURE."""
import json, os, sys
R = sys.argv[1]
def w(p, s, mode="w"):
    f = os.path.join(R, p.lstrip("/")); os.makedirs(os.path.dirname(f), exist_ok=True)
    with open(f, mode) as h: h.write(s)
D = "/sys/class/dmi/id/"
for k, v in dict(sys_vendor="Dell Inc.", product_name="Latitude 5420", product_serial="DEMO123", product_sku="0A20", board_vendor="Dell Inc.", board_name="0DEMO1", bios_version="1.38.0", bios_date="06/12/2026", chassis_type="10").items(): w(D + k, v)
w("/sys/firmware/efi/x", ""); w("/sys/firmware/efi/efivars/SecureBoot-8be4", b"\6\0\0\0\1", "wb"); w("/sys/class/tpm/tpm0/tpm_version_major", "2")
w("/sys/firmware/acpi/tables/MSDM", "xxxxAAAAA-BBBBB-CCCCC-DDDDD-7Q2WK")
w("/proc/cpuinfo", "\n".join(f"processor\t: {i}\nvendor_id\t: GenuineIntel\ncpu family\t: 6\nmodel\t\t: 140\nstepping\t: 1\nmicrocode\t: 0xb8\nmodel name\t: 11th Gen Intel(R) Core(TM) i5-1145G7 @ 2.60GHz\nphysical id\t: 0\ncore id\t: {i//2}\nflags\t: vmx sse4_2 aes avx avx2 avx512f sha_ni\n" for i in range(8)))
w("/proc/stat", "cpu 100 0 100 1000 0 0 0 0\n"); w("/proc/meminfo", "MemTotal: 16166000 kB\nMemAvailable: 14200000 kB\n")
for i in range(8):
    w(f"/sys/devices/system/cpu/cpu{i}/cpufreq/cpuinfo_max_freq", "4400000"); w(f"/sys/devices/system/cpu/cpu{i}/cpufreq/scaling_cur_freq", str(1400000 + i * 90000))
w("/sys/devices/system/cpu/cpu0/cache/index3/level", "3"); w("/sys/devices/system/cpu/cpu0/cache/index3/size", "8192K")
B = "/sys/class/power_supply/BAT0/"
for k, v in dict(type="Battery", present=1, manufacturer="LGC-LGC4.0", model_name="DELL 9JRYT", serial_number="2417", technology="Li-poly", status="Discharging", capacity=81, voltage_now=15600000, energy_full_design=63000000, energy_full=45300000, energy_now=36700000, power_now=7400000, cycle_count=412).items(): w(B + k, str(v))
w("/sys/class/power_supply/AC/type", "Mains"); w("/sys/class/power_supply/AC/online", "0")
P = "/sys/class/powercap/intel-rapl:0/"
for k, v in dict(constraint_0_name="long_term", constraint_0_power_limit_uw=28000000, constraint_0_max_power_uw=28000000, constraint_1_name="short_term", constraint_1_power_limit_uw=60000000, energy_uj=1).items(): w(P + k, str(v))
Z = "/sys/class/thermal/thermal_zone0/"; w(Z + "type", "acpitz"); w(Z + "trip_point_0_type", "critical"); w(Z + "trip_point_0_temp", "107000")
H = "/sys/class/hwmon/hwmon0/"; w(H + "name", "coretemp"); w(H + "temp1_input", "47000"); w(H + "temp1_crit", "100000"); w(H + "temp1_label", "Package id 0"); w(H + "fan1_input", "2480")
w("/sys/class/hwmon/hwmon1/name", "nvme"); w("/sys/class/hwmon/hwmon1/temp1_input", "39000"); w("/sys/class/hwmon/hwmon1/temp1_label", "Composite")
for n, sz in (("nvme0n1", 1000215216), ("sda", 1953525168)):
    w(f"/sys/block/{n}/size", str(sz)); w(f"/sys/block/{n}/queue/rotational", "1" if n == "sda" else "0"); w(f"/sys/block/{n}/device/model", n)
    w(f"/sys/block/{n}/device/x", "")
N = "/sys/block/nvme0n1/device/"; w(N + "hwmon1/temp1_max", "81000"); w(N + "device/current_link_speed", "8.0 GT/s PCIe"); w(N + "device/current_link_width", "4"); w(N + "device/max_link_speed", "8.0 GT/s PCIe"); w(N + "device/max_link_width", "4")
C = "/cmd/"
w(C + "smartctl_-j_-a__dev_nvme0n1", json.dumps({"model_name": "SAMSUNG MZVLB512HBJQ-000L7", "serial_number": "S4EMNX0R", "firmware_version": "5M2QEXF7", "smart_status": {"passed": True}, "temperature": {"current": 39}, "power_on_time": {"hours": 9120}, "power_cycle_count": 2210, "nvme_smart_health_information_log": {"critical_warning": 0, "available_spare": 100, "available_spare_threshold": 10, "percentage_used": 7, "data_units_written": 61000000, "unsafe_shutdowns": 88, "media_errors": 0}}))
w(C + "smartctl_-j_-a_-l_scttempsts__dev_sda", json.dumps({"model_name": "ST1000LM035-1RK172", "serial_number": "WL1ABCD", "firmware_version": "SDM1", "smart_status": {"passed": True}, "temperature": {"current": 36, "op_limit_max": 60}, "interface_speed": {"max": {"string": "6.0 Gb/s"}, "current": {"string": "6.0 Gb/s"}}, "power_on_time": {"hours": 21433}, "power_cycle_count": 3011, "ata_smart_attributes": {"table": [{"id": 5, "name": "Reallocated_Sector_Ct", "value": 100, "raw": {"value": 8}}, {"id": 197, "name": "Current_Pending_Sector", "value": 100, "raw": {"value": 24}}, {"id": 198, "name": "Offline_Uncorrectable", "value": 100, "raw": {"value": 24}}, {"id": 199, "name": "UDMA_CRC_Error_Count", "value": 200, "raw": {"value": 0}}]}}))
dimm = "Memory Device\n\tForm Factor: SODIMM\n\tSize: {}\n\tLocator: {}\n\tType: DDR4\n\tSpeed: 3200 MT/s\n\tManufacturer: {}\n\tSerial Number: 1234\n\tPart Number: {}\n\tConfigured Memory Speed: 3200 MT/s"
w(C + "dmidecode_-t_16,17", "Physical Memory Array\n\tMaximum Capacity: 64 GB\n\n" + dimm.format("16 GB", "DIMM A", "SK Hynix", "HMAA2GS6CJR8N-XN") + "\n\n" + dimm.format("No Module Installed", "DIMM B", "Not Specified", "Not Specified"))
w(C + "lspci_-mm", '00:02.0 "VGA compatible controller" "Intel Corporation" "TigerLake-LP GT2 [Iris Xe Graphics]"\n')
w("/sys/class/net/wlp0s20f3/wireless/x", ""); w("/sys/class/net/wlp0s20f3/address", "00:00:5e:00:53:01"); w("/sys/class/net/wlp0s20f3/device/x", ""); w("/sys/class/net/wlp0s20f3/carrier", "0")
w("/sys/class/net/enp0s31f6/address", "00:00:5e:00:53:02"); w("/sys/class/net/enp0s31f6/device/x", ""); w("/sys/class/net/enp0s31f6/carrier", "1"); w("/sys/class/net/enp0s31f6/speed", "1000")
for n, t in (("wlp0s20f3", "../../../bus/0000:00:14.3"), ("enp0s31f6", "../../../bus/0000:00:1f.6")):
    pass
w("/sys/class/bluetooth/hci0/x", ""); w("/sys/class/video4linux/video0/name", "Integrated_Webcam_HD: Integrate")
w("/proc/asound/cards", " 0 [sofhdadsp      ]: sof-hda-dsp - sof-hda-dsp\n"); w("/proc/asound/card0/codec#0", "Codec: Realtek ALC3204\n"); w("/proc/bus/input/devices", 'N: Name="DELL Touchpad"\n')
w(C + "aplay_-l", "card 0: sofhdadsp [sof-hda-dsp], device 0: HDA Analog (*) []\ncard 0: sofhdadsp [sof-hda-dsp], device 3: HDMI 1 (*) []\n")
w(C + "arecord_-l", "card 0: sofhdadsp [sof-hda-dsp], device 6: DMIC (*) []\n")
w("/sys/class/drm/card0-eDP-1/status", "connected"); w("/sys/class/drm/card0-eDP-1/modes", "1920x1080\n")
e = bytearray(128); e[8:10] = b"\x30\xe4"; e[17] = 31; e[21], e[22] = 31, 17; e[54:62] = bytes([0x7e, 0x36, 0x80, 0xa0, 0x70, 0x38, 0x28, 0x40]); e[72:90] = b"\0\0\0\xfe\0LP140WFA\n    "
w("/sys/class/drm/card0-eDP-1/edid", bytes(e), "wb")
w("/sys/bus/usb/devices/1-2/product", "USB Optical Mouse"); w("/sys/bus/usb/devices/1-2/manufacturer", "Logitech"); w("/sys/bus/usb/devices/1-2/speed", "12")
w("/sys/bus/usb/devices/2-1/product", "Ultra Fit"); w("/sys/bus/usb/devices/2-1/manufacturer", "SanDisk"); w("/sys/bus/usb/devices/2-1/speed", "5000")
w(C + "lsblk_-J_-b_-o_NAME,FSTYPE,LABEL,SIZE", json.dumps({"blockdevices": [{"name": "sdb", "size": 32e9.__int__(), "children": [{"name": "sdb3", "fstype": "vfat", "label": "HWREPORTS", "size": 64000000}]}]}))
