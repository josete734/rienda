package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/draw"
	"image/jpeg"
	"strings"
	"testing"
	"time"
)

func BenchmarkPrepareFrame1080p(b *testing.B) {
	var src bytes.Buffer
	if err := jpeg.Encode(&src, image.NewRGBA(image.Rect(0, 0, 1920, 1080)), nil); err != nil {
		b.Fatal(err)
	}
	data := base64.StdEncoding.EncodeToString(src.Bytes())
	b.ReportAllocs()
	for b.Loop() {
		if _, err := prepareFrame(data, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCropUsesSelectedPixelsAndDropsMetadata(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 41, 39))
	draw.Draw(src, image.Rect(16, 16, 41, 39), image.White, image.Point{}, draw.Src)
	var frame bytes.Buffer
	if err := jpeg.Encode(&frame, src, nil); err != nil {
		t.Fatal(err)
	}
	// Insert a JPEG comment after SOI. It must not be forwarded.
	comment := "private metadata"
	raw := append([]byte{0xff, 0xd8, 0xff, 0xfe, 0, byte(len(comment) + 2)}, comment...)
	raw = append(raw, frame.Bytes()[2:]...)
	out, err := prepareFrame(base64.StdEncoding.EncodeToString(raw), map[string]string{
		"x": "21", "y": "19", "width": "20", "height": "20",
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(out["image"].(string))
	if err != nil || bytes.Contains(data, []byte(comment)) {
		t.Fatal("invalid JPEG or leaked comment", err)
	}
	crop, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil || crop.Bounds().Size() != image.Pt(20, 20) {
		t.Fatal("wrong crop bounds", err)
	}
	for _, p := range []image.Point{{0, 0}, {19, 19}} {
		if r, g, b, _ := crop.At(p.X, p.Y).RGBA(); min(r, g, b) < 0xf000 {
			t.Fatal("wrong crop origin or padding", p)
		}
	}
}

func TestImageGrantAndMCPContent(t *testing.T) {
	h, c, key, _ := testHub(t)
	origin := "http://127.0.0.1:8082"
	api := (&application{h: h}).handler(agentAPI, origin)
	call := func(name string, args object) object {
		t.Helper()
		data, _ := json.Marshal(object{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": object{"name": name, "arguments": args}})
		result := post(t, api, origin, "/mcp", key, string(data), nil, 200)
		if result["error"] != nil {
			return result
		}
		return result["result"].(object)
	}
	for _, args := range []object{
		{"request_id": "a", "x": 0}, {"request_id": "a", "window": "fake"},
		{"request_id": "a", "x": 0.5, "y": 0, "width": 20, "height": 10},
		{"request_id": "a", "x": 0, "y": 0, "width": 0, "height": 10},
	} {
		if call("screenshot", args)["error"] == nil {
			t.Fatal("invalid crop accepted")
		}
	}
	if call("request_access", object{"mode": "read", "task": "test", "screenshots": "true"})["error"] == nil {
		t.Fatal("wrong type")
	}
	req := call("request_access", object{"mode": "control", "task": "Check the light", "screenshots": true})["structuredContent"].(object)
	id := req["request_id"].(string)
	args := object{"request_id": id}
	if call("screenshot", args)["isError"] != true {
		t.Fatal("early image")
	}
	in := input{Ticket: h.session.Ticket, Mode: "control", Window: demoID, Screenshots: true}
	if h.approve(in, true) == nil || h.approve(in, false) != nil {
		t.Fatal("wrong approval boundary")
	}
	if _, err := h.screenshot(t.Context(), "other", map[string]string{"request_id": id}); err != fault("closed") {
		t.Fatal("different client")
	}
	shot := call("screenshot", args)
	parts := shot["content"].([]any)
	meta := shot["structuredContent"].(object)
	img := parts[1].(object)
	if len(parts) != 2 || parts[0].(object)["type"] != "text" || img["type"] != "image" || img["mimeType"] != "image/jpeg" || meta["image"] != nil || meta["live"] != true || meta["width"] != float64(640) {
		t.Fatal("unexpected MCP image")
	}
	before := img["data"].(string)
	if cfg, e := frameConfig(before); e != nil || cfg.Width != 640 {
		t.Fatal("invalid JPEG")
	}
	read := call("read_window", args)["structuredContent"].(object)
	find := call("find_controls", object{"request_id": id, "query": "LiGHT"})["structuredContent"].(object)
	hits := find["controls"].([]any)
	if len(hits) != 1 || read["revision"] != find["revision"] {
		t.Fatal("unstable revision or incorrect filter")
	}
	if call("press", object{"request_id": id, "ref": hits[0].(object)["ref"]})["isError"] != false {
		t.Fatal("press failed")
	}
	change := call("wait_for_change", object{"request_id": id, "revision": read["revision"]})["structuredContent"].(object)
	if change["changed"] != true || change["revision"] == read["revision"] {
		t.Fatal("missed change")
	}
	if call("screenshot", args)["content"].([]any)[1].(object)["data"] == before {
		t.Fatal("image did not update")
	}
	crop := object{"request_id": id, "x": 10, "y": 15, "width": 80, "height": 42}
	data := call("screenshot", crop)["content"].([]any)[1].(object)["data"].(string)
	if cfg, e := frameConfig(data); e != nil || cfg.Width != 80 || cfg.Height != 42 {
		t.Fatal("incorrect crop")
	}
	crop["x"] = 630
	if call("screenshot", crop)["structuredContent"].(object)["error"] != "invalid_region" {
		t.Fatal("out of bounds crop")
	}
	if h.session.Capture.Count != 3 {
		t.Fatal("image count")
	}
	if err := h.revoke(c.ID); err != nil || h.session != nil {
		t.Fatal("revocation")
	}
}

func TestImagesRequireExplicitApproval(t *testing.T) {
	for _, requested := range []bool{false, true} {
		h, c, _, _ := testHub(t)
		r, e := h.requestWithImages(c, "Read the light", "read", requested)
		if e != nil {
			t.Fatal(e)
		}
		ticket := h.session.Ticket
		if !requested && h.approve(input{Ticket: ticket, Mode: "read", Window: demoID, Screenshots: true}, false) == nil {
			t.Fatal("added scope")
		}
		if err := h.decide(ticket, demoID, "read"); err != nil {
			t.Fatal(err)
		}
		if _, e := h.screenshot(t.Context(), c.ID, map[string]string{"request_id": r["request_id"].(string)}); e != fault("screenshots_disabled") {
			t.Fatal("implicit consent")
		}
	}
}

func TestReviewedStillIsIsolated(t *testing.T) {
	h, c, _, _ := testHub(t)
	r, _ := h.request(c, "Check the layout", "visual")
	ticket := h.session.Ticket
	in := input{Mode: "visual", Ticket: ticket, Source: "still", Image: practiceFrame(true)}
	if h.approve(in, true) == nil || h.decide(ticket, demoID, "read") == nil {
		t.Fatal("incorrect consent")
	}
	if _, e := h.windows(t.Context(), ticket); e == nil {
		t.Fatal("visual requested accessibility")
	}
	for _, bad := range []input{{Source: "still", Live: true}, {Source: "native", Window: "arbitrary", Live: true}, {Source: "still", Image: "bad"}} {
		bad.Ticket, bad.Mode = ticket, "visual"
		if h.approve(bad, false) == nil {
			t.Fatal("invalid image accepted")
		}
	}
	if err := h.approve(in, false); err != nil {
		t.Fatal(err)
	}
	id := r["request_id"].(string)
	args := map[string]string{"request_id": id}
	for _, op := range []string{"read", "fill", "press", "scroll"} {
		if _, e := h.operate(t.Context(), c.ID, id, op, "", ""); e != fault("images_only") {
			t.Fatal("visual permission extended", op)
		}
	}
	out, e := h.screenshot(t.Context(), c.ID, args)
	if e != nil || out["live"] != false || out["source"] != "snapshot" {
		t.Fatal("still missing")
	}
	for _, phone := range []bool{true, false} {
		data, _ := json.Marshal(h.snapshot(phone))
		if strings.Contains(string(data), in.Image[:60]) || strings.Contains(string(data), out["image"].(string)[:60]) {
			t.Fatal("image leaked")
		}
	}
	h.setLocked(true)
	if out, e := h.screenshot(t.Context(), c.ID, args); e != fault("closed") || out != nil {
		t.Fatal("leaked after lock")
	}
}

func TestBrowserFrameIsBoundToOneChallenge(t *testing.T) {
	for _, stop := range []bool{true, false} {
		h, c, _, _ := testHub(t)
		r, _ := h.request(c, "Review a graph", "visual")
		ticket := h.session.Ticket
		if h.approve(input{Ticket: ticket, Mode: "visual", Source: "browser", Live: true}, false) != nil {
			t.Fatal("cannot start")
		}
		done := make(chan error, 1)
		go func() {
			_, err := h.screenshot(t.Context(), c.ID, map[string]string{"request_id": r["request_id"].(string)})
			done <- err
		}()
		var id string
		until := time.Now().Add(2 * time.Second)
		for id == "" && time.Now().Before(until) {
			id, _ = h.snapshot(false)["session"].(object)["frame"].(string)
			time.Sleep(time.Millisecond)
		}
		if id == "" || h.snapshot(true)["session"].(object)["frame"] != nil {
			t.Fatal("wrong panel")
		}
		in := input{Ticket: ticket, ID: "wrong", Image: practiceFrame(true)}
		if h.submitFrame(in) == nil {
			t.Fatal("wrong challenge")
		}
		in.ID = id
		if stop {
			h.stop("stopped")
			if <-done != fault("closed") {
				t.Fatal("pending screenshot not cancelled")
			}
		} else if h.submitFrame(in) != nil || <-done != nil {
			t.Fatal("missing frame")
		}
		if h.submitFrame(in) == nil {
			t.Fatal("replay")
		}
	}
}

type scrollFixture struct{ fakeDriver }

func (d *scrollFixture) call(ctx context.Context, q nativeCall) (nativeResponse, error) {
	if q.Op == "read" {
		return nativeResponse{Controls: []control{{Role: "scrollbar", Ref: "bar", Scroll: true}}}, nil
	}
	if q.Op == "scroll" && q.Ref == "bar" && q.Value == "down" && q.Window == "1" {
		d.changes.Add(1)
		return nativeResponse{}, nil
	}
	return d.fakeDriver.call(ctx, q)
}
func TestScrollRequiresFreshControl(t *testing.T) {
	for _, mode := range []string{"control", "read"} {
		h, c, _, _ := testHub(t)
		d := &scrollFixture{}
		h.driver = d
		id := grant(t, h, c, mode)
		out, _ := h.operate(t.Context(), c.ID, id, "read", "", "")
		el := out["controls"].([]control)[0]
		args := map[string]string{"request_id": id, "direction": "down", "ref": el.Ref}
		_, err := h.invoke(t.Context(), c, "scroll", args)
		if mode == "read" {
			if el.Ref != "" || el.Scroll || err != fault("read_only") {
				t.Fatal("read-only scroll")
			}
		} else {
			if err != nil {
				t.Fatal(err)
			}
			if _, err = h.invoke(t.Context(), c, "scroll", args); err != fault("stale") || d.changes.Load() != 1 {
				t.Fatal("replayed scroll")
			}
		}
	}
}

type visualFixture struct {
	fakeDriver
	capture func(ctx context.Context, q nativeCall) nativeResponse
}

func (d *visualFixture) call(ctx context.Context, q nativeCall) (nativeResponse, error) {
	switch q.Op {
	case "sources":
		return nativeResponse{Windows: []window{{"display:1", "Display 1", "Test display"}, {"id", "Notes", "Title"}, {"b", "Terminal", "Shell"}}}, nil
	case "preview", "screenshot":
		return d.capture(ctx, q), nil
	}
	return d.fakeDriver.call(ctx, q)
}

func TestVisualPickerScopeAndStop(t *testing.T) {
	h, c, _, _ := testHub(t)
	d := &visualFixture{}
	h.driver = d
	r, _ := h.request(c, "Check layout", "visual")
	in := input{Ticket: h.session.Ticket, Mode: "visual", Source: "native", Window: "display:1", Live: true}
	if h.approve(in, false) == nil {
		t.Fatal("unoffered source")
	}
	sources, err := h.visualPreview(t.Context(), "sources", in)
	if err != nil || len(sources["windows"].([]window)) != 2 {
		t.Fatal("source filtering", err)
	}
	wrong := in
	wrong.Window = "b"
	if _, err := h.visualPreview(t.Context(), "preview", wrong); err != fault("unknown_window") {
		t.Fatal("unoffered preview", err)
	}
	img := practiceFrame(true)
	d.capture = func(ctx context.Context, q nativeCall) nativeResponse {
		if q.Op != "preview" || q.Window != "display:1" {
			t.Error("wrong source")
		}
		return nativeResponse{Image: img}
	}
	if out, err := h.visualPreview(t.Context(), "preview", in); err != nil || out["image"] != img {
		t.Fatal("preview", err)
	}
	if err := h.approve(in, false); err != nil {
		t.Fatal(err)
	}
	if _, err := h.visualPreview(t.Context(), "sources", in); err != fault("expired") {
		t.Fatal("active picker")
	}
	args := map[string]string{"request_id": r["request_id"].(string)}
	if out, err := h.screenshot(t.Context(), c.ID, args); err != nil || out["source"] != "screen" || out["live"] != true {
		t.Fatal("missing screen", err)
	}
	started := make(chan struct{})
	d.capture = func(ctx context.Context, q nativeCall) nativeResponse {
		close(started)
		<-ctx.Done()
		return nativeResponse{Image: img}
	}
	done := make(chan error, 1)
	go func() {
		out, err := h.screenshot(t.Context(), c.ID, args)
		if out != nil {
			t.Error("late pixels")
		}
		done <- err
	}()
	<-started
	h.stop("stopped")
	if err := <-done; err != fault("closed") {
		t.Fatal(err)
	}
}

func TestImageIdleExpiry(t *testing.T) {
	h, c, _, _ := testHub(t)
	advance := manualClock(h)
	r, _ := h.request(c, "Read graph", "visual")
	if err := h.approve(input{Ticket: h.session.Ticket, Mode: "visual", Source: "still", Image: practiceFrame(true)}, false); err != nil {
		t.Fatal(err)
	}
	advance(idleLifetime)
	if out, err := h.screenshot(t.Context(), c.ID, map[string]string{"request_id": r["request_id"].(string)}); err != fault("closed") || out != nil {
		t.Fatal("expired image")
	}
}
func TestLongWindowImagesAndTimedVisualGrants(t *testing.T) {
	for _, mode := range []string{"visual", "control"} {
		t.Run(mode, func(t *testing.T) {
			h, c, _, _ := testHub(t)
			advance := manualClock(h)
			h.cfg.Preferences.UntilStopped = true
			r, e := h.requestWithImages(c, "Read the lamp", mode, true)
			if e != nil {
				t.Fatal(e)
			}
			in := input{Ticket: h.session.Ticket, Mode: mode}
			if mode == "visual" {
				in.Source = "still"
				in.Image = practiceFrame(true)
			} else {
				in.Window = demoID
				in.Screenshots = true
			}
			if e = h.approve(in, false); e != nil {
				t.Fatal(e)
			}
			for range 2 {
				advance(12 * time.Hour)
				_, e = h.screenshot(t.Context(), c.ID, map[string]string{"request_id": r["request_id"].(string)})
				if mode == "visual" && e != fault("closed") || mode == "control" && e != nil {
					t.Fatal("unexpected capture lifetime", e)
				}
			}
		})
	}
}
