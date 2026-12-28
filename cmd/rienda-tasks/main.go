//go:build darwin

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
)

const version = "0.4.0"
const usage = "rienda-tasks list | run checks | run report < note.txt | run NAME | jobs | status ID | stop ID | pdf ID | preview ID | pause | resume | --stdio | --version"

type object = map[string]any

func main() {
	syscall.Umask(0077)
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("Rienda Tasks", version)
		return nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	s := store{filepath.Join(base, "Rienda Tasks"), filepath.Dir(path)}
	if err = os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(s.dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("Rienda Tasks needs a private directory (0700)")
	}
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "--worker" {
		return s.worker()
	}
	if len(args) == 1 && args[0] == "--stdio" {
		return s.serve(os.Stdin, os.Stdout)
	}
	return s.cli(args, os.Stdin, os.Stdout)
}

func (s store) catalogue() (object, error) {
	tasks := []string{"checks", "report"}
	aliases, err := s.shortcuts()
	if err != nil {
		return nil, err
	}
	for name := range aliases {
		tasks = append(tasks, name)
	}
	sort.Strings(tasks)
	q, err := s.jobs()
	if err != nil {
		return nil, err
	}
	return object{"tasks": tasks, "paused": q.Paused, "limit": maxPending}, nil
}

func (s store) cli(args []string, in io.Reader, out io.Writer) error {
	var data any
	var err error
	switch len(args) {
	case 1:
		switch args[0] {
		case "list":
			data, err = s.catalogue()
		case "jobs":
			data, err = s.jobs()
		case "pause", "resume":
			paused := args[0] == "pause"
			err = s.change(func(q *queue) error {
				q.Paused = paused
				if paused {
					for i := range q.Jobs {
						s.cancel(&q.Jobs[i])
					}
				}
				data = object{"paused": paused}
				return nil
			})
		}
	case 2:
		switch args[0] {
		case "run":
			var text []byte
			if args[1] == "report" {
				text, err = io.ReadAll(io.LimitReader(in, maxInput+1))
				if err != nil {
					return err
				}
				if len(text) > maxInput {
					return errors.New("report too long")
				}
			}
			data, err = s.start(args[1], string(text))
		case "status", "stop":
			data, err = s.lookup(args[1], args[0] == "stop")
		case "pdf", "preview":
			kind := map[string]string{"pdf": "report.pdf", "preview": "preview.png"}[args[0]]
			b, e := s.artifact(args[1], kind)
			if e != nil {
				return e
			}
			_, e = out.Write(b)
			return e
		}
	}
	if err != nil {
		return err
	}
	if data == nil {
		return errors.New(usage)
	}
	return json.NewEncoder(out).Encode(data)
}
