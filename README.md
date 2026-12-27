# Bootopsy

A bootable USB app that shows and tests the hardware of a PC or laptop. It starts without the installed Windows, says which parts are healthy, and saves a report for each machine.

By Koolak. For IT teams that prepare, repair or hand over computers.

![Overview of a laptop with every part drawn and coloured by health](docs/overview.png)

| Battery | Storage |
| --- | --- |
| ![Battery page](docs/battery.png) | ![Storage page](docs/storage.png) |

The interface is in English and [Persian](docs/overview-fa.png). The screenshots show a made-up laptop.

## What it checks

| Part | What you get |
| --- | --- |
| Battery | capacity compared with new, charge cycles, a timed run on battery |
| Processor | known-answer calculations on every core, then full load with temperature and speed |
| Memory | modules and slots, pattern tests with the address of the first error; Memtest86+ is in the start menu |
| Storage | SMART health, wear and hours, read speed, surface scan, the drive's own self-test |
| Display, keyboard, touchpad, speakers, microphone, camera, network, ports | guided hands-on tests where you record the result |

Internal drives are only read, never written to.

## Make the stick

1. Download the ISO from this repository's Releases page.
2. Put it on a USB stick of 2 GB or more. All three ways can also save reports:
   - [Rufus](https://rufus.ie), in ISO Image or DD Image mode. This erases the stick. For legacy BIOS machines, use DD Image mode.
   - [balenaEtcher](https://etcher.balena.io). This erases the stick. If Windows then offers to format it, say no.
   - [Ventoy](https://www.ventoy.net): copy the ISO onto a Ventoy stick. With Secure Boot on, Ventoy asks you to enroll its own key once on each machine.
3. Start the machine from the stick. It works with UEFI, with Secure Boot on, and with legacy BIOS on 64-bit x86 machines with at least 2.5 GB of memory.

The start menu also has a mode that runs from RAM, so one stick can start several machines, and a safe graphics mode for black screens.

Reports go to the `HardwareReports` folder on the same stick or on another one. A stick written as a disk image has a separate `HWREPORTS` drive for them. Each machine gets an HTML and a JSON file, and `devices.csv` lists every machine in one table for Excel.

## What the results mean

- A pass means that no fault was found in this run. It does not rule out one that appears rarely.
- The memory test cannot reach the memory the app itself uses. For all of it, run Memtest86+ from the start menu, with Secure Boot off.
- The quick storage test reads a sample. The full test reads the whole drive.
- Some laptops do not report charge cycles, and some newer Intel cameras only work with their Windows driver.

The app has run on a real Lenovo IdeaPad 3 15ITL6, and in an emulator with Secure Boot, UEFI and legacy BIOS. Other models may behave differently. If something is wrong on yours, open an issue with the model and a photo of the screen.

## Build it

On Ubuntu 24.04 with Go 1.24 or newer, Node.js 20 or newer, and about 15 GB free:

```sh
sudo apt install debootstrap squashfs-tools xorriso mtools dosfstools grub-common grub-pc-bin grub-efi-amd64-bin rsync binutils unzip curl
sudo ./build.sh        # writes work/bootopsy-1.1.iso
```

To work on the app without the hardware, run it against a made-up laptop and open <http://127.0.0.1:8080>:

```sh
(cd app/ui && npm ci && ./build.sh)
python3 app/dev/fixture.py /tmp/laptop
(cd app && go build -o /tmp/hwtest . && BENCH_FIXTURE=/tmp/laptop /tmp/hwtest)
```

`image/vm.sh test uefi` boots the ISO in QEMU (`secure` and `bios` work too), and `image/shot.sh test screen.png` saves its screen.

| Folder | Contents |
| --- | --- |
| `app/` | Go service: hardware readings, tests, reports |
| `app/ui/` | interface, in Preact |
| `image/` | live system, boot menu and ISO |
| `brand.env` | the app's name and version |

The limits for "needs a look" and "faulty" are in `app/hw.go` for batteries, `app/disk.go` for drives and `app/cputest.go` for heat.

## License

The code is under the [MIT license](LICENSE). The ISO also contains other people's software under other licenses, mostly the GPL. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), including what to publish when you share an ISO.
