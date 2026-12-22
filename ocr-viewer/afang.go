package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"geminibridge/internal/imageproc"
)

const sheetPrompt = "Edit this square contact sheet in place. Each rectangle on the grey backing is independent. In each rectangle remove all text, including tiny furigana, punctuation and glyph outlines. Preserve every visible drawing stroke between letters, contours, shading, paper, screentone, panel borders and balloon edges. Restore only missing detail from adjacent pixels within the same rectangle. Do not invent objects or add bubbles. Return one square image at the original framing, keeping every rectangle and grey gutter in exactly the same position."

type webSettings struct {
	Provider string
	Afang    bool
}

func webFolder() string   { return filepath.Join(os.Getenv("LOCALAPPDATA"), "OCR-Viewer") }
func afangFolder() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "GeminiPhotoshopBridge") }

func loadWebSettings() webSettings {
	var opts webSettings
	if raw, err := os.ReadFile(filepath.Join(webFolder(), "gemini.json")); err == nil && json.Unmarshal(raw, &opts) == nil && (opts.Provider == "gemini" || opts.Provider == "gemini-api") {
		return opts
	}
	opts = webSettings{Provider: "gemini-api"}
	if _, err := os.Stat(filepath.Join(afangFolder(), "config.json")); err == nil {
		opts.Afang = true
		if source, readErr := os.ReadFile(filepath.Join(afangFolder(), "web-source")); readErr == nil && strings.TrimSpace(string(source)) == "gemini" {
			opts.Provider = "gemini"
		}
	}
	return opts
}

func (settings webSettings) save() error {
	if err := os.MkdirAll(webFolder(), 0o700); err != nil {
		return fmt.Errorf("tạo thư mục cài đặt: %w", err)
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("mã hóa cài đặt Gemini: %w", err)
	}
	return writeAtomic(filepath.Join(webFolder(), "gemini.json"), data)
}

type sendSheet func(context.Context, []byte, string) ([]byte, error)

type webJob struct {
	source *image.NRGBA
	origin image.Point
	parts  []cleanup
}

// Freeze the selection and page pixels together before the worker starts.
func (v *sheet) webJob(pageMode bool) (*webJob, error) {
	var parts []cleanup
	var crop image.Rectangle
	if pageMode {
		done := make(map[string]image.Rectangle, len(v.edits))
		for _, change := range v.edits {
			done[change.name] = change.pixels.Rect
		}
		for i, b := range v.boxes {
			if done["Gemini "+b.id] == b.rect {
				continue
			}
			class, err := v.classify(i)
			if err != nil {
				return nil, fmt.Errorf("phân loại vùng %s: %w", b.id, err)
			}
			if class.Kind != regionComplex && class.Kind != regionMixed {
				continue
			}
			mask, err := letterMask(v.pic.img, b.rect, class)
			if err != nil {
				return nil, fmt.Errorf("tách chữ vùng %s: %w", b.id, err)
			}
			// A neighboring plain box must remain untouched even when boxes overlap.
			for k, other := range v.boxes {
				if k == i || !b.rect.Overlaps(other.rect) {
					continue
				}
				neighbor, classifyErr := v.classify(k)
				if classifyErr != nil || neighbor.Kind != regionComplex || done["Gemini "+other.id] == other.rect {
					draw.Draw(mask, other.rect, image.Transparent, image.Point{}, draw.Src)
				}
			}
			if bytes.IndexByte(mask.Pix, 255) < 0 {
				continue
			}
			crop = crop.Union(b.rect.Inset(-40).Intersect(v.pic.img.Bounds()))
			if !imageproc.ValidSize(crop.Dx(), crop.Dy()) {
				return nil, errors.New("vùng ghép vượt giới hạn 16.777.216 pixel hoặc 32.768 px mỗi chiều của Afang. Hãy gửi từng vùng")
			}
			parts = append(parts, cleanup{id: b.id, mask: mask})
		}
		if len(parts) == 0 {
			return nil, nil
		}
	} else {
		one, err := v.cleanupSelection()
		if err != nil {
			return nil, err
		}
		crop = one.crop
		parts = []cleanup{*one}
	}
	return &webJob{source: imageNRGBA(v.pic.img.SubImage(crop)), origin: crop.Min, parts: parts}, nil
}

// Match Photoshop Clear Text: only the rendered square leaves the machine.
// Restore using the same immutable layout and mask that produced the upload.
func (j *webJob) clearWeb(ctx context.Context, send sendSheet) ([]patch, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	local := image.NewAlpha(j.source.Bounds())
	for _, part := range j.parts {
		draw.Draw(local, part.mask.Rect.Sub(j.origin), part.mask, part.mask.Rect.Min, draw.Over)
	}
	layout, err := imageproc.ClearSheet(local.Pix, local.Rect.Dx(), local.Rect.Dy())
	if err != nil {
		return nil, fmt.Errorf("tạo bố cục xóa chữ: %w", err)
	}
	var buf bytes.Buffer
	if err = png.Encode(&buf, layout.Render(j.source)); err != nil {
		return nil, fmt.Errorf("mã hóa ảnh ghép: %w", err)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var nonce [32]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return nil, fmt.Errorf("tạo mã lượt: %w", err)
	}
	marker := fmt.Sprintf("[Clear text %x] (%x-%x-%x-%x-%x)", nonce[:16], nonce[16:20], nonce[20:22], nonce[22:24], nonce[24:26], nonce[26:])
	data, err := send(ctx, buf.Bytes(), marker)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if len(data) == 0 || len(data) > imageproc.MaxFile {
		return nil, errors.New("ảnh Gemini trống hoặc quá lớn")
	}
	result, kind, err := imageproc.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("đọc ảnh Gemini: %w", err)
	}
	if kind != "png" && kind != "jpeg" && kind != "webp" {
		return nil, errors.New("định dạng ảnh Gemini không được hỗ trợ")
	}
	cleaned, err := layout.Restore(result, local.Pix)
	if err != nil {
		return nil, fmt.Errorf("khôi phục vùng chữ: %w", err)
	}
	changes := make([]patch, 0, len(j.parts))
	for _, part := range j.parts {
		changes = append(changes, maskedPatch("Gemini "+part.id, cleaned, part.mask.Rect.Min.Sub(j.origin), part.mask))
	}
	return changes, nil
}

type webImage struct {
	Key           string
	Width, Height int
}
type webTurn struct {
	Role, Text, Error string
	UserIndex         int
	Images            []webImage
}

// Never apply a result belonging to another request, even in the same chat.
func replyImage(raw json.RawMessage, marker string) (webImage, error) {
	if len(raw) == 0 {
		return webImage{}, nil
	}
	var turns []webTurn
	if err := json.Unmarshal(raw, &turns); err != nil {
		return webImage{}, fmt.Errorf("đọc lượt trả lời: %w", err)
	}
	index := -1
	var result webImage
	for _, turn := range turns {
		if turn.Role == "user" {
			if strings.HasPrefix(strings.TrimSpace(turn.Text), marker) {
				index = turn.UserIndex
			} else if index >= 0 {
				return webImage{}, errors.New("cuộc trò chuyện đã có yêu cầu khác")
			}
			continue
		}
		if index < 0 || turn.Role != "assistant" || turn.UserIndex != index {
			continue
		}
		if turn.Error != "" {
			return webImage{}, errors.New("lượt xóa chữ gặp lỗi. Kiểm tra phiên và hạn mức Gemini trong Chrome")
		}
		if n := len(turn.Images); n > 0 {
			result = turn.Images[n-1]
		}
	}
	return result, nil
}
