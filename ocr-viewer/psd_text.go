package main

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"math"
	"strings"
	"unicode/utf16"
)

// TySh is a versioned Photoshop ActionDescriptor followed by an unwarped
// transform. Its text engine counts UTF-16 code units, including the final CR.
type psDescriptor []byte

func (d *psDescriptor) word(n int) {
	//nolint:gosec // Only bounded section sizes, indices and descriptor constants.
	*d = binary.BigEndian.AppendUint32(*d, uint32(n))
}

func (d *psDescriptor) key(k string) {
	if len(k) == 4 && k != "warp" {
		d.word(0)
	} else {
		d.word(len(k))
	}
	*d = append(*d, k...)
}

func (d *psDescriptor) header(class string, count int) {
	d.word(16)
	d.word(1)
	*d = append(*d, 0, 0)
	d.key(class)
	d.word(count)
}

func (d *psDescriptor) enum(key, kind, value string) {
	d.key(key)
	*d = append(*d, "enum"...)
	d.key(kind)
	d.key(value)
}

func psUnicode(s string) []byte {
	out := make([]byte, 0, len(s)*2)
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.BigEndian.AppendUint16(out, u)
	}
	return out
}

// EngineData uses PostScript string escaping on bytes, even inside UTF-16 pairs.
func engineString(s string) string {
	b := []byte{'(', 0xfe, 0xff}
	for _, c := range psUnicode(s) {
		if c == '(' || c == ')' || c == '\\' {
			b = append(b, '\\')
		}
		b = append(b, c)
	}
	return string(append(b, ')'))
}

func engineColor(s string) (string, error) {
	if s == "" {
		s = "#000000"
	}
	if len(s) != 7 || s[0] != '#' {
		return "", errors.New("màu chữ PSD cần dạng #RRGGBB")
	}
	rgb, err := hex.DecodeString(s[1:])
	if err != nil {
		return "", fmt.Errorf("màu chữ PSD: %w", err)
	}
	return fmt.Sprintf("[ 1.0 %.6f %.6f %.6f ]", float64(rgb[0])/255, float64(rgb[1])/255, float64(rgb[2])/255), nil
}

// Txt2 holds one model and one point frame per TySh, in TextIndex order.
// Without it Photoshop imports the layer as legacy text (oldTextAge=ate1).
type psTextBlock struct {
	fonts  []string
	models []byte
	count  int
}

func (b *psTextBlock) fontIndex(name string) int {
	if b.fonts == nil {
		b.fonts = []string{"AdobeInvisFont", "MyriadPro-Regular"}
	}
	for i, font := range b.fonts {
		if font == name {
			return i
		}
	}
	b.fonts = append(b.fonts, name)
	return len(b.fonts) - 1
}

func (b *psTextBlock) encode() string {
	if b.count == 0 {
		return ""
	}
	var fonts, separators strings.Builder
	for _, font := range b.fonts {
		fonts.WriteString(" << /0 << /99 /CoolTypeFont /0 << /0 " + engineString(font) + " /2 0 >> >> >>")
	}
	for i, r := range []rune{' ', '\r', '\t', '\u2029', '\x03', '\u3000', '\u00ad'} {
		separators.WriteString(" << /0 " + engineString(string(r)) + " /1 " + engineString("1605513"[i:i+1]) + " >>")
	}
	const frame = " << /0 << /2 << /6 [ -1.0 -1.0 ] /11 << /4 -1 /18 -1.0 /22 .025 >> >> >> >>"
	normal := engineString("Normal RGB")
	// Photoshop 27.0 writes format 13, Adobe Text Engine 7.9.
	version := "<< /0 7 /1 9 /2 0 /3 " + engineString("Photoshop") + " >>"
	return " /98 << /0 13 >> /0 << /1 << /0 [" + fonts.String() + " ] >>" +
		" /5 << /0 [ << /0 << /0 " + normal + " /6 << /0 1 /1 12.0 >> >> >> ] /1 [ << /0 0 >> ] >>" +
		" /6 << /0 [ << /0 << /0 " + normal + " /5 << /0 0 >> >> >> ] /1 [ << /0 0 >> ] >>" +
		" /8 << /0 [" + strings.Repeat(frame, b.count) + " ] >> >> /1 << /4 " + version +
		" /0 << /0 << /0 3 /1 [" + separators.String() + " ] >> /1 0 /2 0 /3 .583 /4 .333 /5 .583 /6 .333 /7 .7 /8 true /15 << /0 " + engineString("") + " >> /16 true /17 0 >>" +
		" /5 [ << /0 0 /1 " + version + " /2 (00001001001111001100011100011101100000010000110000000) /3 (01110) /4 [ ] >> ] /1 [" + string(b.models) + " ] >>"
}

func (b *psTextBlock) typeEngine(t *typeItem, content string, aa int) (string, error) {
	fill, err := engineColor(t.Color)
	if err != nil {
		return "", err
	}
	stroke, err := engineColor(t.StrokeColor)
	if err != nil {
		return "", err
	}
	// TPL stores Photoshop's PostScript name. Some local name tables use spaces instead.
	font := t.Preset.Font
	if font == "" {
		font = t.ResolvedFont
	}
	sx, sy := t.Preset.ScaleX, t.Preset.ScaleY
	if sx == 0 {
		sx = 100
	}
	if sy == 0 {
		sy = 100
	}
	if strings.TrimSpace(font) == "" || len(font) > 512 || strings.ContainsAny(font, "\r\n\x00") || sx < 10 || sx > 500 || sy < 10 || sy > 500 ||
		t.Preset.Tracking < -500 || t.Preset.Tracking > 2000 || t.Leading > 8192 {
		return "", errors.New("thông số font PSD không hợp lệ")
	}
	just := map[string]int{"left": 0, "right": 1, "center": 2}[t.Align]
	props := fmt.Sprintf("<< /Justification %d /AutoHyphenate false /WordSpacing [ .8 1.0 1.33 ] /LetterSpacing [ 0.0 0.0 0.0 ] /GlyphSpacing [ 1.0 1.0 1.0 ] /AutoLeading 1.2 >>", just)
	para := "<< /ParagraphSheet << /DefaultStyleSheet 0 /Properties " + props + " >> /Adjustments << /Axis [ 1.0 0.0 1.0 ] /XY [ 0.0 0.0 ] >> >> "
	lengths := make([]string, len(t.Lines))
	value := engineString(content + "\r")
	units := len(psUnicode(content))/2 + 1
	outline := 128 * float64(t.Stroke) / t.SizePX
	empty := engineString("")
	b.models = append(b.models, " << /0 << /0 "+value+" /5 << /0 ["...)
	for i, line := range t.Lines {
		lengths[i] = fmt.Sprint(len(psUnicode(line))/2 + 1)
		b.models = fmt.Appendf(b.models, " << /0 << /0 << /0 %s /5 << /0 %d /9 false /33 0 >> /6 0 >> >> /1 %s >>", empty, just, lengths[i])
	}
	underline := 0
	if t.Underline {
		underline = 1
	}
	b.models = fmt.Appendf(b.models, " ] >> /6 << /0 [ << /0 << /0 << /0 %s /5 0 /6 << /0 %d /1 %.5f /2 %t /3 %t /4 false /5 %d.0 /6 %.6f /7 %.6f /8 %.0f /11 0 /16 %d /18 false /20 false"+
		" /53 << /99 /SimplePaint /0 << /0 1 /1 %s >> >> /54 << /99 /SimplePaint /0 << /0 1 /1 %s >> >> /56 true /57 %t /58 false /63 %.5f >> >> >> /1 %d >> ] >>",
		empty, b.fontIndex(font), t.SizePX, t.Preset.Bold, t.Preset.Italic, t.Leading, sx/100, sy/100, t.Preset.Tracking, underline, fill, stroke, t.Stroke > 0, outline, units)
	if aa != 3 {
		b.models = fmt.Appendf(b.models, " /10 << /0 %d /2 true >>", aa)
	}
	b.models = fmt.Appendf(b.models, " >> /1 << /0 [ << /0 %d >> ] >> >>", b.count)
	b.count++
	style := fmt.Sprintf(`<< /Font 1 /FontSize %.5f /FauxBold %t /FauxItalic %t /Underline %t /AutoLeading false /Leading %d.0
/HorizontalScale %.6f /VerticalScale %.6f /Tracking %.3f /AutoKerning false /Kerning 0 /Ligatures false
/FillColor << /Type 1 /Values %s >> /FillFlag true /StrokeColor << /Type 1 /Values %s >> /StrokeFlag %t /FillFirst false /OutlineWidth %.5f >>`,
		t.SizePX, t.Preset.Bold, t.Preset.Italic, t.Underline, t.Leading, sx/100, sy/100, t.Preset.Tracking, fill, stroke, t.Stroke > 0, outline)
	resources := fmt.Sprintf(`<< /KinsokuSet [ ] /MojiKumiSet [ ] /TheNormalStyleSheet 0 /TheNormalParagraphSheet 0
/ParagraphSheetSet [ << /Name %s /DefaultStyleSheet 0 /Properties %s >> ]
/StyleSheetSet [ << /Name %s /StyleSheetData %s >> ]
/FontSet [ << /Name %s /Script 0 /FontType 0 /Synthetic 0 >> << /Name %s /Script 0 /FontType 0 /Synthetic 0 >> ]
/SuperscriptSize .583 /SuperscriptPosition .333 /SubscriptSize .583 /SubscriptPosition .333 /SmallCapSize .7 >>`,
		engineString("Normal RGB"), props, engineString("Normal RGB"), style, engineString("AdobeInvisFont"), engineString(font))
	return fmt.Sprintf(`

<< /EngineDict <<
/Editor << /Text %s >>
/ParagraphRun << /DefaultRunData %s /RunArray [ %s] /RunLengthArray [ %s ] /IsJoinable 1 >>
/StyleRun << /DefaultRunData << /StyleSheet << /StyleSheetData << >> >> >> /RunArray [ << /StyleSheet << /StyleSheetData %s >> >> ] /RunLengthArray [ %d ] /IsJoinable 2 >>
/GridInfo << /GridIsOn false /ShowGrid false /GridSize 18.0 /GridLeading 22.0 >>
/AntiAlias %d /UseFractionalGlyphWidths true
/Rendered << /Version 1 /Shapes << /WritingDirection 0 /Children [
<< /ShapeType 0 /Procession 0 /Lines << /WritingDirection 0 /Children [ ] >>
/Cookie << /Photoshop << /ShapeType 0 /PointBase [ 0.0 0.0 ] /Base << /ShapeType 0 /TransformPoint0 [ 1.0 0.0 ] /TransformPoint1 [ 0.0 1.0 ] /TransformPoint2 [ 0.0 0.0 ] >> >> >> >>
] >> >> >>
/ResourceDict %s
/DocumentResources %s >>
`, value, para, strings.Repeat(para, len(t.Lines)), strings.Join(lengths, " "), style, units, aa, resources, resources), nil
}

func (b *psTextBlock) typeToolData(t *typeItem, r image.Rectangle) ([]byte, error) {
	if len(t.Lines) == 0 || len(t.Lines) > 32 || len(t.Text) > 12000 || t.SizePX <= 0 || len(t.LineBoxes) == 0 || len(t.LineBoxes[0]) != 4 {
		return nil, errors.New("dữ liệu lớp chữ PSD không hợp lệ")
	}
	content := strings.Join(t.Lines, "\r")
	if len(content) > 12000 || strings.ContainsAny(content, "\x00\n") || strings.Count(content, "\r") != len(t.Lines)-1 {
		return nil, errors.New("ngắt dòng PSD không hợp lệ")
	}
	aa, ok := map[string]int{"none": 0, "crisp": 1, "strong": 2, "smooth": 3, "sharp": 4}[t.Preset.Antialias]
	if !ok {
		aa = 3
	}
	x := float64(r.Min.X+r.Max.X) / 2
	if t.Align == "left" {
		x = float64(r.Min.X + 2 + t.Stroke)
	}
	if t.Align == "right" {
		x = float64(r.Max.X - 2 - t.Stroke)
	}
	// Older layouts predate the baseline field. Approximate it from the first ink band.
	y := t.LineBoxes[0][3] - t.Stroke
	if t.Baseline != nil {
		y = *t.Baseline
	}
	if y < r.Min.Y-1024 || y > r.Max.Y+1024 {
		return nil, errors.New("đường cơ sở chữ PSD ngoài vùng")
	}
	index := b.count
	engine, err := b.typeEngine(t, content, aa)
	if err != nil {
		return nil, fmt.Errorf("lớp chữ %s: %w", t.ID, err)
	}
	d := psDescriptor{0, 1}
	for _, v := range []float64{1, 0, 0, 1, x, float64(y)} {
		d = binary.BigEndian.AppendUint64(d, math.Float64bits(v))
	}
	d = append(d, 0, 50)
	d.header("TxLr", 6)
	d.key("Txt ")
	d = append(d, "TEXT"...)
	raw := psUnicode(content + "\x00")
	d.word(len(raw) / 2)
	d = append(d, raw...)
	d.enum("textGridding", "textGridding", "None")
	d.enum("Ornt", "Ornt", "Hrzn")
	d.enum("AntA", "Annt", []string{"Anno", "AnCr", "AnSt", "AnSm", "antiAliasSharp"}[aa])
	d.key("TextIndex")
	d = append(d, "long"...)
	d.word(index)
	d.key("EngineData")
	d = append(d, "tdta"...)
	d.word(len(engine))
	d = append(d, engine...)
	d = append(d, 0, 1)
	d.header("warp", 5)
	d.enum("warpStyle", "warpStyle", "warpNone")
	for _, k := range []string{"warpValue", "warpPerspective", "warpPerspectiveOther"} {
		d.key(k)
		d = append(d, "doub"...) //nolint:misspell // Photoshop descriptor OSType for a double.
		d = append(d, make([]byte, 8)...)
	}
	d.enum("warpRotate", "Ornt", "Hrzn")
	return append(d, make([]byte, 16)...), nil
}
