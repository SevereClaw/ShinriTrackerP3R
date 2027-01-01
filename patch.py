"""Usage: python patch.py PATH_TO_SHINRI_TRACKER_EXE"""

import os
import re
import sys
from pathlib import Path

from pe import TauriApp
from recolor import recolor

THEME = Path(__file__).parent / "theme"


def themed_files(app):
    files = {}
    for path in app.entries:
        name = path.rsplit("/", 1)[-1]
        # The QTE trainer copies the look of the game itself.
        if name.startswith("QteTrainer"):
            continue
        # These scripts draw the match card and the marks with colors of their own.
        if name.endswith(".css") or re.match(r"(MatchView|MarkIcon)-.*\.js$", name):
            original = app.text(path)
            text = recolor(original)
            if re.match(r"index-.*\.css$", name):
                text += (THEME / "p3r.css").read_text("utf-8")
            if text != original:
                files[path] = text
        elif re.match(r"index-.*\.js$", name):
            text = app.text(path)
            router = re.search(r"([\w$]+)\.afterEach\(", text)
            if router:
                files[path] = text + (THEME / "motion.js").read_text("utf-8").replace("ROUTER", router[1])

    if not all(any(re.search(rf"/index-.*\.{kind}$", path) for path in files) for kind in ("css", "js")):
        raise ValueError("this version of Shinri Tracker is not supported")
    return files


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    target = Path(sys.argv[1])
    backup = target.with_name(target.stem + ".original" + target.suffix)
    temporary = target.with_name(target.name + ".tmp")
    try:
        data = target.read_bytes()
        app = TauriApp(data)
        if app.patched:
            if not backup.exists():
                raise ValueError(f"already patched, and {backup.name} is missing")
            app = TauriApp(backup.read_bytes())
        else:
            backup.write_bytes(data)
        files = themed_files(app)
        temporary.write_bytes(app.replace(files))
        os.replace(temporary, target)
    except PermissionError:
        temporary.unlink(missing_ok=True)
        sys.exit("Cannot write the file. Close Shinri Tracker, also in the tray, and try again.")
    except (OSError, ValueError) as error:
        sys.exit(f"Could not patch: {error}")
    print(f"Patched {len(files)} files. The original is {backup.name}.")


if __name__ == "__main__":
    main()
