package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Photoshop 8BTP descriptors contain many unrelated tools. Read the font
// attributes only, but walk every record so the original preset IDs survive.
type tplReader struct {
	data []byte
	err  error
}

func (r *tplReader) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.data) {
		r.err = io.ErrUnexpectedEOF
		return nil
	}
	b := r.data[:n]
	r.data = r.data[n:]
	return b
}

func (r *tplReader) num() int {
	if b := r.take(4); b != nil {
		return int(binary.BigEndian.Uint32(b))
	}
	return 0
}

func (r *tplReader) key() string {
	n := r.num()
	if n == 0 {
		n = 4
	}
	return string(r.take(n))
}

func (r *tplReader) text() string {
	b := r.take(2 * r.num())
	chars := make([]uint16, len(b)/2)
	for i := range chars {
		chars[i] = binary.BigEndian.Uint16(b[2*i:])
	}
	return strings.TrimRight(string(utf16.Decode(chars)), "\x00")
}

func (r *tplReader) descriptor(p *fontPreset, depth int) {
	r.text()
	class := r.key()
	if depth == 0 && class == "typeVerticalCreateOrEditTool" {
		p.Vertical = true
	}
	for n := r.num(); n > 0 && r.err == nil; n-- {
		r.value(p, r.key(), depth+1)
	}
}

func (r *tplReader) value(p *fontPreset, key string, depth int) {
	if depth > 48 {
		r.err = errors.New("cấu trúc TPL quá sâu")
		return
	}
	tag := string(r.take(4))
	var number float64
	switch tag {
	case "GlbO", "Objc":
		r.descriptor(p, depth)
		return
	case "VlLs":
		for n := r.num(); n > 0 && r.err == nil; n-- {
			r.value(p, "", depth+1)
		}
		return
	case "TEXT":
		text := r.text()
		switch key {
		case "fontPostScriptName":
			p.Font = text
		case "FntN", "fontName":
			p.Family = text
		case "FntS", "fontStyleName":
			p.Style = text
		}
		return
	case "enum":
		r.key()
		r.key()
		return
	case "type", "GlbC":
		r.text()
		r.key()
		return
	case "tdta", "alis", "Pth ":
		r.take(r.num())
		return
	case "obj ":
		for n := r.num(); n > 0 && r.err == nil; n-- {
			form := string(r.take(4))
			if form == "Idnt" || form == "indx" {
				r.take(4)
				continue
			}
			r.text()
			r.key()
			switch form {
			case "prop":
				r.key()
			case "Enmr":
				r.key()
				r.key()
			case "rele":
				r.take(4)
			case "name":
				r.text()
			case "Clss":
			default:
				r.err = fmt.Errorf("tham chiếu TPL không hỗ trợ %q", form)
			}
		}
		return
	case "UnFl":
		r.take(4)
		r.take(8 * r.num())
		return
	case "comp":
		r.take(8)
		return
	case "bool":
		if b := r.take(1); b != nil && key == "syntheticItalic" {
			p.Italic = b[0] != 0
		}
		return
	case "long":
		if b := r.take(4); b != nil {
			number = float64(int32(binary.BigEndian.Uint32(b))) //nolint:gosec // Photoshop long is a signed two's-complement integer.
		}
	case "doub", "UntF": //nolint:misspell // Photoshop descriptor tag.
		if tag == "UntF" {
			r.take(4)
		}
		if b := r.take(8); b != nil {
			number = math.Float64frombits(binary.BigEndian.Uint64(b))
		}
	default:
		if r.err == nil {
			r.err = fmt.Errorf("trường TPL không hỗ trợ %q", tag)
		}
		return
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		r.err = errors.New("số trong TPL không hợp lệ")
		return
	}
	number = math.Round(number*1e4) / 1e4
	switch key {
	case "textNewTextOrientation":
		p.Vertical = p.Vertical || number == 1
	case "HrzS", "horizontalScale":
		p.ScaleX = number
	case "VrtS", "verticalScale":
		p.ScaleY = number
	case "Trck", "tracking":
		p.Tracking = number
	case "autoLeadingPercentage":
		p.AutoLeading = number
	case "AntA", "antiAlias":
		if aa := map[float64]string{0: "none", 1: "crisp", 2: "strong", 8: "smooth", 16: "sharp"}[number]; aa != "" {
			p.Antialias = aa
		}
	}
}

func parsePresets(data []byte) ([]fontPreset, error) {
	r := tplReader{data: data}
	sig, version := string(r.take(4)), r.num()
	if sig != "8BTP" || version < 1 || version > 3 {
		return nil, errors.New("không phải tệp Photoshop Tool Preset")
	}
	var presets []fontPreset
	for blocks := r.num(); blocks > 0 && r.err == nil; blocks-- {
		if string(r.take(4)) != "8BIM" {
			return nil, errors.New("thiếu khối 8BIM")
		}
		tag, size := string(r.take(4)), r.num()
		block := tplReader{data: r.take(size)}
		if len(r.data) > 0 {
			r.take((4 - size%4) % 4)
		}
		if tag != "tptp" {
			continue
		}
		if len(presets) > 0 {
			return nil, errors.New("trùng danh mục preset")
		}
		count := block.num()
		if count > 10000 {
			return nil, errors.New("quá nhiều preset")
		}
		for id := 1; id <= count; id++ {
			name := block.text()
			if strings.HasPrefix(name, "$$$/") {
				if _, label, ok := strings.Cut(name, "="); ok {
					name = label
				}
			}
			if block.num() != 16 {
				return nil, fmt.Errorf("phiên bản preset %d không hỗ trợ", id)
			}
			p := fontPreset{ID: id, Name: name, ScaleX: 100, ScaleY: 100, AutoLeading: 1.2, Antialias: "smooth"}
			block.descriptor(&p, 0)
			if block.err != nil {
				return nil, fmt.Errorf("preset %d: %w", id, block.err)
			}
			if p.Font != "" && p.Name != "" {
				presets = append(presets, p)
			}
		}
		if block.err != nil || len(block.data) != 0 {
			return nil, errors.New("khối preset không hợp lệ")
		}
	}
	if r.err != nil || len(r.data) != 0 || len(presets) == 0 {
		return nil, errors.New("TPL hỏng hoặc không có preset chữ")
	}
	return presets, nil
}

func readLocal(path string) ([]byte, error) {
	const limit = 128 << 20
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("mở %s: %w", filepath.Base(path), err)
	}
	data, readErr := io.ReadAll(io.LimitReader(f, limit+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc %s: %w", filepath.Base(path), err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s vượt %d MiB", filepath.Base(path), limit>>20)
	}
	return data, nil
}
