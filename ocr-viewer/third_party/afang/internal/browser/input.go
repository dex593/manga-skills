package browser

import (
	"context"
	"errors"
	"math"
	"unicode/utf16"

	b "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	c "github.com/chromedp/chromedp"
)

type Input struct {
	Type, Button, Key, Code, Text string
	X, Y, DX, DY                  float64
	Buttons, Count, Mods, VK      int64
}

func (t *Tab) Resize(ctx context.Context, v View) error {
	if !v.Valid() {
		return errors.New("invalid viewport")
	}
	t.windowMu.Lock()
	defer t.windowMu.Unlock()
	if w := t.window.Load(); w != nil && !w.visible() {
		// Resizing the native frame can make a hidden window reappear.
		_, err := c.Call(ctx, emulation.SetDeviceMetricsOverride, emulation.SetDeviceMetricsOverrideParams{Width: v.Width, Height: v.Height})
		return err
	}
	win, err := c.Call(ctx, b.GetWindowForTarget, b.GetWindowForTargetParams{})
	if err != nil {
		return err
	}
	if win.Bounds.WindowState != b.WindowStateNormal {
		if _, err = c.Call(ctx, b.SetWindowBounds, b.SetWindowBoundsParams{WindowID: win.WindowID, Bounds: &b.Bounds{WindowState: b.WindowStateNormal}}); err != nil {
			return err
		}
	}
	_, err = c.Call(ctx, b.SetContentsSize, b.SetContentsSizeParams{WindowID: win.WindowID, Width: v.Width, Height: v.Height})
	return err
}
func (t *Tab) Input(ctx context.Context, i Input) error {
	if t.Native() || !t.Allowed() {
		return errors.New("use Chrome to sign in, then return to Gemini")
	}
	if i.Mods < 0 || i.Mods > 15 || len(i.Text) > 16384 {
		return errors.New("invalid input")
	}
	switch i.Type {
	case "focusPrompt":
		return focusPrompt(ctx, t.origin)
	case "text":
		_, e := c.Call(ctx, input.InsertText, input.InsertTextParams{Text: i.Text})
		return e
	case "compose":
		n := int64(len(utf16.Encode([]rune(i.Text))))
		_, e := c.Call(ctx, input.ImeSetComposition, input.ImeSetCompositionParams{Text: i.Text, SelectionStart: n, SelectionEnd: n})
		return e
	case "rawKeyDown", "keyUp":
		if len(i.Key) > 40 || len(i.Code) > 40 || i.VK < 0 || i.VK > 255 {
			return errors.New("invalid key")
		}
		_, e := c.Call(ctx, input.DispatchKeyEvent, input.DispatchKeyEventParams{Type: input.DispatchKeyEventType(i.Type), Key: i.Key, Code: i.Code, WindowsVirtualKeyCode: i.VK, Modifiers: i.Mods})
		return e
	case "mouseMoved", "mousePressed", "mouseReleased", "mouseWheel", "pick":
		if !(i.X >= 0 && i.X <= 4096 && i.Y >= 0 && i.Y <= 3072) || math.Abs(i.DX) > 20000 || math.Abs(i.DY) > 20000 || i.Count < 0 || i.Count > 3 || i.Buttons < 0 || i.Buttons > 7 {
			return errors.New("invalid pointer")
		}
		if i.Type == "pick" {
			return pick(ctx, t.origin, i.X, i.Y)
		}
		switch i.Button {
		case "left", "right", "middle", "none", "":
		default:
			return errors.New("invalid button")
		}
		_, e := c.Call(ctx, input.DispatchMouseEvent, input.DispatchMouseEventParams{Type: input.DispatchMouseEventType(i.Type), X: i.X, Y: i.Y, DeltaX: i.DX, DeltaY: i.DY, Button: input.MouseButton(i.Button), Buttons: i.Buttons, ClickCount: i.Count, Modifiers: i.Mods})
		return e
	}
	return errors.New("unknown input")
}
