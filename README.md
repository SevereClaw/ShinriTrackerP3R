# Shinri Tracker P3R

[Русская версия](README.ru.md)

A Persona 3 Reload theme with animations for Shinri Tracker on Windows.

![The opening animation with a moon clock, and the transition between pages](docs/preview.png)

- **Theme.** Deep navy and cyan instead of black and gold, in the app and in the overlay. Colors with a meaning, such as ratings and warnings, stay as they are.
- **Opening animation.** A moon clock strikes midnight. Click or press a key to skip it.
- **Transitions between pages.** A shimmering band sweeps over the page and opens the new one.
- **Overlay.** Player cards and the panel slide in.

The animations are off when "Animation effects" are off in Windows settings.

## Install

Made for Shinri Tracker 0.5.11. Newer versions may work too. The patched program has not been tested on Windows yet.

1. Install [Python](https://www.python.org/downloads/) 3.9 or newer and Shinri Tracker.
2. Download this repository with **Code → Download ZIP** and unpack it.
3. Close Shinri Tracker, also in the tray.
4. Open a terminal in the unpacked folder and run:

    ```sh
    python -m pip install -r requirements.txt
    ```

    ```sh
    python patch.py "C:\path\to\shinri-tracker.exe"
    ```

To find the path, right-click the shortcut of Shinri Tracker and choose **Open file location**.

An update of Shinri Tracker removes the theme. Run the last command again to bring it back.

## Remove

Delete `shinri-tracker.exe` and rename `shinri-tracker.original.exe` to `shinri-tracker.exe`.

## Change it

- `theme/p3r.css`: shapes and animations
- `theme/motion.js`: the opening animation and the transitions
- `recolor.py`: colors

This is an unofficial mod. It contains no files of Shinri Tracker and is not affiliated with its author or with Atlus.
