package fusiongate

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type consoleCall func(method, path, body string, want int) *httptest.ResponseRecorder

func signedInConsole(t *testing.T, a *App) consoleCall {
	t.Helper()
	router := a.Router()
	var cookies []*http.Cookie
	var session struct {
		Token string `json:"csrf_token"`
	}
	call := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/admin/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", session.Token)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s status=%d want %d", method, path, rec.Code, want)
		}
		return rec
	}
	login := call("POST", "login", `{"password":"correct horse battery staple"}`, 200)
	cookies = login.Result().Cookies()
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil || session.Token == "" {
		t.Fatal("login did not return csrf token")
	}
	return call
}

func TestClearHistoryPreservesBudget(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	console := signedInConsole(t, a)
	id := budgetTestKey(t, a, "fg_clear_history", 1000000)
	settleSpend(a, id, "completed", 250000)
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, httptest.NewRequest("POST", "/api/admin/ledger/clear", nil))
	if rec.Code != 401 || len(requestListForTest(t, console)) != 1 {
		t.Fatal("anonymous clear must be rejected without removing history")
	}
	console("POST", "ledger/clear", "", 200)
	if len(requestListForTest(t, console)) != 0 {
		t.Fatal("completed request still listed")
	}
	var keys []struct {
		Spent     int64 `json:"spent_micros"`
		Remaining int64 `json:"remaining_micros"`
	}
	if err := json.Unmarshal(console("GET", "keys", "", 200).Body.Bytes(), &keys); err != nil || len(keys) != 1 || keys[0].Spent != 250000 || keys[0].Remaining != 750000 {
		t.Fatalf("budget after clear %+v: %v", keys, err)
	}
}

func TestBackgroundRecoveryRestoresRequests(t *testing.T) {
	var healthy atomic.Bool
	a, key, done := recoveryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if !healthy.Load() {
			http.Error(w, "unavailable", 503)
			return
		}
		if r.Method == "GET" {
			w.Write([]byte(`{"data":[{"id":"native"}]}`))
			return
		}
		w.Write([]byte(`{"answer":"restored"}`))
	})
	defer done()
	console := signedInConsole(t, a)
	send := func() *httptest.ResponseRecorder {
		return gatewayRequest(t, a, "/v1/responses", key, `{"model":"native"}`, "")
	}
	if send().Code == 200 {
		t.Fatal("unexpected upstream success")
	}
	state := func() recoveryFault {
		t.Helper()
		var data struct {
			Faults []recoveryFault `json:"faults"`
		}
		if err := json.Unmarshal(console("GET", "recovery", "", 200).Body.Bytes(), &data); err != nil || len(data.Faults) != 1 {
			t.Fatalf("faults=%v err=%v", data, err)
		}
		return data.Faults[0]
	}
	if f := state(); f.Status != "locked" {
		t.Fatalf("initial state %+v", f)
	}
	healthy.Store(true)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a.StartBackgroundTasks(ctx)
	deadline := time.Now().Add(16 * time.Second)
	for f := state(); f.Status != "half_open" && f.Status != "healthy"; f = state() {
		if time.Now().After(deadline) {
			t.Fatalf("did not recover %+v", f)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := send(); got.Code != 200 || !strings.Contains(got.Body.String(), "restored") {
		t.Fatalf("after recovery %d %s", got.Code, got.Body)
	}
}

func TestKeyEgressOnWire(t *testing.T) {
	for _, mode := range []string{"inherit", "direct", "unavailable"} {
		t.Run(mode, func(t *testing.T) {
			var direct, proxied atomic.Int32
			endpoint := func(count *atomic.Int32) *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					count.Add(1)
					w.Header().Set("Content-Type", "application/json")
					w.Write([]byte(`{"answer":"ok"}`))
				}))
			}
			upstream := endpoint(&direct)
			defer upstream.Close()
			proxy := endpoint(&proxied)
			defer proxy.Close()
			a, err := New(testConfig(t))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			key := insertTestKey(t, a, true)
			p := insertTestProvider(t, a, "egress", "openai_compatible", upstream.URL, "legacy", 1, 1, "normalized", "any", 0, 1, 30)
			insertTestRoute(t, a, p, "native", "native", "chat,stream", 0)
			n := insertIPPoolNodeForTest(t, a, "local", 22000)
			if _, err := a.db.Exec("UPDATE providers SET ip_pool_node_id=?,multi_key_initialized=1 WHERE id=?", n, p); err != nil {
				t.Fatal(err)
			}
			egress := "inherit"
			if mode == "direct" {
				egress = "direct"
			}
			insertProviderKeyForTest(t, a, p, "sk-local", "only", "", egress, nil, 1, 0)
			if mode != "unavailable" {
				if _, err := a.db.Exec("UPDATE ip_pool_nodes SET enabled=1 WHERE id=?", n); err != nil {
					t.Fatal(err)
				}
				proxyURL, err := url.Parse(proxy.URL)
				if err != nil {
					t.Fatal(err)
				}
				a.ipPool.clients[n] = &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
			}
			rec := gatewayRequest(t, a, "/v1/responses", key, `{"model":"native"}`, "")
			got := fmt.Sprintf("%t/%d/%d", rec.Code == 200, direct.Load(), proxied.Load())
			want := map[string]string{"inherit": "true/0/1", "direct": "true/1/0", "unavailable": "false/0/0"}[mode]
			if got != want {
				t.Fatalf("success/direct/proxy=%s want %s: %s", got, want, rec.Body)
			}
		})
	}
}

func TestPublicInferenceExcludesSessionOnlyProviders(t *testing.T) {
	for _, kind := range []string{"grok_console", "grok_web"} {
		t.Run(kind, func(t *testing.T) {
			a, err := New(testConfig(t))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			p := insertTestProvider(t, a, "restricted", kind, "https://example.invalid", "fixture", 1, 1, "normalized", "any", 0, 1, 30)
			insertTestRoute(t, a, p, "public", "internal", "chat,stream", 0)
			rec := gatewayRequest(t, a, "/v1/chat/completions", insertTestKey(t, a, true), `{"model":"public","messages":[{"role":"user","content":"hi"}]}`, "")
			if rec.Code != 404 || !strings.Contains(rec.Body.String(), "no_eligible_model_route") {
				t.Fatalf("status=%d %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestRepeatedUpstreamFailuresIncreaseProbeDelay(t *testing.T) {
	a, key, done := recoveryFixture(t, func(w http.ResponseWriter, r *http.Request) { http.Error(w, "unavailable", 503) })
	defer done()
	console := signedInConsole(t, a)
	for range 2 {
		if gatewayRequest(t, a, "/v1/responses", key, `{"model":"native"}`, "").Code == 200 {
			t.Fatal("unexpected upstream success")
		}
	}
	var data struct {
		Faults []recoveryFault `json:"faults"`
	}
	if err := json.Unmarshal(console("GET", "recovery", "", 200).Body.Bytes(), &data); err != nil || len(data.Faults) != 1 {
		t.Fatalf("faults=%v err=%v", data, err)
	}
	f := data.Faults[0]
	updated, err := time.Parse(time.RFC3339Nano, f.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	next, err := time.Parse(time.RFC3339Nano, f.NextProbeAt)
	if err != nil {
		t.Fatal(err)
	}
	if f.Level != 2 || next.Sub(updated) < 29*time.Second || next.Sub(updated) > 31*time.Second {
		t.Fatalf("second failure level=%d delay=%v", f.Level, next.Sub(updated))
	}
}

func recoveryFixture(t *testing.T, handler http.HandlerFunc) (*App, string, func()) {
	t.Helper()
	cfg := testConfig(t)
	cfg.MaxFailoverAttempts = 1
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	p := insertTestProvider(t, a, "recovery", "openai_compatible", server.URL, "local", 1, 1, "normalized", "any", 0, 5, 30)
	insertTestRoute(t, a, p, "native", "native", "chat,stream", 0)
	return a, insertTestKey(t, a, true), func() { a.Close(); server.Close() }
}
