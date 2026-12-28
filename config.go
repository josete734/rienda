package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	version   = "0.4.0"
	localPort = "47821"
	agentPort = "47822"
	maxAgents = 16
)

type credential struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Digest string `json:"digest"`
	Added  int64  `json:"added"`
	Remote bool   `json:"remote,omitempty"`
}

type preferences struct {
	Device       string `json:"device"`
	Minutes      int    `json:"minutes"`
	UntilStopped bool   `json:"untilStopped"`
	ReadOnly     bool   `json:"readOnly"`
	Language     string `json:"language"`
	Theme        string `json:"theme"`
}

type configuration struct {
	Preferences preferences  `json:"preferences"`
	Agents      []credential `json:"agents"`
}

func secret() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func digest(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func loadConfig(path string) (configuration, error) {
	host, _ := os.Hostname()
	host = short(strings.TrimSuffix(host, ".local"), 48)
	if strings.TrimSpace(host) == "" {
		host = "My computer"
	}
	cfg := configuration{Preferences: preferences{Device: host, Minutes: 5, Language: "auto", Theme: "auto"}}
	if path == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("%w: %v", errSettings, err)
	}
	if err = json.Unmarshal(b, &cfg); err != nil || !cfg.Preferences.valid() || len(cfg.Agents) > maxAgents {
		return cfg, fmt.Errorf("%w: %s", errSettings, path)
	}
	return cfg, nil
}

// Persist only hashes. Capabilities, recent activity and remote access don't survive exit.
func persist(path string, cfg configuration) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func short(s string, max int) string {
	// Most labels need no changes. Only scan for a rune boundary if the
	// byte length could exceed the limit, and release long backing strings.
	if len(s) > max {
		for i := range s {
			if max <= 0 {
				s = strings.Clone(s[:i])
				break
			}
			max--
		}
	}
	s = strings.Map(func(c rune) rune {
		if unicode.Is(unicode.Cf, c) || unicode.IsControl(c) {
			return ' '
		}
		return c
	}, s)
	return strings.TrimSpace(s)
}
func labelOK(s string, max int) bool {
	return utf8.ValidString(s) && s != "" && s == short(s, max)
}
func (p preferences) valid() bool {
	if !labelOK(p.Device, 48) {
		return false
	}
	switch p.Minutes {
	case 2, 5, 10, 15:
	default:
		return false
	}
	switch p.Theme {
	case "light", "dark", "auto":
	default:
		return false
	}
	switch p.Language {
	case "en", "es", "auto":
	default:
		return false
	}
	return true
}

func (h *hub) addAgent(name string, remote bool) (credential, string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var empty credential
	if remote && h.remote == "" {
		return empty, "", fault("offline")
	}
	if !labelOK(name, 36) || len(h.cfg.Agents) >= maxAgents {
		return empty, "", fault("invalid_agent")
	}
	for _, k := range h.cfg.Agents {
		if strings.EqualFold(name, k.Name) {
			return empty, "", fault("name_taken")
		}
	}
	raw := "rn_" + secret()
	c := credential{ID: secret()[:16], Name: name, Digest: digest(raw), Added: h.now().UnixMilli(), Remote: remote}
	next := h.cfg
	next.Agents = append(append([]credential{}, next.Agents...), c)
	if err := persist(h.path, next); err != nil {
		return empty, "", fault("save_failed")
	}
	h.cfg = next
	h.log("agent_added", name, "")
	return c, raw, nil
}
func (h *hub) revoke(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, c := range h.cfg.Agents {
		if c.ID != id {
			continue
		}
		next := h.cfg
		next.Agents = append(append([]credential{}, next.Agents[:i]...), next.Agents[i+1:]...)
		if err := persist(h.path, next); err != nil {
			return fault("save_failed")
		}
		h.cfg = next
		delete(h.lastSeen, id)
		delete(h.cooldown, id)
		if h.session != nil && h.session.Owner == id {
			h.end("revoked")
		}
		h.log("agent_revoked", c.Name, "")
		return nil
	}
	return fault("not_found")
}
func (h *hub) configure(p preferences) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !p.valid() {
		return fault("invalid_settings")
	}
	next := h.cfg
	next.Preferences = p
	if err := persist(h.path, next); err != nil {
		return fault("save_failed")
	}
	if s := h.session; s != nil {
		// Invalidate outstanding dialogs instead of accepting an approval
		// showing a different duration or permission on another device.
		old := h.cfg.Preferences
		changedOffer := s.Mode == "" && (p.Minutes != old.Minutes || p.UntilStopped != old.UntilStopped ||
			p.ReadOnly && s.Requested == "control")
		shortened := s.untilStopped() && !p.UntilStopped || p.Minutes < old.Minutes
		if changedOffer || p.ReadOnly && s.Mode == "control" || shortened {
			h.end("settings_changed")
		}
	}
	h.cfg = next
	return nil
}

type fault string

func (e fault) Error() string { return string(e) }
func millis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}
func configPath() (string, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return "", fmt.Errorf("user settings: %w", e)
	}
	return filepath.Join(dir, "Rienda", "settings.json"), nil
}
