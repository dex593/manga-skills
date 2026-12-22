package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/go-json-experiment/json/jsontext"
)

func (c *chapter) regionData() ([]byte, error) {
	raw, err := readLocal(c.file)
	if err != nil {
		return nil, err
	}
	if sha256.Sum256(raw) != c.jsonHash {
		return nil, errors.New("JSON tọa độ đã thay đổi bên ngoài. Nhấn F5 để tải lại")
	}
	return raw, nil
}

// Replace just the four integer tokens. Original spacing, key order, BOM and
// extensions must survive a drag so the pre-edit fingerprint stays verifiable.
func (c *chapter) withBoxes(raw []byte, original map[string]*typeItem) ([]byte, error) {
	body := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	out := make([]byte, 0, len(raw))
	last := 0
	for i, unit := range c.Units {
		for j, box := range unit.Boxes {
			coords := box.BBox
			if original != nil {
				item := original[fmt.Sprintf("%04d-%02d", i+1, j+1)]
				if item == nil || item.Page != box.Page || len(item.Source) != 4 {
					return nil, fmt.Errorf("không khớp vùng %04d-%02d ở trang %s", i+1, j+1, box.Page)
				}
				coords = item.Source
			}
			path := fmt.Sprintf("/units/%d/boxes/%d/bbox", i, j)
			for {
				tok, err := dec.ReadToken()
				if err != nil {
					return nil, fmt.Errorf("tìm tọa độ %s: %w", path, err)
				}
				if tok.Kind() == '[' && string(dec.StackPointer()) == path {
					break
				}
			}
			for _, n := range coords {
				tok, err := dec.ReadToken()
				if err != nil {
					return nil, fmt.Errorf("đọc tọa độ %s: %w", path, err)
				}
				if tok.Kind() != '0' {
					return nil, fmt.Errorf("tọa độ không hợp lệ ở %s", path)
				}
				end := len(raw) - len(body) + int(dec.InputOffset())
				out = append(out, raw[last:end-len(tok.String())]...)
				out = strconv.AppendInt(out, int64(n), 10)
				last = end
			}
		}
	}
	return append(out, raw[last:]...), nil
}

// A typeset keeps its original source_bbox and placement. Reconstruct the OCR
// file in memory to prove that only cleanup coordinates have changed.
func (c *chapter) checkOriginalRegions(raw []byte, original map[string]*typeItem, want string) error {
	restored, err := c.withBoxes(raw, original)
	if err != nil {
		return err
	}
	matches := func(data []byte) bool { return fmt.Sprintf("%x", sha256.Sum256(data)) == want }
	if matches(restored) {
		return nil
	}
	// Older Viewer builds sorted every key on save. Restore the skill's field
	// order for both Unix and Windows, without ignoring unknown metadata.
	var doc chapter
	dec := json.NewDecoder(bytes.NewReader(restored))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err == nil {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(&doc); err != nil {
			return fmt.Errorf("đối chiếu tọa độ ban đầu: %w", err)
		}
		if matches(buf.Bytes()) || matches(bytes.ReplaceAll(buf.Bytes(), []byte("\n"), []byte("\r\n"))) {
			return nil
		}
	}
	return errors.New("không xác minh được bản OCR gốc của bố cục này. Kiểm tra ảnh, nội dung và thứ tự thoại trong chương")
}
