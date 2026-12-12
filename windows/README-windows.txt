CHART OF NUCLIDES - offline desktop edition
===========================================

A native Windows program (no browser, no HTML, no internet needed).
Double-click ChartOfNuclides.exe to run it. It is a single file: the icon
and the Windows manifest (modern controls, sharp text on high-DPI screens)
are built into it.

Languages: the Language menu has 14 languages. Automatic follows your
Windows language. The translations were made with the help of AI and
may contain mistakes.

Windows may show a SmartScreen warning the first time, because the exe is
not code-signed. Choose "More info" > "Run anyway", or build it yourself
from the source (see below).


WHAT'S INSIDE
-------------
Tabs (also Ctrl+1 to Ctrl+5, or the Go menu):
  Chart         Every nuclide by neutrons (N) and protons (Z). Drag to pan,
                mouse wheel to zoom, click a square for full details in the
                right-hand panel. Zoom far in for full nuclide cards.
  Decay chains  Periodic table > isotope > decay chain diagram, step-through
                (Play, or the space bar and arrow keys), plain-language
                explanation of every step and the radiation it releases.
  Tools         Decay calculator: start from a mass, number of atoms or
                activity (Bq/Ci) and see what is left after any time, for
                the whole main decay path, with an activity-vs-time graph.
                It also estimates the gamma dose rate at any distance.
                Gamma line finder: type a detector peak energy (keV) and get
                the nuclides that emit a line there.
                Nuclide finder: filter by element, half-life range, decay
                mode and data type; copy the list as CSV.
                Unit converter: Bq/Ci/dpm, Gy/rad, Sv/rem, eV/J/u.
  Stats         Counts, decay-mode and half-life breakdowns, isotopes per
                element, records.
  Help          How to read everything, with clickable example pictures.
  Simple view   One tile per element (button at the top right, Ctrl+E, or
                Go > Simple view). Colour by group or by stability; click an
                element for its stable isotopes, natural mix and longest-lived
                isotope, then open it in the full chart or its decay chain.

Detail panel extras: decay constant, mean life, specific activity, Save
(adds to your saved list), Copy details (or Ctrl+C), Decay calculator.

Menus:
  View   side menu instead of tabs (hamburger button with saved and recent
         nuclides), Show filter (measured only, stable, found in nature,
         half-life over 1 year, alpha/beta emitters, gamma lines known),
         colour mode (decay mode, half-life, abundance, even/odd, N-Z,
         binding energy per nucleon, Q-values, separation energies),
         highlight isotopes/isotones/isobars, labels, magic-number lines,
         gaps, fading of model estimates, zoom, jump to a region.
  Theme  9 themes (Night (default), Match Windows, Wall chart, Plain paper, Lab notebook, Blueprint,
         Graphite, High contrast, Terminal), 5 fonts (Engineering =
         Bahnschrift, Humanist = Segoe UI, Serif = Cambria, Monospace =
         Consolas, Readable = Verdana), text colour, heading colour,
         4 decay-colour palettes (incl. colour-blind safe), 3 half-life
         palettes, reset.

Keyboard on the chart: + and - zoom, Home shows the whole chart, the arrow
keys step between squares, PageUp/PageDown scroll pages. Type a name such as
U-235, 60Co or uranium-238 into the search box and press Enter.

Settings are saved to %APPDATA%\ChartOfNuclides\settings.json.


ABOUT THE DATA
--------------
Evaluated values: half-lives, decay modes and branching ratios for the 251
stable nuclides and about 510 important radionuclides (all four natural
decay series, fission products, medical and actinide isotopes), natural
abundances, alpha, beta and gamma-line data for 136 nuclides,
and measured binding energies for a few reference nuclei.

Everything else (the faded squares, Q-values, separation energies and most
binding energies) comes from a liquid-drop mass model with standard beta,
alpha and fission systematics. Those numbers show the overall pattern but can
be badly wrong for a single nucleus. Isomers, full gamma spectra and
uncertainties are not included.


SOURCE CODE (folder src, Go language, no third-party libraries)
---------------------------------------------------------------
  rawdata.go   embedded data tables (stable list, evaluated radionuclides,
               abundances, gamma/alpha/beta lines, notes, binding energies)
  data.go      parsing, the liquid-drop model, physics values, radiation,
               decay chains, formatting
  theme.go     themes, palettes, colour modes, saved settings
  ui.go        all layout, drawing and interaction for the four tabs,
               written against a small Canvas interface
  help.go      Help tab and its clickable example pictures
  simple.go    Simple (elements only) view
  tools.go     decay calculator (exponential integrator along the decay
               path), gamma line finder, chart filters
  nav.go       side menu, saved/recent lists, copy text
  helpdata.go  Help text
  i18n.go      translations: Language menu, lookup of the lang\ files
  lang\        one translation file per language (the same files as
               web\lang); built into the exe
  rsrc_windows_amd64.syso
               Windows resources linked into the exe: the
               radiation-symbol icon and the application manifest
  win.go       Windows layer: window, menus, search box, mouse/keyboard,
               and the GDI implementation of Canvas (pure Win32 calls)
  other.go     stub so the code compiles on non-Windows systems

To build: install Go 1.21+ from https://go.dev/dl/ and run build.bat
(Windows) or build.sh (Linux/macOS cross-compile). Only the Go standard
library is used, so no downloads are needed while building.
