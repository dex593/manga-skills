package main

import (
	"bytes"
	"image"
	"image/draw"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestBatchStrokePreservesTightLines(t *testing.T) {
	c, path := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	first := p.letters[0]
	it := &first.info
	it.Lines = []string{"one", "two", "three", "four", "five"}
	it.Text = strings.Join(it.Lines, " ")
	it.LineBoxes = nil
	it.Shape, it.Leading, it.Fixed = "ellipse", 11, true
	it.Color = "#000000"
	it.SizePT, it.SizePX = 22.5, 22.5
	it.Double, p.letters[1].info.Double = "pair", "pair"
	first.pixels = image.NewNRGBA(image.Rect(203, 38, 245, 95))
	it.Box = rectValues(first.pixels.Rect)
	for i := range it.Lines {
		line := image.Rect(205, 40+i*11, 243, 49+i*11)
		it.LineBoxes = append(it.LineBoxes, rectValues(line))
		draw.Draw(first.pixels, line, image.Black, image.Point{}, draw.Src)
	}
	at := slot{0, 0}
	if err := c.saveCaptions(captionChanges{at: &first, {0, 1}: &p.letters[1]}); err != nil {
		t.Fatal(err)
	}
	if err := c.saveCaptions(captionChanges{at: p.letters[0].moved(image.Pt(3, 4))}); err != nil {
		t.Fatal(err)
	}
	old := slices.Clone(p.letters)
	group := captionGroups(c.Pages, at, nil)[pageScope]
	for _, width := range []int{2, 1, 0, 2} {
		edits, err := refit(t.Context(), nil, c.Pages, at, editRequest{group: group, stroke: width, strokeColor: "#FFFFFF"})
		if err != nil || len(edits) != 2 {
			t.Fatal(width, err)
		}
		if err = c.saveCaptions(edits); err != nil {
			t.Fatal(err)
		}
		loaded, err := c.readTypeset(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, layer := range loaded[0] {
			before, now := old[i].info, layer.info
			if now.Stroke != width || now.Leading != before.Leading || now.Fixed != before.Fixed || now.SizePT != before.SizePT || now.Preset != before.Preset ||
				!slices.Equal(now.Lines, before.Lines) || !slices.Equal(now.Offset, before.Offset) || !slices.Equal(now.Source, before.Source) || !slices.Equal(now.Safe, before.Safe) || layer.pixels.Rect != old[i].pixels.Rect.Inset(-width) {
				t.Fatal("stroke changed layout", now)
			}
		}
		if width == 2 {
			img := loaded[0][0].pixels
			if gap, body := img.NRGBAAt(220, 53), img.NRGBAAt(220, 52); gap.R != 255 || gap.A != 255 || body.R != 0 || body.A != 255 {
				t.Fatal("missing outline or covered fill", gap, body)
			}
			img.Pix[3] = 255
			if loaded[0][0].info.checkInk(img) == nil {
				t.Fatal("paint outside declared lines accepted")
			}
		}
	}
}

func TestBatchStrokeRejectsRealCollision(t *testing.T) {
	c, path := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	at := slot{0, 0}
	// Three transparent pixels separate the fills. Two 2 px outlines collide.
	delta := p.letters[0].pixels.Rect.Min.Sub(p.letters[1].pixels.Rect.Min).Sub(image.Pt(41, 0))
	if err := c.saveCaptions(captionChanges{{0, 1}: p.letters[1].moved(delta)}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	group := captionGroups(c.Pages, at, nil)[pageScope]
	req := editRequest{group: group, stroke: 2, strokeColor: "#FFFFFF"}
	if edits, e := refit(t.Context(), nil, c.Pages, at, req); e == nil || !strings.Contains(e.Error(), "chạm chữ") || edits != nil {
		t.Fatal("accepted collision", e)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) || p.letters[0].info.Stroke != 0 {
		t.Fatal("partially saved", err)
	}
	req.stroke = 1
	if _, err = refit(t.Context(), nil, c.Pages, at, req); err != nil {
		t.Fatal("transparent overlap", err)
	}
}
