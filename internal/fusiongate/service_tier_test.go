package fusiongate

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestServiceTierCodex(t *testing.T) {
	for _, path := range []string{"/v1/chat/completions", "/v1/responses"} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%t", path, stream), func(t *testing.T) {
				a, key, done := bridgeFixture(t, "codex_oauth", func(w http.ResponseWriter, r *http.Request) {
					var body map[string]any
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["service_tier"] != "priority" || asMap(body["reasoning"])["effort"] != "high" || body["prompt_cache_key"] != "abc" {
						t.Errorf("unexpected request: %v (%v)", body, err)
					}
					w.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprint(w, `event: response.output_text.delta
data: {"type":"response.output_text.delta","delta":"pong"}

event: response.completed
data: {"type":"response.completed","response":{"id":"resp_test","status":"completed","service_tier":"default","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"pong"}]}],"usage":{"input_tokens":9,"output_tokens":2}}}

`)
				})
				defer done()
				fields := `"input":"ping","reasoning":{"effort":"high"}`
				if path == "/v1/chat/completions" {
					fields = `"messages":[{"role":"user","content":"ping"}],"reasoning_effort":"high"`
				}
				rec := bridgeRequest(t, a, key, path, fmt.Sprintf(`{"model":"public-model","service_tier":"fast","stream":%t,"prompt_cache_key":"abc",%s}`, stream, fields))
				if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"service_tier":"default"`) {
					t.Errorf("%d: %s", rec.Code, rec.Body.String())
				}
				a.flushLedgerWrites()
				var diag string
				if err := a.db.QueryRow(`SELECT diagnostics_json FROM request_ledger WHERE success=1`).Scan(&diag); err != nil {
					t.Fatal(err)
				}
				for _, field := range []string{`"requested_service_tier":"fast"`, `"forwarded_service_tier":"priority"`, `"observed_service_tier":"default"`} {
					if !strings.Contains(diag, field) {
						t.Errorf("missing %s: %s", field, diag)
					}
				}
			})
		}
	}
}

func TestServiceTierChatFallback(t *testing.T) {
	for _, stream := range []bool{false, true} {
		a, key, done := bridgeFixture(t, "openai_compatible", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/chat/completions" {
				http.Error(w, "unknown endpoint", http.StatusNotFound)
				return
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["service_tier"] != "priority" {
				t.Errorf("unexpected chat request: %v (%v)", body, err)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"role":"assistant","content":"ok"}}],"service_tier":"priority"}

data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]

`)
		})
		rec := bridgeRequest(t, a, key, "/v1/responses", fmt.Sprintf(`{"model":"public-model","input":"ping","stream":%t,"service_tier":"priority"}`, stream))
		done()
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"service_tier":"priority"`) {
			t.Errorf("%d: %s", rec.Code, rec.Body.String())
		}
	}
}

func TestServiceTierRefusalDoesNotRetry(t *testing.T) {
	var attempts atomic.Int32
	a, key, done := bridgeFixture(t, "openai_compatible", func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["service_tier"] != "priority" {
			t.Errorf("unexpected chat request: %v (%v)", body, err)
		}
		http.Error(w, "unsupported service_tier", http.StatusBadRequest)
	})
	defer done()
	rec := bridgeRequest(t, a, key, "/v1/chat/completions", `{"model":"public-model","messages":[{"role":"user","content":"hi"}],"service_tier":"fast"}`)
	if rec.Code != 400 || attempts.Load() != 1 {
		t.Fatalf("status=%d attempts=%d", rec.Code, attempts.Load())
	}
}

func TestServiceTierResponsesToChat(t *testing.T) {
	for _, tier := range []string{"", "priority", "default", "auto", "flex"} {
		body := map[string]any{"model": "m", "input": "hi"}
		if tier != "" {
			body["service_tier"] = tier
		}
		raw, _ := json.Marshal(body)
		chat, _, _, err := bridgeClientToChat(wireResponses, raw, "/v1/responses")
		if err != nil || chat["service_tier"] != body["service_tier"] {
			t.Errorf("tier %q: %v %v", tier, chat, err)
		}
	}
}
