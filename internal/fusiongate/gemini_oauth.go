package fusiongate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const (
	geminiOAuthPlatform     = "gemini"
	geminiOAuthProviderType = "gemini_oauth"
	geminiAPIHost           = "generativelanguage.googleapis.com"
	geminiOAuthAuthorizeURL = "https://accounts.google.com/o/oauth2/v2/auth"
	geminiOAuthTokenURL     = "https://oauth2.googleapis.com/token"
	geminiOAuthUserInfoURL  = "https://openidconnect.googleapis.com/v1/userinfo"
	geminiOAuthRedirectURI  = "http://127.0.0.1:53682/oauth2/callback"
	geminiOAuthScope        = "openid email https://www.googleapis.com/auth/cloud-platform https://www.googleapis.com/auth/generative-language.retriever"
)

var googleProjectID = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)

// GeminiOAuthConfig belongs to the operator's own Google Cloud Desktop OAuth client.
type GeminiOAuthConfig struct {
	ClientID, ClientSecret, ProjectID string
}

func (c GeminiOAuthConfig) configured() bool {
	return c.ClientID != "" && c.ClientSecret != "" && googleProjectID.MatchString(c.ProjectID)
}

func geminiAuthorizeURL(c GeminiOAuthConfig, state, verifier string) string {
	params := url.Values{
		"client_id": {c.ClientID}, "response_type": {"code"}, "redirect_uri": {geminiOAuthRedirectURI},
		"scope": {geminiOAuthScope}, "state": {state}, "code_challenge": {pkceChallenge(verifier)}, "code_challenge_method": {"S256"},
		"access_type": {"offline"}, "prompt": {"consent select_account"},
	}
	return geminiOAuthAuthorizeURL + "?" + params.Encode()
}

func parseGeminiCallback(raw string) (code, state string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme+"://"+u.Host+u.EscapedPath() != geminiOAuthRedirectURI || u.User != nil || u.Fragment != "" {
		return "", "", errors.New("paste the full Google loopback callback URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", "", errors.New("invalid Google callback query")
	}
	if query.Get("error") != "" {
		return "", "", errors.New("Google authorization was not granted")
	}
	if len(query["code"]) != 1 || query.Get("code") == "" || len(query["state"]) != 1 || query.Get("state") == "" {
		return "", "", errors.New("Google callback must include a code and state")
	}
	return query.Get("code"), query.Get("state"), nil
}

func geminiTokenRequest(ctx context.Context, c GeminiOAuthConfig, form url.Values) *http.Request {
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", c.ClientSecret)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, geminiOAuthTokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	return req
}

func (a *App) exchangeGeminiOAuthCode(ctx context.Context, session oauthSession, code string) (ProviderCredential, error) {
	cfg := a.cfg.GeminiOAuth
	req := geminiTokenRequest(ctx, cfg, url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {geminiOAuthRedirectURI}, "code_verifier": {session.Verifier},
	})
	credential, err := a.readOAuthTokenResponse(req, geminiOAuthPlatform, "fusiongate_oauth")
	if err != nil {
		return credential, err
	}
	if credential.RefreshToken == "" || credential.ExpiresAt == "" {
		return ProviderCredential{}, errors.New("Google did not issue a renewable credential")
	}

	// Use Google's UserInfo response for a stable account identifier instead of
	// treating an unverified JWT payload as proof of identity for reauthorization.
	info, _ := http.NewRequestWithContext(ctx, http.MethodGet, geminiOAuthUserInfoURL, nil)
	info.Header.Set("Authorization", "Bearer "+credential.AccessToken)
	resp, err := a.doProviderRequest(info, nil)
	if err != nil {
		return ProviderCredential{}, errors.New("Google account information is unavailable")
	}
	defer resp.Body.Close()
	var account struct {
		Subject string `json:"sub"`
		Email   string `json:"email"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&account) != nil || strings.TrimSpace(account.Subject) == "" {
		return ProviderCredential{}, errors.New("Google account information is invalid")
	}
	credential.AccountID = strings.TrimSpace(account.Subject)
	credential.Email = strings.ToLower(strings.TrimSpace(account.Email))
	credential.IDToken = ""
	credential.Extra = map[string]any{"project_id": cfg.ProjectID, "oauth_client_id": cfg.ClientID}
	return credential, nil
}

var errGeminiAccountMismatch = errors.New("Gemini OAuth account does not match")

func (a *App) reauthorizeGeminiAccount(ctx context.Context, id int64, credential ProviderCredential) error {
	payload, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	sealed, err := a.encrypt(string(payload))
	if err != nil {
		return err
	}
	// Serialize with refresh so an in-flight refresh cannot overwrite this grant.
	select {
	case a.refreshSlots <- struct{}{}:
		defer func() { <-a.refreshSlots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	// Only replace the authorization for the same Google subject. Preserve
	// routing policy, egress, enabled state, and model configuration.
	result, err := a.db.ExecContext(ctx, `UPDATE providers SET credential=?,auth_source=?,auth_email=?,auth_expires_at=?,auth_last_refresh_at=?,auth_has_refresh=1,auth_status='ready',status='unknown',last_error='',health_check_status='',health_check_error='',updated_at=? WHERE id=? AND type=? AND auth_kind='oauth' AND auth_account_id=?`, sealed, credential.Source, credential.Email, nullableString(credential.ExpiresAt), nullableString(credential.LastRefresh), now(), id, geminiOAuthProviderType, credential.AccountID)
	if err != nil {
		return err
	}
	matched, err := result.RowsAffected()
	if err == nil && matched != 1 {
		return errGeminiAccountMismatch
	}
	return err
}

func geminiOAuthModelPath(model, method string) string {
	return "/v1beta/models/" + url.PathEscape(model) + ":" + method
}

func geminiAPICredentialValid(u *url.URL, c *ProviderCredential) bool {
	return c != nil && c.Platform == geminiOAuthPlatform && googleProjectID.MatchString(asString(c.Extra["project_id"])) &&
		u.Scheme == "https" && (u.Host == geminiAPIHost || u.Host == geminiAPIHost+":443") && u.User == nil
}

func setGeminiOAuthAuth(req *http.Request, token string, c *ProviderCredential) error {
	if !geminiAPICredentialValid(req.URL, c) || token == "" {
		return errors.New("Gemini OAuth requires a Google Cloud project and the official Gemini API endpoint")
	}
	query := req.URL.Query()
	for key := range query {
		switch strings.ToLower(key) {
		case "key", "access_token", "oauth_token", "userproject", "$userproject":
			query.Del(key)
		}
	}
	req.URL.RawQuery = query.Encode()
	req.Header.Del("X-Goog-Api-Key")
	req.Header.Del("X-Api-Key")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Goog-User-Project", asString(c.Extra["project_id"]))
	return nil
}
