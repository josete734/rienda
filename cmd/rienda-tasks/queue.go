//go:build darwin

// Rienda Tasks is an opt-in, local, per-user queue. The desktop process
// never imports it or exposes these operations on its HTTP endpoints.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const maxInput = 8192
const maxPending = 8
const historyLimit = 32
const maxRuntime = 5 * time.Minute

type job struct {
	ID      string    `json:"id"`
	Task    string    `json:"task"`
	State   string    `json:"state"`
	Created time.Time `json:"created"`
	Detail  string    `json:"detail,omitempty"`
}

type queue struct {
	Paused bool  `json:"paused"`
	Jobs   []job `json:"jobs"`
}

func (q *queue) find(id string) *job {
	for i := range q.Jobs {
		if q.Jobs[i].ID == id {
			return &q.Jobs[i]
		}
	}
	return nil
}

func (j job) active() bool {
	return j.State == "queued" || j.State == "running" || j.State == "stopping"
}

type store struct{ dir, bin string }

var (
	jobID      = regexp.MustCompile("^[a-f0-9]{24}$")
	taskID     = regexp.MustCompile("^[a-z][a-z0-9-]{0,39}$")
	shortcutID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")
	errUnknown = errors.New("unknown job")
	errPaused  = errors.New("queue paused by owner")
	errBusy    = errors.New("queue full")
	errTask    = errors.New("task not enabled")
)

func (s store) folder(id string) string { return filepath.Join(s.dir, id) }

// The optional mapping is edited locally, never through an agent. A UUID
// stays pinned if someone renames a shortcut or creates one with the same name.
func (s store) shortcuts() (map[string]string, error) {
	path := filepath.Join(s.dir, "shortcuts.json")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	invalid := errors.New("invalid or unprotected shortcuts.json")
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 16384 {
		return nil, invalid
	}
	var allowed map[string]string
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &allowed) != nil {
		return nil, invalid
	}
	for name, uuid := range allowed {
		if !taskID.MatchString(name) || name == "report" || name == "checks" || !shortcutID.MatchString(uuid) {
			return nil, invalid
		}
	}
	return allowed, nil
}

func lock(path string, flags int) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|flags); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func save(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	return err
}

// A short metadata lock serializes submissions, cancellation and worker exit.
// The second lock follows the worker over exec and is released on process death.
func (s store) edit(fn func(*queue) error) error {
	l, err := lock(filepath.Join(s.dir, "queue.lock"), 0)
	if err != nil {
		return err
	}
	defer l.Close()
	path := filepath.Join(s.dir, "queue.json")
	data, err := os.ReadFile(path)
	var q queue
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && json.Unmarshal(data, &q) != nil {
		return errors.New("unreadable queue")
	}
	for _, j := range q.Jobs {
		if !jobID.MatchString(j.ID) {
			return errors.New("invalid job ID in queue")
		}
	}
	if err = fn(&q); err != nil {
		return err
	}
	b, err := json.Marshal(q)
	if err != nil || bytes.Equal(data, b) {
		return err
	}
	return save(path, b)
}

func (s store) cancel(j *job) {
	switch j.State {
	case "queued":
		j.State = "cancelled"
		os.RemoveAll(s.folder(j.ID))
	case "running":
		j.State = "stopping"
	}
}

func (s store) change(fn func(*queue) error) error {
	return s.edit(func(q *queue) error {
		lease, err := lock(filepath.Join(s.dir, "worker.lock"), syscall.LOCK_NB)
		if err != nil && !errors.Is(err, syscall.EWOULDBLOCK) {
			return err
		}
		if lease != nil {
			defer lease.Close()
			for i, j := range q.Jobs {
				if j.active() {
					// Never replay jobs after a crash, including partially executed shortcuts.
					q.Jobs[i].State = "interrupted"
					os.RemoveAll(s.folder(j.ID))
				}
			}
		}
		if err = fn(q); err != nil {
			return err
		}
		if lease == nil || q.Paused {
			return nil
		}
		for _, j := range q.Jobs {
			if j.State != "queued" {
				continue
			}
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			child := exec.Command(exe, "--worker")
			child.Dir = s.dir
			child.ExtraFiles = []*os.File{lease}
			child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			child.Env = s.env()
			if err = child.Start(); err != nil {
				return err
			}
			go child.Wait()
			break
		}
		return nil
	})
}

func (s store) env() []string {
	return []string{"HOME=" + os.Getenv("HOME"), "PATH=/usr/bin:/bin:/usr/sbin:/sbin", "TMPDIR=" + os.TempDir(), "LANG=en_US.UTF-8"}
}

func (s store) start(name, text string) (job, error) {
	var item job
	if name == "report" {
		text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
		if text == "" || len(text) > maxInput || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return item, errors.New("report requires 1–8192 bytes of plain text")
		}
	} else if text != "" {
		return item, errors.New("only report takes text")
	}
	var uuid string
	if name != "checks" && name != "report" {
		allowed, err := s.shortcuts()
		if err != nil {
			return item, err
		}
		uuid = allowed[name]
		if uuid == "" {
			return item, errTask
		}
	}
	var id [12]byte
	if _, err := rand.Read(id[:]); err != nil {
		return item, err
	}
	item = job{ID: hex.EncodeToString(id[:]), Task: name, State: "queued", Created: time.Now().UTC()}
	dir := s.folder(item.ID)
	made := false
	err := s.change(func(q *queue) error {
		if q.Paused {
			return errPaused
		}
		pending := 0
		for _, j := range q.Jobs {
			if j.active() {
				pending++
			}
		}
		if pending >= maxPending {
			return errBusy
		}
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
		made = true
		if err := os.WriteFile(filepath.Join(dir, "input"), []byte(text+uuid), 0600); err != nil {
			return err
		}
		if len(q.Jobs) >= historyLimit {
			for i, old := range q.Jobs {
				if !old.active() {
					os.RemoveAll(s.folder(old.ID))
					q.Jobs = append(q.Jobs[:i], q.Jobs[i+1:]...)
					break
				}
			}
		}
		q.Jobs = append(q.Jobs, item)
		return nil
	})
	if err != nil && made {
		os.RemoveAll(dir)
	}
	return item, err
}

func (s store) jobs() (queue, error) {
	var result queue
	err := s.change(func(q *queue) error { result = *q; return nil })
	return result, err
}

func (s store) lookup(id string, stop bool) (job, error) {
	var item job
	err := s.change(func(q *queue) error {
		j := q.find(id)
		if j == nil {
			return errUnknown
		}
		if stop {
			s.cancel(j)
		}
		item = *j
		return nil
	})
	return item, err
}

func (s store) worker() error {
	lease := os.NewFile(3, "worker.lock")
	if lease == nil {
		return errors.New("no lease")
	}
	defer lease.Close()
	stat, err := lease.Stat()
	if err != nil {
		return err
	}
	known, err := os.Stat(filepath.Join(s.dir, "worker.lock"))
	if err != nil || !os.SameFile(stat, known) {
		return errors.New("bad lease")
	}
	syscall.CloseOnExec(3)
	for {
		var item job
		err = s.edit(func(q *queue) error {
			for i, j := range q.Jobs {
				if !q.Paused && j.State == "queued" {
					q.Jobs[i].State = "running"
					item = q.Jobs[i]
					return nil
				}
			}
			// Release while holding queue.lock so a concurrent submitter starts a successor.
			return lease.Close()
		})
		if err != nil || item.ID == "" {
			return err
		}
		state, detail := s.execute(item)
		err = s.edit(func(q *queue) error {
			j := q.find(item.ID)
			if j == nil {
				return errUnknown
			}
			if j.State == "stopping" || q.Paused {
				state, detail = "cancelled", ""
			}
			if state != "done" || j.Task != "report" {
				os.RemoveAll(s.folder(j.ID))
			}
			j.State, j.Detail = state, detail
			return nil
		})
		if err != nil {
			return err
		}
	}
}

func (s store) execute(item job) (string, string) {
	dir := s.folder(item.ID)
	path := filepath.Join(dir, "input")
	data, err := os.ReadFile(path)
	if err != nil || os.Remove(path) != nil {
		return "failed", "missing input"
	}
	var cmd *exec.Cmd
	var detail string
	switch item.Task {
	case "checks":
		cmd = exec.Command(filepath.Join(s.bin, "suite"), "-test.count=1", "-test.timeout=90s")
		cmd.Dir = s.bin
		detail = "Rienda tests passed"
	case "report":
		cmd = exec.Command(filepath.Join(s.bin, "report"))
		cmd.Dir = dir
		cmd.Stdin = bytes.NewReader(data)
		detail = "report.pdf + preview.png"
	default:
		allowed, err := s.shortcuts()
		if err != nil || len(data) == 0 || allowed[item.Task] != string(data) {
			return "cancelled", "shortcut approval changed"
		}
		cmd = exec.Command("/usr/bin/shortcuts", "run", string(data), "--output-path", "/dev/null")
		cmd.Dir = dir
		detail = "Shortcut completed"
	}
	cmd.Env = s.env()
	if !s.running(item.ID) {
		return "cancelled", ""
	}
	if err = cmd.Start(); err != nil {
		return "failed", "could not start task"
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timeout := time.NewTimer(maxRuntime)
	defer timeout.Stop()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	for {
		reason := "cancelled"
		select {
		case err = <-done:
			if err != nil {
				return "failed", fmt.Sprint("task returned ", cmd.ProcessState.ExitCode())
			}
			return "done", detail
		case <-timeout.C:
			reason = "timeout"
		case <-poll.C:
			if s.running(item.ID) {
				continue
			}
		}
		_ = cmd.Process.Kill()
		<-done
		return reason, ""
	}
}

func (s store) running(id string) bool {
	var ok bool
	err := s.edit(func(q *queue) error {
		j := q.find(id)
		ok = j != nil && j.State == "running" && !q.Paused
		return nil
	})
	return err == nil && ok
}

func (s store) artifact(id, kind string) ([]byte, error) {
	j, err := s.lookup(id, false)
	if err != nil {
		return nil, err
	}
	if j.Task != "report" || j.State != "done" || (kind != "preview.png" && kind != "report.pdf") {
		return nil, errors.New("report not available")
	}
	f, err := os.Open(filepath.Join(s.folder(id), kind))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 8<<20))
}
