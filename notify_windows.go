package main

import (
	"log"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	iconMessage = 0x8001
	hideMessage = 0x8002
	leftClick   = 0x0202
	noticeClick = 0x0405
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	shellNotifyIcon  = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	postMessage      = user32.NewProc("PostMessageW")
	notification     sync.Mutex
	notificationHost uintptr
)

// notifyIconData is NOTIFYICONDATAW.
type notifyIconData struct {
	size        uint32
	window      uintptr
	id, flags   uint32
	callback    uint32
	icon        uintptr
	tip         [128]uint16
	state, mask uint32
	info        [256]uint16
	version     uint32
	title       [64]uint16
	infoFlags   uint32
	guid        windows.GUID
	balloonIcon uintptr
}

type windowClass struct {
	size, style                        uint32
	procedure                          uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}

var windowProcedure = syscall.NewCallback(func(window, message, wide, long uintptr) uintptr {
	switch {
	case message == hideMessage:
		user32.NewProc("DestroyWindow").Call(window)
		return 0
	case message == 2: // WM_DESTROY
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	case message == iconMessage && (long&0xffff == noticeClick || long&0xffff == leftClick):
		if status.Load() == restartNeeded {
			send("restart")
		}
		return 0
	}
	result, _, _ := defWindowProc.Call(window, message, wide, long)
	return result
})

// notify shows a notification of Windows. Its icon stays in the tray while the tracker needs a restart.
func notify(title, body string) {
	hideNotification()
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var instance windows.Handle
		windows.GetModuleHandleEx(0, nil, &instance)
		name := windows.StringToUTF16Ptr("ShinriTrackerP3R")
		class := windowClass{procedure: windowProcedure, instance: uintptr(instance), name: name}
		class.size = uint32(unsafe.Sizeof(class))
		user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
		window, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, 0, uintptr(instance), 0)
		if window == 0 {
			log.Print("notification: ", err)
			return
		}
		icon, _, _ := user32.NewProc("LoadIconW").Call(uintptr(instance), uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("APP"))))
		const withCallback, withIcon, withTip, withInfo = 1, 2, 4, 16
		const ownIcon, large, respectQuietTime = 4, 32, 128
		data := notifyIconData{window: window, id: 1, flags: withCallback | withIcon | withTip | withInfo, callback: iconMessage, icon: icon, balloonIcon: icon, infoFlags: ownIcon | large | respectQuietTime}
		data.size = uint32(unsafe.Sizeof(data))
		copy(data.tip[:127], windows.StringToUTF16(body))
		copy(data.info[:255], windows.StringToUTF16(body))
		copy(data.title[:63], windows.StringToUTF16(title))
		if shown, _, err := shellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&data))); shown == 0 {
			log.Print("notification: ", err)
		} else {
			log.Print("notification shown: ", title)
		}
		notification.Lock()
		notificationHost = window
		notification.Unlock()
		if status.Load() != restartNeeded {
			time.AfterFunc(30*time.Second, func() { postMessage.Call(window, hideMessage, 0, 0) })
		}
		var message [8]uint64
		get := user32.NewProc("GetMessageW")
		for {
			if more, _, _ := get.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0); int32(more) <= 0 {
				break
			}
			user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
		}
		shellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&data)))
	}()
}

func hideNotification() {
	notification.Lock()
	defer notification.Unlock()
	if notificationHost != 0 {
		postMessage.Call(notificationHost, hideMessage, 0, 0)
		notificationHost = 0
	}
}
