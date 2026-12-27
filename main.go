package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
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

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("Rienda", version)
		return
	}
	hosted := len(os.Args) == 2 && os.Args[1] == "--desktop"
	if len(os.Args) > 1 && !hosted {
		fmt.Fprintln(os.Stderr, "Usage: rienda [--version]")
		os.Exit(2)
	}
	if err := run(hosted); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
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
	a := &application{h: h, adminURL: "http://127.0.0.1:" + localPort, mcpURL: "http://127.0.0.1:" + agentPort, quit: quit}
	a.network = &network{app: a}
	admin, e := net.Listen("tcp4", "127.0.0.1:"+localPort)
	if e != nil {
		if wakeInstance(a.adminURL) {
			return nil
		}
		return errors.New("Rienda cannot open its local dashboard (port " + localPort + " is in use)")
	}
	defer admin.Close()
	agent, e := net.Listen("tcp4", "127.0.0.1:"+agentPort)
	if e != nil {
		return errors.New("Rienda cannot start the local MCP listener (port " + agentPort + " is in use)")
	}
	defer agent.Close()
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
	last := ""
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
		state := "idle"
		h.mu.Lock()
		if h.paused {
			state = "paused"
		} else if h.session != nil {
			if h.session.Mode == "" {
				state = "pending"
			} else {
				state = h.session.Mode
			}
		}
		h.mu.Unlock()
		if host != nil && state != last {
			last = state
			if err := host.send(nativeCall{Op: "status", Status: state}); err != nil {
				return err
			}
		}
	}
}

func wakeInstance(origin string) bool {
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, _ := http.NewRequest("POST", origin+"/open", nil)
	req.Header.Set("X-Rienda-Open", "1")
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 204 && res.Header.Get("X-Rienda-Instance") == "1"
}
