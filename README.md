# Chart of Nuclides

An interactive chart of nuclides that runs in your browser, on your phone (works offline), or as a standalone Windows app. Explore 3,400+ nuclides, step through decay chains, calculate decay and dose rates, and identify gamma lines. Free and open source.

## Why I made this

I built this because I wanted a chart of nuclides that was easy to use, worked offline, and actually explained what you're looking at instead of just throwing numbers at you.

## How to use it

- **Browser:** open the web version in any browser. https://firealarm.github.io/Chart-of-nuclides
- **Phone:** add it to your iPhone or Android home screen and it works with no signal.
- **Windows:** download the app from the `windows` folder.
- **Linux, Mac and Chromebook:** use the web version and install it from your browser's address bar.

No account, no ads, no tracking. Your settings and saved nuclides stay on your own device.

## What it does

- Shows every nuclide on a zoomable N–Z chart, coloured by decay mode, half-life, abundance, binding energy and more
- Opens a full detail panel for any nuclide: half-life, decay modes, the radiation it gives off, gamma lines, specific activity, and more
- Walks through decay chains step by step, with a plain-English explanation of each decay
- **Decay calculator:** start with an amount of any radionuclide and see what's left after any time, including daughter build-up and an estimated gamma dose rate
- **Gamma line finder:** type a peak energy from a detector and see which nuclides could cause it
- **Nuclide finder:** filter by element, half-life range and decay mode, then export to CSV
- **Unit converter:** Bq/Ci, Gy/rad, Sv/rem and eV/J
- **Simple view:** a periodic table of just the elements
- Several colour themes, 5 fonts, and an optional side menu
- 
<img width="1469" height="948" alt="image" src="https://github.com/user-attachments/assets/6250e07a-f858-4326-9512-764488509840" />

## Accuracy

About 500 radionuclides and all the stable nuclides use real measured values, but I entered them by hand (with help from AI on the later ones; I don't have all day), so double-check anything important. The faded squares are physics-model estimates and can be way off.

**Don't use this for anything safety-critical.**

## Verify the download

SHA-256 of `ChartOfNuclides.exe` (built with Go 1.24.7):

`6261fdb4768a3d7271e6cb79e2b1515729db1742be5e1c675abaef6c595fa7f5`

To check on Windows, open PowerShell in the folder and run:

    Get-FileHash ChartOfNuclides.exe

Building from source with Go 1.24.7 and `build.bat` / `build.sh` produces an identical file.


## License

MIT. Do whatever you want with it.
