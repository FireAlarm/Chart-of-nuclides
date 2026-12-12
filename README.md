# Chart of nuclides

An interactive chart of nuclides with decay chains, decay and gamma-line tools,
and a simple periodic-table view. Two versions that look and work the same:

- `web/index.html`: a single HTML file. Open it in any modern browser,
  including on a phone. The top-level `index.html` just forwards to it, so a
  GitHub Pages site opens the app at its plain address.
- `windows/`: a native Windows program written in Go. Run
  `ChartOfNuclides.exe`, or rebuild it with `build.bat` (Go 1.21+).
  See `windows/README-windows.txt`.

## Features

Chart of about 3,470 nuclides (pan, zoom, search, ten colour modes, filters,
isotope/isotone/isobar highlighting, full cards when zoomed in), decay chains with
step-through explanations, decay calculator with an activity-vs-time graph and
gamma dose-rate estimate, gamma line finder, nuclide finder with CSV export, unit
converter, shareable links to a nuclide (web), stats, help with clickable diagrams, 7 themes, 5 fonts, text and
heading colours, optional side menu, saved and recent nuclides.

## Privacy

Settings and saved lists stay on the user's device (browser localStorage, or
`%APPDATA%\ChartOfNuclides\settings.json` on Windows). Nothing is sent anywhere.
The web version loads its fonts from Google Fonts and falls back to system fonts
offline.

## Accuracy

The faded squares, Q-values and separation energies are model estimates and can
be far off for a single nucleus. The other values were entered by hand and may
contain mistakes.

## License

MIT, see `LICENSE`.
