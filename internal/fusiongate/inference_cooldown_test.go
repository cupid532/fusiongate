package fusiongate

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInferenceCooldownRejectionAndFallback(t *testing.T) {
	for _, mode := range []string{"circuit_open", "provider_saturated", "fallback"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			a, key, done := bridgeFixture(t, "openai_compatible", func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"id":"test","model":"upstream-model","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
			})
			defer done()
			var id int64
			var base string
			if err := a.db.QueryRow(`SELECT id,base_url FROM providers WHERE name='bridge'`).Scan(&id, &base); err != nil {
				t.Fatal(err)
			}
			if _, err := a.db.Exec(`UPDATE providers SET max_concurrency=1 WHERE id=?`, id); err != nil {
				t.Fatal(err)
			}
			second := insertTestProvider(t, a, "next", "openai_compatible", base, "dummy", 2, 1, "normalized", "any", 1, 5, 30)
			insertTestRoute(t, a, second, "public-model", "upstream-model", "chat,stream", 0)
			a.routeMu.Lock()
			for i, pid := range []int64{id, second} {
				state := a.stateForLocked(Provider{ID: pid})
				if mode == "provider_saturated" {
					state.Inflight = 1
				} else if mode != "fallback" || i == 0 {
					state.CircuitOpenUntil = time.Now().Add([]time.Duration{90 * time.Second, 23500 * time.Millisecond}[i])
				}
			}
			a.routeMu.Unlock()
			rec := bridgeRequest(t, a, key, "/v1/chat/completions", `{"model":"public-model","messages":[{"role":"user","content":"private-text"}]}`)
			a.flushLedgerWrites()
			var rows, attempts, cost, tokens, status int
			var exclusions, gwID string
			if err := a.db.QueryRow(`SELECT count(*),sum(attempt),sum(cost_micros),sum(input_tokens+output_tokens),status_code,candidate_exclusions,gateway_request_id FROM request_ledger`).Scan(&rows, &attempts, &cost, &tokens, &status, &exclusions, &gwID); err != nil {
				t.Fatal(err)
			}
			if rows != 1 || status != rec.Code {
				t.Fatalf("rows=%d ledger=%d status=%d", rows, status, rec.Code)
			}
			retry := rec.Header().Get("Retry-After")
			if mode == "fallback" {
				if status != 200 || calls.Load() != 1 || retry != "" || attempts != 1 {
					t.Fatalf("fallback: %d %d %q %d", status, calls.Load(), retry, attempts)
				}
				return
			}
			if status != 503 || gwID == "" || rec.Header().Get("X-FusionGate-Request-ID") != gwID || calls.Load() != 0 || attempts != 0 || cost != 0 || tokens != 0 || !strings.Contains(exclusions, mode) || strings.Contains(exclusions, "private-text") {
				t.Fatalf("unexpected rejection: status=%d attempts=%d exclusions=%s", status, attempts, exclusions)
			}
			if mode == "provider_saturated" {
				if retry != "" {
					t.Errorf("no known expiry: %s", retry)
				}
			} else if n, err := strconv.Atoi(retry); err != nil || n < 23 || n > 24 {
				t.Errorf("earliest deadline rounded up: got %q", retry)
			}
		})
	}
}
