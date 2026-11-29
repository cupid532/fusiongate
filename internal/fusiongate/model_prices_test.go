package fusiongate

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestModelPriceFamily(t *testing.T) {
	for model, want := range map[string]string{
		"deepseek-chat": "DeepSeek", "cline-pass/DeepSeek-v4-flash": "DeepSeek", "deepseek-ai/R1": "DeepSeek",
		"qwen3.5-plus": "Qwen", "openai/gpt-5": "OpenAI", "claude-sonnet-4": "Claude",
		"Acme/vision-large": "Acme", "Nova-v2": "Nova",
	} {
		if got := modelPriceFamily(model); got != want {
			t.Errorf("modelPriceFamily(%q) = %q, want %q", model, got, want)
		}
	}
}

func TestModelPricesGroupsEnabledRoutesAndLedger(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	enabled := insertTestProvider(t, a, "priced", "openai_compatible", "https://example.invalid/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	stopped := insertTestProvider(t, a, "stopped", "openai_compatible", "https://stopped.example/v1", "secret", 100, 100, "normalized", "any", 0, 3, 30)
	if _, err := a.db.Exec(`UPDATE providers SET enabled=0 WHERE id=?`, stopped); err != nil {
		t.Fatal(err)
	}
	stamp := now()
	insert := `INSERT INTO model_routes(public_name,provider_id,upstream_model,enabled,input_price_micros,cached_price_micros,output_price_micros,long_context_threshold,long_input_price_micros,long_cached_price_micros,long_output_price_micros,pricing_source,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
	if _, err := a.db.Exec(insert, "gpt-5", enabled, "gpt-5", 1, 2_500_000, 250_000, 10_000_000, 200_000, 5_000_000, 500_000, 20_000_000, "https://developers.openai.com/api/docs/pricing.md", stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(insert, "claude-sonnet", enabled, "claude-sonnet", 1, 0, 0, 0, 0, 0, 0, 0, "", stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(insert, "hidden", stopped, "hidden", 1, 9_000_000, 0, 9_000_000, 0, 0, 0, 0, "", stamp, stamp); err != nil {
		t.Fatal(err)
	}
	created := time.Now().UTC().Format(time.RFC3339Nano)
	ledger := `INSERT INTO request_ledger(request_id,created_at,completed_at,public_model,upstream_model,protocol,success,first_byte_ms,input_tokens,cached_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?,?,?,?)`
	if _, err := a.db.Exec(ledger, "ok", created, created, "GPT-5", "gpt-5", "test", 1, 800, 1000, 200, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(ledger, "slow", created, created, "gpt-5", "gpt-5", "test", 0, 1200, 0, 0, 0); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	a.modelPrices(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/model-prices", nil), adminCtx{})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Groups []modelPriceGroup `json:"groups"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Groups) != 2 {
		t.Fatalf("groups=%d, want OpenAI and Claude only; body=%s", len(response.Groups), recorder.Body.String())
	}
	var gpt *modelPriceModel
	for _, group := range response.Groups {
		for i := range group.Models {
			if group.Models[i].ID == "gpt-5" {
				gpt = &group.Models[i]
			}
			if group.Models[i].ID == "hidden" {
				t.Fatal("stopped provider route was listed")
			}
		}
	}
	if gpt == nil {
		t.Fatal("gpt-5 missing")
	}
	if !gpt.Priced || gpt.Standard.InputMicros != 2_500_000 || gpt.LongContext == nil || gpt.LongContext.OutputMicros != 20_000_000 || gpt.ContextThreshold != 200_000 {
		t.Fatalf("price = %#v", gpt)
	}
	if gpt.Requests24h != 2 || gpt.SuccessRate == nil || *gpt.SuccessRate != 50 || gpt.TodayInputTokens != 1000 || gpt.TtfbP50MS == nil || *gpt.TtfbP50MS != 800 {
		t.Fatalf("stats = requests %d success %v today %d ttfb %v", gpt.Requests24h, gpt.SuccessRate, gpt.TodayInputTokens, gpt.TtfbP50MS)
	}
	if len(gpt.Hours) != 24 {
		t.Fatalf("hours=%d", len(gpt.Hours))
	}
}
