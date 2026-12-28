package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
)

//go:embed native/linux/bridge.py
var linuxSource string

type linuxBridge struct {
	mu   sync.Mutex
	ctx  context.Context
	proc *exec.Cmd
	pipe *pipeBridge
}

func (d *linuxBridge) checkLock(ctx context.Context) bool {
	r, err := d.call(ctx, nativeCall{Op: "check_lock"})
	return err == nil && r.Error == ""
}

func (d *linuxBridge) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.proc != nil {
		_ = d.proc.Process.Kill()
		_ = d.proc.Wait()
		d.proc = nil
	}
}
func (d *linuxBridge) call(ctx context.Context, q nativeCall) (nativeResponse, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.proc == nil {
		// Launch only when the owner opens the native window picker.
		cmd := exec.CommandContext(d.ctx, "/usr/bin/python3", "-I", "-S", "-u", "-c", linuxSource)
		rd, err := cmd.StdoutPipe()
		if err != nil {
			return nativeResponse{}, err
		}
		wr, err := cmd.StdinPipe()
		if err != nil {
			_ = rd.Close()
			return nativeResponse{}, err
		}
		if err = cmd.Start(); err != nil {
			_ = wr.Close()
			_ = rd.Close()
			return nativeResponse{Error: "no_desktop"}, nil
		}
		d.proc = cmd
		d.pipe = newPipe(rd, wr, func(string) {})
	}
	r, e := d.pipe.call(ctx, q)
	if e != nil {
		_ = d.proc.Process.Kill()
		_ = d.proc.Wait()
		d.proc = nil
	}
	return r, e
}

func standalone(ctx context.Context) (driver, func(string), func(), error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, nil, nil, errors.New(say("Open Rienda in your graphical desktop session.", "Abre Rienda en tu sesión gráfica."))
	}
	opener, e := exec.LookPath("xdg-open")
	if e != nil {
		return nil, nil, nil, errors.New(say("Rienda needs xdg-open to show its panel.", "Rienda necesita xdg-open para mostrar el panel."))
	}
	d := &linuxBridge{ctx: ctx}
	open := func(link string) {
		go func() {
			if e := exec.CommandContext(ctx, opener, link).Run(); e != nil && ctx.Err() == nil {
				fmt.Fprintln(os.Stderr, say("Rienda couldn't open your default browser.", "Rienda no ha podido abrir tu navegador."))
			}
		}()
	}
	return d, open, d.close, nil
}
