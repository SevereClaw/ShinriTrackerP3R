package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"
)

// report tells other programs on this computer whether Shinri Tracker is open.
// Music → Discord (github.com/SevereClaw/DiscordMonitror) shows it in Discord.
type report struct {
	Running bool   `json:"running"`
	PID     uint32 `json:"pid"`
	Since   int64  `json:"since"`
	Theme   string `json:"theme"`
	Version string `json:"version"`
	Updated int64  `json:"updated"`
}

var (
	// themes has the same names as patch/theme/themes.js.
	themes = []string{"p3", "p3p", "p4", "p5"}
	theme  atomic.Value
)

func setThemeName(name string) {
	if slices.Contains(themes, name) {
		theme.Store(name)
	}
}

func statusFile() string { return filepath.Join(home(), "status.json") }

// restoreThemeName keeps the theme over a restart of this program, because a hidden window does not tell it.
func restoreThemeName() {
	theme.Store("p3")
	saved := report{}
	if data, err := os.ReadFile(statusFile()); err == nil && json.Unmarshal(data, &saved) == nil {
		setThemeName(saved.Theme)
	}
}

// reportStatus writes the file after every change, and every 30 seconds to show that it is not left over.
func reportStatus() {
	last := report{}
	failed := false
	for ; ; time.Sleep(3 * time.Second) {
		now := report{Theme: theme.Load().(string), Version: version}
		if target := findTracker(); target != "" {
			for _, p := range trackerProcesses(target) {
				if started := p.started.Unix(); !now.Running || started < now.Since {
					now.Running, now.PID, now.Since = true, p.id, started
				}
			}
		}
		now.Updated = last.Updated
		if now == last && time.Since(time.Unix(last.Updated, 0)) < 30*time.Second {
			continue
		}
		now.Updated = time.Now().Unix()
		data, _ := json.Marshal(now)
		// Another program may be reading the file, so a failed write is tried again.
		if err := writeFile(statusFile(), data); err != nil {
			if !failed {
				log.Print("status: ", err)
			}
			failed = true
			continue
		}
		failed = false
		last = now
	}
}
