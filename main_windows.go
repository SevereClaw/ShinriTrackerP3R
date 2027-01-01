// Usage: ShinriTrackerP3R.exe [--silent | --watch | --uninstall [--silent] | --check]
// Without options it installs the theme and itself.
// --watch brings the theme back after updates of Shinri Tracker, and updates this program. Windows starts it at sign-in.
// --check only tells an older version that this file can run.
package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"
)

var version = "0.0.0"

func main() {
	silent := slices.Contains(os.Args[1:], "--silent")
	mode := ""
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	if mode == "--check" {
		return
	}
	os.MkdirAll(home(), 0o755)
	openLog()
	log.Printf("version %s %v", version, os.Args[1:])

	var err error
	switch mode {
	case "--watch":
		watch()
		return
	case "--uninstall":
		if !silent && !ask(text("Remove the P3R theme from Shinri Tracker?", "Убрать тему P3R из Shinri Tracker?")) {
			return
		}
		err = uninstall()
	default:
		err = install(silent)
	}
	if err != nil {
		log.Print(err)
		if !silent {
			show(err.Error(), true)
		}
		os.Exit(1)
	}
	if silent {
		return
	}
	if mode == "--uninstall" {
		show(text("The theme is removed.", "Тема удалена."), false)
	} else {
		show(text("The theme is installed. It stays after updates of Shinri Tracker.", "Тема установлена. Она останется и после обновлений Shinri Tracker."), false)
	}
}

func home() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "ShinriTrackerP3R") }

func installed() string { return filepath.Join(home(), "ShinriTrackerP3R.exe") }

func openLog() {
	path := filepath.Join(home(), "log.txt")
	if info, err := os.Stat(path); err == nil && info.Size() > 200_000 {
		os.Remove(path)
	}
	if file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(file)
	}
}

func install(silent bool) error {
	target := findTracker()
	if target == "" {
		return errors.New(text("Shinri Tracker was not found. Install it first.", "Shinri Tracker не найден. Сначала установите его."))
	}
	release, err := becomeWatcher()
	if err != nil {
		return err
	}
	defer release()

	running := len(trackerProcesses(target)) > 0
	restart := !running || silent || ask(text("Shinri Tracker is running. Restart it to show the theme?", "Shinri Tracker запущен. Перезапустить его, чтобы включить тему?"))
	if _, err := applyTheme(target, true); err != nil {
		return err
	}
	if err := installSelf(); err != nil {
		return err
	}
	if restart {
		stopTracker(target)
		if err := startTracker(target); err != nil {
			return err
		}
	}
	release()
	return start(installed(), "--watch")
}

func uninstall() error {
	release, err := becomeWatcher()
	if err != nil {
		return err
	}
	defer release()
	if target := findTracker(); target != "" {
		running := len(trackerProcesses(target)) > 0
		if err := removeTheme(target); err != nil {
			return err
		}
		if running {
			stopTracker(target)
			if err := start(target); err != nil {
				log.Print(err)
			}
		}
	}
	return removeSelf()
}

func watch() {
	release, err := becomeWatcher()
	if err != nil {
		log.Print(err)
		return
	}
	defer release()
	cleanSelf()

	const poll, updateInterval = 2 * time.Second, 6 * time.Hour
	nextUpdate := time.Now().Add(updateDelay())
	var target string
	var seen, settled fileState
	failures := 0
	for !stopRequested(poll) {
		if time.Now().After(nextUpdate) {
			nextUpdate = time.Now().Add(updateInterval)
			if updated, err := updateSelf(); err != nil {
				log.Print("update: ", err)
			} else if updated {
				release()
				if err := start(installed(), "--watch"); err != nil {
					log.Print(err)
				}
				return
			}
		}
		state := stat(target)
		if state == (fileState{}) {
			target = findTracker()
			continue
		}
		// An installer may still be writing, so the file must stay the same between two looks.
		if state != seen {
			seen = state
			continue
		}
		if state == settled {
			continue
		}
		processes := trackerProcesses(target)
		changed, err := applyTheme(target, false)
		if err != nil {
			log.Print("theme: ", err)
			if failures++; failures < 10 {
				continue
			}
		}
		failures = 0
		settled = stat(target)
		seen = settled
		// Right after its own update the tracker has just opened. Later a restart could interrupt a match.
		if changed && slices.ContainsFunc(processes, func(p process) bool { return time.Since(p.started) < time.Minute }) {
			stopTracker(target)
			if err := startTracker(target); err != nil {
				log.Print(err)
			}
			settled = stat(target)
			seen = settled
		}
	}
}
