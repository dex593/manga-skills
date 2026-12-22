package browser

import (
	"context"
	"strings"
	"unsafe"

	"geminibridge/internal/notice"

	b "github.com/chromedp/cdproto/browser"
	c "github.com/chromedp/chromedp"
	"golang.org/x/sys/windows"
)

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	findWindowEx  = user32.NewProc("FindWindowExW")
	getWindow     = user32.NewProc("GetWindow")
	getWindowText = user32.NewProc("GetWindowTextW")
	showWindow    = user32.NewProc("ShowWindow")
	isIconic      = user32.NewProc("IsIconic")
)

type chromeWindow struct {
	id   b.WindowID
	pid  uint32
	hwnd windows.HWND
}

func (w *chromeWindow) owned() bool {
	var pid uint32
	if w == nil {
		return false
	}
	_, err := windows.GetWindowThreadProcessId(w.hwnd, &pid)
	return err == nil && pid == w.pid
}

func (w *chromeWindow) visible() bool { return w.owned() && windows.IsWindowVisible(w.hwnd) }

func (w *chromeWindow) show(show bool) error {
	if !w.owned() {
		return notice.Message("Cửa sổ Gemini đã đóng. Hãy kết nối lại từ panel.")
	}
	cmd := uintptr(windows.SW_HIDE)
	if show {
		// Watching Gemini is passive. Photoshop must keep receiving keyboard input.
		cmd = windows.SW_SHOWNA
		if minimized, _, _ := isIconic.Call(uintptr(w.hwnd)); minimized != 0 {
			cmd = windows.SW_SHOWNOACTIVATE
		}
	}
	// ShowWindow returns the previous visibility, including zero on a successful restore.
	_, _, _ = showWindow.Call(uintptr(w.hwnd), cmd)
	if windows.IsWindowVisible(w.hwnd) != show {
		return notice.Message("Windows chưa đổi được trạng thái cửa sổ Gemini. Hãy thử lại.")
	}
	return nil
}

func (t *Tab) watchWindow(ctx context.Context) (*chromeWindow, error) {
	target, err := c.Call(ctx, b.GetWindowForTarget, b.GetWindowForTargetParams{})
	if err != nil {
		return nil, err
	}
	if w := t.window.Load(); w.owned() && w.id == target.WindowID {
		return w, nil
	}
	pid := uint32(c.FromContext(ctx).Browser.Process().Pid)
	class, _ := windows.UTF16PtrFromString("Chrome_WidgetWin_1")
	var candidates []windows.HWND
	for hwnd := uintptr(0); ; {
		hwnd, _, _ = findWindowEx.Call(0, hwnd, uintptr(unsafe.Pointer(class)), 0)
		if hwnd == 0 {
			break
		}
		w := chromeWindow{hwnd: windows.HWND(hwnd), pid: pid}
		if w.owned() {
			if owner, _, _ := getWindow.Call(hwnd, 4 /* GW_OWNER */); owner == 0 {
				candidates = append(candidates, w.hwnd)
			}
		}
	}
	if len(candidates) > 1 {
		title, err := c.Run(ctx, c.Evaluate[string]("document.title"))
		if err != nil {
			return nil, err
		}
		matches := candidates[:0]
		for _, hwnd := range candidates {
			var buf [1024]uint16
			n, _, _ := getWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if n == 0 {
				continue
			}
			caption := windows.UTF16ToString(buf[:n])
			if title != "" && (caption == title || strings.HasPrefix(caption, title+" - ") || strings.HasPrefix(caption, title+" – ")) {
				matches = append(matches, hwnd)
			}
		}
		candidates = matches
	}
	if len(candidates) != 1 {
		return nil, notice.Message("Bridge chưa xác định được cửa sổ chứa tab Gemini. Hãy chọn tab Gemini trong Chrome rồi thử lại.")
	}
	w := &chromeWindow{id: target.WindowID, pid: pid, hwnd: candidates[0]}
	t.window.Store(w)
	return w, nil
}
