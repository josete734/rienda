package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sync"
)

// The native process owns the accessibility handles. Only the core owns network
// sockets. No command line, script, file path or system keystroke is accepted.
type pipeBridge struct {
	in      io.Reader
	out     *json.Encoder
	writer  sync.Mutex
	replies chan nativeResponse
	closed  chan struct{}
	event   func(string)
}

func newPipe(in io.Reader, out io.Writer, event func(string)) *pipeBridge {
	b := &pipeBridge{in: in, out: json.NewEncoder(out), replies: make(chan nativeResponse, 1), closed: make(chan struct{}), event: event}
	go b.listen()
	return b
}
func (b *pipeBridge) listen() {
	defer close(b.closed)
	scan := bufio.NewScanner(b.in)
	scan.Buffer(make([]byte, 8192), 2<<20)
	for scan.Scan() {
		var response nativeResponse
		if json.Unmarshal(scan.Bytes(), &response) != nil {
			break
		}
		if response.ID == "" {
			switch response.Op {
			case "open", "stop", "lock", "unlock", "quit":
				b.event(response.Op)
			}
			continue
		}
		select {
		case b.replies <- response:
		default:
		}
	}
	b.event("quit")
}
func (b *pipeBridge) send(q nativeCall) error {
	b.writer.Lock()
	defer b.writer.Unlock()
	return b.out.Encode(q)
}
func (b *pipeBridge) call(ctx context.Context, q nativeCall) (nativeResponse, error) {
	select {
	case <-b.closed:
		return nativeResponse{}, io.EOF
	default:
	}
	q.ID = secret()[:16]
	if err := ctx.Err(); err != nil {
		return nativeResponse{}, err
	}
	if err := b.send(q); err != nil {
		return nativeResponse{}, err
	}
	for {
		select {
		case <-ctx.Done():
			return nativeResponse{}, ctx.Err()
		case <-b.closed:
			return nativeResponse{}, io.EOF
		case r := <-b.replies:
			if r.ID == q.ID {
				return r, nil
			}
		}
	}
}
