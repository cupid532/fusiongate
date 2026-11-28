package fusiongate

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOutputModeControlsUpstreamStream(t *testing.T) {
	for _, tc := range []struct {
		name, mode, path, payload string
		wantStream                any
		wantJSON                  bool
	}{
		{"adaptive follows a streaming client", outputAuto, "/v1/chat/completions", `{"model":"public-model","messages":[{"role":"user","content":"hi"}],"stream":true}`, true, false},
		{"adaptive follows a JSON client", outputAuto, "/v1/chat/completions", `{"model":"public-model","messages":[{"role":"user","content":"hi"}],"stream":false}`, false, true},
		{"forced stream buffers SSE for a JSON client", outputStream, "/v1/responses", `{"model":"public-model","input":"hi","stream":false}`, true, true},
		{"forced JSON returns JSON to a streaming client", outputJSON, "/v1/messages", `{"model":"public-model","messages":[{"role":"user","content":"hi"}],"max_tokens":16,"stream":true}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got map[string]any
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &got)
				if got["stream"] == true {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = w.Write([]byte(outputModeSSE(r.URL.Path)))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(outputModeJSON(r.URL.Path)))
			}))
			defer upstream.Close()
			a, err := New(testConfig(t))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			id := insertTestProvider(t, a, "output-mode", "openai_compatible", upstream.URL, "secret", 1, 100, "normalized", "any", 0, 3, 30)
			if _, err := a.db.Exec(`UPDATE providers SET output_mode=? WHERE id=?`, tc.mode, id); err != nil {
				t.Fatal(err)
			}
			insertTestRoute(t, a, id, "public-model", "upstream-model", "chat,stream", 1)
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.payload))
			req.Header.Set("Authorization", "Bearer "+insertTestKey(t, a, false))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			a.Router().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || got["stream"] != tc.wantStream || got["model"] != "upstream-model" {
				t.Fatalf("status=%d upstream=%v wantStream=%v body=%s", rec.Code, got, tc.wantStream, rec.Body.String())
			}
			downstreamJSON := json.Valid(rec.Body.Bytes()) && !strings.Contains(rec.Body.String(), "data:")
			if downstreamJSON != tc.wantJSON {
				t.Fatalf("downstreamJSON=%v body=%s", downstreamJSON, rec.Body.String())
			}
		})
	}
}

func TestOutputModeDoesNotForceGeminiBridgeToStream(t *testing.T) {
	var got map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"chat","choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`))
	}))
	defer upstream.Close()
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertTestProvider(t, a, "gemini-output", "openai_compatible", upstream.URL, "secret", 1, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.db.Exec(`UPDATE providers SET output_mode='json' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	insertTestRoute(t, a, id, "public-model", "gemini-model", "chat,stream", 1)
	req := httptest.NewRequest(http.MethodPost, "/v1beta/models/public-model:streamGenerateContent", strings.NewReader(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`))
	req.Header.Set("x-goog-api-key", insertTestKey(t, a, false))
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || got["stream"] != false {
		t.Fatalf("status=%d upstream=%v body=%s", rec.Code, got, rec.Body.String())
	}
}

func outputModeSSE(path string) string {
	switch {
	case strings.Contains(path, "/responses"):
		return codexCompletedSSE("resp-output-mode")
	case strings.Contains(path, "/messages"):
		return "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg\",\"type\":\"message\",\"role\":\"assistant\",\"content\":[],\"model\":\"upstream-model\",\"usage\":{\"input_tokens\":1,\"output_tokens\":1}}}\n\nevent: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\nevent: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"OK\"}}\n\nevent: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\nevent: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":1}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	default:
		return "data: {\"id\":\"chat\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"OK\"},\"finish_reason\":null}]}\n\ndata: {\"id\":\"chat\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":1,\"completion_tokens\":1,\"total_tokens\":2}}\n\ndata: [DONE]\n\n"
	}
}

func outputModeJSON(path string) string {
	switch {
	case strings.Contains(path, "/responses"):
		return `{"id":"resp-output-mode","object":"response","status":"completed","model":"upstream-model","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"OK"}]}]}`
	case strings.Contains(path, "/messages"):
		return `{"id":"msg","type":"message","role":"assistant","model":"upstream-model","content":[{"type":"text","text":"OK"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`
	default:
		return `{"id":"chat","object":"chat.completion","model":"upstream-model","choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`
	}
}
