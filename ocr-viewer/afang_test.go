package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pngBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAfangPageSheet(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 700, 500))
	draw.Draw(img, img.Rect, image.White, image.Point{}, draw.Src)
	boxes := []region{
		{id: "1", rect: image.Rect(420, 300, 470, 345)},
		{id: "2", rect: image.Rect(260, 210, 310, 255)},
		{id: "3", rect: image.Rect(80, 90, 130, 135)},
	}
	draw.Draw(img, boxes[1].rect.Inset(6), image.Black, image.Point{}, draw.Src)
	for _, r := range []region{boxes[0], boxes[2]} {
		b := r.rect.Inset(-8)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := color.NRGBA{R: 255, G: byte(160 * ((x + y) % 2)), A: 255}
				if r.id == "3" {
					c.R, c.B = 0, 255
				}
				img.SetNRGBA(x, y, c)
			}
		}
	}
	v := &sheet{page: &page{boxes: boxes}, pic: &picture{img: img}, classes: make(map[int]regionClass)}
	job, err := v.webJob(true)
	if err != nil || job == nil || len(job.parts) != 2 || job.origin.X == 0 || job.origin.Y == 0 {
		t.Fatal("selection", err)
	}
	if job.parts[0].id != "1" || job.parts[1].id != "3" {
		t.Fatal("plain box sent")
	}
	job.parts[0].mask.SetAlpha(438, 315, color.Alpha{})
	calls := 0
	send := func(_ context.Context, data []byte, marker string) ([]byte, error) {
		calls++
		if !strings.HasPrefix(marker, "[Clear text ") || !strings.HasSuffix(marker, ")") {
			t.Fatal("missing job marker")
		}
		square, e := png.Decode(bytes.NewReader(data))
		if e != nil || square.Bounds().Size() != image.Pt(2048, 2048) {
			t.Fatal("expected one 2048px sheet", e)
		}
		out := imageNRGBA(square)
		for i := 0; i < len(out.Pix); i += 4 {
			if out.Pix[i] > out.Pix[i+2] {
				out.Pix[i], out.Pix[i+1], out.Pix[i+2] = 20, 180, 30
			} else if out.Pix[i] < out.Pix[i+2] {
				out.Pix[i], out.Pix[i+1], out.Pix[i+2] = 230, 190, 10
			}
		}
		return pngBytes(t, out), nil
	}
	changes, err := job.clearWeb(t.Context(), send)
	if err != nil || calls != 1 || len(changes) != 2 {
		t.Fatal("sheet restore", err, calls, len(changes))
	}
	if changes[0].name != "Gemini 1" || changes[1].name != "Gemini 3" {
		t.Fatal("wrong layer ownership")
	}
	result := imageNRGBA(img)
	for _, change := range changes {
		change.apply(result)
	}
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			want := img.NRGBAAt(x, y)
			if job.parts[0].mask.AlphaAt(x, y).A != 0 {
				want = color.NRGBA{R: 20, G: 180, B: 30, A: 255}
			}
			if job.parts[1].mask.AlphaAt(x, y).A != 0 {
				want = color.NRGBA{R: 230, G: 190, B: 10, A: 255}
			}
			if got := result.NRGBAAt(x, y); got != want {
				t.Fatalf("pixel %d,%d = %v want %v", x, y, got, want)
			}
		}
	}
	v.edits = changes
	if next, e := v.webJob(true); e != nil || next != nil {
		t.Fatal("resent cleaned boxes", e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, e := job.clearWeb(ctx, send); !errors.Is(e, context.Canceled) || len(got) != 0 || calls != 1 {
		t.Fatal("canceled job sent or applied")
	}
}

func TestAfangRejectsWrongResults(t *testing.T) {
	r := image.Rect(15, 12, 57, 45)
	m := image.NewAlpha(r)
	draw.Draw(m, r, image.Opaque, image.Point{}, draw.Src)
	j := webJob{source: image.NewNRGBA(image.Rect(0, 0, 80, 80)), parts: []cleanup{{id: "1", mask: m}}}
	for _, bad := range [][]byte{[]byte("invalid"), pngBytes(t, image.NewNRGBA(image.Rect(0, 0, 80, 55)))} {
		got, err := j.clearWeb(t.Context(), func(_ context.Context, _ []byte, _ string) ([]byte, error) { return bad, nil })
		if err == nil || len(got) != 0 {
			t.Fatal("accepted invalid response")
		}
	}
	raw := json.RawMessage(`[{"role":"user","text":"old","userIndex":1},{"role":"assistant","userIndex":1,"images":[{"key":"old"}]},{"role":"user","text":"current [sheet-v1]","userIndex":2},{"role":"assistant","userIndex":1,"images":[{"key":"wrong"}]},{"role":"assistant","userIndex":2,"images":[{"key":"correct"}]}]`)
	if im, err := replyImage(raw, "current"); err != nil || im.Key != "correct" {
		t.Fatal("wrong response", err, im)
	}
	if im, err := replyImage(raw, "missing"); err != nil || im.Key != "" {
		t.Fatal("accepted unmarked response")
	}
	if _, err := replyImage(raw, "old"); err == nil {
		t.Fatal("another request replaced this one")
	}
}

func TestAfangSettings(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if got := loadWebSettings(); got != (webSettings{Provider: "gemini-api"}) {
		t.Fatal(got)
	}
	if err := os.MkdirAll(afangFolder(), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"config.json": "{}", "web-source": "gemini"} {
		if err := os.WriteFile(filepath.Join(afangFolder(), name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := loadWebSettings(); !got.Afang || got.Provider != "gemini" {
		t.Fatal(got)
	}
	opts := webSettings{Provider: "gemini-api"}
	if err := opts.save(); err != nil {
		t.Fatal(err)
	}
	if got := loadWebSettings(); got != opts {
		t.Fatal("lost profile selection", got)
	}
}
