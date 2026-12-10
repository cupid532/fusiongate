package fusiongate

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestChatResponseFormatMapsToResponsesTextFormat(t *testing.T) {
	raw := []byte(`{"model":"public-model","messages":[{"role":"user","content":"hi"}],"response_format":{"type":"json_schema","json_schema":{"name":"answer","schema":{"type":"object","properties":{"ok":{"type":"boolean"}}},"strict":true}}}`)
	if err := validateBridgeRoute(wireChat, wireResponses, raw, "/v1/chat/completions"); err != nil {
		t.Fatalf("Chat→Responses must keep structured output: %v", err)
	}
	chat, _, _, err := bridgeClientToChat(wireChat, raw, "/v1/chat/completions")
	if err != nil {
		t.Fatal(err)
	}
	encoded, path, err := bridgeUpstreamBody(wireResponses, chat, resolvedRoute{
		Provider: Provider{Type: "openai_compatible"},
		Route:    Route{UpstreamModel: "upstream-model"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if path != "/v1/responses" {
		t.Fatalf("path = %s", path)
	}
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["response_format"]; ok {
		t.Fatalf("response_format must not leak into Responses body: %v", body)
	}
	format := asMap(asMap(body["text"])["format"])
	if asString(format["type"]) != "json_schema" || asString(format["name"]) != "answer" || format["strict"] != true {
		t.Fatalf("text.format = %v", format)
	}
	schema := asMap(format["schema"])
	if asString(schema["type"]) != "object" {
		t.Fatalf("schema = %v", schema)
	}
}

func TestChatJsonObjectMapsToResponsesTextFormat(t *testing.T) {
	raw := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}],"response_format":{"type":"json_object"}}`)
	chat, _, _, err := bridgeClientToChat(wireChat, raw, "/v1/chat/completions")
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := bridgeUpstreamBody(wireResponses, chat, resolvedRoute{
		Provider: Provider{Type: "codex_oauth"},
		Route:    Route{UpstreamModel: "upstream-model"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	format := asMap(asMap(body["text"])["format"])
	if asString(format["type"]) != "json_object" {
		t.Fatalf("text.format = %v", format)
	}
}

func TestResponsesTextFormatMapsToChatResponseFormat(t *testing.T) {
	raw := []byte(`{"model":"m","input":"hi","text":{"format":{"type":"json_schema","name":"answer","schema":{"type":"object"},"strict":true}}}`)
	chat, _, _, err := bridgeClientToChat(wireResponses, raw, "/v1/responses")
	if err != nil {
		t.Fatal(err)
	}
	format := asMap(chat["response_format"])
	if asString(format["type"]) != "json_schema" {
		t.Fatalf("response_format = %v", format)
	}
	schema := asMap(format["json_schema"])
	if asString(schema["name"]) != "answer" || schema["strict"] != true {
		t.Fatalf("json_schema = %v", schema)
	}
}

func TestAdaptiveContractModeDropsWhenNoPreservingChannel(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	a, key, done := messagesOnlyFixture(t, &bodies, &mu)
	defer done()
	if _, err := a.db.Exec(`INSERT INTO settings(key,value) VALUES('inference_settings',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		`{"strategy":"priority_failover","channel_attempts":3,"max_attempts":9,"channel_window_seconds":30,"failover_window_seconds":120,"session_idle_days":7,"session_max_days":30,"session_capacity":10000,"bridge_contract_mode":"adaptive"}`); err != nil {
		t.Fatal(err)
	}

	rec := bridgeRequest(t, a, key, "/v1/chat/completions", jsonContractBody)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"content":"hello"`) {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get(bridgeLostContractHeader); got != "response_format" {
		t.Fatalf("Lost-Contract header = %q", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 {
		t.Fatalf("upstream calls = %d", len(bodies))
	}
	if _, ok := bodies[0]["response_format"]; ok {
		t.Fatalf("contract must be dropped upstream: %v", bodies[0])
	}
}

func TestChatStructuredOutputReachesCodexResponses(t *testing.T) {
	var received map[string]any
	a, key, done := bridgeFixture(t, "codex_oauth", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &received)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"{\\\"ok\\\":true}\"}\n\n")
		fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"usage\":{\"input_tokens\":3,\"output_tokens\":2}}}\n\n")
	})
	defer done()
	if _, err := a.db.Exec(`UPDATE providers SET base_url=base_url||'/backend-api/codex'`); err != nil {
		t.Fatal(err)
	}
	rec := bridgeRequest(t, a, key, "/v1/chat/completions", jsonContractBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	format := asMap(asMap(received["text"])["format"])
	if asString(format["type"]) != "json_object" {
		t.Fatalf("codex text.format = %v body=%v", format, received)
	}
	if rec.Header().Get(bridgeLostContractHeader) != "" {
		t.Fatalf("preserved contracts must not advertise a loss")
	}
}

func TestCallerConsentedLossSetsResponseHeader(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	a, key, done := messagesOnlyFixture(t, &bodies, &mu)
	defer done()

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(jsonContractBody))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(bridgeLossHeader, "response_format")
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get(bridgeLostContractHeader); got != "response_format" {
		t.Fatalf("Lost-Contract header = %q", got)
	}
}
