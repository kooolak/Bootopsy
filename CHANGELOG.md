# Changelog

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
