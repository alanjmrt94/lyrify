//go:build windows

package wintray

import (
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/translate"
	"golang.org/x/sys/windows"
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsTabStop          = 0x00010000
	wsBorder           = 0x00800000
	cbsDropDownList    = 0x0003
	esNumber           = 0x2000
	bsAutoCheckbox     = 0x0003
	bmGetCheck         = 0x00F0
	bmSetCheck         = 0x00F1
	cbAddString        = 0x0143
	cbSetCurSel        = 0x014E
	cbGetCurSel        = 0x0147
	wmSetFont          = 0x0030
	wmGetText          = 0x000D
	wmSetText          = 0x000C
	defaultGuiFont     = 17
	idLyricsLang       = 2001
	idUILang           = 2002
	idOffset           = 2003
	idFontSize         = 2004
	idMultiline        = 2005
	idSave             = 2006
	idClose            = 2007
)

var (
	procSendMessage     = user32.NewProc("SendMessageW")
	procGetWindowText   = user32.NewProc("GetWindowTextW")
	procSetWindowText   = user32.NewProc("SetWindowTextW")
	procGetStockObject  = windows.NewLazySystemDLL("gdi32.dll").NewProc("GetStockObject")
	procShowWindow      = user32.NewProc("ShowWindow")
	procUpdateWindow    = user32.NewProc("UpdateWindow")
	procGetParent       = user32.NewProc("GetParent")
	settingsProc        = syscall.NewCallback(settingsWndProc)
	settingsClassOnce   sync.Once
	settingsHwnd        windows.Handle
	lyricsLangValues    = []string{"original", "es", "en", "zh", "it", "fr", "de"}
	uiLangValues        = []string{"auto", "es", "en"}
)

func openNativeSettings() {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		runSettingsWindow()
	}()
}

// OpenSettingsAndWait opens the native options dialog and blocks until it closes.
func OpenSettingsAndWait() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	runSettingsWindow()
}

func runSettingsWindow() {
	if cfg, err := config.Load(); err == nil {
		i18n.SetLanguage(cfg.Overlay.UILanguage)
	}
	settingsClassOnce.Do(func() {
		hInst, _, _ := procGetModuleHandle.Call(0)
		name, _ := windows.UTF16PtrFromString("LyrifySettingsWnd")
		wc := wndClassEx{
			CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
			LpfnWndProc:   settingsProc,
			HInstance:     windows.Handle(hInst),
			HbrBackground: windows.Handle(6), // COLOR_WINDOW+1
			LpszClassName: name,
		}
		procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	})

	if settingsHwnd != 0 {
		procShowWindow.Call(uintptr(settingsHwnd), 5)
		procSetForeground.Call(uintptr(settingsHwnd))
		return
	}

	hInst, _, _ := procGetModuleHandle.Call(0)
	className, _ := windows.UTF16PtrFromString("LyrifySettingsWnd")
	title, _ := windows.UTF16PtrFromString(i18n.T("settings.title"))
	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow|wsVisible,
		uintptr(cwUseDefault), uintptr(cwUseDefault),
		420, 280,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	settingsHwnd = windows.Handle(hwnd)
	buildSettingsControls(settingsHwnd)
	fillSettingsControls(settingsHwnd)
	procShowWindow.Call(hwnd, 5)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		if m.HWnd != settingsHwnd && !isChildOf(m.HWnd, settingsHwnd) {
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	settingsHwnd = 0
}

func isChildOf(hwnd, parent windows.Handle) bool {
	if hwnd == 0 || parent == 0 {
		return false
	}
	seen := 0
	for h := hwnd; h != 0 && seen < 32; seen++ {
		if h == parent {
			return true
		}
		p, _, _ := procGetParent.Call(uintptr(h))
		next := windows.Handle(p)
		if next == 0 || next == h {
			return false
		}
		h = next
	}
	return false
}

func settingsWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch wParam & 0xffff {
		case idSave:
			saveSettingsControls(windows.Handle(hwnd))
			procDestroyWindow.Call(hwnd)
			return 0
		case idClose:
			procDestroyWindow.Call(hwnd)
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

func buildSettingsControls(hwnd windows.Handle) {
	font, _, _ := procGetStockObject.Call(defaultGuiFont)
	addLabel(hwnd, 16, 16, 160, 20, i18n.T("lyrics.lang"), font)
	createChild(hwnd, "COMBOBOX", "", cbsDropDownList|wsTabStop|wsVisible|wsChild, 180, 14, 200, 160, idLyricsLang, font)
	addLabel(hwnd, 16, 48, 160, 20, i18n.T("ui.lang"), font)
	createChild(hwnd, "COMBOBOX", "", cbsDropDownList|wsTabStop|wsVisible|wsChild, 180, 46, 200, 120, idUILang, font)
	addLabel(hwnd, 16, 80, 160, 20, i18n.T("lyrics.offset"), font)
	createChild(hwnd, "EDIT", "", wsBorder|wsTabStop|wsVisible|wsChild, 180, 78, 80, 24, idOffset, font)
	addLabel(hwnd, 16, 112, 160, 20, i18n.T("font.size"), font)
	createChild(hwnd, "EDIT", "", wsBorder|esNumber|wsTabStop|wsVisible|wsChild, 180, 110, 80, 24, idFontSize, font)
	createChild(hwnd, "BUTTON", i18n.T("lyrics.multiline"), bsAutoCheckbox|wsTabStop|wsVisible|wsChild, 16, 146, 240, 24, idMultiline, font)
	createChild(hwnd, "BUTTON", i18n.T("apply"), wsTabStop|wsVisible|wsChild, 180, 190, 140, 28, idSave, font)
	createChild(hwnd, "BUTTON", i18n.T("close"), wsTabStop|wsVisible|wsChild, 328, 190, 70, 28, idClose, font)
}

func addLabel(parent windows.Handle, x, y, w, h int, text string, font uintptr) {
	createChild(parent, "STATIC", text, wsVisible|wsChild, x, y, w, h, 0, font)
}

func createChild(parent windows.Handle, class, text string, style uintptr, x, y, w, h, id int, font uintptr) windows.Handle {
	cls, _ := windows.UTF16PtrFromString(class)
	caption, _ := windows.UTF16PtrFromString(text)
	hInst, _, _ := procGetModuleHandle.Call(0)
	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(caption)),
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		uintptr(parent),
		uintptr(id),
		hInst,
		0,
	)
	if hwnd != 0 && font != 0 {
		procSendMessage.Call(hwnd, wmSetFont, font, 1)
	}
	return windows.Handle(hwnd)
}

func fillSettingsControls(hwnd windows.Handle) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	lyrics := getDlgItem(hwnd, idLyricsLang)
	for _, v := range lyricsLangValues {
		p, _ := windows.UTF16PtrFromString(v)
		procSendMessage.Call(uintptr(lyrics), cbAddString, 0, uintptr(unsafe.Pointer(p)))
	}
	procSendMessage.Call(uintptr(lyrics), cbSetCurSel, uintptr(indexOf(lyricsLangValues, cfg.Overlay.LyricsLanguage)), 0)

	ui := getDlgItem(hwnd, idUILang)
	labels := []string{i18n.T("ui.lang.auto"), "es", "en"}
	for _, v := range labels {
		p, _ := windows.UTF16PtrFromString(v)
		procSendMessage.Call(uintptr(ui), cbAddString, 0, uintptr(unsafe.Pointer(p)))
	}
	procSendMessage.Call(uintptr(ui), cbSetCurSel, uintptr(indexOf(uiLangValues, i18n.NormalizeUILang(cfg.Overlay.UILanguage))), 0)

	setText(getDlgItem(hwnd, idOffset), strconv.Itoa(cfg.Overlay.LyricsOffsetMs))
	setText(getDlgItem(hwnd, idFontSize), strconv.Itoa(cfg.Overlay.FontSize))
	check := uintptr(0)
	if cfg.Overlay.Multiline {
		check = 1
	}
	procSendMessage.Call(uintptr(getDlgItem(hwnd, idMultiline)), bmSetCheck, check, 0)
}

func saveSettingsControls(hwnd windows.Handle) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	lyricsSel, _, _ := procSendMessage.Call(uintptr(getDlgItem(hwnd, idLyricsLang)), cbGetCurSel, 0, 0)
	if int(lyricsSel) >= 0 && int(lyricsSel) < len(lyricsLangValues) {
		cfg.Overlay.LyricsLanguage = translate.NormalizeLang(lyricsLangValues[lyricsSel])
	}
	uiSel, _, _ := procSendMessage.Call(uintptr(getDlgItem(hwnd, idUILang)), cbGetCurSel, 0, 0)
	if int(uiSel) >= 0 && int(uiSel) < len(uiLangValues) {
		cfg.Overlay.UILanguage = uiLangValues[uiSel]
	}
	if n, err := strconv.Atoi(getText(getDlgItem(hwnd, idOffset))); err == nil {
		cfg.Overlay.LyricsOffsetMs = n
	}
	if n, err := strconv.Atoi(getText(getDlgItem(hwnd, idFontSize))); err == nil {
		cfg.Overlay.FontSize = n
	}
	checked, _, _ := procSendMessage.Call(uintptr(getDlgItem(hwnd, idMultiline)), bmGetCheck, 0, 0)
	cfg.Overlay.Multiline = checked == 1
	if err := config.Save(cfg); err != nil {
		fmt.Printf("lyrify: no se pudo guardar config: %v\n", err)
	}
}

func getDlgItem(parent windows.Handle, id int) windows.Handle {
	proc := user32.NewProc("GetDlgItem")
	h, _, _ := proc.Call(uintptr(parent), uintptr(id))
	return windows.Handle(h)
}

func setText(hwnd windows.Handle, text string) {
	p, _ := windows.UTF16PtrFromString(text)
	procSetWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(p)))
}

func getText(hwnd windows.Handle) string {
	buf := make([]uint16, 64)
	procGetWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func indexOf(list []string, want string) int {
	for i, v := range list {
		if v == want {
			return i
		}
	}
	return 0
}
