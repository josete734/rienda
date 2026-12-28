package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"sync"
	"sync/atomic"
)

// The native process owns the accessibility handles. Only the core owns network
// sockets. No command line, script, file path or system keystroke is accepted.
type pipeBridge struct {
	in      io.Reader
	out     *json.Encoder
	writer  sync.Mutex
	pending atomic.Pointer[pendingReply]
	closed  chan struct{}
	event   func(string)
}

type pendingReply struct {
	id    string
	reply chan nativeResponse
}

func newPipe(in io.Reader, out io.Writer, event func(string)) *pipeBridge {
	b := &pipeBridge{in: in, out: json.NewEncoder(out), closed: make(chan struct{}), event: event}
	go b.listen()
	return b
}
func (b *pipeBridge) listen() {
	defer close(b.closed)
	scan := bufio.NewScanner(b.in)
	scan.Buffer(make([]byte, 8192), 8<<20)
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
		p := b.pending.Load()
		if p == nil || response.ID != p.id {
			continue
		}
		select {
		case p.reply <- response:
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
	if err := ctx.Err(); err != nil {
		return nativeResponse{}, err
	}
	// Device calls are serialized. Give each its own slot so a cancelled
	// call's late frame can never displace the next call's reply.
	q.ID = secret()[:16]
	p := &pendingReply{id: q.ID, reply: make(chan nativeResponse, 1)}
	if !b.pending.CompareAndSwap(nil, p) {
		return nativeResponse{}, fault("busy")
	}
	defer b.pending.Store(nil)
	if err := b.send(q); err != nil {
		return nativeResponse{}, err
	}
	select {
	case <-ctx.Done():
		return nativeResponse{}, ctx.Err()
	case <-b.closed:
		return nativeResponse{}, io.EOF
	case r := <-p.reply:
		return r, nil
	}
}
