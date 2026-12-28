package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// This client transport talks only to the owner's already running local service.
// Do not forward environment proxies, follow redirects or print request bodies.
func stdio(in io.Reader, out io.Writer, key string) error {
	if key == "" {
		return errors.New("set RIENDA_TOKEN in the client environment")
	}
	client := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	return relayStdio(in, out, client, "http://127.0.0.1:"+agentPort+"/mcp", key)
}

func relayStdio(in io.Reader, out io.Writer, client *http.Client, endpoint, key string) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 8192), 65537)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		var call rpcRequest
		if len(scanner.Bytes()) == 0 {
			continue
		}
		if json.Unmarshal(scanner.Bytes(), &call) != nil {
			if err := enc.Encode(object{"jsonrpc": "2.0", "id": nil, "error": object{"code": -32700, "message": "Parse error"}}); err != nil {
				return err
			}
			continue
		}
		req, err := http.NewRequest("POST", endpoint, bytes.NewReader(scanner.Bytes()))
		if err != nil {
			return errors.New("invalid local endpoint")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Authorization", "Bearer "+key)
		if v := call.Params.Meta.Version; v != "" {
			req.Header.Set("MCP-Protocol-Version", v)
			req.Header.Set("Mcp-Method", call.Method)
			if call.Method == "tools/call" {
				req.Header.Set("Mcp-Name", call.Params.Name)
			}
		}
		res, err := client.Do(req)
		if err != nil {
			return errors.New("cannot reach Rienda on this computer")
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 6<<20))
		res.Body.Close()
		if res.StatusCode == 401 {
			return errors.New("Rienda rejected the client key")
		}
		if res.StatusCode == 202 && call.ID == nil {
			continue
		}
		if err != nil || !json.Valid(data) {
			return errors.New("invalid local response")
		}
		if err := enc.Encode(json.RawMessage(data)); err != nil {
			return err
		}
	}
	return scanner.Err()
}
