//go:build windows

package wintray

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/alanjmrt94/lyrify/internal/appicon"
	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/ui/window"
	"golang.org/x/sys/windows"
)

const (
	nimAdd    = 0
	nimDelete = 2

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	wmApp           = 0x8000
	wmTray          = wmApp + 1
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmCommand       = 0x0111
	wmRButtonUp     = 0x0205
	wmLButtonUp     = 0x0202
	wmContextMenu   = 0x007B
	wmNull          = 0x0000
	tpmRightButton  = 0x0002
	tpmBottomAlign  = 0x0020
	mfString        = 0x0000
	idiApplication  = 32512
	imageIcon       = 1
	lrLoadFromFile  = 0x0010
	lrDefaultSize   = 0x0040
	cwUseDefault    = 0x80000000
	hwndMessage     = ^uintptr(2) // HWND_MESSAGE = -3
	menuOptions     = 1001
	menuQuit        = 1002
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             windows.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     windows.Handle
	HIcon         windows.Handle
	HCursor       windows.Handle
	HbrBackground windows.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       windows.Handle
}

type point struct {
	X int32
	Y int32
}

type msg struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessage      = user32.NewProc("PostMessageW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenu       = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procLoadImage        = user32.NewProc("LoadImageW")
	procLoadIcon         = user32.NewProc("LoadIconW")
	procShellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
)

type trayState struct {
	hwnd    windows.Handle
	icon    windows.Handle
	nid     notifyIconData
	handler Handler
	done    chan struct{}
}

var (
	trayMu   sync.Mutex
	current  *trayState
	wndProc  = syscall.NewCallback(trayWndProc)
	classAtom uintptr
)

// Start shows the Windows notification icon and returns a stop function.
func Start(h Handler) func() {
	st := &trayState{handler: h, done: make(chan struct{})}
	trayMu.Lock()
	current = st
	trayMu.Unlock()

	go st.loop()
	return func() {
		trayMu.Lock()
		hwnd := windows.Handle(0)
		if current != nil {
			hwnd = current.hwnd
		}
		trayMu.Unlock()
		if hwnd != 0 {
			procPostMessage.Call(uintptr(hwnd), wmClose, 0, 0)
		}
		<-st.done
	}
}

func (st *trayState) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(st.done)

	if cfg, err := config.Load(); err == nil {
		i18n.SetLanguage(cfg.Overlay.UILanguage)
	}

	hInst, _, _ := procGetModuleHandle.Call(0)
	className, _ := windows.UTF16PtrFromString("LyrifyTrayWnd")
	if classAtom == 0 {
		wc := wndClassEx{
			CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
			LpfnWndProc:   wndProc,
			HInstance:     windows.Handle(hInst),
			LpszClassName: className,
		}
		atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			fmt.Fprintf(os.Stderr, "lyrify: bandeja RegisterClass: %v\n", err)
			return
		}
		classAtom = atom
	}

	hwnd, _, err := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0, 0,
		hwndMessage,
		0, hInst, 0,
	)
	if hwnd == 0 {
		fmt.Fprintf(os.Stderr, "lyrify: bandeja CreateWindow: %v\n", err)
		return
	}
	st.hwnd = windows.Handle(hwnd)
	st.icon = loadTrayIcon()

	st.nid = notifyIconData{
		CbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		HWnd:             st.hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTray,
		HIcon:            st.icon,
	}
	tip, _ := windows.UTF16FromString("Lyrify")
	copy(st.nid.SzTip[:], tip)
	if r, _, err := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&st.nid))); r == 0 {
		fmt.Fprintf(os.Stderr, "lyrify: bandeja Shell_NotifyIcon: %v\n", err)
	}

	var m msg
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}

	procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&st.nid)))
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	trayMu.Lock()
	st := current
	trayMu.Unlock()

	switch msg {
	case wmTray:
		switch lParam {
		case wmRButtonUp, wmLButtonUp, wmContextMenu:
			showTrayMenu(windows.Handle(hwnd), st)
			return 0
		}
	case wmCommand:
		switch wParam & 0xffff {
		case menuOptions:
			go openOptions(st)
			return 0
		case menuQuit:
			if st != nil && st.handler.OnQuit != nil {
				go st.handler.OnQuit()
			} else {
				os.Exit(0)
			}
			return 0
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func showTrayMenu(hwnd windows.Handle, st *trayState) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	opt, _ := windows.UTF16PtrFromString(i18n.T("tray.options"))
	quit, _ := windows.UTF16PtrFromString(i18n.T("tray.quit"))
	procAppendMenu.Call(menu, mfString, menuOptions, uintptr(unsafe.Pointer(opt)))
	procAppendMenu.Call(menu, mfString, menuQuit, uintptr(unsafe.Pointer(quit)))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForeground.Call(uintptr(hwnd))
	procTrackPopupMenu.Call(menu, tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	procPostMessage.Call(uintptr(hwnd), wmNull, 0, 0)
	_ = st
}

func openOptions(st *trayState) {
	if st != nil && st.handler.OnOptions != nil {
		st.handler.OnOptions()
		return
	}
	if fn := currentWindowOptions(); fn != nil {
		fn()
		return
	}
	if window.Available() {
		if exe, err := os.Executable(); err == nil {
			cmd := exec.Command(exe, "--window", "--settings")
			if err := cmd.Start(); err == nil {
				return
			}
		}
	}
	OpenSettings()
}

func loadTrayIcon() windows.Handle {
	data := appicon.ICOBytes()
	if len(data) > 0 {
		f, err := os.CreateTemp("", "lyrify-tray-*.ico")
		if err == nil {
			path := f.Name()
			_, werr := f.Write(data)
			_ = f.Chmod(0o600)
			_ = f.Close()
			if werr == nil {
				p, _ := windows.UTF16PtrFromString(path)
				h, _, _ := procLoadImage.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
				_ = os.Remove(path)
				if h != 0 {
					return windows.Handle(h)
				}
			} else {
				_ = os.Remove(path)
			}
		}
	}
	h, _, _ := procLoadIcon.Call(0, idiApplication)
	return windows.Handle(h)
}
