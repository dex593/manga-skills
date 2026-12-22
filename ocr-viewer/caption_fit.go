package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func squared(x float64) float64 { return x * x }

var wrapModes = []string{"", "balanced", "round", "tall", "wide", "ellipse", "diamond", "sine", "rect"}
var errCaptionFit = errors.New("chữ không vừa khoang hoặc đè lên chữ dịch khác. Giảm cỡ hoặc đổi cách bo")

// TextShapeR samples the desired width at the middle of each printed row.
// The profile guides word breaks only. The real safe contour stays binding.
func lineProfile(row, n int, t *typeItem) float64 {
	if n < 3 {
		return 1
	}
	y := math.Abs(2*(float64(row)+.5)/float64(n) - 1)
	arc := math.Cos(y * math.Pi / 2)
	switch t.Wrap {
	case "balanced":
		return .85 + .30*arc
	case "round":
		return max(.30, math.Pow(arc, .80))
	case "tall":
		return max(.46, math.Pow(arc, .50))
	case "wide":
		return max(.58, math.Pow(arc, .40))
	case "ellipse":
		return math.Pow(1-y*y, .30)
	case "diamond":
		return max(.15, math.Pow(1-y, .60))
	case "sine":
		return max(.15, math.Pow(arc, .60))
	case "rect":
		return 1
	}
	edge := .87
	if t.Shape == "ellipse" {
		aspect := float64(t.Safe[2]-t.Safe[0]) / float64(t.Safe[3]-t.Safe[1])
		edge = min(.78, max(.51, .43+.17*aspect))
	}
	return 1 - (1-edge)*squared(2*float64(row)/float64(n-1)-1)
}

func silhouette(t *typeItem, w, h float64) float64 {
	n := len(t.Lines)
	ratio := float64(t.Box[2]-t.Box[0]-4) / float64(t.Box[3]-t.Box[1]-4)
	aspect := w / h
	switch t.Wrap {
	case "wide":
		aspect = max(1.75, aspect)
	case "tall":
		aspect = min(.62, aspect)
	case "round":
		aspect = 1
	}
	score := 1.6 * squared(max(0, math.Abs(math.Log(aspect/ratio/.92))-.26))
	if n < 3 || t.Wrap == "rect" || (t.Wrap == "" && t.Shape == "rect") {
		return score
	}
	width := func(i int) float64 { return float64(t.LineBoxes[i][2] - t.LineBoxes[i][0]) }
	peak := 0
	for i := 1; i < n; i++ {
		if width(i) > width(peak) {
			peak = i
		}
	}
	unit := width(peak)
	// Penalize a pinched middle, abrupt shoulders and an edge wider than the body.
	for i := 1; i < n; i++ {
		delta := (width(i) - width(i-1)) / unit
		if i > peak {
			delta = -delta
		}
		score += 3*squared(min(0, delta)) + 1.8*squared(max(0, math.Abs(delta)-.38))
	}
	if peak == 0 || peak == n-1 {
		score += .32
	}
	return score + .8*squared(max(0, math.Abs(width(0)-width(n-1))/unit-.22))
}

func breakPenalty(last string) float64 {
	switch strings.ToLower(last) {
	case "của", "với", "và", "những", "các", "một", "từng", "để", "tại", "vì", "về", "rằng":
		return .48
	}
	if strings.ContainsAny(last, ",.!?;:…") {
		return -.13
	}
	return 0
}

type lineChoice struct {
	lines []string
	width float64
	score float64
}

// Fit all row counts. Reward a broad middle in an oval and discourage
// one-word tails, separated punctuation and a narrow waist.
func (f *inkFace) choices(ctx context.Context, t *typeItem, maxRows int) []lineChoice {
	words := strings.Fields(t.Text)
	count := len(words)
	locked := make([]bool, count+1)
	for _, keep := range t.Keep {
		seq := strings.Fields(keep)
		if len(seq) < 2 {
			continue
		}
		for start := 0; start+len(seq) <= count; start++ {
			if slices.Equal(words[start:start+len(seq)], seq) {
				for j := 1; j < len(seq); j++ {
					locked[start+j] = true
				}
			}
		}
	}
	space := (f.glyphs[' '].advance + 2*f.tracking) * f.sx
	widths := make([]float64, count+1)
	letters := make([]int, count+1)
	penalty := make([]float64, count+1)
	for i, word := range words {
		widths[i+1] = widths[i] + f.walk(word, nil) + space
		letters[i+1] = letters[i]
		if strings.IndexFunc(word, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			letters[i+1]++
		}
		penalty[i+1] = breakPenalty(word)
		first, _ := utf8.DecodeRuneInString(word)
		last, _ := utf8.DecodeLastRuneInString(word)
		if strings.ContainsRune(",.;:!?%)]}”", first) && i > 0 {
			locked[i] = true
		}
		if strings.ContainsRune("([{“", last) && i+1 < count {
			locked[i+1] = true
		}
	}
	var options []lineChoice
	for rows := 1; rows <= min(maxRows, count, 32); rows++ {
		if t.Rows > 0 && rows != t.Rows {
			continue
		}
		if ctx.Err() != nil {
			return nil
		}
		target := make([]float64, rows)
		var weight float64
		for i := range target {
			target[i] = lineProfile(i, rows, t)
			weight += target[i]
		}
		unit := max(.01, (widths[count]-float64(rows)*space)/weight)
		cost := make([]float64, count+1)
		for i := 1; i <= count; i++ {
			cost[i] = math.Inf(1)
		}
		prev := make([][]int, rows)
		for row := range rows {
			prev[row] = make([]int, count+1)
			for end := count - (rows - row - 1); end > row; end-- {
				best := math.Inf(1)
				if !locked[end] {
					for start := end - 1; start >= row; start-- {
						width := widths[end] - widths[start] - space
						if width > unit*2.5 && start < end-1 {
							break
						}
						if math.IsInf(cost[start], 1) || (rows > 1 && letters[start] == letters[end]) {
							continue
						}
						c := cost[start] + 4*squared(width/unit-target[row])
						if end < count {
							c += penalty[end]
						}
						if end == start+1 && count > rows {
							c += .14
						}
						if c < best {
							best = c
							prev[row][end] = start
						}
					}
				}
				cost[end] = best
			}
			cost[row] = math.Inf(1)
		}
		if math.IsInf(cost[count], 1) {
			continue
		}
		opt := lineChoice{lines: make([]string, rows), score: cost[count]/float64(rows) + .055*float64(rows-1)}
		end := count
		for row := rows - 1; row >= 0; row-- {
			start := prev[row][end]
			opt.lines[row] = strings.Join(words[start:end], " ")
			opt.width = max(opt.width, widths[end]-widths[start]-space)
			end = start
		}
		if opt.width > 0 {
			options = append(options, opt)
		}
	}
	return options
}

func captionLimits(t *typeItem, pageWidth int) (minimum, maximum float64) {
	ratio := map[string]float64{"emphasis": .052, "whisper": .022, "thought": .030, "narration": .028, "fear": .033, "title": .075}[t.Kind]
	if ratio == 0 {
		ratio = .033
	}
	w, h := t.Safe[2]-t.Safe[0], t.Safe[3]-t.Safe[1]
	short := float64(min(w, h))
	high := max(12, float64(pageWidth)*ratio, .105*short)
	if t.Kind == "dialogue" && !strings.Contains(t.Text, " ") { //nolint:misspell // Skill JSON uses this exact role.
		high = max(high, min(.2*short, float64(pageWidth)*.04))
	}
	floor := .012
	// The extra line of ink can cost a full size step in a small balloon.
	if t.Kind == "whisper" || t.Underline {
		floor = .010
	}
	return max(6, min(t.SizePX, float64(pageWidth)*floor)), min(1024, max(t.SizePX, math.Round(high*2)/2))
}

func rectValues(r image.Rectangle) []int { return []int{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y} }

func (f *inkFace) place(ctx context.Context, t typeItem, p *page, i int, avoid []*image.NRGBA) (*caption, error) {
	safe, ok := t.chamber(image.Rect(0, 0, p.Width, p.Height))
	if !ok || safe.Dx() > 16_000_000/safe.Dy() {
		return nil, errors.New("khoang chữ quá lớn hoặc không hợp lệ")
	}
	area := safe.Inset(t.Padding)
	leading := int(math.Round(t.SizePX * min(1.4, max(1.05, t.Preset.AutoLeading)) * min(1., f.sy)))
	lines := make([]*image.Alpha, len(t.Lines))
	width := 0
	for j, s := range t.Lines {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		m, err := f.renderLine(s, &t)
		if err != nil {
			return nil, err
		}
		if m.Rect.Dx() > area.Dx() || m.Rect.Dy() > area.Dy() {
			return nil, nil
		}
		lines[j] = m
		width = max(width, m.Rect.Dx())
		if j > 0 {
			gap := max(2, int(math.Round(.055*t.SizePX)))
			leading = max(leading, lines[j-1].Rect.Max.Y-m.Rect.Min.Y+gap)
			if j*leading+m.Rect.Max.Y-lines[0].Rect.Min.Y > area.Dy() {
				return nil, nil
			}
		}
	}
	top := lines[0].Rect.Min.Y
	height := (len(lines)-1)*leading + lines[len(lines)-1].Rect.Max.Y - top
	if height > area.Dy() {
		return nil, nil
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, width+4, height+4))
	boxes := make([]image.Rectangle, len(lines))
	for j, m := range lines {
		dx := (width - m.Rect.Dx()) / 2
		switch t.Align {
		case "left":
			dx = 0
		case "right":
			dx = width - m.Rect.Dx()
		}
		start := image.Pt(2+dx, 2+j*leading+m.Rect.Min.Y-top)
		boxes[j] = image.Rectangle{Min: start, Max: start.Add(m.Rect.Size())}
		f.paint(canvas, boxes[j], m, t.Stroke)
	}
	var mass, cx, cy float64
	for k := 3; k < len(canvas.Pix); k += 4 {
		a := float64(canvas.Pix[k])
		mass += a
		cx += a * (float64(k/4%canvas.Rect.Dx()) + .5)
		cy += a * (float64(k/canvas.Stride) + .5)
	}
	if mass == 0 {
		return nil, errors.New("layer không có mực")
	}
	cx /= mass
	cy /= mass
	middle := safe.Min.Add(safe.Size().Sub(canvas.Rect.Size()).Div(2))
	shift := func(extent, size int, center float64) int {
		delta := float64(size)/2 - center
		limit := float64(extent) * .025
		return int(math.Round(min(limit, max(-limit, delta))))
	}
	adjusted := middle.Add(image.Pt(shift(safe.Dx(), width+4, cx), shift(safe.Dy(), height+4, cy)))
	t.Leading = leading
	t.LineBoxes = make([][]int, len(lines))
	for _, origin := range []image.Point{adjusted, middle} {
		box := canvas.Rect.Add(origin)
		placed := *canvas
		placed.Rect = box
		if slices.ContainsFunc(avoid, func(other *image.NRGBA) bool { return inkOverlaps(&placed, other) }) {
			continue
		}
		t.Box = rectValues(box)
		for j, b := range boxes {
			t.LineBoxes[j] = rectValues(b.Add(origin))
		}
		if _, err := t.geometry(p, p.boxes[i]); err != nil {
			continue
		}
		y := origin.Y + 2 - top
		t.Baseline = &y
		t.Optical = []float64{float64(origin.X) + cx, float64(origin.Y) + cy}
		return &caption{patch: patch{name: "Type " + p.boxes[i].id, pixels: &placed}, info: t}, nil
	}
	return nil, nil
}

func fitCaption(ctx context.Context, lib *fontLibrary, p *page, i int, t typeItem, ceiling float64, avoid []*image.NRGBA) (*caption, error) {
	t.Text = norm.NFC.String(strings.Join(strings.Fields(t.Text), " "))
	if t.Rows < 0 || t.Rows > 32 || !slices.Contains(wrapModes, t.Wrap) || t.Stroke < 0 || t.Stroke > 32 {
		return nil, errors.New("kiểu bo, số dòng hoặc độ dày viền không hợp lệ")
	}
	if t.Text == "" || utf8.RuneCountInString(t.Text) > 3000 || len(strings.Fields(t.Text)) > 300 || strings.IndexFunc(t.Text, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return nil, errors.New("nhập lời thoại từ 1 đến 300 từ, tối đa 3.000 ký tự")
	}
	t.Keep = slices.DeleteFunc(slices.Clone(t.Keep), func(s string) bool { return !strings.Contains(" "+t.Text+" ", " "+s+" ") })
	file, ok := lib.lookup(t.Preset)
	if !ok {
		return nil, fmt.Errorf("chưa cài %s. Hãy chọn font khác", t.Preset.Font)
	}
	t.PresetID = t.Preset.ID
	f, err := prepareInk(file, &t)
	if err != nil {
		return nil, err
	}
	if t.Shape == "ellipse" {
		t.Align = "center"
	}
	lo, hi := captionLimits(&t, p.Width)
	hi = min(hi, ceiling*t.PPI/72)
	if t.Fixed {
		t.SizePX = t.SizePT * t.PPI / 72
		if !(t.SizePX > 0 && t.SizePX <= 1024) {
			return nil, errors.New("cỡ chữ phải lớn hơn 0 và không quá 1024 px")
		}
		lo, hi = t.SizePX, t.SizePX
	}
	inset := t.Padding - t.Outset
	w, h := float64(t.Safe[2]-t.Safe[0]-2*inset), float64(t.Safe[3]-t.Safe[1]-2*inset)
	lead := min(1.4, max(1.05, t.Preset.AutoLeading)) * min(1., f.sy)
	if hi < lo || w <= 0 || h <= 0 {
		return nil, errors.New("khoang quá nhỏ để giữ cỡ chữ dễ đọc")
	}
	var best *caption
	bestScore := math.Inf(1)
	for _, opt := range f.choices(ctx, &t, int(min(32, h/(lo*lead)+2))) {
		rows := len(opt.lines)
		limit := min(hi, (w+2)/max(.01, opt.width-.2), (h+1)/max(.1, (float64(rows-1)*lead+.5*f.sy)))
		if t.Fixed {
			limit = hi
		}
		if limit < lo || opt.score+3.2*math.Log(hi/limit) > bestScore {
			continue
		}
		t.Lines = opt.lines
		minStep, maxStep := int(math.Ceil(lo*2)), int(math.Floor(limit*2+.00001))
		var candidate *caption
		if t.Fixed {
			candidate, err = f.place(ctx, t, p, i, avoid)
			if err != nil {
				return nil, err
			}
		}
		for !t.Fixed && minStep <= maxStep {
			step := (minStep + maxStep) / 2
			if candidate == nil && maxStep == int(math.Floor(limit*2+.00001)) {
				step = maxStep
			}
			t.SizePX = float64(step) / 2
			t.SizePT = math.Round(t.SizePX*72/t.PPI*10000) / 10000
			item, e := f.place(ctx, t, p, i, avoid)
			if e != nil {
				return nil, e
			}
			if item == nil {
				maxStep = step - 1
				continue
			}
			candidate = item
			minStep = step + 1
		}
		if candidate == nil {
			continue
		}
		result := candidate.info
		score := opt.score + 3.2*math.Log(hi/result.SizePX)
		if len(strings.Fields(t.Text)) >= 3 {
			coverage := float64(result.Box[3]-result.Box[1]-4) / h
			score += silhouette(&result, w, h) + 2.5*squared(max(0, .46-coverage))
		}
		if score < bestScore {
			bestScore = score
			best = candidate
		}
	}
	if best == nil {
		if t.Fixed || t.Rows > 0 {
			return nil, errCaptionFit
		}
		return nil, errors.New("lời quá dài hoặc lấn vùng khác. Rút ngắn câu hoặc đổi font")
	}
	best.hidden = p.letters[i].hidden
	best.outlines = f
	return best, nil
}
