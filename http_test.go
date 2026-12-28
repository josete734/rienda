package main

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func post(t *testing.T, hd http.Handler, origin, path, token, body string, headers map[string]string, want int) object {
	t.Helper()
	r := httptest.NewRequest("POST", origin+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	for k, v := range headers {
		if k == "Host" {
			r.Host = v
		} else {
			r.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	hd.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s HTTP %d, want %d", path, w.Code, want)
	}
	var out object
	if w.Body.Len() > 0 && json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatal(w.Body.String())
	}
	return out
}

func TestSeparateAuthorities(t *testing.T) {
	h, _, raw, _ := testHub(t)
	a := application{h: h, adminURL: "http://127.0.0.1:8081", mcpURL: "http://127.0.0.1:8082"}
	admin := a.handler(ownerUI, a.adminURL)
	agents := a.handler(agentAPI, a.mcpURL)
	link := a.launch()
	code := strings.Split(link, "#open/")[1]
	post(t, admin, a.adminURL, "/api/bootstrap", raw, "{}", nil, 401)
	token := post(t, admin, a.adminURL, "/api/bootstrap", code, "{}", nil, 200)["token"].(string)
	post(t, admin, a.adminURL, "/api/bootstrap", code, "{}", nil, 401)
	post(t, admin, a.adminURL, "/api/status", raw, "{}", nil, 401)
	post(t, admin, a.adminURL, "/api/status", token, "{}", nil, 200)
	post(t, agents, a.mcpURL, "/api/status", token, "{}", nil, 404)
	post(t, agents, a.mcpURL, "/mcp", token, "{}", nil, 401)
	for _, header := range []map[string]string{{"Origin": "null"}, {"Origin": "https://evil.invalid"}, {"Host": "evil.invalid"}, {"Sec-Fetch-Site": "cross-site"}} {
		post(t, agents, a.mcpURL, "/mcp", raw, "{}", header, 403)
		post(t, admin, a.adminURL, "/api/status", token, "{}", header, 403)
	}
	post(t, agents, a.mcpURL, "/mcp?key=invalid", raw, "{}", nil, 403)
	post(t, agents, a.mcpURL, "/mcp", raw, "{}", map[string]string{"Content-Type": "text/plain"}, 415)
	post(t, agents, a.mcpURL, "/mcp", raw, strings.Repeat("a", 65537), nil, 413)
	post(t, agents, a.mcpURL, "/mcp", raw, "{", nil, 400)
	post(t, agents, a.mcpURL, "/mcp", raw, "[]", nil, 400)
	post(t, agents, a.mcpURL, "/mcp", raw, "{}", nil, 400)
	post(t, admin, a.adminURL, "/api/status", token, "{}{}", nil, 400)
}

func TestPhoneScopePairAndRevoke(t *testing.T) {
	h, c, raw, _ := testHub(t)
	a := application{h: h}
	advance := manualClock(h)
	if _, err := h.invite(false); err == nil {
		t.Fatal("remote invite enabled at startup")
	}
	origin := "https://computer.test.ts.net:8443"
	h.remote = origin
	phone := a.handler(companion, origin)
	link, err := h.invite(false)
	if err != nil {
		t.Fatal(err)
	}
	code := strings.Split(link, "#pair/")[1]
	post(t, phone, origin, "/api/bootstrap", raw, "{}", nil, 401)
	token := post(t, phone, origin, "/api/bootstrap", code, "{}", nil, 200)["token"].(string)
	post(t, phone, origin, "/api/bootstrap", code, "{}", nil, 401)
	for _, op := range []string{"add", "revoke", "preferences", "network", "pause", "invite", "quit", "practice", "clear", "permission", "sources", "preview", "frame", "stop_stream"} {
		res := post(t, phone, origin, "/api/"+op, token, "{}", nil, 400)
		if res["error"] != "forbidden" {
			t.Fatal(op, res)
		}
	}
	state := post(t, phone, origin, "/api/status", token, "{}", nil, 200)
	if state["agents"] != nil || state["events"] != nil {
		t.Fatal("owner details leaked")
	}
	// Approving the simulation from the phone lights the lamp there too.
	if _, e := h.request(credential{ID: "practice", Name: "Rienda"}, "Practice", "control"); e != nil {
		t.Fatal(e)
	}
	post(t, phone, origin, "/api/decide", token, fmt.Sprintf(`{"ticket":%q,"mode":"control","window":%q}`, h.session.Ticket, demoID), nil, 200)
	post(t, phone, origin, "/api/try", token, "{}", nil, 200)
	if !h.session.Pad.On {
		t.Fatal("practice approved from the phone never pressed the switch")
	}
	id, ticket := offer(t, h, c, "read")
	post(t, phone, origin, "/api/try", token, "{}", nil, 400)
	post(t, phone, origin, "/api/decide", token, fmt.Sprintf("{\"ticket\":%q,\"mode\":\"read\",\"window\":\"1\"}", ticket), nil, 200)
	post(t, phone, origin, "/api/try", token, "{}", nil, 400)
	out, _ := h.status(c.ID, id, false)
	if out["state"] != "ready" {
		t.Fatal(out)
	}
	h.unpair()
	post(t, phone, origin, "/api/status", token, "{}", nil, 401)
	if h.session != nil {
		t.Fatal("session survived phone revoke")
	}
	link, _ = h.invite(false)
	advance(2 * time.Minute)
	post(t, phone, origin, "/api/bootstrap", strings.Split(link, "#pair/")[1], "{}", nil, 401)
}

func TestPhonePairLifetime(t *testing.T) {
	h, _, _, _ := testHub(t)
	advance := manualClock(h)
	h.remote = "https://test.invalid:8443"
	code := func(open bool) string {
		t.Helper()
		link, err := h.invite(open)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(link, "#pair/")[1]
	}
	expired := code(true)
	advance(2 * time.Minute)
	if _, ok := h.phone(expired, true); ok {
		t.Fatal("expired QR accepted")
	}
	timed, ok := h.phone(code(false), true)
	if !ok {
		t.Fatal("pair")
	}
	advance(8 * time.Hour)
	if _, ok = h.phone(timed, false); ok {
		t.Fatal("timed phone outlived its limit")
	}
	longCode := code(true)
	long, ok := h.phone(longCode, true)
	if !ok || !h.phoneExpires.IsZero() {
		t.Fatal("missing indefinite pairing")
	}
	if _, ok = h.phone(longCode, true); ok {
		t.Fatal("QR replay")
	}
	advance(31 * 24 * time.Hour)
	if _, ok = h.phone(long, false); !ok {
		t.Fatal("phone expired")
	}
	if h.snapshot(false)["phoneExpires"] != int64(0) {
		t.Fatal("incorrect phone status")
	}
	pending := code(true)
	h.setLocked(true)
	h.setLocked(false)
	if _, ok = h.phone(pending, true); ok {
		t.Fatal("link survived lock")
	}
	if _, ok = h.phone(long, false); ok {
		t.Fatal("pairing survived lock")
	}
	long, ok = h.phone(code(true), true)
	if !ok {
		t.Fatal("re-pair")
	}
	h.unpair()
	if _, ok = h.phone(long, false); ok {
		t.Fatal("token survived unpair")
	}
}

func TestModernDiscoveryAndLegacy(t *testing.T) {
	h, _, raw, _ := testHub(t)
	a := application{h: h}
	origin := "http://127.0.0.1:8080"
	hd := a.handler(agentAPI, origin)
	headers := map[string]string{"MCP-Protocol-Version": modern, "Mcp-Method": "server/discover"}
	body := "{\"jsonrpc\":\"2.0\",\"method\":\"server/discover\",\"id\":1,\"params\":{\"_meta\":{\"io.modelcontextprotocol/protocolVersion\":\"2026-07-28\",\"io.modelcontextprotocol/clientInfo\":{\"name\":\"test\",\"version\":\"1\"},\"io.modelcontextprotocol/clientCapabilities\":{}}}}"
	send := func(s string, code int) object { return post(t, hd, origin, "/mcp", raw, s, headers, code) }
	if send(body, 200)["result"].(object)["resultType"] != "complete" {
		t.Fatal("missing discovery")
	}
	headers["Mcp-Method"] = "tools/list"
	if send(body, 400)["error"].(object)["code"] != float64(-32020) {
		t.Fatal("header mismatch")
	}
	headers["MCP-Protocol-Version"] = "2040-01-01"
	if send(body, 400)["error"].(object)["code"] != float64(-32022) {
		t.Fatal("version mismatch")
	}
	headers = nil
	send("{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}", 202)
	send("{\"jsonrpc\":\"2.0\",\"method\":\"tools/call\",\"params\":{\"name\":\"request_access\"}}", 400)
	if h.session != nil {
		t.Fatal("notification caused side effect")
	}
	for _, p := range protocols[1:] {
		res := send(fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"method\":\"initialize\",\"id\":0,\"params\":{\"protocolVersion\":%q}}", p), 200)
		if res["result"].(object)["protocolVersion"] != p {
			t.Fatal(res)
		}
	}
}

func TestMCPOverLoopback(t *testing.T) {
	h, _, raw, d := testHub(t)
	a := &application{h: h}
	s := httptest.NewUnstartedServer(nil)
	origin := "http://" + s.Listener.Addr().String()
	s.Config.Handler = a.handler(agentAPI, origin)
	s.Start()
	defer s.Close()
	count := 0
	rpc := func(method string, args object) object {
		t.Helper()
		count++
		data, _ := json.Marshal(object{"jsonrpc": "2.0", "id": count, "method": method, "params": args})
		req, _ := http.NewRequestWithContext(t.Context(), "POST", s.URL+"/mcp", strings.NewReader(string(data)))
		req.Header.Set("Authorization", "Bearer "+raw)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		res, e := s.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		var body object
		if e = json.NewDecoder(res.Body).Decode(&body); e != nil || res.StatusCode != 200 {
			t.Fatal(e, res.StatusCode)
		}
		if body["id"] != float64(count) {
			t.Fatal(body)
		}
		if body["error"] != nil {
			return body
		}
		return body["result"].(object)
	}
	call := func(name string, args object) object {
		t.Helper()
		r := rpc("tools/call", object{"name": name, "arguments": args})
		if r["error"] != nil {
			return r
		}
		return r["structuredContent"].(object)
	}
	if len(rpc("tools/list", object{})["tools"].([]any)) != 10 {
		t.Fatal("wrong tool count")
	}
	if call("approve", object{})["error"] == nil {
		t.Fatal("exposed consent")
	}
	if call("request_access", object{"task": "Try", "mode": "read", "window": "1"})["error"] == nil {
		t.Fatal("untrusted window")
	}
	pending := call("request_access", object{"task": "Check my note", "mode": "control"})
	id := pending["request_id"].(string)
	args := object{"request_id": id}
	if call("access_status", args)["state"] != "waiting_for_owner" {
		t.Fatal("did not await consent")
	}
	if call("read_window", args)["error"] != "waiting_for_owner" {
		t.Fatal("data leaked")
	}
	ticket := h.snapshot(false)["session"].(object)["ticket"].(string)
	if _, e := h.windows(t.Context(), ticket); e != nil {
		t.Fatal(e)
	}
	if e := h.decide(ticket, "1", "control"); e != nil {
		t.Fatal(e)
	}
	if call("access_status", args)["state"] != "ready" {
		t.Fatal("approval missing")
	}
	first := call("read_window", args)["controls"].([]any)[0].(object)
	change := object{"request_id": id, "ref": first["ref"]}
	if call("press", change)["state"] != "done" {
		t.Fatal("button failed")
	}
	if call("press", change)["error"] != "stale" {
		t.Fatal("replay")
	}
	if d.changes.Load() != 1 {
		t.Fatal("duplicate mutation")
	}
	if call("end_access", args)["state"] != "closed" || call("read_window", args)["error"] != "closed" {
		t.Fatal("did not stop")
	}
}

func TestPairingQR(t *testing.T) {
	url := "https://test-host.example.ts.net:8443/phone#pair/0123456789-abcdefghijklmABCDEFGHIJKLMNOPQRSTUVWXYZ"
	encoded := strings.TrimPrefix(qrData(url), "data:image/png;base64,")
	b, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(b) < 256 || qrData(strings.Repeat("x", 272)) != "" {
		t.Fatal("invalid QR")
	}
	if p := os.Getenv("RIENDA_TEST_QR"); p != "" {
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}

// A local-only test harness for isolated browser tests. No real desktop driver,
// saved keys or access to the owner's configuration.
func TestPanelFixture(t *testing.T) {
	if os.Getenv("RIENDA_TEST_UI") != "1" {
		t.Skip("run via the UI test harness")
	}
	h, _, _, _ := testHub(t)
	h.cfg.Agents = nil
	h.cfg.Preferences.Device = "Studio"
	h.cfg.Preferences.Language = "es"
	h.cfg.Preferences.Theme = "light"
	ctx, quit := context.WithCancel(t.Context())
	defer quit()
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	agent, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	app := &application{h: h, adminURL: "http://" + listener.Addr().String(), mcpURL: "http://" + agent.Addr().String(), quit: quit}
	if os.Getenv("RIENDA_TEST_COMPANION") == "1" {
		remote, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		h.remote = "http://" + remote.Addr().String()
		phone := httpServer(app.handler(companion, h.remote))
		defer phone.Close()
		go func() { _ = phone.Serve(remote) }()
	}
	ui := httpServer(app.handler(ownerUI, app.adminURL))
	service := httpServer(app.handler(agentAPI, app.mcpURL))
	defer ui.Close()
	defer service.Close()
	go func() { _ = ui.Serve(listener) }()
	go func() { _ = service.Serve(agent) }()
	fmt.Println("FIXTURE", app.launch(), app.mcpURL)
	select {
	case <-ctx.Done():
	case <-time.After(4 * time.Minute):
	}
}

func TestBridgeRoundtrip(t *testing.T) {
	in, childOut := io.Pipe()
	childIn, out := io.Pipe()
	drain, gate := io.Pipe()
	defer childOut.Close()
	defer childIn.Close()
	// Deliver both replies before call starts reading. A cancelled call's
	// late frame must neither occupy a reply slot nor drop the fresh result.
	b := newPipe(in, io.MultiWriter(out, gate), func(string) {})
	go func() {
		defer drain.Close()
		var call nativeCall
		if json.NewDecoder(childIn).Decode(&call) != nil {
			return
		}
		replies := json.NewEncoder(childOut)
		_ = replies.Encode(nativeResponse{ID: "previous", Image: "stale"})
		_ = replies.Encode(nativeResponse{ID: call.ID, Controls: []control{{Role: "button", Name: "OK"}}})
		// The listener must finish dispatching both replies to read this event.
		_ = replies.Encode(nativeResponse{Op: "open"})
		_ = json.NewDecoder(drain).Decode(&call)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	result, e := b.call(ctx, nativeCall{Op: "read"})
	if e != nil || len(result.Controls) != 1 || result.Controls[0].Name != "OK" {
		t.Fatal(result, e)
	}
}

type revokingReader struct {
	io.Reader
	revoke func()
}

func (r *revokingReader) Read(p []byte) (int, error) {
	if r.revoke != nil {
		r.revoke()
		r.revoke = nil
	}
	return r.Reader.Read(p)
}

func TestPhoneRevokedDuringRequest(t *testing.T) {
	h, _, _, _ := testHub(t)
	origin := "https://computer.test.ts.net:8443"
	h.remote = origin
	h.phoneHash = digest("test-phone")
	h.phoneExpires = time.Now().Add(time.Hour)
	app := &application{h: h}
	req := httptest.NewRequest("POST", origin+"/api/status", &revokingReader{strings.NewReader("{}"), h.unpair})
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-phone")
	response := httptest.NewRecorder()
	app.handler(companion, origin).ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("revoked phone got %d", response.Code)
	}
}
func TestShortConnectionConsumesBodyBeforeReply(t *testing.T) {
	h, _, _, _ := testHub(t)
	a := application{h: h, adminURL: "http://127.0.0.1:8081", mcpURL: "http://127.0.0.1:8082"}
	code := strings.Split(a.launch(), "#open/")[1]
	for _, test := range []struct {
		kind           surface
		url, path, key string
		want           int
	}{
		{ownerUI, a.adminURL, "/api/bootstrap", code, 200},
		{ownerUI, a.adminURL, "/api/bootstrap", code, 401},
		{ownerUI, a.adminURL, "/api/status", "bad", 401},
		{agentAPI, a.mcpURL, "/mcp", "bad", 401},
	} {
		body := strings.NewReader("{}")
		req := httptest.NewRequest(http.MethodPost, test.url+test.path, body)
		req.Close = true
		req.Header.Set("Authorization", "Bearer "+test.key)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.handler(test.kind, test.url).ServeHTTP(w, req)
		if w.Code != test.want || body.Len() != 0 {
			t.Errorf("%s returned %d and left %d bytes unread", test.path, w.Code, body.Len())
		}
	}
}

func TestBadBootstrapCannotConsumeTicket(t *testing.T) {
	h, _, _, _ := testHub(t)
	a := application{h: h, adminURL: "http://127.0.0.1:8081"}
	admin := a.handler(ownerUI, a.adminURL)
	code := strings.Split(a.launch(), "#open/")[1]
	post(t, admin, a.adminURL, "/api/bootstrap", code, strings.Repeat(" ", 8193), nil, 413)
	for _, bad := range []string{"{", "null", "[]", "{}{}", "{\"extra\":1}"} {
		post(t, admin, a.adminURL, "/api/bootstrap", code, bad, nil, 400)
	}
	post(t, admin, a.adminURL, "/api/bootstrap", code, "{ }", nil, 200)
}
func TestSeparateAgentKeysForPrivateNetwork(t *testing.T) {
	h, local, localKey, _ := testHub(t)
	app := application{h: h, adminURL: "http://127.0.0.1:8081", mcpURL: "http://127.0.0.1:8082"}
	owner := app.handler(ownerUI, app.adminURL)
	localMCP := app.handler(agentAPI, app.mcpURL)
	ticket := strings.Split(app.launch(), "#open/")[1]
	token := post(t, owner, app.adminURL, "/api/bootstrap", ticket, "{}", nil, 200)["token"].(string)
	add := func(status int) object {
		return post(t, owner, app.adminURL, "/api/add", token, "{\"name\":\"Laptop\",\"remote\":true}", nil, status)
	}
	if add(400)["error"] != "offline" {
		t.Fatal("remote keys require a verified private route")
	}
	h.remote = "https://computer.test.ts.net:8443"
	remoteMCP := app.handler(companion, h.remote)
	remote := add(200)
	key := remote["token"].(string)
	ping := "{\"jsonrpc\":\"2.0\",\"method\":\"ping\",\"id\":1}"
	post(t, remoteMCP, h.remote, "/mcp", localKey, ping, nil, 401)
	post(t, localMCP, app.mcpURL, "/mcp", key, ping, nil, 401)
	if len(h.lastSeen) != 0 {
		t.Fatal("wrong listener counted as authenticated contact")
	}
	post(t, localMCP, app.mcpURL, "/mcp", localKey, ping, nil, 200)
	post(t, remoteMCP, h.remote, "/mcp", key, ping, nil, 200)
	if h.lastSeen[local.ID].IsZero() || h.lastSeen[remote["id"].(string)].IsZero() {
		t.Fatal("missing contact")
	}
	encoded, err := json.Marshal(h.cfg)
	if err != nil {
		t.Fatal(err)
	}
	var restored configuration
	if err = json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}
	again := newHub(restored, "", nil)
	if _, ok := again.authenticate(key, true); ok {
		t.Fatal("remote access persisted across restart")
	}
	again.remote = h.remote
	if _, ok := again.authenticate(key, true); !ok {
		t.Fatal("remote agent lost its scope")
	}
	if _, ok := again.authenticate(localKey, true); ok {
		t.Fatal("legacy local key was promoted")
	}
	if _, ok := again.authenticate(key, false); ok {
		t.Fatal("private-network key worked locally")
	}
	if e := h.revoke(remote["id"].(string)); e != nil {
		t.Fatal(e)
	}
	post(t, remoteMCP, h.remote, "/mcp", key, ping, nil, 401)
	post(t, localMCP, app.mcpURL, "/mcp", localKey, ping, nil, 200)
}

func TestChangedOfferClosesOpenDialogs(t *testing.T) {
	for _, change := range []string{"duration", "permission", "untilStopped"} {
		t.Run(change, func(t *testing.T) {
			h, c, _, _ := testHub(t)
			id, ticket := offer(t, h, c, "control")
			next := h.cfg.Preferences
			if change == "permission" {
				next.ReadOnly = true
			} else if change == "untilStopped" {
				next.UntilStopped = true
			} else {
				next.Minutes = 15
			}
			if err := h.configure(next); err != nil {
				t.Fatal(err)
			}
			if e := h.decide(ticket, "1", "control"); e != fault("expired") {
				t.Fatal("stale approval allowed", e)
			}
			s, _ := h.status(c.ID, id, false)
			if s["state"] != "closed" {
				t.Fatal("request did not close")
			}
		})
	}
}
func TestBusyDashboardPortAndSecondLaunch(t *testing.T) {
	// Occupy the preferred port with an unrelated service. It must never
	// receive a launch request, a Rienda ticket or any probe.
	occupied, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	_, preferred, _ := net.SplitHostPort(occupied.Addr().String())
	panel, err := listenDashboard(preferred)
	if err != nil {
		t.Fatal(err)
	}
	defer panel.Close()
	if panel.Addr().String() == occupied.Addr().String() || !strings.HasPrefix(panel.Addr().String(), "127.0.0.1:") {
		t.Fatal("unexpected dashboard address")
	}
	h, _, _, _ := testHub(t)
	shown := make(chan string, 1)
	a := &application{h: h, adminURL: "http://" + panel.Addr().String(), focus: func(link string) { shown <- link }}
	s := httpServer(a.handler(ownerUI, a.adminURL))
	defer s.Close()
	go func() { _ = s.Serve(panel) }()
	local := httptest.NewUnstartedServer(nil)
	a.mcpURL = "http://" + local.Listener.Addr().String()
	local.Config.Handler = a.handler(agentAPI, a.mcpURL)
	local.Start()
	defer local.Close()
	if !wakeInstance(a.mcpURL) {
		t.Fatal("second launch failed")
	}
	select {
	case link := <-shown:
		if !strings.HasPrefix(link, a.adminURL+"/#open/") {
			t.Fatal("panel opened on wrong origin")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("panel not shown")
	}
	for _, tc := range []struct {
		surface surface
		origin  string
		method  string
		browser bool
	}{
		{companion, "https://machine.test.ts.net:8443", "HEAD", false},
		{ownerUI, a.adminURL, "HEAD", false},
		{agentAPI, a.mcpURL, "HEAD", true},
		{agentAPI, a.mcpURL, "GET", false},
	} {
		req := httptest.NewRequest(tc.method, tc.origin+"/.well-known/rienda", nil)
		if tc.browser {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		a.handler(tc.surface, tc.origin).ServeHTTP(w, req)
		if w.Code != 404 || w.Header().Get("X-Rienda-Panel-Port") != "" {
			t.Fatal("panel discovery on wrong surface")
		}
	}
}

func TestHostEventsAndStatus(t *testing.T) {
	seen := make(chan string, 8)
	newPipe(strings.NewReader(`{"op":"lock"}`+"\n"+`{"op":"unlock"}`+"\n"+`{"op":"shell"}`+"\n"), io.Discard, func(op string) { seen <- op })
	for _, want := range []string{"lock", "unlock", "quit"} {
		if got := <-seen; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	h, c, _, _ := testHub(t)
	h.cfg.Preferences.Language = "es"
	check := func(want string) {
		t.Helper()
		if s := h.hostStatus(); s.Status != want || s.Language != "es" {
			t.Fatalf("got %+v, want %q", s, want)
		}
	}
	check("idle")
	// The owner started the simulation, so the menu bar has nothing to announce.
	if _, e := h.request(credential{ID: "practice", Name: "Rienda"}, "Practice", "control"); e != nil {
		t.Fatal(e)
	}
	check("idle")
	_, ticket := offer(t, h, c, "read")
	check("pending")
	if e := h.decide(ticket, "1", "read"); e != nil {
		t.Fatal(e)
	}
	check("read")
	h.setLocked(true)
	check("paused")
}

func TestStartupFailuresAreDistinct(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "settings.json")
	if e := os.WriteFile(broken, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	_, damaged := loadConfig(broken)
	_, unreadable := loadConfig(filepath.Dir(broken))
	for _, tc := range []struct {
		err  error
		want int
	}{{errPort, 3}, {damaged, 4}, {unreadable, 4}, {io.EOF, 1}} {
		if got := exitCode(tc.err); got != tc.want {
			t.Fatalf("%v exits with %d, want %d", tc.err, got, tc.want)
		}
	}
}

// Check the manifests from this build even when the suite is run from a
// read-only app bundle with no source checkout.
//
//go:embed native/mac/Info.plist native/windows/rienda.manifest
var packageManifests embed.FS

func TestPackagedVersionsMatch(t *testing.T) {
	for file, want := range map[string]string{
		"native/mac/Info.plist":          "<key>CFBundleShortVersionString</key><string>" + version + "</string>",
		"native/windows/rienda.manifest": `name="Rienda" version="` + version + `.0"`,
	} {
		data, e := packageManifests.ReadFile(file)
		if e != nil || !strings.Contains(string(data), want) {
			t.Errorf("%s does not declare %s (%v)", file, version, e)
		}
	}
}

func TestStdioAgainstMCP(t *testing.T) {
	h, _, raw, _ := testHub(t)
	s := httptest.NewUnstartedServer(nil)
	origin := "http://" + s.Listener.Addr().String()
	s.Config.Handler = (&application{h: h}).handler(agentAPI, origin)
	s.Start()
	defer s.Close()
	data := `{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2025-11-25"},"id":1}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","method":"tools/list","id":"query"}
`
	var buf strings.Builder
	if err := relayStdio(strings.NewReader(data), &buf, s.Client(), s.URL+"/mcp", raw); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "screenshot") || !strings.Contains(lines[1], `"id":"query"`) || strings.Contains(buf.String(), raw) {
		t.Fatal("invalid stdio relay")
	}
	if err := relayStdio(strings.NewReader(data), io.Discard, s.Client(), s.URL+"/mcp", "invalid"); err == nil {
		t.Fatal("wrong token accepted")
	}
}
