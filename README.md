# Shinri Tracker P3R

[Русская версия](README.ru.md)

A Persona 3 Reload theme with animations for Shinri Tracker on Windows.

![The opening animation with a moon clock, and the transition between pages](docs/preview.png)

- **Theme.** Deep navy and cyan instead of black and gold, in the app and in the overlay. Colors with a meaning, such as ratings and warnings, stay as they are.
- **Other Personas.** Four small marks at the top right of the window change the colors: Persona 3 Reload, Persona 3 Portable, Persona 4 and Persona 5. Once in about 500 times the panel in the game opens with a tarot card that changes the theme.
- **Opening animation.** A moon clock strikes midnight. Click or press a key to skip it.
- **Transitions between pages.** A shimmering band sweeps over the page and opens the new one.
- **Overlay.** The panel looks like the pause menu of the game, with slanted tabs and rows. It opens and closes in one of four short ways. Player cards slide in.
- **Pages.** Cards, tabs, match rows and titles are slanted like the panel in the game, with a moon in the corner.
- **Font.** Titles and menus use the slanted Exo 2, which has Cyrillic.
- **Icon.** The star of the tracker on a full moon.

The animations are off when "Animation effects" are off in Windows settings.

## Install

1. Install Shinri Tracker.
2. Download `ShinriTrackerP3R.exe` from the [latest release](https://github.com/SevereClaw/ShinriTrackerP3R/releases/latest) and run it.

It needs no administrator rights. The program is not signed, so Windows may show "Windows protected your PC". Choose **More info → Run anyway**.

## Updates

A small program without a window starts with Windows and does two things:

- **Brings the theme back** when Shinri Tracker updates itself. The tracker then restarts once.
- **Updates the theme** from the releases of this repository. It looks for a new version every 6 hours.

The **Check for updates** button at the bottom left of Shinri Tracker looks for a new version at once. When the theme is updated while the tracker runs, a notification appears. Click it or the button to restart the tracker.

If a new version of Shinri Tracker does not start with the theme, the original comes back. The log is in `%LOCALAPPDATA%\ShinriTrackerP3R\log.txt`.

## Discord status

[Music → Discord](https://github.com/SevereClaw/DiscordMonitror) can show your friends that Shinri Tracker is open, with the icon of the chosen theme. The theme only writes the file `%LOCALAPPDATA%\ShinriTrackerP3R\status.json` for it: whether the tracker is open, since when, the theme and the version. It sends nothing to Discord itself.

## Remove

Remove **Shinri Tracker P3R** in Windows Settings, under installed apps. The original Shinri Tracker stays.

## Change it

- `patch/theme/p3r.css`: shapes and animations
- `patch/theme/menu.css`: the font and the panel in the game
- `patch/theme/pages.css`: cards, tabs and rows on the pages
- `patch/theme/motion.js`: the opening animation and the transitions
- `patch/theme/themes.css`, `patch/theme/themes.js`: shapes and the choice of the other themes
- `patch/palette.go`: colors of the other themes
- `patch/recolor.go`: colors

Build with [Go](https://go.dev/dl/) and `./build.sh`. To release, raise the number in `VERSION` and push to `main`.

The font Exo 2 is under the [SIL Open Font License](patch/theme/font/LICENSE).

This is an unofficial mod. It contains no files of Shinri Tracker and is not affiliated with its author or with Atlus.
