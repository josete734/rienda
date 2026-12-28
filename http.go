package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed ui/index.html ui/app.js ui/strings.js ui/vision.js ui/style.css ui/icon.svg ui/cord.webp
var assets embed.FS

type application struct {
	h                     *hub
	adminURL              string
	mcpURL                string
	focus                 func(string)
	quit                  func()
	network               *network
	mu                    sync.Mutex
	launchHash, ownerHash string
	launchUntil, opened   time.Time
}

// A short-lived, single-use launch ticket travels in the URL fragment. It never
// reaches HTTP request logs or the query string. A new window replaces the old one.
func (a *application) launch() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	code := secret()
	a.launchHash = digest(code)
	a.launchUntil = a.h.now().Add(time.Minute)
	a.opened = a.h.now()
	return a.adminURL + "/#open/" + code
}
func (a *application) owner(raw string, exchange bool) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !exchange {
		return "", matches(raw, a.ownerHash)
	}
	if !matches(raw, a.launchHash) || !a.h.now().Before(a.launchUntil) {
		return "", false
	}
	token := "owner_" + secret()
	a.ownerHash = digest(token)
	a.launchHash = ""
	return token, true
}

func (h *hub) invite(untilUnpaired bool) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.locked {
		return "", fault("locked")
	}
	if h.remote == "" {
		return "", fault("offline")
	}
	code := secret()
	h.inviteHash = digest(code)
	h.inviteUntilUnpaired = untilUnpaired
	h.inviteExpires = h.now().Add(2 * time.Minute)
	return h.remote + "/phone#pair/" + code, nil
}
func (h *hub) phone(raw string, exchange bool) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire()
	if h.remote == "" {
		return "", false
	}
	if !exchange {
		return "", matches(raw, h.phoneHash)
	}
	if !matches(raw, h.inviteHash) {
		return "", false
	}
	h.inviteHash = ""
	t := "phone_" + secret()
	h.phoneHash = digest(t)
	h.phoneExpires = h.now().Add(8 * time.Hour)
	if h.inviteUntilUnpaired {
		h.phoneExpires = time.Time{}
	}
	h.inviteUntilUnpaired = false
	h.log("phone_paired", "", "")
	return t, true
}
func (h *hub) unpair() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.phoneHash = ""
	h.inviteHash = ""
	h.log("phone_revoked", "", "")
	if h.session != nil {
		h.end("stopped")
	}
}

// The dashboard and agent endpoints are different listeners. Only the private
// network listener includes the phone surface, never the owner's admin routes.
type surface int

const (
	ownerUI surface = iota
	agentAPI
	companion
)

func (a *application) handler(kind surface, origin string) http.Handler {
	expected := strings.SplitN(origin, "://", 2)[1]
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Cache-Control", "no-store")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'")
		capture := "()"
		if kind == ownerUI {
			capture = "(self)"
		}
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), display-capture="+capture)
		if !strings.EqualFold(r.Host, expected) || r.URL.RawQuery != "" || r.URL.RawPath != "" ||
			len(r.Header.Values("Origin")) > 1 || (len(r.Header.Values("Origin")) == 1 && r.Header.Get("Origin") != origin) ||
			r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Method != "GET" {
			w.WriteHeader(403)
			return
		}
		path := r.URL.Path
		// Local second-launch discovery. No tickets, no redirects and no
		// controller routes on the agent or private-network listener.
		if kind == agentAPI && path == "/.well-known/rienda" && r.Method == "HEAD" && r.Header.Get("Origin") == "" {
			header.Set("X-Rienda-Panel-Port", strings.TrimPrefix(a.adminURL, "http://127.0.0.1:"))
			w.WriteHeader(204)
			return
		}
		if kind != ownerUI && path == "/mcp" {
			a.h.mcp(w, r, kind == companion)
			return
		}
		if kind == agentAPI {
			w.WriteHeader(404)
			return
		}
		if kind == ownerUI && path == "/open" && r.Method == "POST" && r.Header.Get("Origin") == "" && r.Header.Get("X-Rienda-Open") == "1" {
			a.mu.Lock()
			allowed := a.h.now().Sub(a.opened) > time.Second
			a.mu.Unlock()
			if allowed && a.focus != nil {
				a.focus(a.launch())
			}
			w.Header().Set("X-Rienda-Instance", "1")
			w.WriteHeader(204)
			return
		}
		if r.Method == "GET" || r.Method == "HEAD" {
			if path == "/" || path == "/phone" {
				path = "/index.html"
			}
			switch path {
			case "/index.html":
				header.Set("Content-Type", "text/html; charset=utf-8")
			case "/app.js", "/strings.js", "/vision.js":
				header.Set("Content-Type", "text/javascript; charset=utf-8")
			case "/style.css":
				header.Set("Content-Type", "text/css")
			case "/icon.svg":
				header.Set("Content-Type", "image/svg+xml")
			case "/cord.webp":
				header.Set("Content-Type", "image/webp")
			default:
				w.WriteHeader(404)
				return
			}
			data, e := assets.ReadFile("ui" + path)
			if e != nil {
				w.WriteHeader(404)
				return
			}
			if r.Method == "GET" {
				_, _ = w.Write(data)
			}
			return
		}
		if r.Method != "POST" || !strings.HasPrefix(path, "/api/") {
			w.WriteHeader(404)
			return
		}
		// Read even short authentication requests before replying. Closing a
		// socket with client bytes still in flight can reset it on Windows.
		limit := int64(8192)
		if kind == ownerUI && (path == "/api/decide" || path == "/api/frame") {
			if _, ok := a.owner(bearer(r), false); !ok {
				w.WriteHeader(401)
				return
			}
			limit = maxFrameBytes + 8192
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil {
			w.WriteHeader(413)
			return
		}
		if !jsonBody(r) {
			w.WriteHeader(415)
			return
		}
		action := strings.TrimPrefix(path, "/api/")
		if action == "bootstrap" {
			var body map[string]json.RawMessage
			if json.Unmarshal(data, &body) != nil || body == nil || len(body) != 0 {
				respond(w, 400, object{"error": "invalid_request"})
				return
			}
		}
		auth := a.owner
		if kind == companion {
			auth = a.h.phone
		}
		raw := bearer(r)
		token, ok := auth(raw, action == "bootstrap")
		if !ok {
			respond(w, 401, object{"error": "unauthorized"})
			return
		}
		if action == "bootstrap" {
			respond(w, 200, object{"token": token})
			return
		}
		var in input
		d := json.NewDecoder(bytes.NewReader(data))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
			respond(w, 400, object{"error": "invalid_request"})
			return
		}
		out, e := a.manage(r.Context(), action, in, kind == companion)
		if e != nil {
			var f fault
			if !errors.As(e, &f) {
				f = "failed"
			}
			respond(w, 400, object{"error": string(f)})
			return
		}
		if out == nil {
			out = object{"ok": true}
		}
		respond(w, 200, out)
	})
}

type input struct {
	UntilUnpaired bool        `json:"untilUnpaired"`
	Screenshots   bool        `json:"screenshots"`
	Live          bool        `json:"live"`
	Image         string      `json:"image"`
	Source        string      `json:"source"`
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Ticket        string      `json:"ticket"`
	Window        string      `json:"window"`
	Mode          string      `json:"mode"`
	Preferences   preferences `json:"preferences"`
	Enabled       bool        `json:"enabled"`
	Remote        bool        `json:"remote"`
}

func (a *application) manage(ctx context.Context, action string, in input, phone bool) (object, error) {
	h := a.h
	switch action {
	case "status":
		o := h.snapshot(phone)
		if !phone {
			o["mcp"] = a.mcpURL + "/mcp"
			o["platform"] = platformName()
		}
		return o, nil
	case "windows":
		windows, e := h.windows(ctx, in.Ticket)
		return object{"windows": windows}, e
	case "decide":
		return nil, h.approve(in, phone)
	case "stop":
		h.stop("stopped")
		return nil, nil
	case "try":
		return h.tryPad(ctx)
	}
	if phone {
		return nil, fault("forbidden")
	}
	switch action {
	case "sources", "preview":
		return h.visualPreview(ctx, action, in)
	case "frame":
		return nil, h.submitFrame(in)
	case "stop_stream":
		return nil, h.stopStream(in.Ticket)
	case "add":
		c, t, e := h.addAgent(strings.TrimSpace(in.Name), in.Remote)
		return object{"id": c.ID, "token": t}, e
	case "revoke":
		return nil, h.revoke(in.ID)
	case "preferences":
		return nil, h.configure(in.Preferences)
	case "pause":
		h.setPaused(in.Enabled)
		return nil, nil
	case "clear":
		h.mu.Lock()
		h.logbook = nil
		h.mu.Unlock()
		return nil, nil
	case "invite":
		link, e := h.invite(in.UntilUnpaired)
		if e != nil {
			return nil, e
		}
		return object{"link": link, "qr": qrData(link)}, nil
	case "cancel_invite":
		h.mu.Lock()
		h.inviteHash = ""
		h.mu.Unlock()
		return nil, nil
	case "unpair":
		h.unpair()
		return nil, nil
	case "network":
		if a.network == nil {
			return nil, fault("network_unavailable")
		}
		if in.Enabled {
			return nil, a.network.start(ctx)
		}
		a.network.stop()
		return nil, nil
	case "permission":
		if !h.device.TryLock() {
			return nil, fault("busy")
		}
		defer h.device.Unlock()
		ctx, cancel := context.WithTimeout(ctx, operationLimit)
		defer cancel()
		_, e := h.native(ctx, nativeCall{Op: "permission"})
		return nil, e
	case "practice":
		h.mu.Lock()
		mode := "control"
		if h.cfg.Preferences.ReadOnly {
			mode = "read"
		}
		h.mu.Unlock()
		_, e := h.request(credential{ID: "practice", Name: "Rienda"}, "Practice", mode)
		return nil, e
	case "quit":
		h.setPaused(true)
		if a.quit != nil {
			a.quit()
		}
		return nil, nil
	}
	return nil, fault("not_found")
}

// The practice client has no credentials in the agent store and cannot target
// a real window. It uses the same approval, read and action paths as MCP.
func (h *hub) tryPad(ctx context.Context) (object, error) {
	h.mu.Lock()
	s := h.session
	if s == nil || s.Owner != "practice" || s.Selection.ID != demoID {
		h.mu.Unlock()
		return nil, fault("closed")
	}
	id := s.ID
	mode := s.Mode
	h.mu.Unlock()
	client := credential{ID: "practice"}
	args := map[string]string{"request_id": id}
	read, e := h.invoke(ctx, client, "read_window", args)
	if e != nil {
		return nil, e
	}
	if mode == "control" {
		elements := read["controls"].([]control)
		args["ref"] = elements[1].Ref
		if _, e = h.invoke(ctx, client, "press", args); e != nil {
			return nil, e
		}
	}
	return object{"mode": mode}, nil
}

func httpServer(handler http.Handler) *http.Server {
	return &http.Server{Handler: handler, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
}
