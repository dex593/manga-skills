package main

import (
	"encoding/binary"
	"errors"
	"image"
)

func writePSD(path string, src image.Image, edits ...patch) error {
	data, err := encodePSD(src, edits)
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// PSD v1, RGB/8. Type layers retain their cached pixels for non-text readers.
func encodePSD(src image.Image, edits []patch) ([]byte, error) {
	b := src.Bounds()
	if b.Empty() || b.Dx() > 30000 || b.Dy() > 30000 || b.Dx() > maxPixels/b.Dy() || len(edits) >= 8000 {
		return nil, errors.New("vượt giới hạn kích thước hoặc số layer của PSD")
	}
	if b.Min != (image.Point{}) {
		return nil, errors.New("gốc ảnh PSD phải là (0,0)")
	}
	// Keep the result within the viewer's file limit, including the merged image.
	size := int64(64) + int64(b.Dx()*b.Dy())*7 + 128
	typeData := make([][]byte, len(edits)+1)
	var text psTextBlock
	var ppi float64
	for i, e := range edits {
		r := e.pixels.Bounds()
		if r.Empty() || !r.In(b) || len(e.name) > 63 {
			return nil, errors.New("layer PSD không hợp lệ")
		}
		size += int64(r.Dx()*r.Dy())*4 + 160
		if e.text != nil {
			if e.text.PPI < 1 || e.text.PPI > 2400 || (ppi != 0 && ppi != e.text.PPI) {
				return nil, errors.New("các lớp chữ phải có cùng độ phân giải trang")
			}
			ppi = e.text.PPI
			data, err := text.typeToolData(e.text, r)
			if err != nil {
				return nil, err
			}
			typeData[i+1] = data
			size += int64(len(data)) + 16
			if size+int64(len(text.models)) > 160<<20 {
				return nil, errors.New("PSD kèm chữ vượt giới hạn mở lại 160 MiB")
			}
		}
	}
	document := text.encode()
	size += int64(len(document)) + 16
	if size > 160<<20 {
		return nil, errors.New("PSD chưa nén vượt giới hạn mở lại 160 MiB")
	}
	img := imageNRGBA(src)
	layers := append([]patch{{name: "Original", pixels: img}}, edits...)
	out := make([]byte, 0, size)
	// The size, coordinates, layer count and names are bounded above.
	u16 := func(n int) {
		//nolint:gosec // PSD channels use 0xffff for transparency and otherwise fit 16 bits.
		out = binary.BigEndian.AppendUint16(out, uint16(n))
	}
	u32 := func(n int) {
		//nolint:gosec // PSD extent and all sections fit the 160 MiB limit.
		out = binary.BigEndian.AppendUint32(out, uint32(n))
	}
	section := func() func() {
		pos := len(out)
		u32(0)
		return func() {
			//nolint:gosec // section length is bounded by the preflight size check.
			binary.BigEndian.PutUint32(out[pos:], uint32(len(out)-pos-4))
		}
	}
	plane := func(p *image.NRGBA, channel int) {
		for y := p.Rect.Min.Y; y < p.Rect.Max.Y; y++ {
			start := p.PixOffset(p.Rect.Min.X, y)
			end := start + p.Rect.Dx()*4
			for k := start + channel; k < end; k += 4 {
				out = append(out, p.Pix[k])
			}
		}
	}
	out = append(out, "8BPS"...)
	u16(1)
	out = append(out, make([]byte, 6)...)
	u16(3)
	u32(b.Dy())
	u32(b.Dx())
	u16(8)
	u16(3)
	u32(0)
	endResources := section()
	if ppi != 0 {
		// ResolutionInfo (1005). Photoshop converts pixel type sizes to points with this PPI.
		out = append(out, "8BIM"...)
		u16(1005)
		u16(0)
		u32(16)
		for range 2 {
			u32(int(ppi*65536 + .5))
			u16(1)
			u16(1)
		}
	}
	endResources()
	endLayers := section()
	endInfo := section()
	u16(len(layers))
	for i, layer := range layers {
		r := layer.pixels.Bounds()
		u32(r.Min.Y)
		u32(r.Min.X)
		u32(r.Max.Y)
		u32(r.Max.X)
		u16(4)
		for _, id := range []int{0, 1, 2, 0xffff} {
			u16(id)
			u32(2 + r.Dx()*r.Dy())
		}
		out = append(out, "8BIMnorm"...)
		var flags byte
		if layer.hidden {
			flags = 2
		}
		out = append(out, 255, 0, flags, 0)
		extra := section()
		u32(0)
		u32(0)
		//nolint:gosec // ASCII names are limited to 63 bytes.
		out = append(out, byte(len(layer.name)))
		out = append(out, layer.name...)
		out = append(out, make([]byte, 3-len(layer.name)%4)...)
		if data := typeData[i]; data != nil {
			out = append(out, "8BIMTySh"...)
			u32(len(data))
			out = append(out, data...)
			out = append(out, make([]byte, -len(data)&3)...)
		}
		extra()
	}
	for _, layer := range layers {
		for ch := range 4 {
			u16(0)
			plane(layer.pixels, ch)
		}
	}
	endInfo()
	u32(0)
	if document != "" {
		out = append(out, "8BIMTxt2"...)
		u32(len(document))
		out = append(out, document...)
		out = append(out, make([]byte, -len(document)&3)...)
	}
	endLayers()
	for _, change := range edits {
		change.apply(img)
	}
	u16(0)
	for ch := range 3 {
		plane(img, ch)
	}
	return out, nil
}
