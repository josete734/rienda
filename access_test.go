package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDriver struct {
	changes atomic.Int32
	read    func(context.Context) (nativeResponse, error)
}

func (d *fakeDriver) call(ctx context.Context, q nativeCall) (nativeResponse, error) {
	switch q.Op {
	case "windows":
		return nativeResponse{Windows: []window{
			{"1", "Notes", "Shopping list"}, {"2", "Terminal", "Shell"}, {"3", "Browser", "Rienda • Home"},
			{"4", "1Password", "Vault"}, {"5", "Calculator", "Numbers"},
		}}, nil
	case "read":
		if d.read != nil {
			return d.read(ctx)
		}
		return nativeResponse{Controls: []control{
			{Ref: "native-1", Role: "button", Name: "Toggle", Press: true},
			{Ref: "native-2", Role: "text", Name: "Title", Edit: true},
			{Ref: "native-3", Role: "password", Value: "must-not-appear"},
		}}, nil
	case "press", "fill":
		if q.Window != "1" || q.Op == "press" && q.Ref != "native-1" || q.Op == "fill" && q.Ref != "native-2" {
			return nativeResponse{Error: "stale"}, nil
		}
		d.changes.Add(1)
		return nativeResponse{}, nil
	}
	return nativeResponse{}, errors.New("unknown action")
}

func testHub(t testing.TB) (*hub, credential, string, *fakeDriver) {
	t.Helper()
	cfg, _ := loadConfig("")
	cfg.Preferences.Device = "Test device"
	d := &fakeDriver{}
	h := newHub(cfg, "", d)
	c, raw, err := h.addAgent("Test client", false)
	if err != nil {
		t.Fatal(err)
	}
	return h, c, raw, d
}

// Tests advance the hub clock without sleeping or changing native timeouts.
func manualClock(h *hub) func(time.Duration) {
	now := h.now()
	h.now = func() time.Time { return now }
	return func(by time.Duration) { now = now.Add(by) }
}

func offer(t testing.TB, h *hub, c credential, mode string) (string, string) {
	t.Helper()
	o, err := h.request(c, "Check the notes", mode)
	if err != nil {
		t.Fatal(err)
	}
	id := o["request_id"].(string)
	ticket := h.snapshot(false)["session"].(object)["ticket"].(string)
	if ticket == id {
		t.Fatal("owner and agent share a capability")
	}
	ws, e := h.windows(t.Context(), ticket)
	if e != nil || len(ws) != 3 {
		t.Fatalf("window picker: %+v %v", ws, e)
	}
	return id, ticket
}
func grant(t testing.TB, h *hub, c credential, mode string) string {
	t.Helper()
	id, ticket := offer(t, h, c, mode)
	if e := h.decide(ticket, "1", mode); e != nil {
		t.Fatal(e)
	}
	return id
}

func BenchmarkReadControls(b *testing.B) {
	for _, mode := range []string{"read", "control"} {
		b.Run(mode, func(b *testing.B) {
			h, c, _, d := testHub(b)
			id := grant(b, h, c, mode)
			controls := make([]control, 200)
			for i := range controls {
				controls[i] = control{Role: "text", Name: "Task description", Value: "Revisar el presupuesto", Ref: "field", Edit: true}
			}
			d.read = func(context.Context) (nativeResponse, error) {
				return nativeResponse{Controls: controls}, nil
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := h.operate(b.Context(), c.ID, id, "read", "", ""); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestControlSnapshotBoundsAndReferences(t *testing.T) {
	h, c, _, d := testHub(t)
	id := grant(t, h, c, "control")
	controls := make([]control, maxControls+2)
	controls[0] = control{Role: "secure", Ref: "hidden", Edit: true}
	controls[maxControls] = control{Role: "text", Ref: "last", Edit: true, Name: " A\nB\u200bC ", Value: strings.Repeat("ñ", 499) + "🙂X"}
	controls[maxControls+1] = control{Role: "button", Ref: "truncated", Press: true}
	d.read = func(context.Context) (nativeResponse, error) { return nativeResponse{Controls: controls}, nil }
	out, err := h.operate(t.Context(), c.ID, id, "read", "", "")
	if err != nil {
		t.Fatal(err)
	}
	rows := out["controls"].([]control)
	if len(rows) != maxControls || out["truncated"] != true || len(h.session.Refs) != 1 {
		t.Fatal("invalid control or reference count")
	}
	last := rows[len(rows)-1]
	if last.Name != "A B C" || last.Value != strings.Repeat("ñ", 499)+"🙂" || h.session.Refs[last.Ref].Ref != "last" {
		t.Fatal("text or reference changed during filtering")
	}
}

func TestOwnerControlsTargetAndMode(t *testing.T) {
	h, c, _, d := testHub(t)
	id, ticket := offer(t, h, c, "read")
	if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("waiting_for_owner") {
		t.Fatal(e)
	}
	if e := h.decide(id, "1", "read"); e == nil {
		t.Fatal("request self-approved")
	}
	for _, bad := range []string{"2", "3", "4", "forged"} {
		if e := h.decide(ticket, bad, "read"); e != fault("unknown_window") {
			t.Fatal(bad, e)
		}
	}
	if e := h.decide(ticket, "1", "control"); e != fault("read_only") {
		t.Fatal(e)
	}
	if e := h.decide(ticket, "1", "read"); e != nil {
		t.Fatal(e)
	}
	if e := h.decide(ticket, "5", "read"); e == nil {
		t.Fatal("approval replayed")
	}
	data, e := h.operate(t.Context(), c.ID, id, "read", "", "")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(data)
	for _, word := range []string{"native-", "password", "must-not-appear", "\"ref\"", "\"press\"", "\"edit\""} {
		if strings.Contains(string(b), word) {
			t.Fatal(string(b))
		}
	}
	if _, e = h.operate(t.Context(), c.ID, id, "press", "native-1", ""); e != fault("read_only") {
		t.Fatal(e)
	}
	if d.changes.Load() != 0 {
		t.Fatal("unexpected action")
	}
}

func TestUntilStoppedWindow(t *testing.T) {
	for _, mode := range []string{"read", "control"} {
		t.Run(mode, func(t *testing.T) {
			h, c, _, _ := testHub(t)
			advance := manualClock(h)
			p := h.cfg.Preferences
			if p.UntilStopped || p.Minutes != 5 {
				t.Fatal("default changed")
			}
			p.UntilStopped = true
			if e := h.configure(p); e != nil {
				t.Fatal(e)
			}
			id := grant(t, h, c, mode)
			advance(30 * 24 * time.Hour)
			h.tick()
			s, _ := h.status(c.ID, id, false)
			if s["state"] != "ready" || s["until_stopped"] != true || s["idle_expires_at"] != nil || s["expires_at"] != nil {
				t.Fatal("wrong MCP lifetime")
			}
			if h.session.operationTimeout(h.now()) != operationLimit {
				t.Fatal("unbounded native call")
			}
			read, e := h.operate(t.Context(), c.ID, id, "read", "", "")
			if e != nil || !h.session.Idle.IsZero() {
				t.Fatal("read after idle", e)
			}
			first := read["controls"].([]control)[0]
			_, e = h.operate(t.Context(), c.ID, id, "press", first.Ref, "")
			if mode == "read" && e != fault("read_only") || mode == "control" && e != nil {
				t.Fatal("incorrect permissions", e)
			}
			advance(24 * time.Hour)
			if h.snapshot(true)["session"].(object)["untilStopped"] != true {
				t.Fatal("phone shows an expiry")
			}
			h.setLocked(true)
			h.setLocked(false)
			if h.session != nil {
				t.Fatal("lock restored a grant")
			}
		})
	}
}

func TestUntilStoppedBoundaries(t *testing.T) {
	h, c, _, _ := testHub(t)
	advance := manualClock(h)
	id := grant(t, h, c, "read")
	p := h.cfg.Preferences
	p.UntilStopped = true
	if err := h.configure(p); err != nil {
		t.Fatal(err)
	}
	advance(idleLifetime)
	if st, _ := h.status(c.ID, id, false); st["state"] != "closed" {
		t.Fatal("existing timed grant was extended")
	}
	_, ticket := offer(t, h, c, "control")
	advance(requestLifetime)
	if err := h.decide(ticket, "1", "control"); err != fault("expired") {
		t.Fatal("pending request survived", err)
	}
	grant(t, h, c, "control")
	p.UntilStopped = false
	if err := h.configure(p); err != nil || h.session != nil {
		t.Fatal("time limit did not stop access", err)
	}
}

func TestStopOpenEndedGrant(t *testing.T) {
	for _, reason := range []string{"stop", "revoke", "pause", "finish", "unpair"} {
		t.Run(reason, func(t *testing.T) {
			h, c, _, _ := testHub(t)
			h.cfg.Preferences.UntilStopped = true
			id := grant(t, h, c, "control")
			switch reason {
			case "stop":
				h.stop("stopped")
			case "revoke":
				if err := h.revoke(c.ID); err != nil {
					t.Fatal(err)
				}
			case "pause":
				h.setPaused(true)
				h.setPaused(false)
			case "finish":
				h.status(c.ID, id, true)
			case "unpair":
				h.unpair()
			}
			if _, err := h.operate(t.Context(), c.ID, id, "read", "", ""); err != fault("closed") {
				t.Fatal("still open", err)
			}
		})
	}
}

func TestRefIsSingleUseAndScoped(t *testing.T) {
	h, c, _, d := testHub(t)
	id := grant(t, h, c, "control")
	read := func() []control {
		o, e := h.operate(t.Context(), c.ID, id, "read", "", "")
		if e != nil {
			t.Fatal(e)
		}
		return o["controls"].([]control)
	}
	first := read()
	newest := read()
	for _, tc := range []struct {
		id, who, op, ref, value string
		want                    fault
	}{
		{id, c.ID, "press", first[0].Ref, "", "stale"},
		{id, "someone", "press", newest[0].Ref, "", "closed"},
		{"fake", c.ID, "press", newest[0].Ref, "", "closed"},
		{id, c.ID, "fill", newest[0].Ref, "text", "unsupported"},
		{id, c.ID, "fill", newest[1].Ref, "ok\nsubmit", "unsupported"},
		{id, c.ID, "fill", newest[1].Ref, "ok\tother", "unsupported"},
		{id, c.ID, "fill", newest[1].Ref, strings.Repeat("a", 1025), "unsupported"},
	} {
		if _, e := h.operate(t.Context(), tc.who, tc.id, tc.op, tc.ref, tc.value); e != tc.want {
			t.Fatalf("%+v => %v", tc, e)
		}
	}
	if _, e := h.operate(t.Context(), c.ID, id, "press", newest[0].Ref, ""); e != nil {
		t.Fatal(e)
	}
	if _, e := h.operate(t.Context(), c.ID, id, "press", newest[0].Ref, ""); e != fault("stale") {
		t.Fatal(e)
	}
	if _, e := h.operate(t.Context(), c.ID, id, "fill", read()[1].Ref, "Private note"); e != nil {
		t.Fatal(e)
	}
	if d.changes.Load() != 2 {
		t.Fatal("replayed action")
	}
	b, _ := json.Marshal(h.snapshot(false)["events"])
	for _, s := range []string{"Private note", "Shopping list", "Check the notes", newest[0].Ref} {
		if strings.Contains(string(b), s) {
			t.Fatal("activity leak")
		}
	}
}
func TestExpiration(t *testing.T) {
	for _, test := range []string{"pending", "idle", "absolute", "denied", "revoked", "settings", "pause", "disconnect", "native error"} {
		t.Run(test, func(t *testing.T) {
			h, c, raw, d := testHub(t)
			advance := manualClock(h)
			id, ticket := offer(t, h, c, "control")
			if test != "pending" && test != "denied" {
				if e := h.decide(ticket, "1", "control"); e != nil {
					t.Fatal(e)
				}
			}
			switch test {
			case "pending":
				advance(requestLifetime)
			case "idle":
				advance(idleLifetime - time.Second)
				_, _ = h.status(c.ID, id, false)
				advance(time.Second)
			case "absolute":
				for range 4 {
					advance(time.Minute)
					if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != nil {
						t.Fatal(e)
					}
				}
				advance(time.Minute)
			case "denied":
				if e := h.decide(ticket, "", "deny"); e != nil {
					t.Fatal(e)
				}
			case "revoked":
				if e := h.revoke(c.ID); e != nil {
					t.Fatal(e)
				}
				if _, ok := h.authenticate(raw, false); ok {
					t.Fatal("still authenticated")
				}
				if _, e := h.request(c, "New", "read"); e != fault("revoked") {
					t.Fatal(e)
				}
			case "settings":
				p := h.cfg.Preferences
				p.ReadOnly = true
				if e := h.configure(p); e != nil {
					t.Fatal(e)
				}
			case "pause":
				h.setPaused(true)
				h.setPaused(false)
			case "disconnect":
				h.stop("stopped")
			case "native error":
				d.read = func(context.Context) (nativeResponse, error) { return nativeResponse{Error: "locked"}, nil }
				if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("locked") {
					t.Fatal(e)
				}
			}
			if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("closed") {
				t.Fatalf("still available: %v", e)
			}
		})
	}
}

func TestStopInterruptsReadAndDiscardsResult(t *testing.T) {
	h, c, _, d := testHub(t)
	id := grant(t, h, c, "read")
	busy := make(chan struct{})
	d.read = func(ctx context.Context) (nativeResponse, error) {
		close(busy)
		<-ctx.Done()
		return nativeResponse{Controls: []control{{Name: "sensitive"}}}, nil
	}
	done := make(chan error)
	go func() { _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); done <- e }()
	<-busy
	if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("busy") {
		t.Fatal(e)
	}
	h.stop("stopped")
	select {
	case e := <-done:
		if e != fault("closed") {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("stop hung")
	}
}

func TestNoPlaintextOrPersistedGrant(t *testing.T) {
	cfg, _ := loadConfig("")
	path := filepath.Join(t.TempDir(), "Rienda", "settings.json")
	h := newHub(cfg, path, &fakeDriver{})
	c, key, e := h.addAgent("Assistant", false)
	if e != nil {
		t.Fatal(e)
	}
	grant(t, h, c, "control")
	if _, _, e = h.addAgent("assistant", false); e != fault("name_taken") {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil || strings.Contains(string(b), key) || strings.Contains(string(b), "Shopping list") {
		t.Fatal("unexpected persisted state", e)
	}
	saved, e := loadConfig(path)
	if e != nil {
		t.Fatal(e)
	}
	again := newHub(saved, path, nil)
	if _, ok := again.authenticate(key, false); !ok || again.session != nil {
		t.Fatal("agent or session restoration")
	}
	if e = again.revoke(c.ID); e != nil {
		t.Fatal(e)
	}
	saved, e = loadConfig(path)
	if e != nil || len(saved.Agents) != 0 {
		t.Fatal(e)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, e = loadConfig(path); e == nil {
		t.Fatal("corrupt settings accepted")
	}
}

func TestPracticeCannotAccessAnApp(t *testing.T) {
	h, _, _, d := testHub(t)
	a := application{h: h}
	if _, e := a.manage(t.Context(), "practice", input{}, false); e != nil {
		t.Fatal(e)
	}
	ticket := h.session.Ticket
	windows, e := h.windows(t.Context(), ticket)
	if e != nil || len(windows) != 1 || windows[0].ID != demoID {
		t.Fatal(windows, e)
	}
	if h.decide(ticket, "1", "control") == nil {
		t.Fatal("practice gained native control")
	}
	if e := h.decide(ticket, demoID, "control"); e != nil {
		t.Fatal(e)
	}
	if _, e := h.tryPad(t.Context()); e != nil || !h.session.Pad.On || d.changes.Load() != 0 {
		t.Fatal(e)
	}
}
func TestAgentCanUsePracticeWithoutDesktopPermission(t *testing.T) {
	h, c, _, _ := testHub(t)
	h.driver = nil // A new installation without an accessible desktop.
	request, err := h.request(c, "Turn on the practice light", "control")
	if err != nil {
		t.Fatal(err)
	}
	id := request["request_id"].(string)
	ticket := h.snapshot(false)["session"].(object)["ticket"].(string)
	if e := h.decide(ticket, "1", "control"); e != fault("unknown_window") {
		t.Fatal("real windows must be offered by the native picker first")
	}
	if e := h.decide(ticket, demoID, "control"); e != nil {
		t.Fatal(e)
	}
	read, e := h.operate(t.Context(), c.ID, id, "read", "", "")
	if e != nil {
		t.Fatal(e)
	}
	snapshot := read["controls"].([]control)
	if len(snapshot) != 2 || snapshot[1].Name != "Light" || snapshot[1].Value != "off" {
		t.Fatal(snapshot)
	}
	if _, e = h.operate(t.Context(), c.ID, id, "press", snapshot[1].Ref, ""); e != nil {
		t.Fatal(e)
	}
	if !h.snapshot(false)["session"].(object)["pad"].(pad).On {
		t.Fatal("light stayed off")
	}
	if _, e := h.tryPad(t.Context()); e != fault("closed") {
		t.Fatal("wrong practice owner")
	}
	if _, e = h.status(c.ID, id, true); e != nil || h.session != nil {
		t.Fatal("did not end")
	}
}

func TestAgentRequestReplacesPractice(t *testing.T) {
	h, c, _, _ := testHub(t)
	practice := credential{ID: "practice", Name: "Rienda"}
	if _, e := h.request(practice, "Practice", "control"); e != nil {
		t.Fatal(e)
	}
	if e := h.decide(h.session.Ticket, demoID, "control"); e != nil {
		t.Fatal(e)
	}
	// A request that would be refused anyway must not end the simulation.
	h.cfg.Preferences.ReadOnly = true
	if _, e := h.request(c, "Change the notes", "control"); e != fault("read_only") || h.session == nil {
		t.Fatal("refused request ended the practice", e)
	}
	h.cfg.Preferences.ReadOnly = false
	if _, e := h.request(c, "Check the notes", "read"); e != nil {
		t.Fatal("a simulation blocked a real agent", e)
	}
	if s := h.session; s.Owner != c.ID || s.Mode != "" || s.Selection.ID != "" {
		t.Fatalf("grant carried over: %+v", s)
	}
	if _, e := h.request(practice, "Practice", "control"); e != fault("busy") {
		t.Fatal("a simulation replaced a real request", e)
	}
}

func TestLockSuspendsAccess(t *testing.T) {
	h, c, _, _ := testHub(t)
	id := grant(t, h, c, "control")
	h.setLocked(true)
	if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("closed") {
		t.Fatal("grant survived the lock", e)
	}
	if _, e := h.request(c, "Check the notes", "read"); e != fault("locked") {
		t.Fatal(e)
	}
	// The phone is the only screen that can explain a locked computer.
	if h.snapshot(true)["locked"] != true {
		t.Fatal("the phone can't tell a lock from a pause")
	}
	h.setLocked(true)
	h.setLocked(false)
	if h.snapshot(false)["paused"].(bool) {
		t.Fatal("unlocking left Rienda paused")
	}
	if _, e := h.operate(t.Context(), c.ID, id, "read", "", ""); e != fault("closed") {
		t.Fatal("unlocking restored a grant", e)
	}

	// The owner's own pause outlives a lock.
	h.setPaused(true)
	h.setLocked(true)
	if h.snapshot(true)["locked"] != false {
		t.Fatal("unlocking would not lift the owner's pause")
	}
	h.setLocked(false)
	if _, e := h.request(c, "Check the notes", "read"); e != fault("paused") {
		t.Fatal("unlocking resumed access the owner had paused", e)
	}
	// Resuming by hand also recovers from a missed unlock event.
	h.setLocked(true)
	h.setPaused(false)
	if h.snapshot(false)["paused"].(bool) {
		t.Fatal("could not resume")
	}
}

func TestUnansweredRequestIsNotAnExpiredGrant(t *testing.T) {
	for _, tc := range []struct {
		granted bool
		want    string
	}{{false, "unanswered"}, {true, "expired"}} {
		h, c, _, _ := testHub(t)
		h.cfg.Preferences.Minutes = 2
		advance := manualClock(h)
		_, ticket := offer(t, h, c, "read")
		if tc.granted {
			if e := h.decide(ticket, "1", "read"); e != nil {
				t.Fatal(e)
			}
		}
		advance(requestLifetime)
		h.tick()
		if h.session != nil || h.logbook[0].Kind != tc.want {
			t.Fatalf("granted=%v logged %q", tc.granted, h.logbook[0].Kind)
		}
	}
}
