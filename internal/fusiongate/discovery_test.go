package fusiongate

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAnthropicDiscoveryDoesNotProbeGenerationProtocols(t *testing.T) {

	var responseProbes atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "claude-auto"}}})
		case "/v1/responses":
			responseProbes.Add(1)
			if r.Header.Get("x-api-key") != "secret" {
				t.Errorf("api key=%q", r.Header.Get("x-api-key"))
			}
			writeJSON(w, http.StatusOK, map[string]any{"id": "resp-probe", "status": "completed", "output": []any{map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": "OK"}}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "anthropic-auto", "anthropic", upstream.URL, "secret", 1, 100, "normalized", "any", 0, 3, 30)
	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if responseProbes.Load() != 0 || len(discovery.Models) != 1 || matchesCapability(discovery.Models[0].Capabilities, "protocol:responses") {
		t.Fatalf("probes=%d models=%#v", responseProbes.Load(), discovery.Models)
	}
	result, err := a.importDiscoveredModels(context.Background(), providerID, discovery.Models, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 1 {
		t.Fatalf("result=%#v", result)
	}
	var capabilities string
	if err := a.db.QueryRow(`SELECT capabilities FROM model_routes WHERE provider_id=?`, providerID).Scan(&capabilities); err != nil {
		t.Fatal(err)
	}
	if matchesCapability(capabilities, "protocol:responses") {
		t.Fatalf("capabilities=%q", capabilities)
	}
}

func TestAnthropicCompatibleDiscovery(t *testing.T) {
	testAnthropicCompatibleDiscovery(t)
}

func testAnthropicCompatibleDiscovery(t *testing.T) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("limit") != "1000" || r.Header.Get("x-api-key") != "secret" || r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Errorf("discovery query=%q key=%q version=%q", r.URL.RawQuery, r.Header.Get("x-api-key"), r.Header.Get("anthropic-version"))
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "claude-compatible"}}})
	}))
	defer upstream.Close()
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "anthropic-compatible", "anthropic_compatible", upstream.URL, "secret", 1, 100, "normalized", "any", 0, 3, 30)
	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil || len(discovery.Models) != 1 || discovery.Models[0].UpstreamID != "claude-compatible" {
		t.Fatalf("discovery=%#v err=%v", discovery, err)
	}
}

func TestAnthropicDiscoveryDoesNotInventResponsesCapability(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "claude-messages-only"}}})
		case "/v1/responses":
			w.WriteHeader(http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "anthropic-messages-only", "anthropic", upstream.URL, "secret", 1, 100, "normalized", "any", 0, 3, 30)
	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Models) != 1 || matchesCapability(discovery.Models[0].Capabilities, "protocol:responses") {
		t.Fatalf("models=%#v", discovery.Models)
	}
}

func TestProviderCreationDiscoversCandidatesWithoutCreatingRoutes(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer upstream-secret" {
			t.Errorf("authorization = %q", got)
		}
		writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": []any{
			map[string]any{"id": "Chat-Large", "display_name": "Chat Large"},
			map[string]any{"id": "IMAGE-Alpha"},
			map[string]any{"id": "text-embedding-3-small"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	body := `{"name":"automatic","type":"openai_compatible","baseURL":"` + upstream.URL + `/v1","credential":"upstream-secret","priority":100,"weight":100,"request_timeout_ms":5000,"failure_threshold":3,"cooldown_seconds":30}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/providers", strings.NewReader(body))
	rec := httptest.NewRecorder()
	a.providers(rec, req, adminCtx{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response struct {
		ID             int64 `json:"id"`
		ModelDiscovery struct {
			Status     string            `json:"status"`
			Discovered int               `json:"discovered"`
			Skipped    int               `json:"skipped"`
			Models     []discoveredModel `json:"models"`
		} `json:"model_discovery"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.ModelDiscovery.Status != "ok" || response.ModelDiscovery.Discovered != 2 || response.ModelDiscovery.Skipped != 1 {
		t.Fatalf("discovery response = %#v", response.ModelDiscovery)
	}
	if len(response.ModelDiscovery.Models) != 2 || response.ModelDiscovery.Models[0].ID != "chat-large" || response.ModelDiscovery.Models[1].ID != "image-alpha" {
		t.Fatalf("candidate models = %#v", response.ModelDiscovery.Models)
	}
	if calls.Load() != 1 {
		t.Fatalf("model endpoint calls = %d", calls.Load())
	}
	var count int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id=?`, response.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("route count = %d; provider creation must not auto-import", count)
	}
}

func TestImportSelectedModelsIsSelectiveAndLowercasesAllModelIDs(t *testing.T) {
	var rootCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			http.NotFound(w, r)
		case "/models":
			rootCalls.Add(1)
			writeJSON(w, http.StatusOK, map[string]any{"models": []any{
				map[string]any{"id": "Model-B"},
				map[string]any{"id": "MODEL-A"},
				map[string]any{"id": "model-c"},
				map[string]any{"id": "model-a"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "fallback", "openai_compatible", upstream.URL, "secret", 100, 100, "normalized", "any", 0, 3, 30)

	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Discovered != 3 || len(discovery.Models) != 3 {
		t.Fatalf("discovery = %#v", discovery)
	}
	first, err := a.importSelectedModels(context.Background(), providerID, []string{"MODEL-B", "model-a", "model-a"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.importSelectedModels(context.Background(), providerID, []string{"model-a", "MODEL-B"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Selected != 2 || first.Added != 2 || first.Existing != 0 || second.Added != 0 || second.Existing != 2 {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	if rootCalls.Load() != 3 {
		t.Fatalf("root model endpoint calls = %d", rootCalls.Load())
	}

	rows, err := a.db.Query(`SELECT public_name,upstream_model FROM model_routes WHERE provider_id=? ORDER BY public_name`, providerID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got [][2]string
	for rows.Next() {
		var publicName, upstreamModel string
		if err := rows.Scan(&publicName, &upstreamModel); err != nil {
			t.Fatal(err)
		}
		got = append(got, [2]string{publicName, upstreamModel})
	}
	want := [][2]string{{"model-a", "model-a"}, {"model-b", "model-b"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("routes = %#v, want %#v", got, want)
	}
}

func TestDiscoveryURLsAutomaticallyTryCompatiblePathVariants(t *testing.T) {
	urls, err := discoveryURLs(discoveryProvider{Type: "openai_compatible", BaseURL: "https://gateway.example/api/v1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"https://gateway.example/api/v1/models",
		"https://gateway.example/api/models",
		"https://gateway.example/v1/models",
		"https://gateway.example/models",
	}
	if len(urls) != len(want) {
		t.Fatalf("urls=%#v", urls)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Fatalf("urls[%d]=%q, want %q", i, urls[i], want[i])
		}
	}
}

func TestDiscoveryFallsBackAfterForbiddenAndInvalidJSON(t *testing.T) {
	var paths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/v1/models":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"wrong endpoint"}`))
		case "/models":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html>dashboard</html>`))
		case "/api/v1/models":
			writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "MODEL-Compatible"}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	p := discoveryProvider{Type: "openai_compatible", BaseURL: upstream.URL + "/v1", Credential: "secret"}
	models, err := a.fetchDiscoveredModels(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "model-compatible" {
		t.Fatalf("models=%#v", models)
	}
	wantPaths := []string{"/v1/models", "/models", "/api/v1/models"}
	if len(paths) != len(wantPaths) {
		t.Fatalf("paths=%#v", paths)
	}
	for i := range wantPaths {
		if paths[i] != wantPaths[i] {
			t.Fatalf("paths[%d]=%q, want %q", i, paths[i], wantPaths[i])
		}
	}
}

func TestAutomaticImportSkipsRemovedModelsAndManualImportRestoresThem(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "excluded", "openai_compatible", "https://example.com/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	stamp := now()
	if _, err := a.db.Exec(`INSERT INTO model_route_exclusions(provider_id,public_name,upstream_model,created_at) VALUES(?,?,?,?)`, providerID, "model-a", "model-a", stamp); err != nil {
		t.Fatal(err)
	}
	models := []discoveredModel{{ID: "model-a", UpstreamID: "model-a", Capabilities: "chat,stream"}}
	automatic, err := a.importDiscoveredModels(context.Background(), providerID, models, false)
	if err != nil {
		t.Fatal(err)
	}
	if automatic.Added != 0 || automatic.Excluded != 1 {
		t.Fatalf("automatic import = %#v", automatic)
	}
	var routes int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id=?`, providerID).Scan(&routes); err != nil {
		t.Fatal(err)
	}
	if routes != 0 {
		t.Fatalf("automatic sync restored %d removed routes", routes)
	}
	manual, err := a.importDiscoveredModels(context.Background(), providerID, models, true)
	if err != nil {
		t.Fatal(err)
	}
	if manual.Added != 1 || manual.Excluded != 0 {
		t.Fatalf("manual import = %#v", manual)
	}
	var exclusions int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_route_exclusions WHERE provider_id=? AND public_name='model-a'`, providerID).Scan(&exclusions); err != nil {
		t.Fatal(err)
	}
	if exclusions != 0 {
		t.Fatalf("manual restore left %d exclusions", exclusions)
	}
}

func TestImportSelectedModelsRejectsModelsNotReturnedByUpstream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "allowed-model"}}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "safe-import", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)

	result, err := a.importSelectedModels(context.Background(), providerID, []string{"allowed-model", "invented-model"})
	if !errors.Is(err, errSelectedModelsUnavailable) {
		t.Fatalf("error = %v", err)
	}
	if result.Missing != 1 {
		t.Fatalf("result = %#v", result)
	}
	var count int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id=?`, providerID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("route count = %d; stale selection must be atomic", count)
	}
}

func TestImportModelsEndpointOnlyAddsCheckedModels(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{
			map[string]any{"id": "Alpha-Model"},
			map[string]any{"id": "beta-model"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "endpoint", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)

	req := httptest.NewRequest(http.MethodPost, "/api/admin/providers/1/import-models", strings.NewReader(`{"models":["ALPHA-MODEL"]}`))
	rec := httptest.NewRecorder()
	a.providerByID(rec, req, adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var result modelImportResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Added != 1 || result.Selected != 1 {
		t.Fatalf("result = %#v", result)
	}
	var publicName, upstreamModel string
	if err := a.db.QueryRow(`SELECT public_name,upstream_model FROM model_routes WHERE provider_id=?`, providerID).Scan(&publicName, &upstreamModel); err != nil {
		t.Fatal(err)
	}
	if publicName != "alpha-model" || upstreamModel != "alpha-model" {
		t.Fatalf("public=%q upstream=%q", publicName, upstreamModel)
	}
}

func TestManualRouteNormalizesPublicAndPreservesUpstreamModel(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "manual", "openai_compatible", "https://example.com/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)

	body := `{"provider_id":1,"public_name":"GPT-Custom","upstream_model":"GPT-Custom","capabilities":"chat,stream"}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/routes", strings.NewReader(body))
	rec := httptest.NewRecorder()
	a.routes(rec, req, adminCtx{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var publicName, upstreamModel string
	if err := a.db.QueryRow(`SELECT public_name,upstream_model FROM model_routes WHERE provider_id=?`, providerID).Scan(&publicName, &upstreamModel); err != nil {
		t.Fatal(err)
	}
	if publicName != "gpt-custom" || upstreamModel != "GPT-Custom" {
		t.Fatalf("public=%q upstream=%q", publicName, upstreamModel)
	}
}

func TestParseGeminiModelsStripsPrefixAndSkipsEmbeddingOnlyModels(t *testing.T) {
	raw := []byte(`{
	  "models": [
	    {"name":"models/Gemini-2.5-Pro","displayName":"Gemini 2.5 Pro","supportedGenerationMethods":["generateContent","countTokens"]},
	    {"name":"models/text-embedding-004","supportedGenerationMethods":["embedContent"]}
	  ]
	}`)
	models, _, err := parseDiscoveryModels(raw, "gemini")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 {
		t.Fatalf("models = %#v", models)
	}
	if models[0].ID != "gemini-2.5-pro" || models[0].UpstreamID != "Gemini-2.5-Pro" || models[0].Capabilities != "chat,stream" {
		t.Fatalf("generative model = %#v", models[0])
	}
	if models[1].ID != "text-embedding-004" || models[1].Capabilities != "unsupported" {
		t.Fatalf("embedding model = %#v", models[1])
	}
}

func TestParseOpenCodeModelsRecordsPerModelProtocol(t *testing.T) {
	raw := []byte(`{"data":[{"id":"gpt-5.6-sol"},{"id":"claude-sonnet-4-6"},{"id":"gemini-3.7-flash"},{"id":"glm-5.2"}]}`)
	models, _, err := parseDiscoveryModels(raw, "opencode")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"gpt-5.6-sol":       "protocol:responses",
		"claude-sonnet-4-6": "protocol:anthropic",
		"gemini-3.7-flash":  "protocol:gemini",
		"glm-5.2":           "protocol:chat",
	}
	for _, model := range models {
		if !matchesCapability(model.Capabilities, want[model.ID]) {
			t.Fatalf("model=%s capabilities=%s", model.ID, model.Capabilities)
		}
	}
}

func TestParseCodexModelCapabilities(t *testing.T) {
	raw := []byte(`{"models":[{"slug":"gpt-5.4","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"}],"default_reasoning_level":"medium","input_modalities":["text","image"]}]}`)
	models, _, err := parseDiscoveryModels(raw, "codex_oauth")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].Capabilities != "chat,stream,image_input,reasoning:low,reasoning:medium,reasoning:high,reasoning:xhigh,reasoning_default:medium" {
		t.Fatalf("models=%#v", models)
	}
}

func TestModelDiscoveryErrorsRedactGeminiCredential(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	baseURL := upstream.URL
	upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	secret := "secret-with/special+characters"
	_, err = a.fetchDiscoveredModels(context.Background(), discoveryProvider{Type: "gemini", BaseURL: baseURL, Credential: secret})
	if err == nil {
		t.Fatal("expected discovery error")
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "secret-with%2Fspecial") {
		t.Fatalf("credential leaked in error: %s", err)
	}
}

func TestOAuthProviderModelDiscoveryUsesCompatibleAuthorization(t *testing.T) {
	tests := []struct {
		name       string
		platform   string
		wantHeader string
		wantValue  string
		check      func(*testing.T, *http.Request)
	}{
		{
			name:       "codex",
			platform:   "codex",
			wantHeader: "Authorization",
			wantValue:  "Bearer codex-oauth-access",
			check: func(t *testing.T, r *http.Request) {
				if r.URL.Path != "/models" {
					t.Fatalf("path=%q", r.URL.Path)
				}
				if got := r.URL.Query().Get("client_version"); got != defaultCodexCLIVersion {
					t.Fatalf("client_version=%q", got)
				}
				if got := r.Header.Get("ChatGPT-Account-ID"); got != "acct-discovery" {
					t.Fatalf("ChatGPT-Account-ID=%q", got)
				}
				if got := r.Header.Get("Originator"); got != "codex_cli_rs" {
					t.Fatalf("Originator=%q", got)
				}
				if got := r.Header.Get("User-Agent"); got != "codex_cli_rs/"+defaultCodexCLIVersion {
					t.Fatalf("User-Agent=%q", got)
				}
			},
		},
		{
			name:       "claude",
			platform:   "claude",
			wantHeader: "Authorization",
			wantValue:  "Bearer claude-oauth-access",
			check: func(t *testing.T, r *http.Request) {
				if r.URL.Path != "/v1/models" {
					t.Fatalf("path=%q", r.URL.Path)
				}
				if r.Header.Get("Anthropic-Version") != "2023-06-01" || !strings.Contains(r.Header.Get("Anthropic-Beta"), "oauth-2025-04-20") || r.Header.Get("X-App") != "cli" {
					t.Fatalf("Claude OAuth headers=%v", r.Header)
				}
				if got := r.URL.Query().Get("limit"); got != "1000" {
					t.Fatalf("limit=%q", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			accessToken := tc.platform + "-oauth-access"
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get(tc.wantHeader); got != tc.wantValue {
					t.Fatalf("%s=%q", tc.wantHeader, got)
				}
				if strings.Contains(r.URL.RawQuery, accessToken) {
					t.Fatal("OAuth token leaked into discovery URL")
				}
				tc.check(t, r)
				key := "data"
				if tc.platform == "codex" {
					key = "models"
				}
				entry := map[string]any{"id": "MODEL-One"}
				if tc.platform == "codex" {
					entry = map[string]any{"slug": "MODEL-One", "display_name": "Model One"}
				}
				writeJSON(w, http.StatusOK, map[string]any{key: []any{entry}})
			}))
			defer upstream.Close()

			a, err := New(testConfig(t))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			credential := ProviderCredential{Version: 1, Kind: "oauth", Platform: tc.platform, Source: "sub2api", AccessToken: accessToken, RefreshToken: "refresh", ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339)}
			if tc.platform == "codex" {
				credential.AccountID = "acct-discovery"
			}
			providerID, _, err := a.saveOAuthProvider(context.Background(), tc.name+" discovery", 1, credential, 0, false)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := a.db.Exec(`UPDATE providers SET base_url=? WHERE id=?`, upstream.URL, providerID); err != nil {
				t.Fatal(err)
			}

			result, err := a.discoverProviderModels(context.Background(), providerID)
			if err != nil {
				t.Fatal(err)
			}
			if result.Discovered != 1 || len(result.Models) != 1 || result.Models[0].ID != "model-one" {
				t.Fatalf("discovery=%#v", result)
			}
		})
	}
}

func TestDiscoverAndImportAllOAuthModelsUsesSingleRequest(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/models" {
			t.Fatalf("path=%q", r.URL.Path)
		}
		if got := r.URL.Query().Get("client_version"); got != defaultCodexCLIVersion {
			t.Fatalf("client_version=%q", got)
		}
		writeJSON(w, http.StatusOK, map[string]any{"models": []any{
			map[string]any{"slug": "MODEL-Z", "display_name": "Model Z"},
			map[string]any{"slug": "Model-A", "display_name": "Model A"},
			map[string]any{"slug": "text-embedding-3-small", "display_name": "Embedding"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	credential := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "json", AccessToken: "oauth-access", AccountID: "account-auto-models"}
	providerID, _, err := a.saveOAuthProvider(context.Background(), "auto models", 1, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET base_url=? WHERE id=?`, upstream.URL, providerID); err != nil {
		t.Fatal(err)
	}

	discovery, imported, err := a.discoverAndImportAllModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("model endpoint calls=%d, want 1", calls.Load())
	}
	if discovery.Discovered != 2 || discovery.Skipped != 1 || imported.Added != 2 || imported.Existing != 0 {
		t.Fatalf("discovery=%#v imported=%#v", discovery, imported)
	}
	rows, err := a.db.Query(`SELECT public_name,upstream_model FROM model_routes WHERE provider_id=? ORDER BY public_name`, providerID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got [][2]string
	for rows.Next() {
		var publicName, upstreamModel string
		if err := rows.Scan(&publicName, &upstreamModel); err != nil {
			t.Fatal(err)
		}
		got = append(got, [2]string{publicName, upstreamModel})
	}
	want := [][2]string{{"model-a", "model-a"}, {"model-z", "model-z"}}
	if len(got) != len(want) {
		t.Fatalf("routes=%v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("routes=%v, want %v", got, want)
		}
	}
}

func TestOAuthDiscoveryUsesStoredAccessTokenBeforeExpiredMetadataRefresh(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	var modelCalls atomic.Int32
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case "https://models.example.test/models?client_version=" + defaultCodexCLIVersion:
			modelCalls.Add(1)
			if got := r.Header.Get("Authorization"); got != "Bearer still-accepted-access" {
				t.Fatalf("authorization=%q", got)
			}
			return authJSONResponse(http.StatusOK, `{"models":[{"slug":"GPT-5.4","display_name":"GPT-5.4"}]}`), nil
		case codexOAuthTokenURL:
			t.Fatal("discovery must not refresh before the model endpoint rejects the stored token")
			return nil, nil
		default:
			t.Fatalf("unexpected request %s", r.URL)
			return nil, nil
		}
	})}

	credential := ProviderCredential{
		Version:      1,
		Kind:         "oauth",
		Platform:     "codex",
		Source:       "json",
		AccessToken:  "still-accepted-access",
		RefreshToken: "refresh-token",
		ExpiresAt:    time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
	}
	providerID, _, err := a.saveOAuthProvider(context.Background(), "expired metadata", 1, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET base_url=? WHERE id=?`, "https://models.example.test", providerID); err != nil {
		t.Fatal(err)
	}

	discovery, imported, err := a.discoverAndImportAllModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if modelCalls.Load() != 1 || discovery.Discovered != 1 || imported.Added != 1 {
		t.Fatalf("calls=%d discovery=%#v imported=%#v", modelCalls.Load(), discovery, imported)
	}
}

func TestOAuthDiscoveryRefreshesOnceAfterAuthenticationRejection(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	var modelCalls, refreshCalls atomic.Int32
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case "https://models.example.test/models?client_version=" + defaultCodexCLIVersion:
			modelCalls.Add(1)
			switch r.Header.Get("Authorization") {
			case "Bearer stale-access":
				return authJSONResponse(http.StatusUnauthorized, `{"error":"invalid token"}`), nil
			case "Bearer fresh-access":
				return authJSONResponse(http.StatusOK, `{"models":[{"slug":"MODEL-FRESH","display_name":"Model Fresh"}]}`), nil
			default:
				t.Fatalf("unexpected authorization=%q", r.Header.Get("Authorization"))
				return nil, nil
			}
		case codexOAuthTokenURL:
			refreshCalls.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if got := r.Form.Get("refresh_token"); got != "refresh-token" {
				t.Fatalf("refresh token form=%q", got)
			}
			return authJSONResponse(http.StatusOK, `{"access_token":"fresh-access","refresh_token":"fresh-refresh","expires_in":3600}`), nil
		default:
			t.Fatalf("unexpected request %s", r.URL)
			return nil, nil
		}
	})}

	credential := ProviderCredential{
		Version:      1,
		Kind:         "oauth",
		Platform:     "codex",
		Source:       "json",
		AccessToken:  "stale-access",
		RefreshToken: "refresh-token",
		ExpiresAt:    time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	}
	providerID, _, err := a.saveOAuthProvider(context.Background(), "refresh after 401", 1, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET base_url=? WHERE id=?`, "https://models.example.test", providerID); err != nil {
		t.Fatal(err)
	}

	discovery, imported, err := a.discoverAndImportAllModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if modelCalls.Load() != 2 || refreshCalls.Load() != 1 || discovery.Discovered != 1 || imported.Added != 1 {
		t.Fatalf("models=%d refresh=%d discovery=%#v imported=%#v", modelCalls.Load(), refreshCalls.Load(), discovery, imported)
	}
	var encrypted []byte
	if err := a.db.QueryRow(`SELECT credential FROM providers WHERE id=?`, providerID).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	plaintext, err := a.decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	updated, token, err := decodeStoredCredential("oauth", plaintext)
	if err != nil || token != "fresh-access" || updated.RefreshToken != "fresh-refresh" {
		t.Fatalf("updated credential token=%q refresh=%q err=%v", token, updated.RefreshToken, err)
	}
}

func TestCodexDiscoveryDoesNotInventImageModels(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"models": []any{map[string]any{"slug": "gpt-5.5"}}})
	}))
	defer upstream.Close()
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertCodexOAuthTestProvider(t, a, upstream.URL)
	a.db.Exec(`UPDATE providers SET image_mode='responses',image_outer_model='gpt-5.5' WHERE id=?`, id)
	got, err := a.discoverProviderModels(context.Background(), id)
	if err != nil || len(got.Models) != 1 || got.Models[0].ID != "gpt-5.5" {
		t.Fatalf("discovery=%+v err=%v", got, err)
	}
}

func TestDiscoverProviderModelsKeepsConfiguredModelsMissingUpstream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "available-model"}}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "missing-upstream", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	stamp := now()
	if _, err := a.db.Exec(`INSERT INTO model_routes(public_name,provider_id,upstream_model,capabilities,enabled,priority,sort_order,input_price_micros,output_price_micros,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, "configured-model", providerID, "configured-upstream", "chat,stream", 1, 0, 0, 0, 0, stamp, stamp); err != nil {
		t.Fatal(err)
	}

	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Discovered != 1 || len(discovery.Models) != 2 {
		t.Fatalf("discovery = %#v", discovery)
	}
	var configured *discoveredModel
	for i := range discovery.Models {
		if discovery.Models[i].ID == "configured-upstream" {
			configured = &discovery.Models[i]
			break
		}
	}
	if configured == nil || !configured.Existing || !configured.Unavailable || configured.UpstreamID != "configured-upstream" || strings.Join(configured.PublicNames, ",") != "configured-model" {
		t.Fatalf("configured model = %#v", configured)
	}
}

func TestApplySelectedModelsAddsKeepsAndStopsInOneTransaction(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{
			map[string]any{"id": "alpha-model"},
			map[string]any{"id": "beta-model"},
			map[string]any{"id": "gamma-model"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "selection", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.importSelectedModels(context.Background(), providerID, []string{"alpha-model", "beta-model"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`INSERT OR REPLACE INTO model_route_exclusions(provider_id,public_name,upstream_model,created_at) VALUES(?,?,?,?)`, providerID, "gamma-model", "gamma-model", now()); err != nil {
		t.Fatal(err)
	}

	result, err := a.applySelectedModels(context.Background(), providerID, []string{"beta-model", "gamma-model"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Selected != 2 || result.Added != 1 || result.Existing != 1 || result.Removed != 1 {
		t.Fatalf("result = %#v", result)
	}
	rows, err := a.db.Query(`SELECT public_name FROM model_routes WHERE provider_id=? ORDER BY public_name`, providerID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var routes []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		routes = append(routes, name)
	}
	if strings.Join(routes, ",") != "beta-model,gamma-model" {
		t.Fatalf("routes = %#v", routes)
	}
	var alphaExclusions, gammaExclusions int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_route_exclusions WHERE provider_id=? AND public_name='alpha-model'`, providerID).Scan(&alphaExclusions); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_route_exclusions WHERE provider_id=? AND public_name='gamma-model'`, providerID).Scan(&gammaExclusions); err != nil {
		t.Fatal(err)
	}
	if alphaExclusions != 1 || gammaExclusions != 0 {
		t.Fatalf("alpha exclusions=%d gamma exclusions=%d", alphaExclusions, gammaExclusions)
	}
}

func TestApplySelectedModelsAllowsStoppingAllAndRestoringOne(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{
			map[string]any{"id": "alpha-model"},
			map[string]any{"id": "beta-model"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "stop-all", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.importSelectedModels(context.Background(), providerID, []string{"alpha-model", "beta-model"}); err != nil {
		t.Fatal(err)
	}

	stopped, err := a.applySelectedModels(context.Background(), providerID, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Selected != 0 || stopped.Removed != 2 {
		t.Fatalf("stopped = %#v", stopped)
	}
	var routes int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id=?`, providerID).Scan(&routes); err != nil {
		t.Fatal(err)
	}
	if routes != 0 {
		t.Fatalf("routes after stop all = %d", routes)
	}

	restored, err := a.applySelectedModels(context.Background(), providerID, []string{"alpha-model"})
	if err != nil {
		t.Fatal(err)
	}
	if restored.Added != 1 || restored.Removed != 0 {
		t.Fatalf("restored = %#v", restored)
	}
	var exclusions int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_route_exclusions WHERE provider_id=? AND public_name='alpha-model'`, providerID).Scan(&exclusions); err != nil {
		t.Fatal(err)
	}
	if exclusions != 0 {
		t.Fatalf("restored model still has %d exclusions", exclusions)
	}
}

func TestApplySelectedModelsRejectsUnknownSelectionAtomically(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{
			map[string]any{"id": "alpha-model"},
			map[string]any{"id": "beta-model"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "atomic-selection", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.importSelectedModels(context.Background(), providerID, []string{"alpha-model"}); err != nil {
		t.Fatal(err)
	}

	result, err := a.applySelectedModels(context.Background(), providerID, []string{"beta-model", "invented-model"})
	if !errors.Is(err, errSelectedModelsUnavailable) || result.Missing != 1 {
		t.Fatalf("result=%#v error=%v", result, err)
	}
	var route string
	if err := a.db.QueryRow(`SELECT public_name FROM model_routes WHERE provider_id=?`, providerID).Scan(&route); err != nil {
		t.Fatal(err)
	}
	if route != "alpha-model" {
		t.Fatalf("route changed after rejected selection: %q", route)
	}
	var exclusions int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_route_exclusions WHERE provider_id=?`, providerID).Scan(&exclusions); err != nil {
		t.Fatal(err)
	}
	if exclusions != 0 {
		t.Fatalf("rejected selection created %d exclusions", exclusions)
	}
}

func TestProviderModelsEndpointAcceptsEmptySelection(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{map[string]any{"id": "alpha-model"}}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "models-endpoint", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.importSelectedModels(context.Background(), providerID, []string{"alpha-model"}); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/admin/providers/1/models", strings.NewReader(`{"models":[]}`))
	rec := httptest.NewRecorder()
	a.providerByID(rec, req, adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var result modelSelectionResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Removed != 1 || result.Selected != 0 {
		t.Fatalf("result = %#v", result)
	}
}

func TestDiscoveredModelSelectionPreservesUnifiedPublicAlias(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{
			map[string]any{"id": "grok-4.2-mult-xhigh"},
			map[string]any{"id": "grok-4.2-fast"},
		}})
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID := insertTestProvider(t, a, "mapped", "openai_compatible", upstream.URL+"/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	stamp := now()
	if _, err := a.db.Exec(`INSERT INTO model_routes(public_name,provider_id,upstream_model,capabilities,created_at,updated_at) VALUES(?,?,?,?,?,?)`, "grok-4.2", providerID, "grok-4.2-mult-xhigh", "chat,stream", stamp, stamp); err != nil {
		t.Fatal(err)
	}

	discovery, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	var mapped *discoveredModel
	for i := range discovery.Models {
		if discovery.Models[i].ID == "grok-4.2-mult-xhigh" {
			mapped = &discovery.Models[i]
		}
		if discovery.Models[i].ID == "grok-4.2" {
			t.Fatalf("public alias must not appear as a fake unavailable upstream model: %#v", discovery.Models[i])
		}
	}
	if mapped == nil || !mapped.Existing || mapped.Unavailable || strings.Join(mapped.PublicNames, ",") != "grok-4.2" {
		t.Fatalf("mapped discovery = %#v", mapped)
	}

	kept, err := a.applySelectedModels(context.Background(), providerID, []string{"grok-4.2-mult-xhigh"})
	if err != nil {
		t.Fatal(err)
	}
	if kept.Existing != 1 || kept.Added != 0 || kept.Removed != 0 {
		t.Fatalf("kept = %#v", kept)
	}
	var publicName, upstreamModel string
	if err := a.db.QueryRow(`SELECT public_name,upstream_model FROM model_routes WHERE provider_id=?`, providerID).Scan(&publicName, &upstreamModel); err != nil {
		t.Fatal(err)
	}
	if publicName != "grok-4.2" || upstreamModel != "grok-4.2-mult-xhigh" {
		t.Fatalf("route changed while kept: %q -> %q", publicName, upstreamModel)
	}

	stopped, err := a.applySelectedModels(context.Background(), providerID, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Removed != 1 {
		t.Fatalf("stopped = %#v", stopped)
	}
	if err := a.db.QueryRow(`SELECT public_name,upstream_model FROM model_route_exclusions WHERE provider_id=?`, providerID).Scan(&publicName, &upstreamModel); err != nil {
		t.Fatal(err)
	}
	if publicName != "grok-4.2-mult-xhigh" || upstreamModel != "grok-4.2-mult-xhigh" {
		t.Fatalf("exclusion must use real upstream model, got %q/%q", publicName, upstreamModel)
	}

	afterStop, err := a.discoverProviderModels(context.Background(), providerID)
	if err != nil {
		t.Fatal(err)
	}
	var stoppedModel discoveredModel
	for _, model := range afterStop.Models {
		if model.ID == "grok-4.2-mult-xhigh" {
			stoppedModel = model
		}
	}
	if !stoppedModel.Excluded || stoppedModel.Existing {
		t.Fatalf("stopped model discovery = %#v", stoppedModel)
	}
	imported, err := a.importDiscoveredModels(context.Background(), providerID, afterStop.Models, false)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Excluded != 1 {
		t.Fatalf("automatic import restored excluded alias route: %#v", imported)
	}
}

func TestRouteDiscoveryModelIDPrefersSyntheticAliasOverHost(t *testing.T) {
	discovered := map[string]discoveredModel{
		"gpt-5.5":     {ID: "gpt-5.5", UpstreamID: "gpt-5.5"},
		"gpt-image-1": {ID: "gpt-image-1", UpstreamID: "gpt-5.5"},
	}
	route := providerModelRoute{PublicName: "gpt-image-1", UpstreamModel: "gpt-5.5"}
	if got := routeDiscoveryModelID(route, discovered); got != "gpt-image-1" {
		t.Fatalf("route identity = %q, want synthetic alias", got)
	}
}

// Manual OAuth additions use the additive route API. The next full save must
// preserve that route even when the upstream inventory still omits the model.
func TestManualCodexRouteSurvivesSelection(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"models": []any{map[string]string{"slug": "listed"}}})
	}))
	defer upstream.Close()
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ctx := context.Background()
	credential := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "sub2api", AccessToken: "fake", AccountID: "test", ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339)}
	id, _, err := a.saveOAuthProvider(ctx, "codex test", 1, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.db.Exec("UPDATE providers SET base_url=? WHERE id=?", upstream.URL, id); err != nil {
		t.Fatal(err)
	}
	if _, err = a.applySelectedModels(ctx, id, []string{"listed"}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	body := `{"provider_id":` + intString(id) + `,"public_name":"unlisted","upstream_model":"unlisted","enabled":true}`
	a.routes(rec, httptest.NewRequest(http.MethodPost, "/api/admin/routes", strings.NewReader(body)), adminCtx{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", rec.Code, rec.Body.String())
	}
	discovery, err := a.discoverProviderModels(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Models) != 2 || !discovery.Models[0].Existing || !discovery.Models[1].Existing || discovery.Models[1].ID != "unlisted" || !discovery.Models[1].Unavailable {
		t.Fatalf("unexpected discovery: %#v", discovery.Models)
	}
	result, err := a.applySelectedModels(ctx, id, []string{"listed", "unlisted"})
	if err != nil || result.Existing != 2 || result.Removed != 0 || result.Added != 0 {
		t.Fatalf("save: %+v, %v", result, err)
	}
}

func TestDiscoveryErrorIdentifiesEffectiveNodeWithoutLeakingCredential(t *testing.T) {
	const secret = "secret-probe-token"
	id := int64(42)
	client := &http.Client{Transport: roundTripError{err: errors.New("socks connect tcp 127.0.0.1:22001: general SOCKS server failure " + secret)}}
	a := &App{client: client, ipPool: &ipPoolManager{clients: map[int64]*http.Client{id: client}}}
	for _, node := range []*int64{&id, nil} {
		p := discoveryProvider{Type: "openai", BaseURL: "https://example.test/v1", Credential: secret, IPPoolNodeID: node}
		_, err := a.fetchDiscoveredModels(context.Background(), p)
		if err == nil || !strings.Contains(err.Error(), "general SOCKS server failure") || strings.Contains(err.Error(), secret) {
			t.Fatalf("unexpected discovery error: %v", err)
		}
		if strings.Contains(sanitizeError(err.Error()), "[node-42]") != (node != nil) {
			t.Fatalf("wrong egress for discovery: %v", err)
		}
	}
}
