# Chart of Nuclides

An interactive chart of nuclides that runs in your browser, on your phone (works offline), or as a standalone Windows app. Explore 3,400+ nuclides, step through decay chains, calculate decay and dose rates, and identify gamma lines. Free and open source.

## Why I made this

I built this because I wanted a chart of nuclides that was easy to use, worked offline, and actually explained what you're looking at instead of just throwing numbers at you.

## How to use it

- **Browser:** open the web version in any browser.
- **Phone:** add it to your iPhone or Android home screen and it works with no signal.
- **Windows:** download the app from the `windows` folder.
- **Linux, Mac and Chromebook:** use the web version and install it from your browser's address bar.

No account, no ads, no tracking. Your settings and saved nuclides stay on your own device.

## What it does

- Shows every nuclide on a zoomable N–Z chart, colored by decay mode, half-life, abundance, binding energy and more
- Opens a full detail panel for any nuclide: half-life, decay modes, the radiation it gives off, gamma lines, specific activity, and more
- Walks through decay chains step by step, with a plain-English explanation of each decay
- **Decay calculator:** start with an amount of any radionuclide and see what's left after any time, including daughter build-up and an estimated gamma dose rate
- **Gamma line finder:** type a peak energy from a detector and see which nuclides could cause it
- **Nuclide finder:** filter by element, half-life range and decay mode, then export to CSV
- **Unit converter:** Bq/Ci, Gy/rad, Sv/rem and eV/J
- **Simple view:** a periodic table of just the elements
- Available in 14 languages, matching your device automatically (translations made with help from AI)
- Several color themes, 5 fonts, and an optional side menu

## Accuracy

About 500 radionuclides and all the stable nuclides use real measured values, but I entered them by hand (with help from AI on the later ones; I don't have all day), so double-check anything important. The faded squares are physics-model estimates and can be way off.

**Don't use this for anything safety-critical.**

## Translations

The app is available in 14 languages. The translations were made with help from AI, so some may be wrong or sound unnatural.

Found a mistake? [Open an issue](https://github.com/FireAlarm/Chart-of-nuclides/issues/new) with:
- the language
- the wrong text (a screenshot helps)
- what it should say

You can also fix it yourself: each language is a file in `web/lang/` (for example `de.json`). Edit the text after the English original and send a pull request.

## Verify the download

SHA-256 of `ChartOfNuclides.exe` v1.1 (built with Go 1.24.7):

`f27e7eae9ceb57af66316387acb5841f6da27a07f124a143ee0771142afc800b`

To check on Windows, open PowerShell in the folder and run:

    Get-FileHash ChartOfNuclides.exe

Building from source with Go 1.24.7 and `build.bat` / `build.sh` produces an identical file.

## License

MIT. Do whatever you want with it.
