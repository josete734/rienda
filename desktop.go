package main

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Native bridges retain the actual accessibility handles. Window identifiers never
// cross the MCP boundary; agents receive one-use references to a single snapshot.
type window struct {
	ID    string `json:"id"`
	App   string `json:"app"`
	Title string `json:"title"`
}
type control struct {
	Ref    string `json:"ref,omitempty"`
	Role   string `json:"role"`
	Name   string `json:"name,omitempty"`
	Value  string `json:"value,omitempty"`
	Press  bool   `json:"press,omitempty"`
	Edit   bool   `json:"edit,omitempty"`
	Scroll bool   `json:"scroll,omitempty"`
}
type nativeCall struct {
	ID       string `json:"id,omitempty"`
	Op       string `json:"op"`
	Window   string `json:"window,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Value    string `json:"value,omitempty"`
	URL      string `json:"url,omitempty"`
	Status   string `json:"status,omitempty"`
	Language string `json:"language,omitempty"`
}
type nativeResponse struct {
	ID        string    `json:"id,omitempty"`
	Op        string    `json:"op,omitempty"`
	Error     string    `json:"error,omitempty"`
	Windows   []window  `json:"windows,omitempty"`
	Controls  []control `json:"controls,omitempty"`
	Image     string    `json:"image,omitempty"`
	Truncated bool      `json:"truncated,omitempty"`
}
type driver interface {
	call(context.Context, nativeCall) (nativeResponse, error)
}

func (h *hub) native(ctx context.Context, q nativeCall) (nativeResponse, error) {
	if h.driver == nil {
		return nativeResponse{}, fault("bridge_unavailable")
	}
	r, e := h.driver.call(ctx, q)
	if e != nil {
		return nativeResponse{}, fault("bridge_unavailable")
	}
	switch r.Error {
	case "":
		return r, nil
	case "capture_permission", "capture_unavailable", "permission", "locked", "stale", "unsupported", "bridge_unavailable", "not_found", "action_failed", "protected", "no_desktop", "timeout", "closed":
		return nativeResponse{}, fault(r.Error)
	default:
		return nativeResponse{}, fault("bridge_error")
	}
}

// Additional guardrails, not a sandbox. The owner must only share a trusted app.
// Native adapters additionally exclude password fields and their own process.
func eligible(w window) bool {
	if w.ID == "" || w.App == "" || w.ID == demoID || len(w.ID) > 512 {
		return false
	}
	a := strings.ToLower(w.App)
	for _, s := range []string{"rienda", "1password", "bitwarden", "lastpass", "dashlane", "keepass", "passwords", "keychain", "credentialui", "securityagent", "loginwindow", "logonui", "polkit", "pinentry", "terminal", "powershell", "cmd.exe", "pwsh", "conhost", "iterm", "alacritty", "kitty", "wezterm", "ghostty", "xterm", "system settings", "system preferences", "task manager", "regedit", "consent.exe", "sudo", "contraseñas", "keyring", "authenticator"} {
		if strings.Contains(a, s) {
			return false
		}
	}
	t := strings.ToLower(w.Title)
	for _, s := range []string{"rienda", "1password", "bitwarden", "keepass", "password manager", "passwords", "security & privacy", "administrador de contraseñas", "llavero", "windows security"} {
		if strings.Contains(t, s) {
			return false
		}
	}
	return true
}

func validText(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 1024 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

const demoID = "rienda:practice"

var demoWindow = window{ID: demoID, App: "Rienda practice", Title: "Practice"}

type pad struct {
	Text string `json:"text"`
	On   bool   `json:"on"`
}

func (p *pad) run(q nativeCall) (nativeResponse, error) {
	switch q.Op {
	case "read":
		v := "off"
		if p.On {
			v = "on"
		}
		return nativeResponse{Controls: []control{
			{Ref: "1", Role: "text", Name: "Note", Value: p.Text, Edit: true},
			{Ref: "2", Role: "button", Name: "Light", Value: v, Press: true},
		}}, nil
	case "press":
		if q.Ref == "2" {
			p.On = !p.On
			return nativeResponse{}, nil
		}
	case "fill":
		if q.Ref == "1" {
			p.Text = q.Value
			return nativeResponse{}, nil
		}
	}
	return nativeResponse{}, fault("unsupported")
}
