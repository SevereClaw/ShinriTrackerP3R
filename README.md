# Shinri Tracker P3R

[Русская версия](README.ru.md)

A Persona 3 Reload theme with animations for Shinri Tracker on Windows.

![The opening animation with a moon clock, and the transition between pages](docs/preview.png)

- **Theme.** Deep navy and cyan instead of black and gold, in the app and in the overlay. Colors with a meaning, such as ratings and warnings, stay as they are.
- **Opening animation.** A moon clock strikes midnight. Click or press a key to skip it.
- **Transitions between pages.** A shimmering band sweeps over the page and opens the new one.
- **Overlay.** Player cards and the panel slide in.
- **Icon.** The star of the tracker on a full moon.

The animations are off when "Animation effects" are off in Windows settings.

## Install

1. Install Shinri Tracker.
2. Download `ShinriTrackerP3R.exe` from the [latest release](https://github.com/SevereClaw/ShinriTrackerP3R/releases/latest) and run it.

It needs no administrator rights. The program is not signed, so Windows may show "Windows protected your PC". Choose **More info → Run anyway**.

## Updates

A small program without a window starts with Windows and does two things:

- **Brings the theme back** when Shinri Tracker updates itself. The tracker then restarts once.
- **Updates the theme** from the releases of this repository. It looks for a new version every 6 hours. A new theme appears the next time the tracker starts.

If a new version of Shinri Tracker does not start with the theme, the original comes back. The log is in `%LOCALAPPDATA%\ShinriTrackerP3R\log.txt`.

## Remove

Remove **Shinri Tracker P3R** in Windows Settings, under installed apps. The original Shinri Tracker stays.

## Change it

- `patch/theme/p3r.css`: shapes and animations
- `patch/theme/motion.js`: the opening animation and the transitions
- `patch/recolor.go`: colors

Build with [Go](https://go.dev/dl/) and `./build.sh`. To release, raise the number in `VERSION` and push to `main`.

This is an unofficial mod. It contains no files of Shinri Tracker and is not affiliated with its author or with Atlus.
