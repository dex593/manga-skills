package main

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	upIcon      = symbol("M5 15L12 8L19 15")
	addTextIcon = symbol("M3 7V4H16V7M9.5 4V19M6 19H13M18 12V22M13 17H23")
)

func layerLabel(e patch) string {
	if e.text != nil {
		return e.text.Text
	}
	kind, num, _ := strings.Cut(e.name, " ")
	label := map[string]string{"Selection": "Vùng redraw", "Clean": "Đơn sắc", "Gemini": "Gemini", "Repair": "Gemini thủ công", "Paint": "Cọ & Clone Stamp", "Brush": "Cọ", "Clone": "Clone Stamp", "Fill": "Tô màu", "Redraw": "Xóa thoại"}
	return label[kind] + " " + num
}

func (p *page) regionIndex(id string) int {
	for i := range p.boxes {
		if p.boxes[i].id == id {
			return i
		}
	}
	return -1
}

func (v *sheet) selectLayer(id int) {
	if !v.hasLayer(id) {
		return
	}
	e := v.layer(id)
	if e.isSelection() {
		v.setMask(e.remaining)
	}
	if regionID := v.layerRegion(id); regionID != "" {
		v.choose(v.regionIndex(regionID), false)
	}
	v.activeLayer.Set(id)
	v.stage.Focus()
}

func (v *sheet) stackPanel() {
	ui.Row().Style(rail).Children(func() {
		for i, label := range []string{"Theo loại", "Thứ tự"} {
			flat := i == 1
			ui.Button(label).Label(label).Style(control, s.Height(25), s.Padding(2, 8), s.Background(bar), s.When(func() bool { return v.flatLayers.Get() == flat }, s.Background(field), s.TextColor(blue))).OnClick(func() { v.flatLayers.Set(flat) })
		}
		ui.Spacer()
		action(addTextIcon, "Thêm chữ bằng cách kéo trên ảnh", func() { v.switchTool(textTool) }).Style(s.Background(bar))
		action(artTools[marqueeTool].icon, "Khoanh vùng redraw", func() { v.switchTool(marqueeTool) }).Style(s.Background(bar))
	})
	v.layerList()
	ui.Row().Style(rail).Children(func() {
		icon(photoIcon, 15)
		ui.Text("Ảnh gốc").Style(titleStyle)
		ui.Spacer()
		ui.Text("Đã khóa").Style(small)
	})
	ui.Row().Style(rail, s.Gap(3)).Children(func() {
		ui.Text("Chọn layer · Chuột phải để sửa").Style(small, s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		ui.Button("").Label("Xóa layer").Tooltip("Xóa layer đang chọn · Delete").Style(control, s.Padding(4, 6)).Disabled(func() bool {
			v.revision.Get()
			return v.busy.Get() || v.polygonOpen() || !v.hasLayer(v.activeLayer.Get())
		}).OnClick(v.deleteKey).Children(func() {
			icon(trashIcon, 15)
			ui.Text("Xóa layer").Style(s.NoWrap(true))
		})
	})
}

func (v *sheet) hasSelectedText() bool {
	id := v.activeLayer.Peek()
	return (id > 0 && id <= len(v.edits) && v.edits[id-1].text != nil) || (id < 0 && v.hasLayer(id)) || (id == 0 && v.hasLayer(-v.selected.Peek()-1))
}

func (v *sheet) editSelectedText() {
	id := v.activeLayer.Peek()
	switch {
	case id > 0 && v.hasSelectedText():
		v.editFreeText(id, image.Rectangle{})
	case id < 0:
		v.openCaption(-id-1, false)
	case id == 0:
		v.openCaption(v.selected.Peek(), false)
	}
}

func (v *sheet) editTextAt(pos image.Point) {
	id := v.hitLayer(pos, v.layerIDs()).id
	if id == 0 || v.layer(id).text == nil || v.batchPage.Peek() != 0 {
		return
	}
	v.selectLayer(id)
	if id > 0 && v.inlineText.Peek() {
		// A moved layer may have a different frame from its original source.
		if r, ok := v.layer(id).text.chamber(v.pic.img.Rect); ok && r.In(v.pic.img.Rect) {
			v.editFreeText(id, r)
			return
		}
	}
	v.editSelectedText()
}

func (v *sheet) editFreeText(id int, r image.Rectangle) {
	if v.busy.Peek() || v.resizing || v.drawing() || v.activePage() != v {
		return
	}
	v.manualID, v.textRect = id, r
	if !r.Empty() && v.inlineText.Peek() {
		v.typing.Set(true)
		return
	}
	v.editSlot.Set(len(v.letters) + 1)
}

// Adapt one independent text box to the existing fit and preview pipeline.
// The synthetic OCR entry never goes into the source JSON.
func (v *sheet) textDraft(id int, r image.Rectangle) *page {
	var layer caption
	if id > 0 {
		e := v.edits[id-1]
		layer = caption{patch: e, info: *e.text}
		r, _ = typeRect(e.text.Source, v.pic.img.Rect)
	} else {
		id = len(v.edits) + 1
		ppi := 72.
		var preset fontPreset
		if len(v.letters) > 0 {
			it := v.letters[v.selected.Peek()].info
			ppi, preset = it.PPI, it.Preset
		}
		for _, e := range v.edits {
			if e.text != nil {
				ppi, preset = e.text.PPI, e.text.Preset
			}
		}
		if preset.Font == "" {
			preset = defaultTextPreset(v.fonts.Peek())
		}
		layer.info = typeItem{ID: fmt.Sprintf("%04d-01", id), Page: v.Page, Source: rectValues(r), Safe: rectValues(r), Shape: "rect", Align: "center", Padding: 2, Color: "#151515", PPI: ppi, SizePT: 22 * 72 / ppi, SizePX: 22, Preset: preset, PresetID: preset.ID}
	}
	return &page{Page: v.Page, Width: v.Width, Height: v.Height, index: v.page.index, boxes: []region{{rect: r, id: fmt.Sprintf("T%d", id), unit: id - 1}}, letters: []caption{layer}}
}

func defaultTextPreset(lib *fontLibrary) fontPreset {
	if lib == nil || len(lib.fonts) == 0 {
		return fontPreset{}
	}
	for _, face := range []string{"ArialMT", "SegoeUI", "Tahoma", "DejaVuSans"} {
		if i, ok := lib.byName[face]; ok {
			return lib.fonts[i].preset()
		}
	}
	return lib.fonts[0].preset()
}

func (v *sheet) updateFreeText(id int, layer *caption) {
	e := layer.patch
	e.name, e.text = v.edits[id-1].name, &layer.info
	v.replaceLayer(id, e)
}

func (v *sheet) commitText(layer *caption) {
	e := layer.patch
	e.text = &layer.info
	id := v.manualID
	if id == 0 {
		id = len(v.edits) + 1
		e.name = fmt.Sprintf("Text %d", id)
		v.applyChanges([]patch{e})
	} else {
		v.updateFreeText(id, layer)
	}
	v.activeLayer.Set(id)
	v.stackOpen.Set(true)
	v.tool.Set(moveTool)
	v.problem.Set("")
}
