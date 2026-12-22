package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/image/font/sfnt"
)

type localFont struct {
	path                                     string
	index                                    int
	name, family, style, altFamily, altStyle string
}

type fontLibrary struct {
	fonts  []localFont
	byName map[string]int
}

func systemFontDirs() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"), filepath.Join(os.Getenv("WINDIR"), "Fonts")}
	case "darwin":
		return []string{filepath.Join(os.Getenv("HOME"), "Library", "Fonts"), "/Library/Fonts", "/System/Library/Fonts"}
	default:
		return []string{filepath.Join(os.Getenv("HOME"), ".local", "share", "fonts"), "/usr/local/share/fonts", "/usr/share/fonts"}
	}
}

func indexFont(path string) ([]localFont, error) {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("mở font: %w", err)
	}
	var out []localFont
	coll, parseErr := sfnt.ParseCollectionReaderAt(f)
	if parseErr == nil {
		var buf sfnt.Buffer
		for i := 0; i < min(coll.NumFonts(), 256); i++ {
			face, e := coll.Font(i)
			if e != nil {
				continue
			}
			name, getErr := face.Name(&buf, sfnt.NameIDPostScript)
			if getErr != nil || name == "" {
				continue
			}
			family, familyErr := face.Name(&buf, sfnt.NameIDFamily)
			if familyErr != nil {
				family = name
			}
			style, styleErr := face.Name(&buf, sfnt.NameIDSubfamily)
			if styleErr != nil {
				style = ""
			}
			altFamily, fe := face.Name(&buf, sfnt.NameIDTypographicFamily)
			if fe != nil {
				altFamily = family
			}
			altStyle, se := face.Name(&buf, sfnt.NameIDTypographicSubfamily)
			if se != nil {
				altStyle = style
			}
			out = append(out, localFont{path, i, name, family, style, altFamily, altStyle})
		}
	}
	if err = errors.Join(parseErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc font: %w", err)
	}
	return out, nil
}

// Broken, protected or unsupported fonts must not hide the rest of the library.
func listFonts(ctx context.Context, dirs []string) (*fontLibrary, error) {
	chosen := make(map[string]localFont)
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, walkErr error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if walkErr != nil || d.IsDir() || !d.Type().IsRegular() {
				return nil //nolint:nilerr // Skip inaccessible font directories and non-files.
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".otf", ".ttf", ".ttc", ".otc":
				faces, faceErr := indexFont(path)
				if faceErr != nil {
					return nil //nolint:nilerr // One unsupported font must not stop the scan.
				}
				for _, face := range faces {
					other, ok := chosen[face.name]
					if !ok || (strings.Contains(other.path, "-restored-") && !strings.Contains(path, "-restored-")) {
						chosen[face.name] = face
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("lập danh sách font: %w", err)
		}
	}
	lib := &fontLibrary{byName: make(map[string]int)}
	for _, face := range chosen {
		lib.fonts = append(lib.fonts, face)
	}
	slices.SortFunc(lib.fonts, func(a, b localFont) int { return strings.Compare(a.name, b.name) })
	for i, face := range lib.fonts {
		lib.byName[face.name] = i
	}
	return lib, nil
}

func fontKey(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			return unicode.ToLower(c)
		}
		return -1
	}, s)
}

func (lib *fontLibrary) lookup(p fontPreset) (localFont, bool) {
	if i, ok := lib.byName[p.Font]; ok {
		return lib.fonts[i], true
	}
	key := fontKey(p.Font)
	for _, f := range lib.fonts {
		match := strings.EqualFold(f.family, p.Family) && strings.EqualFold(f.style, p.Style)
		alt := strings.EqualFold(f.altFamily, p.Family) && strings.EqualFold(f.altStyle, p.Style)
		if (match || alt) && fontKey(f.name) == key {
			return f, true
		}
	}
	return localFont{}, false
}

func (f localFont) preset() fontPreset {
	return fontPreset{ID: 1, Name: f.family + " " + f.style, Font: f.name, Family: f.family, Style: f.style, ScaleX: 100, ScaleY: 100, Antialias: "smooth", AutoLeading: 1.2}
}

func faceStyle(style string) (bold, italic bool) {
	key := fontKey(style)
	return strings.Contains(key, "bold") || strings.Contains(key, "black") || strings.Contains(key, "heavy"), strings.Contains(key, "italic") || strings.Contains(key, "oblique")
}

func (p fontPreset) emphasis() (bold, italic bool) {
	b, i := faceStyle(p.Style)
	return b || p.Bold, i || p.Italic
}

// Match by typographic family, never by a shared prefix of unrelated names.
func (lib *fontLibrary) styleFace(p *fontPreset, bold, italic bool) error {
	base, ok := lib.lookup(*p)
	if !ok {
		return fmt.Errorf("chưa cài %s", p.Font)
	}
	family := fontKey(base.altFamily)
	best, score := base, -1
	for _, face := range lib.fonts {
		if face.name != base.name && (family == "" || fontKey(face.altFamily) != family) {
			continue
		}
		b, i := faceStyle(face.altStyle)
		if (b && !bold) || (i && !italic) {
			continue
		}
		n := 0
		if b == bold {
			n += 8
		}
		if i == italic {
			n += 4
		}
		if face.name == base.name {
			n += 2
		}
		switch fontKey(face.altStyle) {
		case "regular", "bold", "italic", "bolditalic", "oblique", "boldoblique":
			n++
		}
		if n > score {
			best, score = face, n
		}
	}
	if score < 0 {
		return fmt.Errorf("không có kiểu phù hợp của %s. Chọn font khác", base.family)
	}
	b, i := faceStyle(best.altStyle)
	p.Font, p.Family, p.Style = best.name, best.altFamily, best.altStyle
	p.Bold, p.Italic = bold && !b, italic && !i
	return nil
}
