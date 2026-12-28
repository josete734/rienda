package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func platformName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		return "Linux"
	}
}

// Terminal messages follow the session locale. The panel has its own setting.
func say(en, es string) string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			if strings.HasPrefix(v, "es") {
				return es
			}
			break
		}
	}
	return en
}

var (
	errPort = errors.New(say("Another app is using port "+agentPort+". Close it and open Rienda again.",
		"Otra aplicación usa el puerto "+agentPort+". Ciérrala y vuelve a abrir Rienda."))
	errSettings = errors.New(say("Rienda can't read its settings. Move or delete this file and open Rienda again",
		"Rienda no puede leer sus ajustes. Mueve o borra este archivo y vuelve a abrir Rienda"))
)

// The desktop hosts read these codes to explain a failed start.
func exitCode(err error) int {
	switch {
	case errors.Is(err, errPort):
		return 3
	case errors.Is(err, errSettings):
		return 4
	}
	return 1
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("Rienda", version)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--stdio" {
		if err := stdio(os.Stdin, os.Stdout, os.Getenv("RIENDA_TOKEN")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	hosted := len(os.Args) == 2 && os.Args[1] == "--desktop"
	if len(os.Args) > 1 && !hosted {
		fmt.Fprintln(os.Stderr, say("Usage:", "Uso:"), "rienda [--version | --stdio]")
		os.Exit(2)
	}
	if err := run(hosted); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

func run(hosted bool) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := loadConfig(path)
	if err != nil {
		return err
	}
	ctx, quit := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer quit()
	h := newHub(cfg, path, nil)
	a := &application{h: h, mcpURL: "http://127.0.0.1:" + agentPort, quit: quit}
	a.network = &network{app: a}
	agent, e := net.Listen("tcp4", "127.0.0.1:"+agentPort)
	if e != nil {
		if wakeInstance(a.mcpURL) {
			return nil
		}
		if hosted {
			// The host explains this failure in the owner's language.
			_ = json.NewEncoder(os.Stdout).Encode(h.hostStatus())
		}
		return errPort
	}
	defer agent.Close()
	admin, e := listenDashboard(localPort)
	if e != nil {
		return fmt.Errorf(say("Rienda couldn't open its local panel: %w", "Rienda no ha podido abrir su panel local: %w"), e)
	}
	defer admin.Close()
	a.adminURL = "http://" + admin.Addr().String()
	var host *pipeBridge
	if hosted {
		events := make(chan string, 8)
		host = newPipe(os.Stdin, os.Stdout, func(msg string) { events <- msg })
		h.driver = host
		a.focus = func(link string) { _ = host.send(nativeCall{Op: "open", URL: link}) }
		go func() {
			for {
				select {
				case ev := <-events:
					switch ev {
					case "open":
						a.focus(a.launch())
					case "stop":
						h.setPaused(true)
					case "lock":
						h.setLocked(true)
					case "unlock":
						h.setLocked(false)
					case "quit":
						quit()
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	} else {
		d, open, closeDesktop, err := standalone(ctx)
		if err != nil {
			return err
		}
		defer closeDesktop()
		h.driver = d
		a.focus = open
	}
	controllers := httpServer(a.handler(ownerUI, a.adminURL))
	agents := httpServer(a.handler(agentAPI, a.mcpURL))
	failed := make(chan error, 2)
	go func() { failed <- controllers.Serve(admin) }()
	go func() { failed <- agents.Serve(agent) }()
	defer func() {
		h.setPaused(true)
		a.network.stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = agents.Shutdown(shutdown)
		_ = controllers.Shutdown(shutdown)
	}()
	a.focus(a.launch())
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var last nativeCall
	for {
		select {
		case <-ctx.Done():
			return nil
		case e := <-failed:
			return e
		case <-t.C:
			h.tick()
		case <-h.changed:
		}
		if status := h.hostStatus(); host != nil && status != last {
			last = status
			if err := host.send(status); err != nil {
				return err
			}
		}
	}
}

// What the menu bar or tray shows. The owner's own simulation needs no notice.
func (h *hub) hostStatus() nativeCall {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := "idle"
	if s := h.session; h.paused || h.locked {
		state = "paused"
	} else if s != nil && s.Owner != "practice" {
		state = s.Mode
		if s.Capture.Kind != "" && s.Mode != "visual" {
			state += "_images"
		}
		if state == "" {
			state = "pending"
		}
	}
	return nativeCall{Op: "status", Status: state, Language: h.cfg.Preferences.Language}
}

// The MCP address is part of the client configuration. The dashboard can
// instead use an OS-assigned port without touching another local service.
func listenDashboard(preferred string) (net.Listener, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:"+preferred)
	if err != nil {
		return net.Listen("tcp4", "127.0.0.1:0")
	}
	return listener, nil
}

func wakeInstance(mcpOrigin string) bool {
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	info, err := client.Head(mcpOrigin + "/.well-known/rienda")
	if err != nil {
		return false
	}
	info.Body.Close()
	port, err := strconv.Atoi(info.Header.Get("X-Rienda-Panel-Port"))
	if info.StatusCode != 204 || err != nil || port < 1024 || port > 65535 || strconv.Itoa(port) == agentPort {
		return false
	}
	req, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(port)+"/open", nil)
	req.Header.Set("X-Rienda-Open", "1")
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 204 && res.Header.Get("X-Rienda-Instance") == "1"
}
