package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	white       = s.Hex("#ffffff")
	ink         = s.Hex("#ebebeb")
	muted       = s.Hex("#bdbdbd")
	line        = s.Hex("#191919")
	panel       = s.Hex("#323232")
	bar         = s.Hex("#272727")
	paper       = s.Hex("#222222")
	field       = s.Hex("#414141")
	hover       = s.Hex("#505050")
	blue        = s.Hex("#86c7ff")
	lightBlue   = s.Hex("#304962")
	accent      = s.Hex("#1267c4")
	accentHover = s.Hex("#1473e6")
	orange      = s.Hex("#ffb273")
	frameBlue   = s.Hex("#166ac9")
	frameOrange = s.Hex("#be4b0a")
	titleStyle  = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(ink))
	small       = s.Of(s.FontSize(12), s.TextColor(muted))
	rail        = s.Of(s.Height(34), s.Padding(0, 10), s.Gap(7), s.Background(bar), s.BorderColor(line), s.BorderWidth(0, 0, 1, 0), s.NoShrink(true))
	control     = s.Of(s.Padding(5, 8), s.Height(28), s.Radius(3), s.Gap(6), s.FontSize(13), s.BorderWidth(0), s.Background(panel), s.TextColor(ink), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(hover), s.TextColor(white)), s.Pressed(s.Background(line), s.TextColor(white)),
		s.Disabled(s.Background(panel), s.TextColor(muted), s.Cursor(s.CursorNotAllowed)))
	secondary = s.Of(control, s.Background(field), s.BorderColor(line), s.BorderWidth(1),
		s.Hover(s.Background(accentHover), s.TextColor(white)), s.Pressed(s.Background(accent)))
	solid = s.Of(control, s.Background(accent), s.TextColor(white), s.FontWeight(s.Semibold),
		s.Hover(s.Background(accentHover), s.TextColor(white)), s.Pressed(s.Background(s.Hex("#0956a5")), s.TextColor(white)))
)

func symbol(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var (
	moveIcon       = symbol("M12 2V22M2 12H22M9 5L12 2L15 5M9 19L12 22L15 19M5 9L2 12L5 15M19 9L22 12L19 15")
	searchIcon     = symbol("M17 10A7 7 0 1 1 3 10A7 7 0 1 1 17 10ZM15 15L21 21")
	typeIcon       = symbol("M4 7V4H20V7M12 4V20M8 20H16")
	layersIcon     = symbol("M2 8L12 3L22 8L12 13ZM2 12L12 17L22 12M2 16L12 21L22 16")
	saveIcon       = symbol("M4 3H16L21 8V21H3V3ZM8 3V9H15V3M7 21V14H17V21")
	importIcon     = symbol("M12 3V15M7 10L12 15L17 10M4 15V20H20V15")
	sparkIcon      = symbol("M10 4Q11 13 19 14Q11 15 10 22Q9 15 2 14Q9 13 10 4ZM19 2V8M16 5H22")
	leftPanelIcon  = symbol("M3 4H21V20H3ZM9 4V20")
	rightPanelIcon = symbol("M3 4H21V20H3ZM15 4V20")
	pencilIcon     = symbol("M4 16L16 4Q18 2 20 4Q22 6 20 8L8 20L3 21ZM14 6L18 10")
	scan           = symbol("M8 3H5Q3 3 3 5V8 M16 3H19Q21 3 21 5V8 M3 16V19Q3 21 5 21H8 M16 21H19Q21 21 21 19V16 M7 8H17M12 8V16M10 16H14")
	folderIcon     = symbol("M3 18V6Q3 4 5 4H10L12 7H19Q21 7 21 9V10M3 18L5 11H22L20 19Q20 20 18 20H5Q3 20 3 18Z")
	fileIcon       = symbol("M13 3H6Q4 3 4 5V19Q4 21 6 21H18Q20 21 20 19V10L13 3V10H20M8 14H16M8 17H14")
	reloadIcon     = symbol("M20 10A8 8 0 1 0 19 16M20 4V10H14")
	prevIcon       = symbol("M15 6L9 12L15 18")
	nextIcon       = symbol("M9 6L15 12L9 18")
	plusIcon       = symbol("M5 12H19M12 5V19")
	minusIcon      = symbol("M5 12H19")
	fitIcon        = symbol("M8 4H4V8M16 4H20V8M4 16V20H8M16 20H20V16M8 9H16V15H8Z")
	widthIcon      = symbol("M3 4V20M21 4V20M6 12H18M9 9L6 12L9 15M15 9L18 12L15 15")
	boxIcon        = symbol("M4 8V4H8M16 4H20V8M4 16V20H8M16 20H20V16M8 8H16V16H8Z")
	copyIcon       = symbol("M9 8H18Q20 8 20 10V19Q20 21 18 21H9Q7 21 7 19V10Q7 8 9 8ZM15 5V3H4V16")
	closeIcon      = symbol("M6 6L18 18M6 18L18 6")
	photoIcon      = symbol("M5 4H19Q21 4 21 6V18Q21 20 19 20H5Q3 20 3 18V6Q3 4 5 4ZM3 17L9 11L14 16L17 13L21 17M16 8A1 1 0 1 1 14 8A1 1 0 1 1 16 8")
	orderIcon      = symbol("M8 6H21M8 12H21M8 18H21M3 6H4M3 12H4M3 18H4")
	eyeIcon        = symbol("M2 12Q12 -2 22 12Q12 26 2 12ZM15 12A3 3 0 1 1 9 12A3 3 0 1 1 15 12")
	eyeOffIcon     = symbol("M3 3L21 21M9 6Q16 4 22 12L19 15M15 18Q8 20 2 12L5 9")
	downIcon       = symbol("M6 9L12 15L18 9")
	undoIcon       = symbol("M4 11L10 5M4 11L10 17M4 11H15Q21 11 21 16V19")
)

func icon(pic *ui.SVG, size float32) {
	ui.Icon(pic).Style(s.Width(s.Px(size)), s.Height(s.Px(size)))
}

func action(pic *ui.SVG, label string, click func()) ui.Element {
	return ui.Button("").Label(label).Tooltip(label).Style(control, s.Padding(4), s.Width(28)).OnClick(click).Children(func() { icon(pic, 17) })
}

func separator() {
	ui.Box().Style(s.Width(1), s.Height(18), s.Background(line), s.Margin(0, 6))
}

func count(n int) {
	ui.Textf("%d", n).Style(small, s.Padding(1, 5), s.Background(field), s.Radius(2))
}
