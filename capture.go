package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strconv"
	"strings"
	"time"
)

// Frames never enter the event log, status responses or the settings file.
// A browser replies only to a currently outstanding request on the local panel.
const maxFrameBytes = 4 << 20
const maxEdge = 1920

type frameRequest struct {
	ID    string
	Reply chan string
}
type captureState struct {
	Kind    string
	Still   string
	Browser bool
	Pending *frameRequest
	Count   int
}

func (s *access) visualGrant(in input) (window, captureState, error) {
	var c captureState
	var target window
	switch in.Source {
	case "browser":
		target = window{ID: "browser", App: "Screen share"}
		c.Browser = true
		c.Kind = "screen"
	case "native":
		var ok bool
		target, ok = s.Offered[in.Window]
		if !ok || target.ID == demoID {
			return window{}, c, fault("unknown_window")
		}
		c.Kind = "window"
		if strings.HasPrefix(target.ID, "display:") {
			c.Kind = "screen"
		}
	case "still":
		if in.Live {
			return window{}, c, fault("invalid_request")
		}
		target = window{ID: "still", App: "Snapshot"}
	default:
		return window{}, c, fault("invalid_request")
	}
	if !in.Live {
		if _, err := frameConfig(in.Image); err != nil {
			return window{}, c, err
		}
		c.Kind = "snapshot"
		c.Still = in.Image
	}
	return target, c, nil
}

// Only the local owner may preview sources, and only while reviewing this
// particular image-only request. The agent never sees the source list.
func (h *hub) visualPreview(ctx context.Context, op string, in input) (object, error) {
	if !h.device.TryLock() {
		return nil, fault("busy")
	}
	defer h.device.Unlock()
	h.mu.Lock()
	h.expire()
	s := h.session
	if s == nil || s.Requested != "visual" || s.Mode != "" || s.Ticket != in.Ticket {
		h.mu.Unlock()
		return nil, fault("expired")
	}
	if op == "preview" {
		if _, ok := s.Offered[in.Window]; !ok || in.Window == demoID {
			h.mu.Unlock()
			return nil, fault("unknown_window")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, operationLimit)
	defer cancel()
	s.Cancel = cancel
	h.mu.Unlock()
	r, e := h.native(ctx, nativeCall{Op: op, Window: in.Window})
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	if h.session != s || s.Mode != "" || ctx.Err() != nil {
		return nil, fault("expired")
	}
	s.Cancel = nil
	if e != nil {
		return nil, e
	}
	if op == "preview" {
		if _, err := frameConfig(r.Image); err != nil {
			return nil, err
		}
		return object{"image": r.Image}, nil
	}
	s.Offered = map[string]window{}
	list := []window{}
	for _, w := range r.Windows {
		w.App = short(w.App, 96)
		w.Title = short(w.Title, 160)
		if !eligible(w) {
			continue
		}
		s.Offered[w.ID] = w
		list = append(list, w)
		if len(list) >= 80 {
			break
		}
	}
	return object{"windows": list}, nil
}

func (h *hub) submitFrame(in input) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	s := h.session
	if s == nil || s.Ticket != in.Ticket || s.Mode != "visual" || s.Capture.Pending == nil || s.Capture.Pending.ID != in.ID {
		return fault("expired")
	}
	if _, err := frameConfig(in.Image); err != nil {
		return err
	}
	s.Capture.Pending.Reply <- in.Image
	s.Capture.Pending = nil
	return nil
}
func (h *hub) stopStream(ticket string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.session; s == nil || s.Ticket != ticket || s.Mode != "visual" || !s.Capture.Browser {
		return fault("expired")
	}
	h.end("stopped")
	return nil
}

func frameConfig(data string) (image.Config, error) {
	if len(data) == 0 || len(data) > maxFrameBytes {
		return image.Config{}, fault("capture_unavailable")
	}
	cfg, err := jpeg.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || max(cfg.Width, cfg.Height) > maxEdge {
		return image.Config{}, fault("capture_unavailable")
	}
	return cfg, nil
}

// Re-encode the requested pixels only. File metadata and pixels outside a
// requested region must never travel with the image block.
func prepareFrame(data string, args map[string]string) (object, error) {
	cfg, err := frameConfig(data)
	if err != nil {
		return nil, err
	}
	x, _ := strconv.Atoi(args["x"])
	y, _ := strconv.Atoi(args["y"])
	w, h := cfg.Width, cfg.Height
	if len(args["width"]) > 0 {
		w, _ = strconv.Atoi(args["width"])
		h, _ = strconv.Atoi(args["height"])
	}
	if x < 0 || y < 0 || w <= 0 || h <= 0 || w > cfg.Width-x || h > cfg.Height-y {
		return nil, fault("invalid_region")
	}
	img, err := jpeg.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil {
		return nil, fault("capture_unavailable")
	}
	region := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(region, region.Bounds(), img, image.Pt(x, y), draw.Src)
	var b bytes.Buffer
	if jpeg.Encode(&b, region, &jpeg.Options{Quality: 90}) != nil || b.Len() > maxFrameBytes*3/4 {
		return nil, fault("capture_unavailable")
	}
	return object{"width": w, "height": h, "x": x, "y": y, "source_width": cfg.Width, "source_height": cfg.Height, "image": base64.StdEncoding.EncodeToString(b.Bytes())}, nil
}

// The practice light is a rendering of simulated state, never the owner's desktop.
func practiceFrame(on bool) string {
	img := image.NewRGBA(image.Rect(0, 0, 640, 360))
	fill := func(box image.Rectangle, c color.RGBA) {
		draw.Draw(img, box, &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	ink := color.RGBA{39, 40, 41, 255}
	fill(img.Bounds(), color.RGBA{248, 246, 242, 255})
	fill(image.Rect(280, 239, 360, 262), ink)
	fill(image.Rect(294, 271, 346, 284), ink)
	for y := 0; y < 240; y++ {
		for x := 0; x < 640; x++ {
			r := (x-320)*(x-320) + (y-144)*(y-144)
			switch {
			case r < 76*76 && on:
				img.SetRGBA(x, y, color.RGBA{255, 185, 69, 255})
			case r < 76*76:
				img.SetRGBA(x, y, color.RGBA{216, 217, 215, 255})
			case r < 86*86:
				img.SetRGBA(x, y, ink)
			case on && r < 138*138:
				img.SetRGBA(x, y, color.RGBA{255, 235, 199, 255})
			}
		}
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, &jpeg.Options{Quality: 94})
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func (h *hub) screenshot(ctx context.Context, owner string, args map[string]string) (object, error) {
	if !h.device.TryLock() {
		return nil, fault("busy")
	}
	defer h.device.Unlock()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	s := h.session
	if s == nil || s.ID != args["request_id"] || s.Owner != owner {
		return nil, fault("closed")
	}
	if s.Mode == "" {
		return nil, fault("waiting_for_owner")
	}
	if s.Capture.Kind == "" {
		return nil, fault("screenshots_disabled")
	}
	ttl := min(operationLimit, s.Deadline.Sub(h.now()), s.Idle.Sub(h.now()))
	ctx, cancel := context.WithTimeout(ctx, ttl)
	defer cancel()
	s.Cancel = cancel
	data := s.Capture.Still
	var pending *frameRequest
	if s.Capture.Browser && data == "" {
		pending = &frameRequest{secret()[:16], make(chan string, 1)}
		s.Capture.Pending = pending
	}
	q := nativeCall{Op: "screenshot", Window: s.Selection.ID}
	if s.Mode == "visual" {
		q.Op = "preview"
	}
	on := s.Pad.On
	h.mu.Unlock()
	var err error
	switch {
	case data != "":
	case pending != nil:
		select {
		case data = <-pending.Reply:
		case <-ctx.Done():
			err = fault("capture_unavailable")
		}
	case q.Window == demoID:
		data = practiceFrame(on)
	default:
		var r nativeResponse
		r, err = h.native(ctx, q)
		data = r.Image
	}
	var result object
	if checker, ok := h.driver.(interface{ checkLock(context.Context) bool }); ok && err == nil && q.Window != demoID && !checker.checkLock(ctx) {
		err = fault("locked")
	}
	if err == nil {
		result, err = prepareFrame(data, args)
	}
	h.mu.Lock()
	h.expire()
	if h.session != s {
		return nil, fault("closed")
	}
	s.Cancel = nil
	s.Capture.Pending = nil
	if ctx.Err() != nil || err == fault("locked") || err == fault("closed") || err == fault("bridge_unavailable") {
		h.end("interrupted")
		return nil, fault("closed")
	}
	if err != nil {
		h.log("action_failed", s.Name, s.Selection.App)
		return nil, err
	}
	s.Idle = h.now().Add(idleLifetime)
	s.Capture.Count++
	h.log("screenshot", s.Name, s.Selection.App)
	result["source"] = s.Capture.Kind
	result["live"] = s.Capture.Still == ""
	result["sequence"] = s.Capture.Count
	result["returned_at"] = h.now().UTC().Format(time.RFC3339)
	return result, nil
}
