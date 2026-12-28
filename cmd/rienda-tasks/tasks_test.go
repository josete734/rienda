//go:build darwin

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Reserve the worker lease so tests can inspect the queue before any work runs.
func pending(t *testing.T) (store, *os.File) {
	t.Helper()
	s := store{t.TempDir(), t.TempDir()}
	f, err := lock(filepath.Join(s.dir, "worker.lock"), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return s, f
}

func TestQueueBoundedAndPrivate(t *testing.T) {
	s, _ := pending(t)
	var wg sync.WaitGroup
	for range 24 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.start("report", "private body"); err != nil && !errors.Is(err, errBusy) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	q, err := s.jobs()
	if err != nil || len(q.Jobs) != maxPending {
		t.Fatalf("%v %v", err, q)
	}
	data, err := os.ReadFile(filepath.Join(s.dir, "queue.json"))
	if err != nil || bytes.Contains(data, []byte("private body")) {
		t.Fatal("body leaked to status")
	}
	ids := map[string]bool{}
	for _, j := range q.Jobs {
		if !jobID.MatchString(j.ID) || ids[j.ID] {
			t.Fatal("invalid job identifier")
		}
		ids[j.ID] = true
		info, err := os.Stat(filepath.Join(s.folder(j.ID), "input"))
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("input not private")
		}
	}
	if err = s.cli([]string{"pause"}, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err = s.start("checks", ""); !errors.Is(err, errPaused) {
		t.Fatal(err)
	}
	q, err = s.jobs()
	if err != nil || !q.Paused {
		t.Fatal("pause did not persist")
	}
	for _, j := range q.Jobs {
		_, err = os.Stat(s.folder(j.ID))
		if j.State != "cancelled" || !os.IsNotExist(err) {
			t.Fatal("pending input was retained")
		}
	}
	if err = s.cli([]string{"resume"}, nil, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err = s.start("checks", ""); err != nil {
		t.Fatal(err)
	}
}

func TestLostWorkerNeverReplays(t *testing.T) {
	s, lease := pending(t)
	j, err := s.start("report", "body")
	if err != nil {
		t.Fatal(err)
	}
	lease.Close()
	got, err := s.lookup(j.ID, false)
	if err != nil || got.State != "interrupted" {
		t.Fatal(got, err)
	}
	if _, err = os.Stat(s.folder(j.ID)); !os.IsNotExist(err) {
		t.Fatal("input retained")
	}
	if _, err = s.artifact(j.ID, "preview.png"); err == nil {
		t.Fatal("read interrupted report")
	}
}

func TestAllowlistCheckedAgainWhenRunning(t *testing.T) {
	s, _ := pending(t)
	path := filepath.Join(s.dir, "shortcuts.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, data := range []string{`{"x":"--help"}`, `{"report":"10000000-0000-0000-0000-000000000001"}`, `{"../job":"10000000-0000-0000-0000-000000000001"}`} {
		write(data)
		if _, err := s.shortcuts(); err == nil {
			t.Fatal("accepted invalid mapping")
		}
	}
	write(`{"sample":"10000000-0000-0000-0000-000000000001"}`)
	j, err := s.start("sample", "")
	if err != nil {
		t.Fatal(err)
	}
	write(`{"sample":"10000000-0000-0000-0000-000000000002"}`)
	if state, detail := s.execute(j); state != "cancelled" || detail != "shortcut approval changed" {
		t.Fatal(state, detail)
	}
	if err = os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = s.shortcuts(); err == nil {
		t.Fatal("accepted shared mapping")
	}
}

func TestTaskBoundaries(t *testing.T) {
	s, _ := pending(t)
	for _, x := range [][2]string{{"report", ""}, {"report", strings.Repeat("x", maxInput+1)}, {"checks", "a"}, {"../report", ""}, {"custom", ""}, {"report", "bad\x00input"}} {
		if _, err := s.start(x[0], x[1]); err == nil {
			t.Fatal("invalid request accepted")
		}
	}
	if _, err := s.lookup("../queue.json", true); !errors.Is(err, errUnknown) {
		t.Fatal(err)
	}
	j, err := s.start("report", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.artifact(j.ID, "report.pdf"); err == nil {
		t.Fatal("read before completion")
	}
	if err = s.edit(func(q *queue) error { q.find(j.ID).State = "done"; return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err = s.artifact(j.ID, "../queue.json"); err == nil {
		t.Fatal("invalid artifact accepted")
	}
	for range historyLimit + 1 {
		item, err := s.start("checks", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.lookup(item.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.lookup(j.ID, false); !errors.Is(err, errUnknown) {
		t.Fatal("old report not evicted")
	}
	if _, err = os.Stat(s.folder(j.ID)); !os.IsNotExist(err) {
		t.Fatal("artifact not evicted")
	}
}

func TestCancelActiveTask(t *testing.T) {
	s, _ := pending(t)
	j, err := s.start("checks", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.edit(func(q *queue) error { q.find(j.ID).State = "running"; return nil }); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(s.bin, "suite"), []byte("#!/bin/sh\ntouch started\nexec /bin/sleep 15\n"), 0700); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() { state, _ := s.execute(j); done <- state }()
	for range 100 {
		if _, e := os.Stat(filepath.Join(s.bin, "started")); e == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err = os.Stat(filepath.Join(s.bin, "started")); err != nil {
		t.Fatal(err)
	}
	result, err := s.lookup(j.ID, true)
	if err != nil || result.State != "stopping" {
		t.Fatal(err, result)
	}
	select {
	case state := <-done:
		if state != "cancelled" {
			t.Fatal(state)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("task still running")
	}
}

func TestTaskRPC(t *testing.T) {
	s, _ := pending(t)
	var in, out bytes.Buffer
	enc := json.NewEncoder(&in)
	enc.Encode(object{"jsonrpc": "2.0", "method": "notifications/initialized"})
	enc.Encode(object{"jsonrpc": "2.0", "method": "tools/call", "params": object{"name": "start_task", "arguments": object{"task": "checks"}}})
	enc.Encode(object{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	enc.Encode(object{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": object{"name": "start_task", "arguments": object{"task": "checks", "command": "unexpected"}}})
	enc.Encode(object{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": object{"name": "start_task", "arguments": object{"task": "report", "text": "<literal>"}}})
	if err := s.serve(&in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "job_status") || !strings.Contains(lines[1], "-32602") || !strings.Contains(lines[2], "queued") || strings.Contains(out.String(), "literal") {
		t.Fatal("wrong RPC responses")
	}
	q, err := s.jobs()
	if err != nil || len(q.Jobs) != 1 || q.Jobs[0].Task != "report" {
		t.Fatal(err, q)
	}
}
