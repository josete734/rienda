package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Serve is optional. Only a separate, temporary loopback listener is forwarded.
// No persistent serve, no Funnel, and no wildcard bind or automatic elevation.
const tailPort = "8443"

var tailName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,180}[.]ts[.]net$`)

type network struct {
	app *application
	mu  sync.Mutex
	run *relay
}
type relay struct {
	server *http.Server
	cancel context.CancelFunc
	done   chan struct{}
}

func tailscaleCLI() string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{"/opt/homebrew/bin/tailscale", "/usr/local/bin/tailscale", "/Applications/Tailscale.app/Contents/MacOS/Tailscale"}
	case "windows":
		if dir := os.Getenv("ProgramFiles"); dir != "" {
			candidates = []string{filepath.Join(dir, "Tailscale", "tailscale.exe")}
		}
	default:
		candidates = []string{"/usr/bin/tailscale", "/usr/local/bin/tailscale"}
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p
		}
	}
	if p, e := exec.LookPath("tailscale"); e == nil && filepath.IsAbs(p) {
		return p
	}
	return ""
}

func (n *network) start(parent context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.run != nil {
		return nil
	}
	cli := tailscaleCLI()
	if cli == "" {
		return fault("tailscale_missing")
	}
	ctx, cancel := context.WithTimeout(parent, 16*time.Second)
	defer cancel()
	var status struct {
		BackendState string
		Self         struct{ DNSName string }
	}
	raw, err := exec.CommandContext(ctx, cli, "status", "--json").Output()
	if err != nil || json.Unmarshal(raw, &status) != nil || status.BackendState != "Running" {
		return fault("tailscale_offline")
	}
	name := strings.ToLower(strings.TrimSuffix(status.Self.DNSName, "."))
	if !tailName.MatchString(name) {
		return fault("tailscale_dns")
	}
	// Leave existing site and proxy settings alone, even on a different profile.
	existing, e := exec.CommandContext(ctx, cli, "serve", "status", "--json").Output()
	if e != nil || !json.Valid(existing) {
		return fault("tailscale_check")
	}
	if bytes.Contains(existing, []byte(`"`+tailPort+`"`)) || bytes.Contains(existing, []byte(":"+tailPort)) {
		return fault("tailscale_busy")
	}
	origin := "https://" + name + ":" + tailPort
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return fault("network_unavailable")
	}
	server := httpServer(n.app.handler(companion, origin))
	probe := secret()
	routes := server.Handler
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == name+":"+tailPort && r.URL.Path == "/ready" && r.Method == "HEAD" {
			w.Header().Set("X-Rienda-Probe", probe)
			w.WriteHeader(204)
			return
		}
		routes.ServeHTTP(w, r)
	})
	procCtx, kill := context.WithCancel(context.Background())
	cmd := exec.CommandContext(procCtx, cli, "serve", "--https="+tailPort, "http://"+listener.Addr().String())
	if cmd.Start() != nil {
		kill()
		_ = listener.Close()
		return fault("network_unavailable")
	}
	run := &relay{server: server, cancel: kill, done: make(chan struct{})}
	n.run = run
	go func() { _ = server.Serve(listener); kill() }()
	go func() {
		_ = cmd.Wait()
		_ = server.Close()
		close(run.done)
		n.mu.Lock()
		defer n.mu.Unlock()
		if n.run == run {
			n.disconnect()
		}
	}()
	// Confirm *this* foreground route over trusted HTTPS before generating links.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		select {
		case <-ctx.Done():
			n.disconnect()
			return fault("tailscale_timeout")
		case <-run.done:
			n.disconnect()
			return fault("tailscale_denied")
		case <-time.After(300 * time.Millisecond):
			req, _ := http.NewRequestWithContext(ctx, "HEAD", origin+"/ready", nil)
			res, e := client.Do(req)
			if e != nil {
				continue
			}
			_ = res.Body.Close()
			if res.StatusCode == 204 && res.Header.Get("X-Rienda-Probe") == probe {
				h := n.app.h
				h.mu.Lock()
				h.remote = origin
				h.log("online", "", "")
				h.mu.Unlock()
				return nil
			}
		}
	}
}
func (n *network) disconnect() {
	if n.run == nil {
		return
	}
	run := n.run
	n.run = nil
	h := n.app.h
	h.mu.Lock()
	if h.remote != "" {
		h.remote = ""
		h.inviteHash = ""
		h.phoneHash = ""
		h.end("stopped")
		h.log("offline", "", "")
	}
	h.mu.Unlock()
	run.cancel()
	_ = run.server.Close()
	<-run.done
}
func (n *network) stop() { n.mu.Lock(); defer n.mu.Unlock(); n.disconnect() }
