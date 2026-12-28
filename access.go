package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"sync"
	"time"
)

const (
	requestLifetime = 2 * time.Minute
	idleLifetime    = 2 * time.Minute
	operationLimit  = 8 * time.Second
	maxControls     = 200
	maxWindows      = 80
)

type object = map[string]any

type event struct {
	At    int64  `json:"at"`
	Kind  string `json:"kind"`
	Agent string `json:"agent,omitempty"`
	App   string `json:"app,omitempty"`
}
type access struct {
	ID          string
	Ticket      string
	Owner       string
	Name        string
	Task        string
	Requested   string
	WantsImages bool
	Capture     captureState
	Mode        string
	Selection   window
	Offered     map[string]window
	Refs        map[string]actionRef
	Deadline    time.Time
	Idle        time.Time
	Pad         pad
	Cancel      context.CancelFunc
	Recent      []event
}
type hub struct {
	mu                  sync.Mutex
	device              sync.Mutex
	cfg                 configuration
	path                string
	driver              driver
	now                 func() time.Time
	session             *access
	paused              bool // chosen by the owner
	locked              bool // reported by the system
	logbook             []event
	lastSeen            map[string]time.Time
	cooldown            map[string]time.Time
	changed             chan struct{}
	remote              string
	phoneHash           string
	phoneExpires        time.Time
	inviteHash          string
	inviteExpires       time.Time
	inviteUntilUnpaired bool
}

// Only approved windows may have no deadline. Pending requests, image-only
// grants and individual native calls are always bounded.
func (s *access) untilStopped() bool {
	return (s.Mode == "read" || s.Mode == "control") && s.Deadline.IsZero()
}

func (s *access) operationTimeout(now time.Time) time.Duration {
	if s.untilStopped() {
		return operationLimit
	}
	return min(operationLimit, s.Deadline.Sub(now), s.Idle.Sub(now))
}

func (s *access) touch(now time.Time) {
	if !s.untilStopped() {
		s.Idle = now.Add(idleLifetime)
	}
}

func newHub(cfg configuration, path string, d driver) *hub {
	// Wall-clock deadlines also expire during system sleep.
	return &hub{
		cfg: cfg, path: path, driver: d,
		now:      func() time.Time { return time.Now().Round(0) },
		changed:  make(chan struct{}, 1),
		lastSeen: map[string]time.Time{}, cooldown: map[string]time.Time{},
	}
}

// Call with the hub lock held. Never record titles, arguments, window content or keys.
func (h *hub) log(kind, agent, app string) {
	ev := event{h.now().UnixMilli(), kind, agent, app}
	if s := h.session; s != nil && (kind == "images_enabled" || kind == "screenshot" || kind == "scroll" || kind == "read" || kind == "press" || kind == "fill" || kind == "granted" || kind == "action_failed") {
		s.Recent = append([]event{ev}, s.Recent...)
		if len(s.Recent) > 5 {
			s.Recent = s.Recent[:5]
		}
	}
	h.logbook = append([]event{ev}, h.logbook...)
	if len(h.logbook) > 100 {
		h.logbook = h.logbook[:100]
	}
	select {
	case h.changed <- struct{}{}:
	default:
	}
}
func (h *hub) end(reason string) {
	if h.session == nil {
		return
	}
	s := h.session
	if s.Cancel != nil {
		s.Cancel()
	}
	h.session = nil
	h.log(reason, s.Name, s.Selection.App)
}
func (h *hub) expire() {
	t := h.now()
	s := h.session
	if s != nil && !s.untilStopped() && !t.Before(s.Deadline) {
		if s.Mode == "" {
			h.end("unanswered")
		} else {
			h.end("expired")
		}
	} else if s != nil && !s.Idle.IsZero() && !t.Before(s.Idle) {
		h.end("idle")
	}
	if h.inviteHash != "" && !t.Before(h.inviteExpires) {
		h.inviteHash = ""
	}
	if h.phoneHash != "" && !h.phoneExpires.IsZero() && !t.Before(h.phoneExpires) {
		h.phoneHash = ""
		h.log("phone_revoked", "", "")
	}
}
func (h *hub) tick() { h.mu.Lock(); defer h.mu.Unlock(); h.expire() }
func (h *hub) stop(reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.end(reason)
}

// Resuming by hand also clears the lock, so a missed unlock event can't strand the owner.
func (h *hub) setPaused(v bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.suspend(v, h.locked && v, "paused", "resumed")
}

// Locking the computer suspends access. Unlocking never lifts the owner's own pause.
func (h *hub) setLocked(v bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if v {
		h.inviteHash = ""
		if h.phoneHash != "" && h.phoneExpires.IsZero() {
			h.phoneHash = ""
			h.log("phone_revoked", "", "")
		}
	}
	h.suspend(h.paused, v, "locked", "unlocked")
}
func (h *hub) suspend(paused, locked bool, on, off string) {
	before := h.paused || h.locked
	h.paused, h.locked = paused, locked
	if after := paused || locked; after && !before {
		h.end("stopped")
		h.log(on, "", "")
	} else if before && !after {
		h.log(off, "", "")
	}
}

func matches(raw, hash string) bool {
	return raw != "" && hash != "" && subtle.ConstantTimeCompare([]byte(digest(raw)), []byte(hash)) == 1
}
func (h *hub) authenticate(raw string, remote bool) (credential, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if remote && h.remote == "" {
		return credential{}, false
	}
	for _, a := range h.cfg.Agents {
		if a.Remote == remote && matches(raw, a.Digest) {
			h.lastSeen[a.ID] = h.now()
			return a, true
		}
	}
	return credential{}, false
}

func (h *hub) request(c credential, task, mode string) (object, error) {
	return h.requestWithImages(c, task, mode, false)
}
func (h *hub) requestWithImages(c credential, task, mode string, images bool) (object, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	if h.paused {
		return nil, fault("paused")
	}
	if h.locked {
		return nil, fault("locked")
	}
	if !labelOK(task, 140) || (mode != "read" && mode != "control" && mode != "visual") {
		return nil, fault("invalid_request")
	}
	if c.ID != "practice" {
		if c.Remote && h.remote == "" {
			return nil, fault("offline")
		}
		found := false
		for _, a := range h.cfg.Agents {
			if a.ID == c.ID {
				found = true
				break
			}
		}
		if !found {
			return nil, fault("revoked")
		}
		if h.now().Before(h.cooldown[c.ID]) {
			return nil, fault("please_wait")
		}
	}
	if h.cfg.Preferences.ReadOnly && mode == "control" {
		return nil, fault("read_only")
	}
	if h.session != nil {
		// A real agent takes over from the owner's own simulation.
		if h.session.Owner != "practice" || c.ID == "practice" {
			return nil, fault("busy")
		}
		h.end("finished")
	}
	s := &access{
		ID: secret(), Ticket: secret(), Owner: c.ID, Name: c.Name,
		Task: task, Requested: mode, WantsImages: images || mode == "visual", Deadline: h.now().Add(requestLifetime),
		// An owner can choose the simulated window without enumerating real ones.
		Offered: map[string]window{demoID: demoWindow},
	}
	h.session = s
	h.cooldown[c.ID] = h.now().Add(5 * time.Second)
	h.log("requested", c.Name, "")
	return agentState(s), nil
}
func agentState(s *access) object {
	state := "waiting_for_owner"
	if s.Mode != "" {
		state = "ready"
	}
	o := object{"request_id": s.ID, "state": state}
	if s.untilStopped() {
		o["until_stopped"] = true
	} else {
		o["expires_at"] = s.Deadline.UTC().Format(time.RFC3339)
	}
	if s.Mode != "" {
		o["mode"] = s.Mode
		o["screenshots"] = s.Capture.Kind != ""
		if s.Capture.Kind != "" {
			o["source"] = s.Capture.Kind
			o["live"] = s.Capture.Still == ""
		}
		o["app"] = s.Selection.App
		if !s.Idle.IsZero() {
			o["idle_expires_at"] = s.Idle.UTC().Format(time.RFC3339)
		}
	}
	return o
}
func (h *hub) status(owner, id string, finish bool) (object, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	s := h.session
	if s == nil || s.Owner != owner || s.ID != id {
		return object{"state": "closed"}, nil
	}
	if finish {
		h.end("finished")
		return object{"state": "closed"}, nil
	}
	return agentState(s), nil
}

// Caller holds h.mu. The displayed list and the set of approvable targets
// must come from the same filtered snapshot.
func (s *access) offerWindows(native []window) []window {
	list := make([]window, 0, min(len(native), maxWindows)+1)
	for _, w := range native {
		w.App = short(w.App, 96)
		w.Title = short(w.Title, 160)
		if eligible(w) {
			list = append(list, w)
			if len(list) == maxWindows {
				break
			}
		}
	}
	if s.Requested != "visual" {
		list = append(list, demoWindow)
	}
	s.Offered = make(map[string]window, len(list))
	for _, w := range list {
		s.Offered[w.ID] = w
	}
	return list
}

func (h *hub) windows(ctx context.Context, ticket string) ([]window, error) {
	h.mu.Lock()
	h.expire()
	s := h.session
	if s == nil || s.Mode != "" || s.Requested == "visual" || s.Ticket != ticket {
		h.mu.Unlock()
		return nil, fault("expired")
	}
	h.mu.Unlock()
	if !h.device.TryLock() {
		return nil, fault("busy")
	}
	defer h.device.Unlock()
	var list []window
	if s.Owner != "practice" {
		ctx, cancel := context.WithTimeout(ctx, operationLimit)
		defer cancel()
		r, e := h.native(ctx, nativeCall{Op: "windows"})
		if e != nil {
			return nil, e
		}
		list = r.Windows
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	if h.session != s || s.Mode != "" {
		return nil, fault("expired")
	}
	return s.offerWindows(list), nil
}

// A human must select a target we actually offered for the current ticket.
// The approval ticket and the agent's request_id are independent capabilities.
func (h *hub) decide(ticket, win, mode string) error {
	return h.approve(input{Ticket: ticket, Window: win, Mode: mode}, false)
}
func (h *hub) approve(in input, phone bool) error {
	ticket, win, mode := in.Ticket, in.Window, in.Mode
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	s := h.session
	if s == nil || s.Ticket != ticket || s.Mode != "" {
		return fault("expired")
	}
	if mode == "deny" {
		h.end("denied")
		return nil
	}
	if s.Requested == "visual" {
		if phone || mode != "visual" {
			return fault("forbidden")
		}
		target, capture, err := s.visualGrant(in)
		if err != nil {
			return err
		}
		s.Capture = capture
		h.grant(s, target, mode)
		return nil
	}
	if mode != "read" && mode != "control" {
		return fault("invalid_request")
	}
	if mode == "control" && (s.Requested == "read" || h.cfg.Preferences.ReadOnly) {
		return fault("read_only")
	}
	target, ok := s.Offered[win]
	if !ok {
		return fault("unknown_window")
	}
	if in.Screenshots {
		if phone || !s.WantsImages || (win != demoID && platformName() == "Linux") {
			return fault("forbidden")
		}
		s.Capture = captureState{Kind: "window"}
	}
	h.grant(s, target, mode)
	return nil
}

func (h *hub) grant(s *access, target window, mode string) {
	s.Selection = target
	s.Offered = nil
	s.Mode = mode
	now := h.now()
	if h.cfg.Preferences.UntilStopped && mode != "visual" {
		s.Deadline = time.Time{}
	} else {
		s.Deadline = now.Add(time.Duration(h.cfg.Preferences.Minutes) * time.Minute)
	}
	s.touch(now)
	h.log("granted", s.Name, target.App)
	if s.Capture.Kind != "" {
		h.log("images_enabled", s.Name, target.App)
	}
}

// Controls and images share one device and the same grant check. On success
// the caller owns both locks and must defer unlockGrant. Drop h.mu while
// waiting on the device so Stop can interrupt the operation.
func (h *hub) lockGrant(owner, id string) (*access, error) {
	if !h.device.TryLock() {
		return nil, fault("busy")
	}
	h.mu.Lock()
	h.expire()
	s := h.session
	if s == nil || s.Owner != owner || s.ID != id {
		h.unlockGrant()
		return nil, fault("closed")
	}
	if s.Mode == "" {
		h.unlockGrant()
		return nil, fault("waiting_for_owner")
	}
	return s, nil
}

func (h *hub) unlockGrant() {
	h.mu.Unlock()
	h.device.Unlock()
}

func (h *hub) operate(ctx context.Context, owner, id, op, ref, value string) (object, error) {
	s, err := h.lockGrant(owner, id)
	if err != nil {
		return nil, err
	}
	defer h.unlockGrant()
	if s.Mode == "visual" {
		return nil, fault("images_only")
	}
	q := nativeCall{Op: op, Window: s.Selection.ID}
	if op != "read" {
		if s.Mode != "control" || h.cfg.Preferences.ReadOnly {
			return nil, fault("read_only")
		}
		el, ok := s.Refs[ref]
		if !ok {
			return nil, fault("stale")
		}
		switch op {
		case "press":
			if !el.Press {
				return nil, fault("unsupported")
			}
		case "scroll":
			if !el.Scroll || value != "up" && value != "down" {
				return nil, fault("unsupported")
			}
			q.Value = value
		case "fill":
			if !el.Edit || !validText(value) {
				return nil, fault("unsupported")
			}
			q.Value = value
		default:
			return nil, fault("unsupported")
		}
		q.Ref = el.Ref
	}
	// No replay of a mutating action or references from a previous snapshot.
	s.Refs = nil
	var r nativeResponse
	if s.Selection.ID == demoID {
		r, err = s.Pad.run(q)
	} else {
		ttl := s.operationTimeout(h.now())
		if ttl <= 0 {
			h.end("expired")
			return nil, fault("expired")
		}
		ctx, cancel := context.WithTimeout(ctx, ttl)
		s.Cancel = cancel
		h.mu.Unlock()
		r, err = h.native(ctx, q)
		ctxErr := ctx.Err()
		cancel()
		h.mu.Lock()
		h.expire()
		if h.session != s {
			return nil, fault("closed")
		}
		s.Cancel = nil
		if ctxErr != nil {
			h.end("interrupted")
			return nil, fault("interrupted")
		}
	}
	if err != nil {
		h.log("action_failed", s.Name, s.Selection.App)
		if err != fault("stale") && err != fault("unsupported") {
			h.end("interrupted")
		}
		return nil, err
	}
	s.touch(h.now())
	h.log(op, s.Name, s.Selection.App)
	if op != "read" {
		return object{"state": "done", "refresh_required": true}, nil
	}
	return s.controlSnapshot(r), nil
}

// Keep only the handle and permitted actions between reads. Labels and
// field values belong in this response, even if the grant stays open.
type actionRef struct {
	Ref                 string
	Press, Edit, Scroll bool
}

func (s *access) controlSnapshot(r nativeResponse) object {
	var handles [maxControls]string
	actions := 0
	out := make([]control, 0, min(len(r.Controls), maxControls))
	for _, c := range r.Controls {
		if len(out) == maxControls {
			r.Truncated = true
			break
		}
		if c.Role == "password" || c.Role == "secure" {
			continue
		}
		c.Role = short(c.Role, 48)
		c.Name = short(c.Name, 160)
		c.Value = short(c.Value, 500)
		if s.Mode != "control" || c.Ref == "" {
			c.Press = false
			c.Edit = false
			c.Scroll = false
		}
		if c.Press || c.Edit || c.Scroll {
			handles[len(out)] = c.Ref
			actions++
		}
		c.Ref = ""
		out = append(out, c)
	}
	// Calculate the revision before attaching fresh single-use references.
	hash := sha256.New()
	hash.Write([]byte(s.ID))
	_ = json.NewEncoder(hash).Encode(out)
	revision := base64.RawURLEncoding.EncodeToString(hash.Sum(nil))[:20]
	if actions > 0 {
		s.Refs = make(map[string]actionRef, actions)
		for i := range out {
			if handles[i] != "" {
				c := &out[i]
				c.Ref = secret()[:16]
				s.Refs[c.Ref] = actionRef{handles[i], c.Press, c.Edit, c.Scroll}
			}
		}
	}
	return object{"controls": out, "truncated": r.Truncated, "app": s.Selection.App, "mode": s.Mode, "revision": revision}
}

func (h *hub) snapshot(phone bool) object {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	s := h.session
	var current object
	if s != nil {
		current = object{"ticket": s.Ticket, "agent": s.Name, "task": s.Task, "requested": s.Requested, "mode": s.Mode, "app": s.Selection.App, "title": s.Selection.Title, "expires": millis(s.Deadline), "idle": millis(s.Idle), "practice": s.Owner == "practice"}
		current["recent"] = s.Recent
		current["untilStopped"] = s.untilStopped()
		if !phone && s.Capture.Pending != nil {
			current["frame"] = s.Capture.Pending.ID
		}
		current["wantsImages"] = s.WantsImages
		current["capture"] = s.Capture.Kind
		current["still"] = s.Capture.Still != ""
		current["shots"] = s.Capture.Count
		if s.Selection.ID == demoID {
			current["pad"] = s.Pad
		}
	}
	p := h.cfg.Preferences
	o := object{"now": millis(h.now()), "preferences": p, "session": current, "paused": h.paused || h.locked, "locked": h.locked && !h.paused, "version": version}
	if phone {
		return o
	}
	agents := []object{}
	for _, a := range h.cfg.Agents {
		agents = append(agents, object{"id": a.ID, "name": a.Name, "added": a.Added, "seen": millis(h.lastSeen[a.ID]), "remote": a.Remote})
	}
	o["agents"] = agents
	o["events"] = h.logbook
	o["remote"] = h.remote
	o["paired"] = h.phoneHash != ""
	if h.phoneHash != "" {
		o["phoneExpires"] = millis(h.phoneExpires)
	}
	return o
}
