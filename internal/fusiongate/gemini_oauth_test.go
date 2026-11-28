package fusiongate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGeminiOAuthLoginRefreshAndNativeInference(t *testing.T) {
	cfg := testConfig(t)
	cfg.GeminiOAuth = GeminiOAuthConfig{ClientID: "desktop-client", ClientSecret: "desktop-secret", ProjectID: "example-project"}
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var challenge string
	const payload = `{ "contents":[{"parts":[{"text":"hello"}]}], "generationConfig":{"temperature":0.1} }`
	a.client.Transport = authRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Scheme + "://" + req.URL.Host + req.URL.Path {
		case geminiOAuthTokenURL:
			if err := req.ParseForm(); err != nil || req.Form.Get("client_secret") != cfg.GeminiOAuth.ClientSecret || req.Form.Get("client_id") != cfg.GeminiOAuth.ClientID {
				t.Errorf("invalid Google token request: %v", err)
			}
			switch req.Form.Get("grant_type") {
			case "authorization_code":
				if req.Form.Get("redirect_uri") != geminiOAuthRedirectURI || req.Form.Get("code") != "google-code" || pkceChallenge(req.Form.Get("code_verifier")) != challenge {
					t.Error("wrong callback or PKCE verifier")
				}
				return authJSONResponse(200, `{"access_token":"initial-token","refresh_token":"renew-token","expires_in":3600}`), nil
			case "refresh_token":
				if req.Form.Get("refresh_token") != "renew-token" {
					t.Error("wrong refresh token")
				}
				return authJSONResponse(200, `{"access_token":"renewed-token","expires_in":3600}`), nil
			}
		case geminiOAuthUserInfoURL:
			if req.Header.Get("Authorization") != "Bearer initial-token" {
				t.Error("userinfo did not use the exchanged token")
			}
			return authJSONResponse(200, `{"sub":"google-subject","email":"user@example.com"}`), nil
		case "https://" + geminiAPIHost + "/v1beta/models":
			if req.Header.Get("Authorization") != "Bearer initial-token" || req.Header.Get("X-Goog-User-Project") != cfg.GeminiOAuth.ProjectID {
				t.Error("model discovery did not send Gemini OAuth headers")
			}
			return authJSONResponse(200, `{"models":[{"name":"models/gemini-upstream","supportedGenerationMethods":["generateContent"]},{"name":"models/embedding-only","supportedGenerationMethods":["embedContent"]}]}`), nil
		case "https://" + geminiAPIHost + "/v1beta/models/gemini-upstream:generateContent":
			body, _ := io.ReadAll(req.Body)
			if string(body) != payload || req.Header.Get("Authorization") != "Bearer renewed-token" || req.Header.Get("X-Goog-User-Project") != cfg.GeminiOAuth.ProjectID || req.Header.Get("X-Goog-Api-Key") != "" || req.URL.RawQuery != "" {
				t.Error("native forwarding changed the body or forwarded caller credentials")
			}
			return authJSONResponse(200, `{"candidates":[{"content":{"parts":[{"text":"hello"}]}}]}`), nil
		}
		t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL.Path)
		return nil, errors.New("unexpected test upstream request")
	})

	admin := adminCtx{CSRF: "owner"}
	start := httptest.NewRecorder()
	a.oauthStart(start, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"platform":"gemini"}`)), admin)
	var session struct {
		SessionID string `json:"session_id"`
		URL       string `json:"auth_url"`
	}
	if start.Code != http.StatusOK || json.Unmarshal(start.Body.Bytes(), &session) != nil || session.SessionID == "" {
		t.Fatalf("OAuth start: status=%d", start.Code)
	}
	authURL, err := url.Parse(session.URL)
	if err != nil || authURL.Host != "accounts.google.com" || strings.Contains(session.URL, cfg.GeminiOAuth.ClientSecret) {
		t.Fatal("invalid authorization URL")
	}
	q := authURL.Query()
	challenge = q.Get("code_challenge")
	if q.Get("state") != session.SessionID || challenge == "" || q.Get("code_challenge_method") != "S256" || q.Get("redirect_uri") != geminiOAuthRedirectURI || q.Get("access_type") != "offline" {
		t.Fatal("authorization URL lacks callback or PKCE parameters")
	}
	complete := func(callback string, owner adminCtx) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"session_id": session.SessionID, "callback": callback})
		rec := httptest.NewRecorder()
		a.oauthComplete(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body))), owner)
		return rec
	}
	callback := geminiOAuthRedirectURI + "?code=google-code&state=" + session.SessionID
	for _, attempt := range []struct {
		callback string
		owner    adminCtx
	}{
		{geminiOAuthRedirectURI + "?code=google-code", admin},
		{strings.Replace(callback, "127.0.0.1", "example.com", 1), admin},
		{callback, adminCtx{CSRF: "another-session"}},
	} {
		if rec := complete(attempt.callback, attempt.owner); rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid callback accepted: %d", rec.Code)
		}
	}
	login := complete(callback, admin)
	var saved struct{ ID int64 }
	if login.Code != http.StatusCreated || json.Unmarshal(login.Body.Bytes(), &saved) != nil || saved.ID == 0 || strings.Contains(login.Body.String(), "renew-token") {
		t.Fatalf("OAuth complete: status=%d", login.Code)
	}
	if rec := complete(callback, admin); rec.Code != http.StatusBadRequest {
		t.Fatalf("callback replay accepted: %d", rec.Code)
	}
	var routes int
	if err := a.db.QueryRow(`SELECT count(*) FROM model_routes WHERE provider_id=? AND upstream_model='gemini-upstream'`, saved.ID).Scan(&routes); err != nil || routes != 1 {
		t.Fatalf("discovered routes=%d: %v", routes, err)
	}
	z := resolvedRoute{Provider: Provider{ID: saved.ID, Type: geminiOAuthProviderType}, AuthCredential: &ProviderCredential{RefreshToken: "renew-token"}}
	if err := a.refreshProviderCredential(context.Background(), &z, true); err != nil || z.Credential != "renewed-token" || z.AuthCredential.RefreshToken != "renew-token" || z.AuthCredential.AccountID != "google-subject" {
		t.Fatalf("refresh did not preserve identity and refresh token: %v", err)
	}
	if _, err := a.db.Exec(`UPDATE model_routes SET public_name='gemini-alias' WHERE provider_id=?`, saved.ID); err != nil {
		t.Fatal(err)
	}
	key := insertTestKey(t, a, false)
	req := httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-alias:generateContent?access_token=caller&key=caller", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", "caller")
	req.Header.Set("X-Goog-User-Project", "another-project")
	rec := httptest.NewRecorder()
	a.Router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "candidates") {
		t.Fatalf("native Gemini request: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := gatewayRequest(t, a, "/v1/chat/completions", key, `{"model":"gemini-alias","messages":[{"role":"user","content":"hello"}]}`, "test"); rec.Code != http.StatusNotFound {
		t.Fatalf("Gemini OAuth accepted non-native inference: %d", rec.Code)
	}
}

func TestGeminiOAuthNeverSendsTokensToCustomHosts(t *testing.T) {
	credential := &ProviderCredential{Platform: geminiOAuthPlatform, Extra: map[string]any{"project_id": "example-project"}}
	for _, endpoint := range []string{"https://example.com", "https://generativelanguage.googleapis.com.example.com", "http://generativelanguage.googleapis.com", "https://generativelanguage.googleapis.com:444"} {
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		if err := setGeminiOAuthAuth(req, "google-token", credential); err == nil || req.Header.Get("Authorization") != "" {
			t.Fatalf("OAuth token accepted for %s", endpoint)
		}
	}
}
