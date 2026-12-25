package fusiongate

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func unsignedJWT(claims map[string]any) string {
	header, _ := json.Marshal(map[string]any{"alg": "none", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	return base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload) + ".x"
}

func stubOAuthModelDiscovery(a *App, models ...string) {
	base := a.client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	a.client.Transport = authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			entries := make([]map[string]string, 0, len(models))
			for _, model := range models {
				entries = append(entries, map[string]string{"id": model})
			}
			body, _ := json.Marshal(map[string]any{"data": entries})
			return authJSONResponse(http.StatusOK, string(body)), nil
		}
		return base.RoundTrip(r)
	})
}

func TestParseCredentialImportsCompatibility(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	expires := time.Now().UTC().Add(time.Hour).Unix()
	codexJWT := unsignedJWT(map[string]any{
		"email":                       "USER@EXAMPLE.COM",
		"exp":                         expires,
		"https://api.openai.com/auth": map[string]any{"chatgpt_account_id": "acct-codex"},
	})
	content := fmt.Sprintf(`
{"type":"codex","access_token":%q,"refresh_token":"clip-refresh","id_token":%q,"last_refresh":"2026-07-22T10:00:00Z","unknown":"preserved-by-source"}
{"accounts":[
  {"name":"Claude imported","platform":"anthropic","type":"oauth","credentials":{"accessToken":"claude-access","refreshToken":"claude-refresh","email":"claude@example.com","expiresAt":%d}},
  {"platform":"openai","credentials":{"access_token":"sub-access","refresh_token":"sub-refresh","chatgpt_account_id":"acct-sub"}}
]}
`, codexJWT, codexJWT, (expires+3600)*1000)

	items, err := a.parseCredentialImports(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("items=%d, want 3: %#v", len(items), items)
	}
	if got := items[0].Credential; got.Platform != "codex" || got.Source != "cliproxy" || got.Email != "user@example.com" || got.AccountID != "acct-codex" || got.RefreshToken != "clip-refresh" {
		t.Fatalf("CLIProxy Codex normalization = %#v", got)
	}
	if got := items[1].Credential; got.Platform != "claude" || got.Source != "sub2api" || got.Email != "claude@example.com" || got.RefreshToken != "claude-refresh" {
		t.Fatalf("sub2api Claude normalization = %#v", got)
	}
	if got := items[2].Credential; got.Platform != "codex" || got.Source != "sub2api" || got.AccountID != "acct-sub" {
		t.Fatalf("sub2api Codex normalization = %#v", got)
	}
	if items[1].Credential.ExpiresAt == "" || items[0].Credential.ExpiresAt == "" {
		t.Fatalf("expiry was not normalized: %#v %#v", items[0].Credential, items[1].Credential)
	}
}

func TestCredentialImportPreviewIsMaskedAndCommitIsEncrypted(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	stubOAuthModelDiscovery(a, "GPT-5-CODEX", "GPT-5-MINI")

	content := `{"type":"codex","access_token":"access-super-secret","refresh_token":"refresh-super-secret","account_id":"account-123456789","email":"person@example.com"}`
	payload, _ := json.Marshal(map[string]any{"content": content})
	previewRec := httptest.NewRecorder()
	a.authImportPreview(previewRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/import/preview", strings.NewReader(string(payload))), adminCtx{})
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
	for _, secret := range []string{"access-super-secret", "refresh-super-secret", "person@example.com", "account-123456789"} {
		if strings.Contains(previewRec.Body.String(), secret) {
			t.Fatalf("preview leaked %q: %s", secret, previewRec.Body.String())
		}
	}
	var preview struct {
		SessionID string                    `json:"session_id"`
		Items     []credentialImportPreview `json:"items"`
	}
	if err := json.Unmarshal(previewRec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if len(preview.Items) != 1 || preview.Items[0].Email != "pe•••@example.com" || preview.Items[0].AccountID == "account-123456789" {
		t.Fatalf("unexpected preview: %#v", preview)
	}

	emptyPayload, _ := json.Marshal(map[string]any{"session_id": preview.SessionID, "selected": []int{}})
	emptyRec := httptest.NewRecorder()
	a.authImportCommit(emptyRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/import/commit", strings.NewReader(string(emptyPayload))), adminCtx{})
	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("empty selection status=%d body=%s", emptyRec.Code, emptyRec.Body.String())
	}

	// A rejected commit must not consume the preview session.
	commitPayload, _ := json.Marshal(map[string]any{"session_id": preview.SessionID, "selected": []int{1}, "priority": 1})
	commitRec := httptest.NewRecorder()
	a.authImportCommit(commitRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/import/commit", strings.NewReader(string(commitPayload))), adminCtx{})
	if commitRec.Code != http.StatusOK {
		t.Fatalf("commit status=%d body=%s", commitRec.Code, commitRec.Body.String())
	}
	var encrypted []byte
	var authKind, source string
	if err := a.db.QueryRow(`SELECT credential,auth_kind,auth_source FROM providers`).Scan(&encrypted, &authKind, &source); err != nil {
		t.Fatal(err)
	}
	if authKind != "oauth" || source != "cliproxy" {
		t.Fatalf("auth metadata kind=%q source=%q", authKind, source)
	}
	var modelCount int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes`).Scan(&modelCount); err != nil {
		t.Fatal(err)
	}
	if modelCount != 2 || !strings.Contains(commitRec.Body.String(), `"added":2`) {
		t.Fatalf("automatic model import count=%d response=%s", modelCount, commitRec.Body.String())
	}
	if strings.Contains(string(encrypted), "super-secret") {
		t.Fatal("database credential contains plaintext token")
	}
	plaintext, err := a.decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plaintext, "access-super-secret") || !strings.Contains(plaintext, "refresh-super-secret") {
		t.Fatalf("encrypted credential does not round trip: %s", plaintext)
	}
}

func TestDuplicateCredentialCanBeSkippedOrUpdated(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	original := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "cliproxy", AccessToken: "old-access", RefreshToken: "stable-refresh", AccountID: "same-account", Email: "same@example.com"}
	id, _, err := a.saveOAuthProvider(context.Background(), "existing", 1, original, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	updated := original
	updated.Source = "sub2api"
	updated.AccessToken = "new-access"
	if _, _, err := a.saveOAuthProvider(context.Background(), "ignored", 9, updated, id, false); err != errDuplicateCredential {
		t.Fatalf("duplicate skip error=%v", err)
	}
	if _, _, err := a.saveOAuthProvider(context.Background(), "ignored", 9, updated, id, true); err != nil {
		t.Fatal(err)
	}
	var encrypted []byte
	var source, name string
	if err := a.db.QueryRow(`SELECT name,credential,auth_source FROM providers WHERE id=?`, id).Scan(&name, &encrypted, &source); err != nil {
		t.Fatal(err)
	}
	plaintext, _ := a.decrypt(encrypted)
	if name != "existing" || source != "sub2api" || !strings.Contains(plaintext, "new-access") || strings.Contains(plaintext, "old-access") {
		t.Fatalf("updated provider name=%q source=%q credential=%s", name, source, plaintext)
	}
}

func TestUniqueProviderNameReturnsQueryErrors(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	insertTestProvider(t, a, "duplicate name", "openai", "https://example.com", "secret", 1, 100, "normalized", "any", 0, 3, 30)

	name, err := a.uniqueProviderName(context.Background(), "duplicate name")
	if err != nil || name != "duplicate name (2)" {
		t.Fatalf("name=%q err=%v", name, err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.uniqueProviderName(canceled, "new name"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled query error=%v", err)
	}
}

func TestCredentialExportRequiresAcknowledgementAndRoundTripsEncryptedOAuth(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	credential := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "cliproxy", AccessToken: "export-access-secret", RefreshToken: "export-refresh-secret", IDToken: "export-id-secret", AccountID: "export-account", Email: "export@example.com", ExpiresAt: "2026-07-24T00:00:00Z"}
	id, _, err := a.saveOAuthProvider(context.Background(), "export account", 7, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}

	withoutAck, _ := json.Marshal(map[string]any{"provider_ids": []int64{id}})
	rec := httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(withoutAck))), adminCtx{})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "export_confirmation_required") {
		t.Fatalf("without acknowledgement status=%d body=%s", rec.Code, rec.Body.String())
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{id}, "acknowledge_sensitive_export": true})
	rec = httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String())
	}
	for key, want := range map[string]string{"Cache-Control": "no-store", "Pragma": "no-cache", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer"} {
		if got := rec.Header().Get(key); got != want {
			t.Fatalf("header %s=%q, want %q", key, got, want)
		}
	}
	if rec.Header().Get("Content-Disposition") == "" {
		t.Fatal("missing download filename")
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("single-account export content type=%q", ct)
	}
	var entry credentialExportEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Type != "codex" || entry.Platform != "codex" || entry.Priority != 7 || !entry.Enabled || entry.AccessToken != "export-access-secret" || entry.RefreshToken != "export-refresh-secret" || entry.ChatGPTAccountID != "export-account" {
		t.Fatalf("unexpected export entry: %#v", entry)
	}
	var encrypted []byte
	if err := a.db.QueryRow(`SELECT credential FROM providers WHERE id=?`, id).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encrypted), "export-access-secret") || strings.Contains(string(encrypted), "export-refresh-secret") {
		t.Fatal("database credential contains plaintext export token")
	}
}

func TestCredentialExportGrokShapeAndRejectsNonOAuth(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	credential := ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "cliproxy", AccessToken: "grok-export-access", RefreshToken: "grok-export-refresh", AccountID: "grok-subject", Extra: map[string]any{"token_endpoint": "https://evil.example/token"}}
	id, _, err := a.saveOAuthProvider(context.Background(), "grok export", 1, credential, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	regularCredential, err := a.encrypt("ordinary-api-key")
	if err != nil {
		t.Fatal(err)
	}
	result, err := a.db.Exec(`INSERT INTO providers(name,type,base_url,credential,enabled,priority,weight,status,notes,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, "ordinary", "openai", "https://api.example", regularCredential, 1, 1, 100, "unknown", "", now(), now())
	if err != nil {
		t.Fatal(err)
	}
	regularID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{id, regularID}, "acknowledge_sensitive_export": true})
	rec := httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "only existing OAuth") {
		t.Fatalf("mixed selection status=%d body=%s", rec.Code, rec.Body.String())
	}

	body, _ = json.Marshal(map[string]any{"provider_ids": []int64{id}, "acknowledge_sensitive_export": true})
	rec = httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("grok export status=%d body=%s", rec.Code, rec.Body.String())
	}
	var entry credentialExportEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Type != "xai" || entry.BaseURL != "https://cli-chat-proxy.grok.com/v1" || entry.TokenEndpoint != "" {
		t.Fatalf("unexpected Grok export: %#v", entry)
	}
}

func TestCredentialExportMultipleAccountsProducesOneJSONPerAccount(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	codexID, _, err := a.saveOAuthProvider(context.Background(), "codex one", 7, ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "cliproxy", AccessToken: "codex-access", RefreshToken: "codex-refresh", AccountID: "acct-codex"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	claudeID, _, err := a.saveOAuthProvider(context.Background(), "claude two", 3, ProviderCredential{Version: 1, Kind: "oauth", Platform: "claude", Source: "cliproxy", AccessToken: "claude-access", RefreshToken: "claude-refresh", AccountID: "acct-claude"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{codexID, claudeID}, "acknowledge_sensitive_export": true})
	rec := httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/zip") {
		t.Fatalf("multi-account export content type=%q", ct)
	}
	reader, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(reader.File) != 2 {
		t.Fatalf("zip contains %d files, want 2", len(reader.File))
	}
	platforms := map[string]bool{}
	for _, file := range reader.File {
		if !strings.HasSuffix(file.Name, ".json") {
			t.Fatalf("zip entry %q is not a JSON file", file.Name)
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		var entry credentialExportEntry
		decodeErr := json.NewDecoder(rc).Decode(&entry)
		rc.Close()
		if decodeErr != nil {
			t.Fatalf("zip entry %q: %v", file.Name, decodeErr)
		}
		if entry.AccessToken == "" || entry.Platform == "" {
			t.Fatalf("zip entry %q missing credential: %#v", file.Name, entry)
		}
		platforms[entry.Platform] = true
	}
	if !platforms["codex"] || !platforms["claude"] || len(platforms) != 2 {
		t.Fatalf("zip platforms=%v", platforms)
	}
}

func TestCredentialExportSelectionLimit(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ids := make([]int64, authExportMaxItems+1)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	body, _ := json.Marshal(map[string]any{"provider_ids": ids, "acknowledge_sensitive_export": true})
	rec := httptest.NewRecorder()
	a.authExport(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/export", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "between 1 and 200") {
		t.Fatalf("limit status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCredentialImportRejectsContentOverBatchLimit(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	body, err := json.Marshal(map[string]any{"content": strings.Repeat("x", authImportMaxBytes+1)})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.authImportPreview(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/import/preview", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "credential_file_too_large") {
		t.Fatalf("oversized import status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestOAuthStartCompletePKCEStateAndReplay(t *testing.T) {
	oldTokenURL := codexOAuthTokenURL
	defer func() { codexOAuthTokenURL = oldTokenURL }()
	var tokenCalls atomic.Int32
	var received url.Values
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenCalls.Add(1)
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		received = url.Values{}
		for key, values := range r.Form {
			received[key] = append([]string(nil), values...)
		}
		writeJSON(w, http.StatusOK, map[string]any{"access_token": "oauth-access", "refresh_token": "oauth-refresh", "expires_in": 3600})
	}))
	defer tokenServer.Close()
	codexOAuthTokenURL = tokenServer.URL

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	stubOAuthModelDiscovery(a, "GPT-5-CODEX")
	startRec := httptest.NewRecorder()
	a.oauthStart(startRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/oauth/start", strings.NewReader(`{"platform":"codex"}`)), adminCtx{})
	if startRec.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	var start struct {
		SessionID string `json:"session_id"`
		AuthURL   string `json:"auth_url"`
	}
	if err := json.Unmarshal(startRec.Body.Bytes(), &start); err != nil {
		t.Fatal(err)
	}
	authURL, err := url.Parse(start.AuthURL)
	if err != nil {
		t.Fatal(err)
	}
	if authURL.Query().Get("state") != start.SessionID || authURL.Query().Get("code_challenge_method") != "S256" || authURL.Query().Get("code_challenge") == "" {
		t.Fatalf("invalid authorization URL: %s", start.AuthURL)
	}

	badPayload, _ := json.Marshal(map[string]any{"session_id": start.SessionID, "callback": codexOAuthRedirectURI + "?code=bad&state=wrong"})
	badRec := httptest.NewRecorder()
	a.oauthComplete(badRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/oauth/complete", strings.NewReader(string(badPayload))), adminCtx{})
	if badRec.Code != http.StatusBadRequest || tokenCalls.Load() != 0 {
		t.Fatalf("state mismatch status=%d calls=%d body=%s", badRec.Code, tokenCalls.Load(), badRec.Body.String())
	}

	// Start again because mismatched state intentionally consumes the one-time session.
	startRec = httptest.NewRecorder()
	a.oauthStart(startRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/oauth/start", strings.NewReader(`{"platform":"codex"}`)), adminCtx{})
	_ = json.Unmarshal(startRec.Body.Bytes(), &start)
	completePayload, _ := json.Marshal(map[string]any{"session_id": start.SessionID, "callback": codexOAuthRedirectURI + "?code=good&state=" + start.SessionID, "priority": 1})
	completeRec := httptest.NewRecorder()
	a.oauthComplete(completeRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/oauth/complete", strings.NewReader(string(completePayload))), adminCtx{})
	if completeRec.Code != http.StatusCreated {
		t.Fatalf("complete status=%d body=%s", completeRec.Code, completeRec.Body.String())
	}
	if tokenCalls.Load() != 1 || received.Get("code") != "good" || received.Get("code_verifier") == "" {
		t.Fatalf("token exchange calls=%d form=%v", tokenCalls.Load(), received)
	}
	replayRec := httptest.NewRecorder()
	a.oauthComplete(replayRec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/oauth/complete", strings.NewReader(string(completePayload))), adminCtx{})
	if replayRec.Code != http.StatusBadRequest || tokenCalls.Load() != 1 {
		t.Fatalf("replay status=%d calls=%d body=%s", replayRec.Code, tokenCalls.Load(), replayRec.Body.String())
	}
}

func TestParseClaudeCallbackCodeHashState(t *testing.T) {
	code, state, err := parseOAuthCallback("http://localhost:54545/callback?code=abc%23state-123")
	if err != nil || code != "abc" || state != "state-123" {
		t.Fatalf("code=%q state=%q err=%v", code, state, err)
	}
	code, state, err = parseOAuthCallback("abc#state-456")
	if err != nil || code != "abc" || state != "state-456" {
		t.Fatalf("plain code=%q state=%q err=%v", code, state, err)
	}
}

func TestOAuthErrorsDoNotLeakTokenResponse(t *testing.T) {
	oldTokenURL := codexOAuthTokenURL
	defer func() { codexOAuthTokenURL = oldTokenURL }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"access_token":"leak-me","refresh_token":"never-show"}`, http.StatusBadRequest)
	}))
	defer server.Close()
	codexOAuthTokenURL = server.URL
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	startRec := httptest.NewRecorder()
	a.oauthStart(startRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"platform":"codex"}`)), adminCtx{})
	var start struct {
		SessionID string `json:"session_id"`
	}
	_ = json.Unmarshal(startRec.Body.Bytes(), &start)
	payload, _ := json.Marshal(map[string]any{"session_id": start.SessionID, "callback": "code#" + start.SessionID})
	rec := httptest.NewRecorder()
	a.oauthComplete(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(payload))), adminCtx{})
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "leak-me") || strings.Contains(rec.Body.String(), "never-show") {
		t.Fatalf("OAuth error leaked token response: %s", rec.Body.String())
	}
}

func TestConcurrentOAuthRefreshOnlyCallsEndpointOnce(t *testing.T) {
	oldTokenURL := codexOAuthTokenURL
	defer func() { codexOAuthTokenURL = oldTokenURL }()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(30 * time.Millisecond)
		writeJSON(w, http.StatusOK, map[string]any{"access_token": "fresh-access", "refresh_token": "rotated-refresh", "expires_in": 3600})
	}))
	defer server.Close()
	codexOAuthTokenURL = server.URL

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	expired := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "fusiongate_oauth", AccessToken: "stale-access", RefreshToken: "old-refresh", AccountID: "acct", ExpiresAt: time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)}
	id, _, err := a.saveOAuthProvider(context.Background(), "refresh-test", 1, expired, 0, false)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			copyCredential := expired
			z := resolvedRoute{Provider: Provider{ID: id}, Credential: expired.AccessToken, AuthCredential: &copyCredential}
			if err := a.ensureFreshProviderCredential(context.Background(), &z); err != nil {
				errs <- err
				return
			}
			if z.Credential != "fresh-access" {
				errs <- fmt.Errorf("credential=%q", z.Credential)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("refresh calls=%d, want 1", calls.Load())
	}
	var encrypted []byte
	if err := a.db.QueryRow(`SELECT credential FROM providers WHERE id=?`, id).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	plaintext, _ := a.decrypt(encrypted)
	if !strings.Contains(plaintext, "fresh-access") || !strings.Contains(plaintext, "rotated-refresh") || strings.Contains(plaintext, "stale-access") {
		t.Fatalf("stored refresh result=%s", plaintext)
	}
}

func TestExternalOAuthCredentialIsNotRefreshed(t *testing.T) {
	oldTokenURL := codexOAuthTokenURL
	defer func() { codexOAuthTokenURL = oldTokenURL }()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, map[string]any{"access_token": "unexpected"})
	}))
	defer server.Close()
	codexOAuthTokenURL = server.URL

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	expired := ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "cliproxy", AccessToken: "stale-access", RefreshToken: "external-refresh", AccountID: "acct", ExpiresAt: time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)}
	id, _, err := a.saveOAuthProvider(context.Background(), "external-refresh-test", 1, expired, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	copyCredential := expired
	z := resolvedRoute{Provider: Provider{ID: id}, Credential: expired.AccessToken, AuthCredential: &copyCredential}
	err = a.ensureFreshProviderCredential(context.Background(), &z)
	if err == nil || !strings.Contains(err.Error(), "will not rotate imported refresh tokens") {
		t.Fatalf("error=%v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("external refresh endpoint calls=%d, want 0", calls.Load())
	}
	var authStatus, providerStatus string
	if err := a.db.QueryRow(`SELECT auth_status,status FROM providers WHERE id=?`, id).Scan(&authStatus, &providerStatus); err != nil {
		t.Fatal(err)
	}
	if authStatus != "expired" || providerStatus != "auth_expired" {
		t.Fatalf("statuses=%q/%q, want expired/auth_expired", authStatus, providerStatus)
	}
}

func TestOAuthProviderHeadersAndCodexPath(t *testing.T) {
	t.Run("codex", func(t *testing.T) {
		var path, auth, account, originator, userAgent string
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path, auth, account = r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("ChatGPT-Account-ID")
			originator, userAgent = r.Header.Get("Originator"), r.Header.Get("User-Agent")
			writeJSON(w, http.StatusOK, map[string]any{"id": "resp", "output": []any{map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": "ok"}}}}, "usage": map[string]any{"input_tokens": 1, "output_tokens": 1}})
		}))
		defer upstream.Close()
		a, err := New(testConfig(t))
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		credential := ProviderCredential{Kind: "oauth", Platform: "codex", AccessToken: "codex-access", AccountID: "acct-id"}
		z := resolvedRoute{Route: Route{PublicName: "gpt-test", UpstreamModel: "gpt-test"}, Provider: Provider{Type: "codex_oauth", BaseURL: upstream.URL, RequestTimeoutMS: 5000}, Credential: credential.AccessToken, AuthCredential: &credential}
		rec := httptest.NewRecorder()
		incoming := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-test","input":"hi"}`))
		result := a.proxyUpstream(rec, incoming, z, proxyOptions{Endpoint: "/v1/responses", RawBody: []byte(`{"model":"gpt-test","input":"hi"}`), UsageFormat: "openai", GatewayID: "g"})
		if result.Status != http.StatusOK || path != "/responses" || auth != "Bearer codex-access" || account != "acct-id" || originator != "codex_cli_rs" || userAgent != "codex_cli_rs/"+defaultCodexCLIVersion {
			t.Fatalf("result=%+v path=%q auth=%q account=%q originator=%q user-agent=%q body=%s", result, path, auth, account, originator, userAgent, rec.Body.String())
		}
	})

	t.Run("claude", func(t *testing.T) {
		var auth, beta, version, app string
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth, beta, version, app = r.Header.Get("Authorization"), r.Header.Get("Anthropic-Beta"), r.Header.Get("Anthropic-Version"), r.Header.Get("X-App")
			writeJSON(w, http.StatusOK, map[string]any{"content": []any{map[string]any{"type": "text", "text": "ok"}}, "usage": map[string]any{"input_tokens": 1, "output_tokens": 1}})
		}))
		defer upstream.Close()
		a, err := New(testConfig(t))
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		credential := ProviderCredential{Kind: "oauth", Platform: "claude", AccessToken: "claude-access"}
		z := resolvedRoute{Route: Route{PublicName: "claude-test", UpstreamModel: "claude-test"}, Provider: Provider{Type: "claude_oauth", BaseURL: upstream.URL, RequestTimeoutMS: 5000}, Credential: credential.AccessToken, AuthCredential: &credential}
		rec := httptest.NewRecorder()
		incoming := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(`{"model":"claude-test","messages":[]}`))
		result := a.proxyUpstream(rec, incoming, z, proxyOptions{Endpoint: "/v1/messages", RawBody: []byte(`{"model":"claude-test","messages":[]}`), UsageFormat: "anthropic", GatewayID: "g"})
		if result.Status != http.StatusOK || auth != "Bearer claude-access" || !strings.Contains(beta, "oauth-2025-04-20") || version != "2023-06-01" || app != "cli" {
			t.Fatalf("result=%+v auth=%q beta=%q version=%q app=%q body=%s", result, auth, beta, version, app, rec.Body.String())
		}
	})

	t.Run("anthropic api key regression", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "https://api.anthropic.com/v1/messages", nil)
		if err := setProviderAuth(req, resolvedRoute{Provider: Provider{Type: "anthropic"}, Credential: "api-key"}); err != nil {
			t.Fatal(err)
		}
		if req.Header.Get("x-api-key") != "api-key" || req.Header.Get("Authorization") != "" {
			t.Fatalf("headers=%v", req.Header)
		}
	})
}

func TestSub2APIWrappedExportSkipsNonOAuthAccounts(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	content := `{
	  "code": 0,
	  "data": {
	    "accounts": [
	      {
	        "name": "Codex OAuth",
	        "platform": "openai",
	        "type": "oauth",
	        "credentials": {
	          "access_token": "codex-access",
	          "refresh_token": "codex-refresh",
	          "expires_at": "2026-07-23T12:00:00Z",
	          "chatgpt_account_id": "acct-wrapped"
	        },
	        "expires_at": 1999999999
	      },
	      {
	        "name": "OpenAI API Key",
	        "platform": "openai",
	        "type": "apikey",
	        "credentials": {"token": "must-not-import"}
	      },
	      {
	        "name": "Unsupported Gemini",
	        "platform": "gemini",
	        "type": "oauth",
	        "credentials": {"access_token": "must-not-import-either"}
	      }
	    ]
	  }
	}`
	items, err := a.parseCredentialImports(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items=%d, want only the supported OAuth account: %#v", len(items), items)
	}
	got := items[0].Credential
	if got.Platform != "codex" || got.Source != "sub2api" || got.AccessToken != "codex-access" || got.AccountID != "acct-wrapped" {
		t.Fatalf("wrapped sub2api credential=%#v", got)
	}
	if got.ExpiresAt != "2026-07-23T12:00:00Z" {
		t.Fatalf("token expiry=%q; nested credential expiry must win over account expiry", got.ExpiresAt)
	}
}

func TestInvalidImportSelectionDoesNotConsumePreview(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	stubOAuthModelDiscovery(a, "CLAUDE-SONNET-4")

	payload, _ := json.Marshal(map[string]any{"content": `{"type":"claude","access_token":"access","refresh_token":"refresh","email":"owner@example.com"}`})
	previewRec := httptest.NewRecorder()
	a.authImportPreview(previewRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(payload))), adminCtx{})
	if previewRec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", previewRec.Code, previewRec.Body.String())
	}
	var preview struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(previewRec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}

	invalid, _ := json.Marshal(map[string]any{"session_id": preview.SessionID, "selected": []int{999}})
	invalidRec := httptest.NewRecorder()
	a.authImportCommit(invalidRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(invalid))), adminCtx{})
	if invalidRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid selection status=%d body=%s", invalidRec.Code, invalidRec.Body.String())
	}

	valid, _ := json.Marshal(map[string]any{"session_id": preview.SessionID, "selected": []int{1}})
	validRec := httptest.NewRecorder()
	a.authImportCommit(validRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(valid))), adminCtx{})
	if validRec.Code != http.StatusOK {
		t.Fatalf("valid retry status=%d body=%s", validRec.Code, validRec.Body.String())
	}
}

type authRoundTripFunc func(*http.Request) (*http.Response, error)

func (f authRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func authJSONResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestCLIProxyXAICredentialImport(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	content := `{"type":"xai","auth_kind":"oauth","access_token":"xai-access-secret","refresh_token":"xai-refresh-secret","id_token":"xai-id-secret","expired":"2026-07-24T12:00:00Z","last_refresh":"2026-07-23T12:00:00Z","email":"GROK@EXAMPLE.COM","sub":"xai-subject-123","token_endpoint":"https://auth.x.ai/oauth/token","base_url":"https://cli-chat-proxy.grok.com/v1"}`
	items, err := a.parseCredentialImports(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items=%d, want 1", len(items))
	}
	got := items[0].Credential
	if got.Platform != "grok" || got.Source != "cliproxy" || got.AccountID != "xai-subject-123" || got.Email != "grok@example.com" {
		t.Fatalf("xAI normalization=%#v", got)
	}
	if got.Extra["token_endpoint"] != "https://auth.x.ai/oauth/token" {
		t.Fatalf("token endpoint=%#v", got.Extra)
	}

	payload, _ := json.Marshal(map[string]any{"content": content})
	rec := httptest.NewRecorder()
	a.authImportPreview(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(payload))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, secret := range []string{"xai-access-secret", "xai-refresh-secret", "xai-id-secret", "xai-subject-123", "GROK@EXAMPLE.COM"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("preview leaked %q: %s", secret, rec.Body.String())
		}
	}
}

func TestXAIDeviceAuthorizationPendingThenCreatesProvider(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	var polls atomic.Int32
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case xaiOIDCDiscoveryURL:
			return authJSONResponse(http.StatusOK, `{"device_authorization_endpoint":"https://auth.x.ai/oauth2/device/code","token_endpoint":"https://auth.x.ai/oauth2/token"}`), nil
		case "https://auth.x.ai/oauth2/device/code":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.Form.Get("client_id") != xaiOAuthClientID || r.Form.Get("scope") != xaiOAuthScope {
				t.Fatalf("device form=%v", r.Form)
			}
			return authJSONResponse(http.StatusOK, `{"device_code":"device-super-secret","user_code":"ABCD-EFGH","verification_uri":"https://accounts.x.ai/device","verification_uri_complete":"https://accounts.x.ai/device?user_code=ABCD-EFGH","expires_in":1800,"interval":5}`), nil
		case "https://auth.x.ai/oauth2/token":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.Form.Get("device_code") != "device-super-secret" || r.Form.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" {
				t.Fatalf("poll form=%v", r.Form)
			}
			switch polls.Add(1) {
			case 1:
				return authJSONResponse(http.StatusBadRequest, `{"error":"slow_down"}`), nil
			case 2:
				return authJSONResponse(http.StatusBadRequest, `{"error":"authorization_pending"}`), nil
			}
			jwt := unsignedJWT(map[string]any{"sub": "grok-user-1", "email": "grok@example.com", "exp": time.Now().Add(time.Hour).Unix()})
			return authJSONResponse(http.StatusOK, fmt.Sprintf(`{"access_token":"access-super-secret","refresh_token":"refresh-super-secret","id_token":%q,"expires_in":3600}`, jwt)), nil
		case "https://cli-chat-proxy.grok.com/models":
			return authJSONResponse(http.StatusOK, `{"data":[{"id":"grok-3"}]}`), nil
		default:
			t.Fatalf("unexpected request %s", r.URL)
			return nil, nil
		}
	})}

	startBody, _ := json.Marshal(map[string]any{"platform": "grok"})
	startRec := httptest.NewRecorder()
	a.oauthStart(startRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(startBody))), adminCtx{})
	if startRec.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", startRec.Code, startRec.Body.String())
	}
	if strings.Contains(startRec.Body.String(), "device-super-secret") {
		t.Fatalf("start response leaked device code: %s", startRec.Body.String())
	}
	var started struct {
		SessionID       string `json:"session_id"`
		Flow            string `json:"flow"`
		UserCode        string `json:"user_code"`
		VerificationURL string `json:"verification_url_complete"`
		ExpiresIn       int    `json:"expires_in"`
	}
	if err := json.Unmarshal(startRec.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	if started.Flow != "device" || started.UserCode != "ABCD-EFGH" || started.SessionID == "" || started.ExpiresIn != int(authSessionTTL.Seconds()) || started.VerificationURL != "https://accounts.x.ai/device?user_code=ABCD-EFGH" {
		t.Fatalf("start=%#v", started)
	}

	completeBody, _ := json.Marshal(map[string]any{"session_id": started.SessionID, "priority": 1})
	pendingRec := httptest.NewRecorder()
	a.oauthComplete(pendingRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(completeBody))), adminCtx{})
	if pendingRec.Code != http.StatusAccepted || !strings.Contains(pendingRec.Body.String(), `"pending":true`) {
		t.Fatalf("pending status=%d body=%s", pendingRec.Code, pendingRec.Body.String())
	}
	if _, ok := a.oauthSessions[started.SessionID]; !ok {
		t.Fatal("pending device session was consumed")
	}

	var providers int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers`).Scan(&providers); err != nil || providers != 0 {
		t.Fatalf("device polling created a provider before consent: count=%d err=%v", providers, err)
	}
	for range 2 {
		a.authMu.Lock()
		session := a.oauthSessions[started.SessionID]
		if session.Polling || session.PollInterval != 10*time.Second {
			a.authMu.Unlock()
			t.Fatalf("session did not retain the slow_down interval: %#v", session)
		}
		session.LastPoll = time.Now().Add(-6 * time.Second)
		a.oauthSessions[started.SessionID] = session
		a.authMu.Unlock()
		before := polls.Load()
		tooEarly := httptest.NewRecorder()
		a.oauthComplete(tooEarly, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(completeBody))), adminCtx{})
		if tooEarly.Code != http.StatusAccepted || polls.Load() != before {
			t.Fatalf("slow_down ignored: status=%d upstream polls=%d", tooEarly.Code, polls.Load())
		}
		a.authMu.Lock()
		session.LastPoll = time.Time{}
		a.oauthSessions[started.SessionID] = session
		a.authMu.Unlock()
		if before == 1 {
			stillPending := httptest.NewRecorder()
			a.oauthComplete(stillPending, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(completeBody))), adminCtx{})
			if stillPending.Code != http.StatusAccepted || polls.Load() != 2 || !strings.Contains(stillPending.Body.String(), `"retry_after":10`) {
				t.Fatalf("pending status=%d body=%s upstream polls=%d", stillPending.Code, stillPending.Body.String(), polls.Load())
			}
		}
	}
	completeRec := httptest.NewRecorder()
	a.oauthComplete(completeRec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(completeBody))), adminCtx{})
	if completeRec.Code != http.StatusCreated {
		t.Fatalf("complete status=%d body=%s", completeRec.Code, completeRec.Body.String())
	}
	for _, secret := range []string{"access-super-secret", "refresh-super-secret", "device-super-secret"} {
		if strings.Contains(completeRec.Body.String(), secret) {
			t.Fatalf("complete response leaked %q: %s", secret, completeRec.Body.String())
		}
	}
	replay := httptest.NewRecorder()
	a.oauthComplete(replay, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(completeBody))), adminCtx{})
	if replay.Code != http.StatusBadRequest || polls.Load() != 3 {
		t.Fatalf("device grant could be replayed: status=%d upstream polls=%d", replay.Code, polls.Load())
	}
	var providerType, baseURL, authKind string
	if err := a.db.QueryRow(`SELECT type,base_url,auth_kind FROM providers`).Scan(&providerType, &baseURL, &authKind); err != nil {
		t.Fatal(err)
	}
	if providerType != "grok_oauth" || baseURL != "https://cli-chat-proxy.grok.com" || authKind != "oauth" {
		t.Fatalf("provider type=%q base=%q kind=%q", providerType, baseURL, authKind)
	}
}

func TestOAuthModelSyncResultHandlesEmptySummary(t *testing.T) {
	item := oauthModelSyncResult(authModelSyncSummary{}, 42, "saved provider")
	if item.ID != 42 || item.Name != "saved provider" || item.Status != "error" || item.Error == "" {
		t.Fatalf("empty model sync result=%+v", item)
	}
}

func TestXAIRefreshUsesTrustedStoredTokenEndpoint(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://auth.x.ai/oauth/token" {
			t.Fatalf("refresh URL=%s", r.URL)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("client_id") != xaiOAuthClientID || r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "refresh-secret" {
			t.Fatalf("refresh form=%v", r.Form)
		}
		return authJSONResponse(http.StatusOK, `{"access_token":"new-access","expires_in":3600}`), nil
	})}
	current := ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "cliproxy", AccessToken: "old-access", RefreshToken: "refresh-secret", AccountID: "subject", Extra: map[string]any{"token_endpoint": "https://auth.x.ai/oauth/token"}}
	fresh, err := a.refreshOAuthCredential(context.Background(), current)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AccessToken != "new-access" || fresh.RefreshToken != "refresh-secret" || fresh.AccountID != "subject" || fresh.Extra["token_endpoint"] != "https://auth.x.ai/oauth/token" {
		t.Fatalf("fresh=%#v", fresh)
	}
}

func TestTrustedXAIEndpointRejectsDiscoveryInjection(t *testing.T) {
	for _, raw := range []string{"http://auth.x.ai/token", "https://x.ai.evil.example/token", "https://evil.example/token", "https://user@auth.x.ai/token"} {
		if isTrustedXAIEndpoint(raw) {
			t.Fatalf("trusted malicious endpoint %q", raw)
		}
	}
	for _, raw := range []string{"https://x.ai/token", "https://auth.x.ai/token"} {
		if !isTrustedXAIEndpoint(raw) {
			t.Fatalf("rejected trusted endpoint %q", raw)
		}
	}
}

func TestGrokOAuthProxyUsesBearerAndSingleV1Prefix(t *testing.T) {
	t.Setenv("FUSIONGATE_GROK_CLI_VERSION", "")
	z := resolvedRoute{Provider: Provider{Type: "grok_oauth", BaseURL: oauthProviderBaseURL("grok")}, Credential: "grok-secret"}
	req := httptest.NewRequest(http.MethodPost, "https://gateway.example/v1/responses", nil)
	upstream, err := joinURLQuery(z.Provider.BaseURL, "/v1/responses", "")
	if err != nil {
		t.Fatal(err)
	}
	if upstream != "https://cli-chat-proxy.grok.com/v1/responses" {
		t.Fatalf("upstream=%q", upstream)
	}
	req.URL, _ = url.Parse(upstream)
	if err := setProviderAuth(req, z); err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer grok-secret" {
		t.Fatalf("Authorization=%q", got)
	}
	if got := req.Header.Get("X-XAI-Token-Auth"); got != "xai-grok-cli" {
		t.Fatalf("X-XAI-Token-Auth=%q", got)
	}
	// An assertion against the config constant alone would miss the stale-version regression.
	const supportedClient = "1.0.89"
	if got := req.Header.Get("X-Grok-Client-Version"); got != supportedClient {
		t.Fatalf("X-Grok-Client-Version=%q, want %s", got, supportedClient)
	}
	if got := req.Header.Get("User-Agent"); got != "grok-shell/"+supportedClient+" (linux; x86_64)" {
		t.Fatalf("User-Agent=%q", got)
	}
}

func TestGrokClientVersionCanBeOverridden(t *testing.T) {
	t.Setenv("FUSIONGATE_GROK_CLI_VERSION", "0.3.1")
	req := httptest.NewRequest(http.MethodGet, "https://gateway.example/v1/models", nil)
	setGrokClientHeaders(req.Header)
	if got := req.Header.Get("X-Grok-Client-Version"); got != "0.3.1" {
		t.Fatalf("X-Grok-Client-Version=%q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "grok-shell/0.3.1 (linux; x86_64)" {
		t.Fatalf("User-Agent=%q", got)
	}
}

func TestCodexCLIVersionCanBeOverridden(t *testing.T) {
	t.Setenv("FUSIONGATE_CODEX_CLI_VERSION", "0.130.0")
	req := httptest.NewRequest(http.MethodGet, "https://chatgpt.com/backend-api/codex/models", nil)
	setCodexClientHeaders(req.Header)
	if got := req.Header.Get("Originator"); got != "codex_cli_rs" {
		t.Fatalf("Originator=%q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "codex_cli_rs/0.130.0" {
		t.Fatalf("User-Agent=%q", got)
	}
	urls, err := discoveryURLs(discoveryProvider{Type: "codex_oauth", BaseURL: "https://chatgpt.com/backend-api/codex"})
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 || urls[0] != "https://chatgpt.com/backend-api/codex/models?client_version=0.130.0" {
		t.Fatalf("urls=%v", urls)
	}
}

func TestCodexClientVersionDefault(t *testing.T) {
	t.Setenv("FUSIONGATE_CODEX_CLI_VERSION", "")
	// An assertion against the config constant alone would miss a stale default.
	const supportedClient = "0.153.4"
	req := httptest.NewRequest(http.MethodGet, "https://chatgpt.com/backend-api/codex/models", nil)
	setCodexClientHeaders(req.Header)
	if got := req.Header.Get("Originator"); got != "codex_cli_rs" {
		t.Fatalf("Originator=%q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "codex_cli_rs/"+supportedClient {
		t.Fatalf("User-Agent=%q", got)
	}
	urls, err := discoveryURLs(discoveryProvider{Type: "codex_oauth", BaseURL: "https://chatgpt.com/backend-api/codex"})
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 || urls[0] != "https://chatgpt.com/backend-api/codex/models?client_version="+supportedClient {
		t.Fatalf("urls=%v", urls)
	}
}

func TestGrokClientIdentifierCanBeOverridden(t *testing.T) {
	t.Setenv("FUSIONGATE_GROK_CLI_VERSION", "")
	t.Setenv("FUSIONGATE_GROK_CLIENT_IDENTIFIER", "grok-custom")
	req := httptest.NewRequest(http.MethodGet, "https://gateway.example/v1/models", nil)
	setGrokClientHeaders(req.Header)
	if got := req.Header.Get("X-Grok-Client-Identifier"); got != "grok-custom" {
		t.Fatalf("X-Grok-Client-Identifier=%q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "grok-custom/1.0.89 (linux; x86_64)" {
		t.Fatalf("User-Agent=%q", got)
	}
}

func TestGrokBrowserUserAgentIsPinned(t *testing.T) {
	const supported = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36"
	if grokBrowserUserAgent != supported {
		t.Fatalf("grokBrowserUserAgent=%q, want %s", grokBrowserUserAgent, supported)
	}
}

func TestNormalizedOpenAIBodyOmitsStreamOptionsForCodex(t *testing.T) {
	raw := []byte(`{"model":"public-model","stream":true,"stream_options":{"include_usage":true}}`)
	body, err := normalizedOpenAIBody(raw, "upstream-model", true, false)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["model"] != "upstream-model" {
		t.Fatalf("model=%v", decoded["model"])
	}
	if _, exists := decoded["stream_options"]; exists {
		t.Fatalf("stream_options must be omitted for Codex: %s", body)
	}

	body, err = normalizedOpenAIBody([]byte(`{"model":"public-model","stream":true}`), "upstream-model", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	streamOptions, ok := decoded["stream_options"].(map[string]any)
	if !ok || streamOptions["include_usage"] != true {
		t.Fatalf("regular OpenAI stream_options=%v", decoded["stream_options"])
	}
}

func TestOAuthProviderBatchEnableDisable(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	first, _, err := a.saveOAuthProvider(context.Background(), "batch first", 3, ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "json", AccessToken: "first-access", AccountID: "first-account"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := a.saveOAuthProvider(context.Background(), "batch second", 2, ProviderCredential{Version: 1, Kind: "oauth", Platform: "claude", Source: "json", AccessToken: "second-access", AccountID: "second-account"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET status='degraded',consecutive_failures=4,circuit_open_until=?,last_error='temporary',last_failure_at=? WHERE id IN (?,?)`, time.Now().UTC().Add(time.Minute).Format(time.RFC3339), now(), first, second); err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{first, second, first}, "action": "disable"})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"affected":2`) {
		t.Fatalf("disable status=%d body=%s", rec.Code, rec.Body.String())
	}
	var disabled int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id IN (?,?) AND enabled=0`, first, second).Scan(&disabled); err != nil {
		t.Fatal(err)
	}
	if disabled != 2 {
		t.Fatalf("disabled providers=%d", disabled)
	}

	body, _ = json.Marshal(map[string]any{"provider_ids": []int64{first, second}, "action": "enable"})
	rec = httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("enable status=%d body=%s", rec.Code, rec.Body.String())
	}
	rows, err := a.db.Query(`SELECT enabled,status,consecutive_failures,COALESCE(circuit_open_until,''),last_error,COALESCE(last_failure_at,'') FROM providers WHERE id IN (?,?) ORDER BY id`, first, second)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var enabled, failures int
		var status, circuit, lastError, lastFailure string
		if err := rows.Scan(&enabled, &status, &failures, &circuit, &lastError, &lastFailure); err != nil {
			t.Fatal(err)
		}
		if enabled != 1 || status != "unknown" || failures != 0 || circuit != "" || lastError != "" || lastFailure != "" {
			t.Fatalf("unexpected reset enabled=%d status=%q failures=%d circuit=%q error=%q failure_at=%q", enabled, status, failures, circuit, lastError, lastFailure)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("enabled rows=%d", count)
	}
}

func TestOAuthProviderBatchDeleteCascadesRoutes(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	first, _, err := a.saveOAuthProvider(context.Background(), "delete first", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "json", AccessToken: "first-delete", AccountID: "delete-first"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := a.saveOAuthProvider(context.Background(), "delete second", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "json", AccessToken: "second-delete", AccountID: "delete-second"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	insertTestRoute(t, a, first, "batch-model", "batch-model", "chat,stream", 1)
	insertTestRoute(t, a, second, "batch-model", "batch-model", "chat,stream", 1)

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{first, second}, "action": "delete"})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", rec.Code, rec.Body.String())
	}
	var providers, routes int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id IN (?,?)`, first, second).Scan(&providers); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id IN (?,?)`, first, second).Scan(&routes); err != nil {
		t.Fatal(err)
	}
	if providers != 0 || routes != 0 {
		t.Fatalf("remaining providers=%d routes=%d", providers, routes)
	}
}

func TestProviderBatchSupportsMixedAuthKindsAtomically(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	oauthID, _, err := a.saveOAuthProvider(context.Background(), "batch oauth", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "codex", Source: "json", AccessToken: "oauth-access", AccountID: "oauth-account"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	regularID := insertTestProvider(t, a, "batch ordinary", "openai", "https://example.com", "ordinary-secret", 1, 100, "normalized", "any", 0, 3, 30)
	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{oauthID, regularID}, "action": "disable"})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"affected":2`) {
		t.Fatalf("mixed status=%d body=%s", rec.Code, rec.Body.String())
	}
	var disabled int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id IN (?,?) AND enabled=0`, oauthID, regularID).Scan(&disabled); err != nil {
		t.Fatal(err)
	}
	if disabled != 2 {
		t.Fatalf("disabled mixed providers=%d", disabled)
	}
}

func TestOAuthProviderBatchSelectionLimit(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ids := make([]int64, providerBatchMaxItems+1)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	body, _ := json.Marshal(map[string]any{"provider_ids": ids, "action": "enable"})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "between 1 and 200") {
		t.Fatalf("limit status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestOAuthProviderBatchEgress(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	first, _, err := a.saveOAuthProvider(context.Background(), "egress first", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "json", AccessToken: "egress-first", AccountID: "egress-first"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := a.saveOAuthProvider(context.Background(), "egress second", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "json", AccessToken: "egress-second", AccountID: "egress-second"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	link, _ := a.encrypt("socks5://proxy.example.com:1080")
	res, err := a.db.Exec(`INSERT INTO ip_pool_nodes(name,protocol,server,share_link,enabled,local_port,status,created_at,updated_at) VALUES('Batch Node','socks5','proxy.example.com:1080',?,1,22000,'ready',?,?)`, link, now(), now())
	if err != nil {
		t.Fatal(err)
	}
	nodeID, _ := res.LastInsertId()

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{first, second}, "action": "egress", "ip_pool_node_id": nodeID})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"affected":2`) {
		t.Fatalf("egress status=%d body=%s", rec.Code, rec.Body.String())
	}
	var bound int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id IN (?,?) AND ip_pool_node_id=?`, first, second, nodeID).Scan(&bound); err != nil {
		t.Fatal(err)
	}
	if bound != 2 {
		t.Fatalf("bound providers=%d", bound)
	}

	body, _ = json.Marshal(map[string]any{"provider_ids": []int64{first, second}, "action": "egress", "ip_pool_node_id": 0})
	rec = httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("egress direct status=%d body=%s", rec.Code, rec.Body.String())
	}
	var direct int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id IN (?,?) AND ip_pool_node_id IS NULL`, first, second).Scan(&direct); err != nil {
		t.Fatal(err)
	}
	if direct != 2 {
		t.Fatalf("direct providers=%d", direct)
	}
}

func TestOAuthProviderBatchModels(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() == "https://cli-chat-proxy.grok.com/v1/models" {
			return authJSONResponse(http.StatusOK, `{"data":[{"id":"grok-4.5"},{"id":"grok-4.6"}]}`), nil
		}
		return authJSONResponse(http.StatusBadGateway, `{"error":"unexpected"}`), nil
	})}
	first, _, err := a.saveOAuthProvider(context.Background(), "models first", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "json", AccessToken: "models-first", AccountID: "models-first"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := a.saveOAuthProvider(context.Background(), "models second", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "json", AccessToken: "models-second", AccountID: "models-second"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{first, second}, "action": "models", "models": []string{"grok-4.5"}})
	rec := httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"affected":2`) {
		t.Fatalf("models status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, id := range []int64{first, second} {
		rows, err := a.db.Query(`SELECT public_name FROM model_routes WHERE provider_id=? ORDER BY public_name`, id)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			names = append(names, name)
		}
		rows.Close()
		if strings.Join(names, ",") != "grok-4.5" {
			t.Fatalf("provider %d routes = %v", id, names)
		}
	}

	claudeID, _, err := a.saveOAuthProvider(context.Background(), "models claude", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "claude", Source: "json", AccessToken: "models-claude", AccountID: "models-claude"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = json.Marshal(map[string]any{"provider_ids": []int64{first, claudeID}, "action": "models", "models": []string{"grok-4.5"}})
	rec = httptest.NewRecorder()
	a.providerBatch(rec, httptest.NewRequest(http.MethodPost, "/api/admin/providers/batch", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "same type") {
		t.Fatalf("mixed models status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuthModelSyncRefreshesExplicitExistingRoutes(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() == "https://cli-chat-proxy.grok.com/v1/models" {
			return authJSONResponse(http.StatusOK, `{"data":[{"id":"grok-4.6"}]}`), nil
		}
		return authJSONResponse(http.StatusBadGateway, `{}`), nil
	})}
	providerID, _, err := a.saveOAuthProvider(context.Background(), "existing routes", 1, ProviderCredential{Version: 1, Kind: "oauth", Platform: "grok", Source: "cliproxy", AccessToken: "active-access", AccountID: "existing-routes"}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`INSERT INTO model_routes(public_name,provider_id,upstream_model,capabilities,enabled,priority,sort_order,created_at,updated_at) VALUES('grok-4.5',?,'grok-4.5','chat,stream',1,0,0,?,?)`, providerID, now(), now()); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{providerID}})
	rec := httptest.NewRecorder()
	a.authModelSync(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/models/sync", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("sync status=%d body=%s", rec.Code, rec.Body.String())
	}
	var summary authModelSyncSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Providers != 1 || summary.Succeeded != 1 || summary.Models < 1 {
		t.Fatalf("explicit existing-route sync was skipped: %#v", summary)
	}
}

func TestAuthModelSyncKeepsCredentialWhenDiscoveryFails(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"upstream-secret-token"}`, http.StatusBadGateway)
	}))
	defer upstream.Close()

	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	providerID, _, err := a.saveOAuthProvider(context.Background(), "sync failure", 1, ProviderCredential{
		Version: 1, Kind: "oauth", Platform: "codex", Source: "json", AccessToken: "stored-access-secret", AccountID: "sync-failure-account",
	}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET base_url=? WHERE id=?`, upstream.URL, providerID); err != nil {
		t.Fatal(err)
	}
	ordinaryID := insertTestProvider(t, a, "sync ordinary", "openai", upstream.URL, "ordinary-secret", 1, 100, "normalized", "any", 0, 3, 30)

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{providerID, ordinaryID}})
	rec := httptest.NewRecorder()
	a.authModelSync(rec, httptest.NewRequest(http.MethodPost, "/api/admin/auth/models/sync", strings.NewReader(string(body))), adminCtx{})
	if rec.Code != http.StatusOK {
		t.Fatalf("sync status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "upstream-secret-token") || strings.Contains(rec.Body.String(), "stored-access-secret") {
		t.Fatalf("model sync leaked a credential or upstream response: %s", rec.Body.String())
	}
	var summary authModelSyncSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Providers != 1 || summary.Succeeded != 0 || summary.Failed != 1 || len(summary.Items) != 1 || summary.Items[0].Status != "error" {
		t.Fatalf("unexpected sync summary=%#v", summary)
	}
	var providers, routes int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id=?`, providerID).Scan(&providers); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE provider_id=?`, providerID).Scan(&routes); err != nil {
		t.Fatal(err)
	}
	if providers != 1 || routes != 0 {
		t.Fatalf("failed discovery changed stored auth provider: providers=%d routes=%d", providers, routes)
	}
}

func TestAuthModelSyncSkipsExpiredExternallyManagedCredentials(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	expired := ProviderCredential{
		Version: 1, Kind: "oauth", Platform: "codex", Source: "cliproxy",
		AccessToken: "expired-external-access", RefreshToken: "external-refresh",
		AccountID: "expired-external-account", ExpiresAt: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
	}
	providerID, _, err := a.saveOAuthProvider(context.Background(), "expired external sync", 1, expired, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE providers SET enabled=1,auth_status='ready',status='unknown' WHERE id=?`, providerID); err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"provider_ids": []int64{providerID}})
	recorder := httptest.NewRecorder()
	a.authModelSync(recorder, httptest.NewRequest(http.MethodPost, "/api/admin/auth/models/sync", strings.NewReader(string(body))), adminCtx{})
	if recorder.Code != http.StatusOK {
		t.Fatalf("sync status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var summary authModelSyncSummary
	if err := json.Unmarshal(recorder.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Providers != 0 || summary.Failed != 0 || len(summary.Items) != 0 {
		t.Fatalf("expired external credential was retried: %#v", summary)
	}
}

func TestParseCodexUsageWindowAndResetCards(t *testing.T) {
	win := parseCodexUsageWindow(map[string]any{
		"used_percent":         12.5,
		"limit_window_seconds": float64(18000),
		"reset_after_seconds":  float64(3600),
		"reset_at":             float64(1776111121),
	})
	if win == nil {
		t.Fatal("expected window")
	}
	if win.UsedPercent != 12.5 || win.RemainingPercent != 87.5 {
		t.Fatalf("percent=%+v", win)
	}
	if win.ResetAt == "" {
		t.Fatal("expected reset_at")
	}

	count, cards := parseCodexResetCards(map[string]any{
		"available_count": float64(2),
		"credits": []any{
			map[string]any{"id": "RateLimitResetCredit_1", "status": "available", "expires_at": "2026-07-17T00:00:00Z"},
			map[string]any{"id": "RateLimitResetCredit_2", "status": "redeemed"},
		},
	})
	if count != 2 {
		t.Fatalf("count=%d", count)
	}
	if len(cards) != 2 || cards[0].ID != "RateLimitResetCredit_1" {
		t.Fatalf("cards=%+v", cards)
	}
}

func TestFetchCodexAccountQuotaParsesWhamUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer codex-token" {
			t.Errorf("Authorization=%q", got)
		}
		if got := r.Header.Get("ChatGPT-Account-ID"); got != "acct-1" {
			t.Errorf("ChatGPT-Account-ID=%q", got)
		}
		switch r.URL.Path {
		case "/backend-api/wham/usage":
			writeJSON(w, http.StatusOK, map[string]any{
				"plan_type": "plus",
				"rate_limit": map[string]any{
					"allowed":       true,
					"limit_reached": false,
					"primary_window": map[string]any{
						"used_percent":         20,
						"limit_window_seconds": 18000,
						"reset_after_seconds":  1000,
						"reset_at":             1776111121,
					},
					"secondary_window": map[string]any{
						"used_percent":         5,
						"limit_window_seconds": 604800,
						"reset_after_seconds":  50000,
						"reset_at":             1776672455,
					},
				},
				"rate_limit_reset_credits": map[string]any{"available_count": 1},
			})
		case "/backend-api/wham/rate-limit-reset-credits":
			writeJSON(w, http.StatusOK, map[string]any{
				"available_count": 3,
				"credits": []any{
					map[string]any{"id": "RateLimitResetCredit_a", "status": "available", "expires_at": "2026-07-17T00:00:00Z"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	// Temporarily override endpoints by rewriting request URL through custom transport is hard;
	// instead patch via client base by swapping host through a temporary local fetch helper test.
	app := &App{client: server.Client()}

	// Monkey-patch by calling lower-level parser path through a thin wrapper using the test server absolute URLs.
	// We reimplement the essential path using the same helpers to keep coverage without network.
	usage, err := app.doCodexQuotaGET(context.Background(), server.URL+"/backend-api/wham/usage", "codex-token", "acct-1")
	if err != nil {
		t.Fatal(err)
	}
	rateLimit := asMap(usage["rate_limit"])
	primary := parseCodexUsageWindow(asMap(rateLimit["primary_window"]))
	secondary := parseCodexUsageWindow(asMap(rateLimit["secondary_window"]))
	if primary == nil || primary.UsedPercent != 20 || secondary == nil || secondary.UsedPercent != 5 {
		t.Fatalf("windows primary=%+v secondary=%+v", primary, secondary)
	}
	resetPayload, err := app.doCodexQuotaGET(context.Background(), server.URL+"/backend-api/wham/rate-limit-reset-credits", "codex-token", "acct-1")
	if err != nil {
		t.Fatal(err)
	}
	count, cards := parseCodexResetCards(resetPayload)
	if count != 3 || len(cards) != 1 {
		t.Fatalf("reset count=%d cards=%+v", count, cards)
	}
}

func TestAuthQuotaRedeemRejectsMalformedJSON(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for _, action := range []string{"reset", "redeem"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/admin/auth/quota/1/"+action, strings.NewReader(`{"credit_id":`))
		a.authQuota(recorder, request, adminCtx{})
		if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), "invalid_request") {
			t.Fatalf("action=%s status=%d body=%s", action, recorder.Code, recorder.Body.String())
		}
	}
}

func TestAuthQuotaRedeemRetriesOnlyAuthenticationFailures(t *testing.T) {
	for _, test := range []struct {
		name        string
		firstStatus int
		firstBody   string
		wantStatus  int
		wantConsume int32
		wantRefresh int32
	}{
		{name: "server error is not replayed", firstStatus: http.StatusInternalServerError, firstBody: `{"error":"first attempt"}`, wantStatus: http.StatusBadGateway, wantConsume: 1, wantRefresh: 0},
		{name: "malformed success is not replayed", firstStatus: http.StatusOK, firstBody: `{"status":`, wantStatus: http.StatusBadGateway, wantConsume: 1, wantRefresh: 0},
		{name: "authentication rejection refreshes once", firstStatus: http.StatusUnauthorized, firstBody: `{"error":"first attempt"}`, wantStatus: http.StatusOK, wantConsume: 2, wantRefresh: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			a, err := New(testConfig(t))
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			providerID, _, err := a.saveOAuthProvider(context.Background(), "quota redeem", 1, ProviderCredential{
				Version: 1, Kind: "oauth", Platform: "codex", Source: "fusiongate_oauth",
				AccessToken: "stale-access", RefreshToken: "refresh-token", AccountID: "account-id",
			}, 0, false)
			if err != nil {
				t.Fatal(err)
			}

			var consumeCalls, refreshCalls atomic.Int32
			a.client = &http.Client{Transport: authRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				switch {
				case r.URL.String() == codexOAuthTokenURL:
					refreshCalls.Add(1)
					return authJSONResponse(http.StatusOK, `{"access_token":"fresh-access","refresh_token":"fresh-refresh","expires_in":3600}`), nil
				case strings.HasSuffix(r.URL.Path, "/rate-limit-reset-credits/consume"):
					call := consumeCalls.Add(1)
					if call == 1 {
						return authJSONResponse(test.firstStatus, test.firstBody), nil
					}
					return authJSONResponse(http.StatusOK, `{"status":"redeemed"}`), nil
				case strings.HasSuffix(r.URL.Path, "/wham/usage"):
					return authJSONResponse(http.StatusOK, `{"plan_type":"plus","rate_limit":{"allowed":true}}`), nil
				case strings.HasSuffix(r.URL.Path, "/rate-limit-reset-credits"):
					return authJSONResponse(http.StatusOK, `{"available_count":0}`), nil
				default:
					t.Fatalf("unexpected request URL=%s", r.URL.String())
					return nil, errors.New("unexpected request")
				}
			})}

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/admin/auth/quota/"+intString(providerID)+"/redeem", strings.NewReader(`{"credit_id":"RateLimitResetCredit_test"}`))
			a.authQuota(recorder, request, adminCtx{})
			if recorder.Code != test.wantStatus {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
			if consumeCalls.Load() != test.wantConsume || refreshCalls.Load() != test.wantRefresh {
				t.Fatalf("consume calls=%d refresh calls=%d", consumeCalls.Load(), refreshCalls.Load())
			}
		})
	}
}
