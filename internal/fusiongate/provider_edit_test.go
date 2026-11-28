package fusiongate

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func patchProviderForTest(t *testing.T, a *App, id int64, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/api/admin/providers/"+intString(id), strings.NewReader(body))
	rec := httptest.NewRecorder()
	a.providerByID(rec, req, adminCtx{})
	return rec
}

func TestProviderWebsiteCreateEditAndFallback(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	create := httptest.NewRecorder()
	a.providers(create, httptest.NewRequest(http.MethodPost, "/api/admin/providers", strings.NewReader(`{"name":"website-provider","type":"openai_compatible","baseURL":"https://api.example.com/v1","website_url":" https://shop.example.com/topup?tab=credit ","credential":"sk-website","auto_discover":false}`)), adminCtx{})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	check := func(want string) {
		t.Helper()
		var stored string
		if err := a.db.QueryRow(`SELECT website_url FROM providers WHERE id=?`, created.ID).Scan(&stored); err != nil || stored != want {
			t.Fatalf("stored website=%q want=%q err=%v", stored, want, err)
		}
		listed := httptest.NewRecorder()
		a.providers(listed, httptest.NewRequest(http.MethodGet, "/api/admin/providers", nil), adminCtx{})
		if listed.Code != http.StatusOK {
			t.Fatalf("list status=%d body=%s", listed.Code, listed.Body.String())
		}
		var providers []Provider
		if err := json.Unmarshal(listed.Body.Bytes(), &providers); err != nil {
			t.Fatal(err)
		}
		if len(providers) != 1 || providers[0].WebsiteURL != want || providers[0].BaseURL != "https://api.example.com/v1" {
			t.Fatalf("listed providers=%+v want website=%q", providers, want)
		}
	}
	check("https://shop.example.com/topup?tab=credit")
	for _, invalid := range []string{"javascript:alert(1)", "ftp://shop.example.com", "https://user:pass@shop.example.com", "/relative"} {
		body, _ := json.Marshal(map[string]string{"website_url": invalid})
		rec := patchProviderForTest(t, a, created.ID, string(body))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid website %q status=%d body=%s", invalid, rec.Code, rec.Body.String())
		}
	}
	check("https://shop.example.com/topup?tab=credit")
	patched := patchProviderForTest(t, a, created.ID, `{"website_url":"https://new.example.com/billing"}`)
	if patched.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", patched.Code, patched.Body.String())
	}
	check("https://new.example.com/billing")
	cleared := patchProviderForTest(t, a, created.ID, `{"website_url":"  "}`)
	if cleared.Code != http.StatusOK {
		t.Fatalf("clear status=%d body=%s", cleared.Code, cleared.Body.String())
	}
	check("")
	badCreate := httptest.NewRecorder()
	a.providers(badCreate, httptest.NewRequest(http.MethodPost, "/api/admin/providers", strings.NewReader(`{"name":"bad-website","type":"openai_compatible","baseURL":"https://api.example.com","website_url":"javascript:alert(1)","credential":"sk-bad","auto_discover":false}`)), adminCtx{})
	if badCreate.Code != http.StatusBadRequest {
		t.Fatalf("bad create status=%d body=%s", badCreate.Code, badCreate.Body.String())
	}
}

func TestEditAPIKeyProviderConnectionAndCredential(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "old-name", "openai_compatible", "http://old.test", "old-secret", 1, 100, "normalized", "any", 0, 3, 30)
	routeID := insertTestRoute(t, a, id, "stable-model", "upstream-model", "chat,stream", 1)
	if _, err := a.db.Exec(`UPDATE providers SET status='circuit_open',consecutive_failures=7,circuit_open_until=?,last_error='old failure',last_failure_at=? WHERE id=?`, now(), now(), id); err != nil {
		t.Fatal(err)
	}

	rec := patchProviderForTest(t, a, id, `{
		"name":" updated-name ",
		"type":"anthropic",
		"baseURL":"http://updated.test/",
		"credential":" new-secret ",
		"priority":4,
		"weight":75,
		"notes":"rotated key",
		"passthrough_mode":"transparent",
		"client_policy":"claude_code",
		"max_concurrency":8,
		"request_timeout_ms":45000,
		"failure_threshold":5,
		"cooldown_seconds":90
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response struct {
		OK                bool `json:"ok"`
		CredentialUpdated bool `json:"credential_updated"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if !response.OK || !response.CredentialUpdated {
		t.Fatalf("patch response=%+v", response)
	}

	var name, providerType, baseURL, notes, passthroughMode, clientPolicy, status, lastError string
	var credential []byte
	var priority, weight, maxConcurrency, requestTimeoutMS, failureThreshold, cooldownSeconds, failures int
	var circuitOpenUntil, lastFailureAt sql.NullString
	if err := a.db.QueryRow(`SELECT name,type,base_url,credential,priority,weight,notes,passthrough_mode,client_policy,max_concurrency,request_timeout_ms,failure_threshold,cooldown_seconds,status,consecutive_failures,circuit_open_until,last_error,last_failure_at FROM providers WHERE id=?`, id).Scan(
		&name, &providerType, &baseURL, &credential, &priority, &weight, &notes, &passthroughMode, &clientPolicy, &maxConcurrency, &requestTimeoutMS, &failureThreshold, &cooldownSeconds, &status, &failures, &circuitOpenUntil, &lastError, &lastFailureAt,
	); err != nil {
		t.Fatal(err)
	}
	plain, err := a.decrypt(credential)
	if err != nil {
		t.Fatal(err)
	}
	if name != "updated-name" || providerType != "anthropic" || baseURL != "http://updated.test" || plain != "new-secret" {
		t.Fatalf("connection update name=%q type=%q base=%q credential=%q", name, providerType, baseURL, plain)
	}
	if priority != 4 || weight != 75 || notes != "rotated key" || passthroughMode != "transparent" || clientPolicy != "claude_code" || maxConcurrency != 8 || requestTimeoutMS != 45000 || failureThreshold != 5 || cooldownSeconds != 90 {
		t.Fatalf("scheduling update priority=%d weight=%d notes=%q passthrough=%q policy=%q concurrency=%d timeout=%d threshold=%d cooldown=%d", priority, weight, notes, passthroughMode, clientPolicy, maxConcurrency, requestTimeoutMS, failureThreshold, cooldownSeconds)
	}
	if status != "unknown" || failures != 0 || circuitOpenUntil.Valid || lastError != "" || lastFailureAt.Valid {
		t.Fatalf("health was not reset status=%q failures=%d circuit=%v error=%q last_failure=%v", status, failures, circuitOpenUntil, lastError, lastFailureAt)
	}
	var routeCount int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM model_routes WHERE id=? AND provider_id=?`, routeID, id).Scan(&routeCount); err != nil {
		t.Fatal(err)
	}
	if routeCount != 1 {
		t.Fatal("editing the provider removed its existing model route")
	}
}

func TestEditProviderProtocolPolicy(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertTestProvider(t, a, "protocol-policy", "anthropic", "http://protocol.test", "secret", 1, 100, "normalized", "any", 0, 3, 30)
	rec := patchProviderForTest(t, a, id, `{"protocol_policy":"auto","protocol_preference":" responses, messages,responses "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var policy, preference string
	if err := a.db.QueryRow(`SELECT protocol_policy,protocol_preference FROM providers WHERE id=?`, id).Scan(&policy, &preference); err != nil {
		t.Fatal(err)
	}
	if policy != "auto" || preference != "responses,messages" {
		t.Fatalf("policy=%q preference=%q", policy, preference)
	}
	rec = patchProviderForTest(t, a, id, `{"output_mode":"stream"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("output status=%d body=%s", rec.Code, rec.Body.String())
	}
	var outputMode string
	if err := a.db.QueryRow(`SELECT output_mode FROM providers WHERE id=?`, id).Scan(&outputMode); err != nil {
		t.Fatal(err)
	}
	if outputMode != "stream" {
		t.Fatalf("output_mode=%q", outputMode)
	}
	rec = patchProviderForTest(t, a, id, `{"output_mode":"sse"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "output_mode must be auto, stream, or json") {
		t.Fatalf("invalid output status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, body := range []string{`{"protocol_policy":"random"}`, `{"protocol_preference":"responses,bogus"}`, `{"protocol_policy":"fixed","protocol_preference":""}`, `{"protocol_policy":"fixed","protocol_preference":"responses,messages"}`, `{"type":"claude_oauth","protocol_policy":"fixed","protocol_preference":"messages"}`} {
		rec := patchProviderForTest(t, a, id, body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d response=%s", body, rec.Code, rec.Body.String())
		}
	}
	rec = patchProviderForTest(t, a, id, `{"protocol_policy":"fixed","protocol_preference":"responses"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("fixed responses status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestEditLegacyFixedProtocolPreferenceWithoutReplacingIt(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertTestProvider(t, a, "legacy-protocol", "anthropic", "http://protocol.test", "secret", 1, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.db.Exec(`UPDATE providers SET protocol_policy='fixed', protocol_preference='responses,messages' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rec := patchProviderForTest(t, a, id, `{"name":"renamed-protocol"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var policy, preference string
	if err := a.db.QueryRow(`SELECT protocol_policy,protocol_preference FROM providers WHERE id=?`, id).Scan(&policy, &preference); err != nil {
		t.Fatal(err)
	}
	if policy != "fixed" || preference != "responses,messages" {
		t.Fatalf("policy=%q preference=%q", policy, preference)
	}
	rec = patchProviderForTest(t, a, id, `{"protocol_preference":"responses,messages"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("new multi-value preference status=%d", rec.Code)
	}
}

func TestEditProviderBlankCredentialKeepsExistingSecret(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "keep-key", "openai_compatible", "http://same.test", "existing-secret", 1, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.db.Exec(`UPDATE providers SET status='degraded',consecutive_failures=2,last_error='temporary' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rec := patchProviderForTest(t, a, id, `{"name":"keep-key","type":"openai_compatible","baseURL":"http://same.test","credential":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response struct {
		CredentialUpdated bool `json:"credential_updated"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.CredentialUpdated {
		t.Fatal("blank credential was reported as updated")
	}
	var credential []byte
	var status, lastError string
	var failures int
	if err := a.db.QueryRow(`SELECT credential,status,consecutive_failures,last_error FROM providers WHERE id=?`, id).Scan(&credential, &status, &failures, &lastError); err != nil {
		t.Fatal(err)
	}
	plain, err := a.decrypt(credential)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "existing-secret" {
		t.Fatalf("blank credential replaced existing secret with %q", plain)
	}
	if status != "degraded" || failures != 2 || lastError != "temporary" {
		t.Fatalf("unchanged connection unexpectedly reset health status=%q failures=%d error=%q", status, failures, lastError)
	}
}

func TestEditOAuthProviderConnectionIsRejected(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "oauth-provider", "grok_oauth", "https://api.x.ai", "oauth-secret", 1, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.db.Exec(`UPDATE providers SET auth_kind='oauth' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rec := patchProviderForTest(t, a, id, `{"credential":"replacement"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "credential files") {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	var credential []byte
	if err := a.db.QueryRow(`SELECT credential FROM providers WHERE id=?`, id).Scan(&credential); err != nil {
		t.Fatal(err)
	}
	plain, err := a.decrypt(credential)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "oauth-secret" {
		t.Fatal("rejected OAuth edit changed the stored credential")
	}
}

func TestEditProviderValidatesConnectionFields(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertTestProvider(t, a, "validated", "openai_compatible", "http://valid.test", "secret", 1, 100, "normalized", "any", 0, 3, 30)

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "empty name", body: `{"name":"  "}`},
		{name: "unsupported type", body: `{"type":"grok_oauth"}`},
		{name: "invalid URL", body: `{"baseURL":"not-a-url"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := patchProviderForTest(t, a, id, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestEditProviderDuplicateNameRollsBackCredential(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "original-name", "openai_compatible", "http://original.test", "original-secret", 1, 100, "normalized", "any", 0, 3, 30)
	insertTestProvider(t, a, "existing-name", "openai_compatible", "http://existing.test", "existing-secret", 1, 100, "normalized", "any", 0, 3, 30)
	if err := a.migrateProviderAPIKeys(context.Background()); err != nil {
		t.Fatal(err)
	}

	rec := patchProviderForTest(t, a, id, `{"name":"existing-name","credential":"replacement-secret"}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "provider_conflict") {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}

	var name string
	var providerCredential, keyCredential []byte
	if err := a.db.QueryRow(`SELECT name,credential FROM providers WHERE id=?`, id).Scan(&name, &providerCredential); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRow(`SELECT credential FROM provider_api_keys WHERE provider_id=? ORDER BY sort_order,id LIMIT 1`, id).Scan(&keyCredential); err != nil {
		t.Fatal(err)
	}
	providerSecret, err := a.decrypt(providerCredential)
	if err != nil {
		t.Fatal(err)
	}
	keySecret, err := a.decrypt(keyCredential)
	if err != nil {
		t.Fatal(err)
	}
	if name != "original-name" || providerSecret != "original-secret" || keySecret != "original-secret" {
		t.Fatalf("name=%q provider credential=%q key credential=%q", name, providerSecret, keySecret)
	}
}

func TestEditProviderDuplicateCredentialReturnsConflict(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "duplicate-key", "openai_compatible", "http://duplicate-key.test", "first-secret", 1, 100, "normalized", "any", 0, 3, 30)
	if err := a.migrateProviderAPIKeys(context.Background()); err != nil {
		t.Fatal(err)
	}
	insertProviderKeyForTest(t, a, id, "second-secret", "second", "", providerKeyEgressInherit, nil, 1, 1)

	rec := patchProviderForTest(t, a, id, `{"credential":"second-secret","notes":"must roll back"}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "duplicate_api_key") {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}

	var encrypted []byte
	var notes string
	if err := a.db.QueryRow(`SELECT credential,notes FROM providers WHERE id=?`, id).Scan(&encrypted, &notes); err != nil {
		t.Fatal(err)
	}
	secret, err := a.decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if secret != "first-secret" || notes != "" {
		t.Fatalf("provider credential=%q notes=%q", secret, notes)
	}
}

func TestEditProviderLaterMutationFailureRollsBackProvider(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	id := insertTestProvider(t, a, "rollback-later", "openai_compatible", "http://original.test", "secret", 1, 100, "normalized", "any", 0, 3, 30)
	if err := a.migrateProviderAPIKeys(context.Background()); err != nil {
		t.Fatal(err)
	}
	var keyID int64
	if err := a.db.QueryRow(`SELECT id FROM provider_api_keys WHERE provider_id=? ORDER BY sort_order,id LIMIT 1`, id).Scan(&keyID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`INSERT INTO provider_api_key_models(provider_key_id,model,display_name,capabilities,discovered_at) VALUES(?,?,?,?,?)`, keyID, "stable-model", "Stable Model", "chat", now()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`INSERT INTO provider_api_key_model_health(provider_key_id,model,status,last_checked_at) VALUES(?,'stable-model','healthy',?)`, keyID, now()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`CREATE TRIGGER fail_provider_health_cleanup BEFORE DELETE ON provider_api_key_model_health BEGIN SELECT RAISE(ABORT, 'forced health cleanup failure'); END`); err != nil {
		t.Fatal(err)
	}

	rec := patchProviderForTest(t, a, id, `{"baseURL":"http://replacement.test","notes":"must roll back"}`)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "forced health cleanup failure") {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}

	var baseURL, notes string
	var modelCount int
	if err := a.db.QueryRow(`SELECT base_url,notes FROM providers WHERE id=?`, id).Scan(&baseURL, &notes); err != nil {
		t.Fatal(err)
	}
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM provider_api_key_models WHERE provider_key_id=? AND model='stable-model'`, keyID).Scan(&modelCount); err != nil {
		t.Fatal(err)
	}
	if baseURL != "http://original.test" || notes != "" || modelCount != 1 {
		t.Fatalf("base URL=%q notes=%q model count=%d", baseURL, notes, modelCount)
	}
}

func TestProviderHealthCheckToggle(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id := insertTestProvider(t, a, "health-toggle", "openai_compatible", "http://health-toggle.test", "secret", 1, 100, "normalized", "any", 0, 3, 30)
	if rec := patchProviderForTest(t, a, id, `{"health_check_enabled":false}`); rec.Code != http.StatusOK {
		t.Fatalf("disable status=%d body=%s", rec.Code, rec.Body.String())
	}
	var enabled int
	var status, message string
	if err := a.db.QueryRow(`SELECT health_check_enabled,health_check_status,health_check_error FROM providers WHERE id=?`, id).Scan(&enabled, &status, &message); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || status != "disabled" || message == "" {
		t.Fatalf("disabled state enabled=%d status=%q message=%q", enabled, status, message)
	}
	if rec := patchProviderForTest(t, a, id, `{"health_check_enabled":true}`); rec.Code != http.StatusOK {
		t.Fatalf("enable status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err := a.db.QueryRow(`SELECT health_check_enabled,health_check_status,health_check_error FROM providers WHERE id=?`, id).Scan(&enabled, &status, &message); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || status != "pending" || message != "" {
		t.Fatalf("enabled state enabled=%d status=%q message=%q", enabled, status, message)
	}
}
