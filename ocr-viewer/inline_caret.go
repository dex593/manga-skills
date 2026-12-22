package main

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/unicode/norm"
)

// The fitter collapses whitespace and composes accents. The native input
// still edits the original runes, including pasted decomposed Vietnamese.
func draftOffsets(raw string) []int {
	var offsets []int
	pos := 0
	for _, word := range strings.Fields(raw) {
		gap := strings.Index(raw, word)
		pos += utf8.RuneCountInString(raw[:gap])
		raw = raw[gap+len(word):]
		offsets = append(offsets, pos)
		var it norm.Iter
		it.InitString(norm.NFC, word)
		for !it.Done() {
			start := it.Pos()
			segment := it.Next()
			pos += utf8.RuneCountInString(word[start:it.Pos()])
			for range utf8.RuneCount(segment) {
				offsets = append(offsets, pos)
			}
		}
	}
	return offsets
}

type caretLine struct {
	top, bottom float32
	offsets     []int
	x           []float32
}

// Like TypeR's caretLines, hit-test the lines painted on the page, not
// the input control's independent wrapping and scroll position.
func (layer *caption) caretLines(raw string) []caretLine {
	offsets := draftOffsets(raw)
	lines := make([]caretLine, len(layer.info.Lines))
	at := 0
	for i, text := range layer.info.Lines {
		b := layer.info.LineBoxes[i]
		n := utf8.RuneCountInString(text)
		line := caretLine{float32(b[1]), float32(b[3]), offsets[at : at+n+1], make([]float32, 0, n+1)}
		f := layer.outlines
		width := f.walk(text, func(_ sfnt.Segments, pen float64) {
			line.x = append(line.x, float32(pen*f.sx))
		})
		for j := range line.x {
			line.x[j] = float32(b[0]) + line.x[j]*float32(b[2]-b[0])/float32(max(.001, width))
		}
		line.x = append(line.x, float32(b[2]))
		lines[i] = line
		at += n + 1
	}
	return lines
}

func (l caretLine) start() int { return l.offsets[0] }
func (l caretLine) end() int   { return l.offsets[len(l.offsets)-1] }

func (l caretLine) xAt(index int) float32 {
	for i, offset := range l.offsets {
		if index <= offset {
			return l.x[i]
		}
	}
	return l.x[len(l.x)-1]
}

func (l caretLine) nearest(x float32) int {
	best := 0
	for i, left := range l.x {
		if math.Abs(float64(x-left)) < math.Abs(float64(x-l.x[best])) {
			best = i
		}
	}
	return l.offsets[best]
}

type inlineCaret struct {
	field        *ui.TextAreaElement
	overlay      ui.Element
	lines        []caretLine
	text         []rune
	anchor, edge int
	goal         float32
	vertical     bool
}

func (c *inlineCaret) row(at int) int {
	for i := 1; i < len(c.lines); i++ {
		if at < c.lines[i].start() {
			return i - 1
		}
	}
	return len(c.lines) - 1
}

func (c *inlineCaret) locate(pt ui.Point, tr projection) (line caretLine, offset int) {
	x, y := (pt.X-tr.left)/tr.k, (pt.Y-tr.top)/tr.k
	i := 0
	for i+1 < len(c.lines) && y >= (c.lines[i].bottom+c.lines[i+1].top)/2 {
		i++
	}
	line = c.lines[i]
	return line, line.nearest(x)
}

func (c *inlineCaret) pointer(ev ui.PointerEvent, tr projection) {
	if ev.Button != 0 || ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove {
		return
	}
	line, at := c.locate(ev.Window, tr)
	if ev.Kind == ui.PointerPress {
		c.field.Focus()
		c.vertical = false
		start, end := c.field.TextSelection()
		switch {
		case ev.Clicks >= 3:
			c.anchor, c.edge = line.start(), line.end()
		case ev.Clicks == 2:
			c.anchor, c.edge = at, at
			for c.anchor > line.start() && !unicode.IsSpace(c.text[c.anchor-1]) {
				c.anchor--
			}
			for c.edge < line.end() && !unicode.IsSpace(c.text[c.edge]) {
				c.edge++
			}
		case ev.Mods&ui.Shift != 0:
			if start == end || c.anchor != end {
				c.anchor = start
			}
			c.edge = c.anchor
		default:
			c.anchor, c.edge = at, at
		}
	}
	if at < c.anchor {
		c.field.SetTextSelection(c.edge, at)
	} else {
		c.field.SetTextSelection(c.anchor, max(c.edge, at))
	}
	c.overlay.Repaint()
}

func (c *inlineCaret) key(k ui.TextKey) bool {
	// Native editing handles graphemes, word movement, clipboard and undo.
	c.overlay.Repaint()
	a, b := c.field.TextSelection()
	if a == b || c.anchor != b {
		c.anchor = a
	}
	at := b
	if c.anchor == b {
		at = a
	}
	vertical := k.Key == ui.KeyUp || k.Key == ui.KeyDown
	if k.Mods&^ui.Shift != 0 || !vertical && k.Key != ui.KeyHome && k.Key != ui.KeyEnd {
		c.vertical = false
		return false
	}
	i := c.row(at)
	line := c.lines[i]
	switch {
	case vertical:
		if !c.vertical {
			c.goal = line.xAt(at)
		}
		if k.Key == ui.KeyUp {
			i--
		} else {
			i++
		}
		switch {
		case i < 0:
			at = 0
		case i >= len(c.lines):
			at = len(c.text)
		default:
			at = c.lines[i].nearest(c.goal)
		}
	case k.Key == ui.KeyHome:
		at = line.start()
	default:
		at = line.end()
	}
	c.vertical = vertical
	if k.Mods&ui.Shift == 0 {
		c.anchor = at
	}
	c.field.SetTextSelection(c.anchor, at)
	return true
}

func (c *inlineCaret) draw(p *ui.Painter, tr projection) {
	if !c.field.Focused() {
		return
	}
	a, b := c.field.TextSelection()
	mark := func(line caretLine, x, w float32, color s.Color) {
		p.Fill(ui.Rect{X: tr.left + x*tr.k, Y: tr.top + line.top*tr.k, W: w, H: (line.bottom - line.top) * tr.k}, color, 0)
	}
	if a == b {
		line := c.lines[c.row(a)]
		mark(line, line.xAt(a), 1.4, accent)
		return
	}
	for _, line := range c.lines {
		if b <= line.start() || a > line.end() {
			continue
		}
		x := line.xAt(a)
		mark(line, x, max(2, (line.xAt(b)-x)*tr.k), blue.Alpha(.32))
	}
}
