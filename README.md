<p align="center"><img src="docs/hero.svg" width="100%" alt="Bootopsy. Know what is wrong before you hand it over. A bootable USB app that opens up any PC or laptop, tests every part and saves a report you can sign."></p>

<p align="center">
<a href="#make-the-stick"><b>Make the stick</b></a> &nbsp;&nbsp;
<a href="docs/sample-report.pdf"><b>See a sample report</b></a> &nbsp;&nbsp;
<a href="#what-the-results-mean"><b>How far to trust it</b></a> &nbsp;&nbsp;
<a href="README.fa.md"><b>فارسی</b></a>
</p>

Plug it in, start the machine from it, press one button. Bootopsy runs without the installed Windows, and in a normal start it never writes to the internal drives. By Kooolak, for IT teams that prepare, repair or hand over computers.

![One press tests the processor, memory, graphics and storage, colours every part by its result and ends in a report](docs/demo.gif)

<p align="center"><sub>The app's own interface with a made-up laptop and results, sped up. On a real machine the automatic quick tests take a few minutes.</sub></p>

## It knows the machine it is testing

A fixed "95 °C is too hot" is wrong for many laptops. Bootopsy reads the limits that this processor and this drive report about themselves, and judges against those. When a machine does not report a limit, the app says "Not reported" and does not guess.

| Seen under full load | What it concludes |
| --- | --- |
| Close to its own temperature limit, rated speed held | Normal for a thin laptop |
| At its limit and slower than its rated speed | Cooling problem: check the fan and thermal paste |
| Slow, but cool and at the maker's power limit | Working as designed |
| Slow, cool and below its power limit | Check the charger and BIOS power settings |

![Processor page with the temperature curve and the processor's own limits](docs/processor.png)

## What it checks

| Part | How |
| --- | --- |
| **Processor** | Every core repeats a calculation whose answer was worked out in advance, cold and again hot. In between: full load, with temperature, speed and power |
| **Memory** | Patterns written to all free memory and read back, with the address of the first error. Memtest86+ is in the start menu |
| **Storage** | SMART health, wear, hours, link speed, read speed, a sample or a full read of the surface, the drive's own self-test |
| **Graphics** | Intel, AMD and NVIDIA: pictures whose every pixel is known in advance, cold and hot, video memory filled and read back, temperature under load. With two graphics chips, each is tested by itself |
| **Battery** | Capacity compared with new, charge cycles, a timed run on battery |
| **By hand** | Display, keyboard, touchpad, speakers, microphone, camera, network and ports, one guided step at a time |

<table>
<tr><td width="50%"><img src="docs/keyboard.png" alt="Keyboard test"></td><td width="50%"><img src="docs/storage.png" alt="Storage page"></td></tr>
<tr><td><img src="docs/memory.png" alt="Memory page"></td><td><img src="docs/battery.png" alt="Battery page"></td></tr>
</table>

The interface is in English and [Persian](docs/overview-fa.png). The pictures show a made-up laptop.

## Erase a drive before handover

The app can also erase an internal drive before a machine changes hands. **An erased drive cannot be recovered**, so this is locked in a normal start and takes several steps on purpose:

1. Start the machine from the stick with its own menu entry, **Start with drive erasing unlocked**.
2. Choose one drive and type the end of its serial number.
3. Hold a button for three seconds. A 15-second countdown follows, in which you can still cancel.

NVMe drives erase themselves where they support it; others are overwritten in full. The result is read back and goes into the report. USB drives, the stick itself and drives in use are never erased, and only one drive is erased at a time.

## A report worth filing

One file per machine that opens in any browser and prints on A4: the verdict, how each part was checked, the measurements, the full specifications with serial numbers, and lines to sign. There is a JSON copy for scripts, and `devices.csv` lists every machine in one table for Excel.

[![Three pages of a sample report](docs/report.png)](docs/sample-report.pdf)

## Make the stick

1. Download the `.iso` file from the [latest release](../../releases/latest). **That one file is all you need.** The large `sources` file next to it is only there because of open-source licenses, so skip it.
2. Put it on a USB stick of 2 GB or more. All three ways can also save reports:
   - [Rufus](https://rufus.ie), in ISO Image or DD Image mode. This erases the stick. For legacy BIOS machines, use DD Image mode.
   - [balenaEtcher](https://etcher.balena.io). This erases the stick. If Windows then offers to format it, say no.
   - [Ventoy](https://www.ventoy.net): copy the ISO onto a Ventoy stick. With Secure Boot on, Ventoy asks you to enroll its own key once on each machine.
3. Start the machine from the stick. It works with UEFI, with Secure Boot on, and with legacy BIOS on 64-bit x86 machines with at least 2.5 GB of memory.

The start menu also has a mode that runs from RAM, so one stick can start several machines, and a safe graphics mode for black screens.

Reports go to the `HardwareReports` folder on the same stick or on another one. A stick written as a disk image has a separate `HWREPORTS` drive for them. Each machine gets an HTML and a JSON file, and `devices.csv` lists every machine in one table for Excel.

## What the results mean

- **A pass means that no fault was found within what was tested.** It does not rule out one that appears rarely.
- Quick tests say "Passed quick test", never "Healthy", and the report gives the share that was covered, such as 91% of memory or 6% of a drive.
- The app cannot test the memory it is using. For all of it, run Memtest86+ from the start menu, with Secure Boot off.
- Hardware errors that the processor logged and corrected by itself during a test are reported too.
- NVIDIA cards run on Linux's free driver. From the GTX 16 and RTX 20 on they are tested at full speed. Older ones stay at their start-up speed, so wrong pictures and bad memory are found but heat is not tested, and the result says so.
- Chips that only show a picture, as in many servers, have no 3D part to test. The app says so instead of passing them.
- The graphics test has run on real hardware with version 1.4.2, but not on every kind of card yet.
- Many AMD processors do not report their temperature limit. The app then shows the temperature and judges only the speed.
- Some laptops do not report charge cycles, and some newer Intel cameras only work with their Windows driver.

Version 1.0 has run on a real Lenovo IdeaPad 3 15ITL6, and version 1.4.2 has been tested on real hardware too. Version 1.4.3 changes how an erase is stopped and has not been tried on real hardware yet. The versions in between were tested in an emulator with UEFI and Secure Boot. If something is wrong on your machine, [open an issue](../../issues/new/choose) with the model and a photo of the screen.

## Build it

On Ubuntu 24.04 with Go 1.25 or newer, Node.js 20 or newer, and about 15 GB free:

```sh
sudo apt install debootstrap squashfs-tools xorriso mtools dosfstools grub-common grub-pc-bin grub-efi-amd64-bin rsync binutils unzip curl
sudo ./build.sh        # writes work/bootopsy-1.4.3.iso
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
| `app/gputest/` | the graphics test, a program of its own |
| `app/ui/` | interface, in Preact |
| `image/` | live system, boot menu and ISO |
| `release/` | builds a release from pinned inputs and compares it with the tested ISO |
| `docs/make/` | draws the pictures on this page |
| `brand.env` | the app's name and version |

The rules for "needs a look" and "faulty" are in `app/cpuprofile.go` for processors, `app/disk.go` for drives, `app/gpu.go` for graphics and `app/hw.go` for batteries. The rules that guard erasing are in `app/erase.go`. See [CHANGELOG.md](CHANGELOG.md) for what is new.

## License

The code is under the [MIT license](LICENSE). The ISO also contains other people's software under other licenses, mostly the GPL. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), including what to publish when you share an ISO.
