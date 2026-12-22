package main

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

// Both views edit the same draft and commit only the latest fitted layer.
type inlineEntry struct {
	frame                     *ui.Signal[image.Rectangle]
	text, mode, rows, problem *ui.Signal[string]
	preset                    *ui.Signal[fontPreset]
	size, thickness           *ui.Signal[float64]
	fill, edge                *ui.Signal[s.Color]
	bold, italic, underline   *ui.Signal[int]
	auto                      *ui.Signal[bool]
	ppi                       float64
	ready                     func() *captionPreview
	apply, cancel             func()
	textKey                   func(ui.TextKey) bool
}

// Keep line breaks and baselines, but rasterize the outlines once at
// display resolution instead of resampling already antialiased glyphs.
func (layer *caption) inlineBitmap(k float32) *ui.Bitmap {
	src, t := layer.pixels, layer.info
	scale := func(n int) int { return int(math.Round(float64(float32(n) * k))) }
	r := image.Rect(0, 0, max(1, scale(src.Rect.Dx())), max(1, scale(src.Rect.Dy())))
	if k == 1 || r.Dx() > 2_000_000/r.Dy() {
		return ui.NewBitmap(src).Pixelated()
	}
	fallback := func() *ui.Bitmap {
		if k >= 1 {
			return ui.NewBitmap(src).Pixelated()
		}
		small := image.NewRGBA(r)
		draw.CatmullRom.Scale(small, r, src, src.Rect, draw.Src, nil)
		return ui.NewBitmap(small)
	}
	// Preserve very fine strokes and bound the cost at extreme zoom.
	if layer.outlines == nil || t.Baseline == nil || t.SizePX*float64(k) < 8 ||
		scale(t.Stroke) > 32 || t.Stroke > 0 && scale(t.Stroke) == 0 {
		return fallback()
	}
	t.SizePX *= float64(k)
	t.Stroke = scale(t.Stroke)
	dst := image.NewNRGBA(r)
	for i, line := range t.Lines {
		mask, err := layer.outlines.renderLine(line, &t)
		if err != nil {
			return fallback()
		}
		b := t.LineBoxes[i]
		x := (scale(b[0]+b[2]-2*src.Rect.Min.X) - mask.Rect.Dx()) / 2
		y := scale(*t.Baseline+i*t.Leading-src.Rect.Min.Y) + mask.Rect.Min.Y
		box := mask.Rect.Sub(mask.Rect.Min).Add(image.Pt(x, y))
		layer.outlines.paint(dst, box, mask, t.Stroke)
	}
	return ui.NewBitmap(dst)
}

func (v *sheet) typeOnImage(e *inlineEntry) {
	stageSize, dpi := v.stage.Size(), ui.Current().Scale()
	projectionAt := func() projection {
		stageSize.Get()
		r := v.stage.Bounds()
		tr := v.cam.Get().project(v.page, r.W, r.H, dpi.Get())
		tr.left += r.X
		tr.top += r.Y
		return tr
	}
	box := ui.NewMemo(func() ui.Rect { return projectionAt().box(e.frame.Get()) })
	var field *ui.TextAreaElement
	pending := false
	submit := func() {
		if field.Composing() {
			return
		}
		if strings.TrimSpace(e.text.Peek()) == "" {
			e.cancel()
			return
		}
		r := e.ready()
		if r == nil || v.fonts.Peek() == nil {
			pending = true
			return
		}
		e.apply()
	}
	ui.Shortcut(ui.Cmd, ui.KeyEnter, submit)
	backdrop := ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).OnClick(submit).OnScroll(func(ev ui.ScrollEvent) bool {
		r := v.stage.Bounds()
		ev.X, ev.Y = ev.X-r.X, ev.Y-r.Y
		return v.scrollZoom(ev)
	})
	placeCaret := v.manualID > 0
	if placeCaret {
		// Cover just the old lettering. The committed layer stays intact until Apply.
		rect := v.edits[v.manualID-1].pixels.Rect
		base := v.withoutLayer(v.manualID, rect)
		behind := ui.NewMemo(func() ui.Rect { return projectionAt().box(rect) })
		ui.Watch(behind.Get, func(_, _ ui.Rect) { backdrop.Repaint() })
		backdrop.Draw(func(p *ui.Painter, _ ui.Rect) {
			p.Clip(v.stage.Bounds(), 0, func() {
				p.Fill(behind.Peek(), white, 0)
				p.Image(base, behind.Peek(), ui.FillBox)
			})
		})
	}
	frame := ui.Box().Label("Khung chữ tự do").Style(s.Position(s.Absolute),
		s.Left(func() float32 { return box.Get().X }), s.Top(func() float32 { return box.Get().Y }),
		s.Width(func() float32 { return box.Get().W }), s.Height(func() float32 { return box.Get().H }),
		s.BorderWidth(1), s.BorderColor(accentHover), s.Overflow(s.Clip), s.Justify(s.Center), s.Align(s.Stretch))
	proof := ui.NewSignal[*captionPreview](nil)
	var caret *inlineCaret
	bold := func() bool {
		b, _ := e.preset.Get().emphasis()
		return e.bold.Get() > 0 || e.bold.Get() == 0 && b
	}
	italic := func() bool {
		_, i := e.preset.Get().emphasis()
		return e.italic.Get() > 0 || e.italic.Get() == 0 && i
	}
	frame.OnClick(func() { field.Focus() }).ContextMenu(func(m *ui.Menu) { m.EditItems() }).Children(func() {
		field = ui.TextAreaBase(e.text).Lines(1, 32).OnSubmit(submit).OnTextKey(func(k ui.TextKey) bool {
			if e.textKey(k) {
				return true
			}
			return caret != nil && e.ready() != nil && caret.key(k)
		})
		shown := func() *captionPreview {
			if field.Composing() || strings.TrimSpace(e.text.Get()) == "" {
				return nil
			}
			return proof.Get()
		}
		field.Label("Gõ chữ trên ảnh").AutoFocus().FocusRing(false).Style(
			s.MinWidth(0), s.MinHeight(0), s.MaxHeight(s.Fill), s.Width(s.Fill), s.Padding(0, 2),
			s.Font(func() string { return e.preset.Get().Family }), s.TextAlign(s.Center), s.TextColor(e.fill), s.CaretColor(accent),
			s.When(bold, s.FontWeight(s.Bold)), s.Italic(italic), s.Underline(func() bool { return e.underline.Get() > 0 }),
			s.FontSize(func() float32 { return min(180, max(10, float32(e.size.Get()*e.ppi/72)*projectionAt().k)) }),
			s.When(func() bool { return shown() != nil }, s.Opacity(0)))
		ui.Watch(e.ready, func(r, _ *captionPreview) {
			// Keep the last layout across a quick refit. A slow or invalid
			// fit must never leave the live input hidden indefinitely.
			switch {
			case r == nil:
				ui.OnCleanup(ui.Current().After(90*time.Millisecond, func() { proof.Set(nil) }))
			case r.changes == nil:
				proof.Set(nil)
			default:
				proof.Set(r)
			}
			if pending && r != nil && !field.Composing() && v.fonts.Peek() != nil {
				pending = false
				e.apply()
			}
		})
		ui.Watch(e.text.Get, func(_, _ string) { pending = false })
		ui.DynamicOn(shown, func(r *captionPreview) {
			caret = nil
			if r == nil {
				return
			}
			layer := r.changes[slot{}]
			c := &inlineCaret{field: field, lines: layer.caretLines(r.text), text: []rune(r.text)}
			caret = c
			if placeCaret && r.text == v.edits[v.manualID-1].text.Text {
				_, at := c.locate(v.start, v.transform())
				field.SetTextSelection(at, at)
			}
			placeCaret = false
			scale := ui.NewMemo(func() float32 { return projectionAt().k * dpi.Get() })
			pic := ui.NewMemo(func() *ui.Bitmap { return layer.inlineBitmap(scale.Get()) })
			c.overlay = ui.Box().KeepFocus().Style(s.Position(s.Absolute), s.Insets(0), s.Cursor(s.CursorText)).OnPointer(func(ev ui.PointerEvent) {
				if e.ready() == r {
					c.pointer(ev, projectionAt())
				}
			}).Draw(func(p *ui.Painter, _ ui.Rect) {
				tr := projectionAt()
				b := tr.box(layer.pixels.Rect)
				snap := func(x float32) float32 { return float32(math.Round(float64(x*p.Scale()))) / p.Scale() }
				b.X, b.Y = snap(b.X), snap(b.Y)
				b.W, b.H = max(1/p.Scale(), snap(b.W)), max(1/p.Scale(), snap(b.H))
				p.Image(pic.Get(), b, ui.FillBox)
				c.draw(p, tr)
			})
			ui.Watch(field.Focused, func(_, _ bool) { c.overlay.Repaint() })
		})
	})
	for i, grip := range resizeHandles(ui.Rect{}) {
		at := func() handle { return resizeHandles(box.Get())[i] }
		// Extend the 8 px handle's hit area outward, away from the text.
		origin := func(low, high resizeEdge) float32 {
			switch {
			case grip.edges&low != 0:
				return 10
			case grip.edges&high != 0:
				return 4
			}
			return 7
		}
		left, top := origin(resizeLeft, resizeRight), origin(resizeTop, resizeBottom)
		var start ui.Point
		var initial image.Rectangle
		ui.Box().Style(s.Position(s.Absolute), s.Cursor(grip.edges.cursor()), s.Width(14), s.Height(14),
			s.Left(func() float32 { return at().X - left }), s.Top(func() float32 { return at().Y - top })).OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				pending = false
				start, initial = ev.Window, e.frame.Peek()
			case ui.PointerMove, ui.PointerRelease:
				e.frame.Set(v.dragRect(initial, grip.edges, start, ev.Window, minTextSide))
				if ev.Kind == ui.PointerRelease {
					field.Focus()
				}
			case ui.PointerCancel:
				e.frame.Set(initial)
			}
		}).Children(func() {
			ui.Box().IgnoreInput(true).Style(s.Position(s.Absolute), s.Left(left-4), s.Top(top-4),
				s.Width(8), s.Height(8), s.Background(white), s.BorderWidth(1.5), s.BorderColor(accentHover))
		})
	}
	ui.AttachTo(frame, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 10, EdgeMargin: 8}, func(bar ui.Element) {
		bar.Label("Định dạng chữ").Style(s.Padding(5, 7), s.Gap(3), s.Background(panel), s.Radius(5), s.BorderColor(line), s.BorderWidth(1), s.Shadow(s.BoxShadow{Y: 3, Blur: 12, Color: s.RGBA(0, 0, 0, .34)}))
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			for _, system := range []bool{false, true} {
				open := ui.NewSignal(false)
				label := "Chọn preset"
				if system {
					label = "Chọn font"
				}
				btn := ui.Button("").Label(label).Tooltip(func() string { p := e.preset.Get(); return p.Name + " · " + p.Font }).Style(control, s.Background(paper), s.Width(108), s.Height(28), s.Padding(3, 6)).OnClick(func() { toggle(open) }).Children(func() {
					ui.Text(func() string {
						if system {
							return e.preset.Get().Font
						}
						if book := v.book.Get(); book != nil {
							selected := e.preset.Get()
							for i := range book.presets {
								if samePreset(book.presets[i], selected) {
									return selected.Name
								}
							}
						}
						return "Preset"
					}).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					icon(downIcon, 13)
				})
				ui.Popover(btn, open, func(pop ui.Element) {
					pop.Style(s.Width(342), s.Height(315), s.Gap(6), s.Padding(10), s.Background(panel))
					v.fontPicker(e.preset, ui.NewSignal(true), e.problem, system, func() {
						open.Set(false)
						field.Focus()
					})
				}, ui.Placement{Align: s.End})
			}
			ui.NumberInput(e.size, .1, 1024, .5).Label("Cỡ chữ (pt)").Style(s.Width(115), s.Height(28)).OnChange(func() { e.auto.Set(false) })
			ui.Text("pt").Style(small)
			ui.SelectNamed(e.mode, wrapModes, wrapLabel).Label("Kiểu bo thoại").Style(s.Width(130), s.Height(28)).OnChange(func() { field.Focus() })
			ui.ColorWell(e.fill).Label("Chọn màu chữ").Style(s.Width(27), s.Height(26))
			more := ui.NewSignal(false)
			settings := ui.Button("•••").Label("Tuỳ chọn chữ").Tooltip("Tự căn, số dòng, kiểu chữ và viền").Style(control, s.Padding(3, 7)).OnClick(func() { toggle(more) })
			ui.Popover(settings, more, func(pop ui.Element) {
				pop.Style(s.Width(302), s.Padding(10), s.Gap(8), s.Background(panel))
				ui.Row().Style(s.Gap(5)).Children(func() {
					emphasisButton("Đậm", e.bold, false, func() bool { b, _ := e.preset.Get().emphasis(); return b })
					emphasisButton("Nghiêng", e.italic, false, func() bool { _, i := e.preset.Get().emphasis(); return i })
					emphasisButton("Gạch chân", e.underline, false, func() bool { return false })
				})
				ui.Row().Style(s.Gap(5)).Children(func() {
					ui.Checkbox(e.auto, "Tự căn")
					ui.Spacer()
					ui.Text("Số dòng")
					lineCountPicker(e.rows, func() {})
				})
				ui.Row().Style(s.Gap(7)).Children(func() {
					ui.Text("Viền (px)")
					ui.NumberInput(e.thickness, 0, 32, 1).Label("Độ dày viền (px)").Style(s.Width(96))
					ui.Spacer()
					ui.ColorWell(e.edge).Label("Chọn màu viền")
				})
			})
			separator()
			action(closeIcon, "Hủy gõ chữ", e.cancel).Tooltip("Hủy · Esc")
			action(symbol("M4 12L10 18L20 6"), "Áp dụng", submit).Tooltip("Áp dụng · Ctrl+Enter").Style(s.Background(accent), s.TextColor(white))
		})
		message := func() string {
			if msg := e.problem.Get(); msg != "" {
				return msg
			}
			if strings.TrimSpace(e.text.Get()) == "" {
				return "Kéo các điểm để đổi khung   ·   Ctrl+Enter để áp dụng   ·   Esc để hủy"
			}
			r := e.ready()
			if r == nil {
				return "Đang căn chữ…"
			}
			if r.issue != "" {
				return r.issue
			}
			t := r.changes[slot{}].info
			return fmt.Sprintf("%d dòng   ·   Giãn dòng %d px   ·   Ctrl+Enter để áp dụng", len(t.Lines), t.Leading)
		}
		ui.Text(message).Tooltip(message).Style(small, s.SingleLine(true), s.MaxWidth(552), s.When(func() bool {
			r := e.ready()
			return e.problem.Get() != "" || (strings.TrimSpace(e.text.Get()) != "" && r != nil && r.issue != "")
		}, s.TextColor(orange)))
	})
}

func lineCountPicker(rows *ui.Signal[string], changed func()) {
	opts := make([]string, 33)
	for i := range opts {
		opts[i] = strconv.Itoa(i)
	}
	ui.SelectNamed(rows, opts, func(n string) string {
		if n == "0" {
			return "Tự chọn"
		}
		return n
	}).Label("Số dòng").Style(s.MinWidth(108), s.Width(108), s.Height(32)).OnChange(changed)
}
