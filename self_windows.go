package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\`
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	selfName     = "ShinriTrackerP3R"
)

var stopEvent windows.Handle

// becomeWatcher asks the running watcher to end and takes its place, so only one changes files at a time.
func becomeWatcher() (release func(), err error) {
	stopEvent, err = windows.CreateEvent(nil, 1, 0, windows.StringToUTF16Ptr(`Local\ShinriTrackerP3R-stop`))
	if stopEvent == 0 {
		return nil, err
	}
	mutex, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\ShinriTrackerP3R`))
	if mutex == 0 {
		return nil, err
	}
	// Only the existence of the mutex counts, because Go may move between threads.
	for range 150 {
		if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			windows.ResetEvent(stopEvent)
			released := false
			return func() {
				if !released {
					windows.CloseHandle(mutex)
					released = true
				}
			}, nil
		}
		windows.CloseHandle(mutex)
		windows.SetEvent(stopEvent)
		time.Sleep(200 * time.Millisecond)
		if mutex, err = windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\ShinriTrackerP3R`)); mutex == 0 {
			return nil, err
		}
	}
	windows.CloseHandle(mutex)
	return nil, errors.New(text("The theme is being installed already.", "Тема уже устанавливается."))
}

func stopRequested(wait time.Duration) bool {
	// A click should not wait for the next look.
	for ; wait > 200*time.Millisecond && len(commands) == 0; wait -= 200 * time.Millisecond {
		if event, _ := windows.WaitForSingleObject(stopEvent, 200); event == windows.WAIT_OBJECT_0 {
			return true
		}
	}
	event, _ := windows.WaitForSingleObject(stopEvent, uint32(wait.Milliseconds()))
	return event == windows.WAIT_OBJECT_0
}

func start(path string, arguments ...string) error {
	command := exec.Command(path, arguments...)
	command.Dir = filepath.Dir(path)
	return command.Start()
}

func installSelf() error {
	current, err := os.Executable()
	if err != nil {
		return err
	}
	if !strings.EqualFold(current, installed()) {
		data, err := os.ReadFile(current)
		if err != nil {
			return err
		}
		if err := swap(installed(), data); err != nil {
			return err
		}
	}
	quoted := `"` + installed() + `"`
	if err := setValues(runKey, map[string]string{selfName: quoted + " --watch"}); err != nil {
		return err
	}
	return setValues(uninstallKey+selfName, map[string]string{
		"DisplayName":     "Shinri Tracker P3R",
		"DisplayVersion":  version,
		"DisplayIcon":     installed(),
		"Publisher":       "SevereClaw",
		"UninstallString": quoted + " --uninstall",
	})
}

func setValues(path string, values map[string]string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	for name, value := range values {
		if err := key.SetStringValue(name, value); err != nil {
			return err
		}
	}
	return nil
}

func cleanSelf() { cleanReplaced(installed()) }

func removeSelf() error {
	if key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE); err == nil {
		key.DeleteValue(selfName)
		key.Close()
	}
	registry.DeleteKey(registry.CURRENT_USER, uninstallKey+selfName)
	// A running program cannot delete itself.
	command := exec.Command("cmd.exe")
	command.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
		CmdLine:    `cmd.exe /d /c "for /l %i in (1,1,60) do (ping -n 2 127.0.0.1 >nul & rmdir /s /q "` + home() + `" 2>nul & if not exist "` + home() + `" exit)"`,
	}
	command.Dir = os.TempDir()
	return command.Start()
}

func text(english, russian string) string {
	language, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if language&0x3ff == 0x19 {
		return russian
	}
	return english
}

func message(body string, style uint32) int32 {
	answer, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(body), windows.StringToUTF16Ptr("Shinri Tracker P3R"), style|windows.MB_SETFOREGROUND)
	return answer
}

func ask(body string) bool { return message(body, windows.MB_YESNO|windows.MB_ICONQUESTION) == 6 }

func show(body string, failed bool) {
	if failed {
		message(body, windows.MB_ICONERROR)
	} else {
		message(body, windows.MB_ICONINFORMATION)
	}
}
