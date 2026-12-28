# Changelog

## 1.3

- New graphics test for Intel and AMD chips: pictures whose every pixel is known in advance, cold and hot, video memory filled and read back, and the temperature under load. NVIDIA cards need their maker's driver, so for them the app says that they were not tested. A moving picture shows faults on the way to the screen.
- New page to erase an internal drive before a machine changes hands. NVMe drives erase themselves; others are overwritten in full. The result is read back and goes into the report.
- Erasing is locked in a normal start. It needs its own entry in the start menu, the end of the drive's serial number typed in, a button held for three seconds and a 15-second countdown. USB drives, the stick itself and drives in use are never erased, and only one drive at a time.
- The report names virtual machines in the machine's type for laptops too, and fits narrow screens.
- A devices.csv from an older version is kept as it is, and a new list is started beside it when the columns differ.
- The machine cannot be shut down or restarted from the app while a drive is being erased.

## 1.2.1

- Battery test: the steady load now runs for the whole test. It stopped after 3 seconds (10 in the full test), so the estimated runtime of earlier versions was too long.
- Network port: the port is switched on, so a connected cable and its speed are seen.
- Browser shortcuts such as Ctrl+T and Ctrl+W no longer cover or close the app, and results recorded by hand survive a restart of the interface.
- A laptop without a detected battery is marked as needing a look instead of leaving the battery out.
- A hot NVMe drive is reported as hot, not as failing.
- Touchscreens and touchpads are recognized by what they can do, not only by name.
- Processor: the lower power limit that many laptops set separately is taken into account, and corrected hardware errors are counted in one more form.
- Keyboard test: a key is no longer reported as registered twice only because the machine was busy.
- Wi-Fi search tries again when the card was only just switched on.
- Alt+Shift switches the keyboard to Persian for the asset tag, name and note.
- Long labels on the overview are no longer cut off on 4:3 screens.
- A test done by hand can no longer be passed without running it: the report then says that it was not run here. Results name what was actually seen, such as how many keys were pressed.
- Virtual machines are recognized, and their results do not count.
- Laptops are recognized by battery, built-in screen and lid as well, not only by the type in the firmware. All-in-ones and mini PCs are named as such.
- Points out memory that is installed but cannot be used, batteries whose own data is impossible, and a wrong clock.
- A drive's result is dropped when another drive takes its place.
- Reports are never overwritten, and each one's SHA-256 fingerprint is shown and written to devices.csv.
- Starts only from its own stick, never from a similar system on an internal drive, and does not touch the journals of internal drives while starting.
- The app answers only its own page, IPv6 is off, and the downloaded browser is checked against a fixed SHA-256.

## 1.2

- Reads the processor's own temperature, speed and power limits, and the drives' own temperature limits, and judges against them. Limits that a machine does not report are shown as "Not reported".
- Processor test: answers are compared with a result worked out in advance, cold and hot. Errors that the processor logged itself are counted.
- Memory quick test covers all free memory instead of at most 6 GB.
- Storage quick test reads more on fast drives and says how much it covered.
- Quick tests read "Passed quick test" instead of "Healthy".
- New report: three A4 pages with charts, coverage, full specifications and signature lines, and a preview in the app.
- The app shows its name and mark.

## 1.1

- Reports can be saved on sticks made with Ventoy and with Rufus in ISO mode.
- Full keyboard map with number pad and extra keys.

## 1.0

- First version.
