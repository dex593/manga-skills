package browser

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	c "github.com/chromedp/chromedp"
)

type Frame struct {
	Version                    int
	ID, Generation             int64
	Session                    int64
	Time                       int64
	Width, Height              int
	ViewWidth, ViewHeight, DPR float64
	Format                     string
	Metadata                   *page.ScreencastFrameMetadata
}

func Packet(meta Frame, data []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	meta.Version = 1
	meta.Width = cfg.Width
	meta.Height = cfg.Height
	meta.Format = format
	header, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 4+len(header)+len(data))
	binary.BigEndian.PutUint32(out, uint32(len(header)))
	copy(out[4:], header)
	copy(out[4+len(header):], data)
	return out, nil
}

type View struct {
	Width, Height, Generation int64
	DPR                       float64
	Quality                   string
}

func (v View) Valid() bool {
	return v.Width >= 160 && v.Width <= 4096 && v.Height >= 100 && v.Height <= 3072 && v.DPR >= 1 && v.DPR <= 4 && v.Generation >= 0
}
func (t *Tab) Cast(ctx context.Context, view View, publish func([]byte)) error {
	if !view.Valid() {
		return errors.New("invalid viewport")
	}
	if !t.casting.CompareAndSwap(false, true) {
		return errors.New("another viewport is connected")
	}
	defer t.casting.Store(false)
	if !t.Native() {
		if err := t.Resize(ctx, view); err != nil {
			return err
		}
	}
	q := int64(76)
	format := "jpeg"
	fps := 25
	switch view.Quality {
	case "low":
		q = 52
		fps = 12
	case "high":
		q = 92
		fps = 30
	case "png":
		format = "png"
		fps = 15
	}
	_, err := c.Call(ctx, page.StartScreencast, page.StartScreencastParams{Format: page.StartScreencastFormat(format), Quality: &q, MaxWidth: 2048, MaxHeight: 1600})
	defer func() {
		cleanup, cancel := context.WithTimeout(t.Ctx, 2*time.Second)
		defer cancel()
		if _, err := c.Call(cleanup, page.StopScreencast, cdp.Empty{}); err != nil && t.Ctx.Err() == nil {
			slog.Debug("Chrome did not confirm screencast shutdown")
		}
	}()
	fallback := err != nil
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	var last time.Time
	var pending *page.EventScreencastFrame
	flush := time.NewTimer(time.Hour)
	flush.Stop()
	defer flush.Stop()
	var id int64
	var sawSignIn bool
	var previousPath string
	emit := func(data []byte, session int64, md *page.ScreencastFrameMetadata) {
		if t.Native() || !t.Allowed() || len(data) == 0 {
			return
		}
		w, h := float64(view.Width), float64(view.Height)
		if md != nil && md.DeviceWidth > 0 && md.DeviceHeight > 0 {
			w, h = md.DeviceWidth, md.DeviceHeight
		}
		id++
		pkt, e := Packet(Frame{ID: id, Generation: view.Generation, Session: session, Time: time.Now().UnixMilli(), ViewWidth: w, ViewHeight: h, DPR: view.DPR, Metadata: md}, data)
		if e == nil {
			publish(pkt)
			last = time.Now()
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.dead:
			return errors.New("browser window closed")
		case e := <-t.frames:
			_, err := c.Call(ctx, page.ScreencastFrameAck, page.ScreencastFrameAckParams{SessionID: e.SessionID})
			if err != nil {
				return err
			}
			if time.Since(last) >= time.Second/time.Duration(fps) {
				pending = nil
				flush.Stop()
				emit(e.Data, e.SessionID, e.Metadata)
			} else {
				pending = e
				flush.Reset(max(time.Nanosecond, time.Second/time.Duration(fps)-time.Since(last)))
			}
		case <-flush.C:
			if pending != nil {
				emit(pending.Data, pending.SessionID, pending.Metadata)
				pending = nil
			}
		case <-tick.C:
			path := t.Conversation()
			if t.signingIn() {
				sawSignIn = true
				if !t.Native() {
					if e := t.nativeWindow(ctx); e != nil {
						return e
					}
				}
			} else if path != "" && t.Native() {
				start := t.nativePath.Load()
				if sawSignIn || (start != nil && path != *start) {
					if e := t.Resume(ctx, view); e != nil {
						return e
					}
				}
			}
			if path != "" {
				sawSignIn = false
			}
			if !t.Native() && path != "" && (fallback || last.IsZero() || previousPath != path) {
				shot, e := c.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{Format: "jpeg", Quality: &q})
				if e == nil {
					emit(shot.Data, 0, nil)
				}
			}
			previousPath = path
		}
	}
}
