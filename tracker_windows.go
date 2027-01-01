package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/SevereClaw/ShinriTrackerP3R/patch"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const trackerName = "Shinri Tracker"

type fileState struct {
	size    int64
	written time.Time
}

func stat(path string) fileState {
	if path == "" {
		return fileState{}
	}
	info, err := os.Stat(path)
	if err != nil {
		return fileState{}
	}
	return fileState{info.Size(), info.ModTime()}
}

func findTracker() string {
	folders := []string{}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		key, err := registry.OpenKey(root, uninstallKey+trackerName, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		folder, _, _ := key.GetStringValue("InstallLocation")
		key.Close()
		folders = append(folders, strings.Trim(folder, `"`))
	}
	folders = append(folders, filepath.Join(os.Getenv("LOCALAPPDATA"), trackerName))
	for _, folder := range folders {
		path := filepath.Join(folder, "shinri-tracker.exe")
		if filepath.IsAbs(path) && stat(path).size > 0 {
			return path
		}
	}
	return ""
}

func beside(target, suffix string) string { return strings.TrimSuffix(target, ".exe") + suffix }

type change int

const (
	unchanged change = iota
	restored
	updated
)

// applyTheme reports what it did to the program. A version that failed to start is tried again only when forced.
func applyTheme(target string, force bool) (change, error) {
	cleanReplaced(target)
	data, err := os.ReadFile(target)
	if err != nil {
		return unchanged, err
	}
	app, err := patch.Open(data)
	if err != nil {
		return unchanged, err
	}
	done := restored
	backup := beside(target, ".original.exe")
	switch app.Theme() {
	case version:
		return unchanged, nil
	case "":
		if err := writeFile(backup, data); err != nil {
			return unchanged, err
		}
	default:
		done = updated
		if data, err = os.ReadFile(backup); err != nil {
			return unchanged, err
		}
		if app, err = patch.Open(data); err != nil {
			return unchanged, err
		}
	}
	if !force && isRejected(data) {
		return unchanged, nil
	}
	themed, err := app.Apply(version, link())
	if err != nil {
		return unchanged, err
	}
	if err := swap(target, themed); err != nil {
		return unchanged, err
	}
	refreshIcons()
	log.Print("theme applied")
	return done, nil
}

func removeTheme(target string) error {
	backup := beside(target, ".original.exe")
	data, err := os.ReadFile(target)
	if err != nil {
		return err
	}
	if app, err := patch.Open(data); err == nil && app.Theme() != "" {
		original, err := os.ReadFile(backup)
		if err != nil {
			return err
		}
		if err := swap(target, original); err != nil {
			return err
		}
	}
	os.Remove(backup)
	refreshIcons()
	return nil
}

// refreshIcons tells Windows to draw the icons of programs and shortcuts again.
func refreshIcons() {
	const associationsChanged = 0x08000000
	windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify").Call(associationsChanged, 0, 0, 0)
}

func writeFile(path string, data []byte) error {
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o755); err != nil {
		os.Remove(temporary)
		return err
	}
	return os.Rename(temporary, path)
}

// swap replaces a program. Windows allows to rename one that is running, but not to overwrite it.
func swap(target string, data []byte) error {
	temporary := target + ".tmp"
	if err := os.WriteFile(temporary, data, 0o755); err != nil {
		os.Remove(temporary)
		return err
	}
	if os.Rename(temporary, target) == nil {
		return nil
	}
	replaced := beside(target, fmt.Sprintf(".replaced-%d.exe", time.Now().UnixNano()))
	if err := os.Rename(target, replaced); err != nil {
		os.Remove(temporary)
		return err
	}
	if err := os.Rename(temporary, target); err != nil {
		return errors.Join(err, os.Rename(replaced, target))
	}
	return nil
}

func cleanReplaced(target string) {
	files, _ := filepath.Glob(beside(target, ".replaced-*.exe"))
	for _, file := range files {
		os.Remove(file)
	}
}

func rejectedFile() string { return filepath.Join(home(), "rejected.txt") }

func fingerprint(original []byte) string {
	sum := sha256.Sum256(original)
	return version + " " + hex.EncodeToString(sum[:])
}

func isRejected(original []byte) bool {
	saved, _ := os.ReadFile(rejectedFile())
	return string(saved) == fingerprint(original)
}

// startTracker brings the original back when the program with the theme crashes at once.
func startTracker(target string) error {
	command := exec.Command(target)
	command.Dir = filepath.Dir(target)
	if err := command.Start(); err == nil {
		ended := make(chan error, 1)
		go func() { ended <- command.Wait() }()
		select {
		case err := <-ended:
			if err == nil {
				return nil
			}
			log.Print("tracker ended: ", err)
		case <-time.After(8 * time.Second):
			return nil
		}
	} else {
		log.Print(err)
	}
	original, err := os.ReadFile(beside(target, ".original.exe"))
	if err != nil {
		return err
	}
	if err := removeTheme(target); err != nil {
		return err
	}
	os.WriteFile(rejectedFile(), []byte(fingerprint(original)), 0o644)
	start(target)
	return errors.New(text("Shinri Tracker did not start with the theme, so the original is back.", "Shinri Tracker не запустился с темой, поэтому возвращён оригинал."))
}

type process struct {
	id      uint32
	started time.Time
}

// trackerProcesses also finds a running program that swap has renamed.
func trackerProcesses(target string) (found []process) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snapshot)
	prefix := strings.ToLower(beside(target, "."))
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if !strings.HasPrefix(strings.ToLower(windows.UTF16ToString(entry.ExeFile[:])), "shinri-tracker.") {
			continue
		}
		handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
		if err != nil {
			continue
		}
		name := make([]uint16, 1024)
		size := uint32(len(name))
		var created, exited, kernel, user windows.Filetime
		if windows.QueryFullProcessImageName(handle, 0, &name[0], &size) == nil &&
			windows.GetProcessTimes(handle, &created, &exited, &kernel, &user) == nil &&
			strings.HasPrefix(strings.ToLower(windows.UTF16ToString(name[:size])), prefix) {
			found = append(found, process{entry.ProcessID, time.Unix(0, created.Nanoseconds())})
		}
		windows.CloseHandle(handle)
	}
	return found
}

func stopTracker(target string) {
	for _, p := range trackerProcesses(target) {
		handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, p.id)
		if err != nil {
			log.Print("stop: ", err)
			continue
		}
		windows.TerminateProcess(handle, 0)
		windows.WaitForSingleObject(handle, 5000)
		windows.CloseHandle(handle)
	}
	cleanReplaced(target)
}
