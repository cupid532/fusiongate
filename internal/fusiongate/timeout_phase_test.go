package fusiongate

import (
	"encoding/json"
	"net/http/httptrace"
	"testing"
	"time"
)

func TestNonStreamingTimeoutPhase(t *testing.T) {
	d := &attemptDiagnostics{start: time.Now()}
	tr := d.trace()
	d.timedOut("upstream_total_timeout")
	check := func(reason string, success bool, termination, phase string) {
		t.Helper()
		var data map[string]any
		if err := json.Unmarshal([]byte(d.encoded(reason, success)), &data); err != nil {
			t.Fatal(err)
		}
		got, _ := data["timeout_phase"].(string)
		if got != phase || data["termination_reason"] != termination {
			t.Fatalf("got %v want %s/%s", data, termination, phase)
		}
	}
	timeout := func(phase string) { t.Helper(); check("upstream_timeout", false, "upstream_total_timeout", phase) }
	timeout("preparing")
	tr.GetConn("example.invalid")
	timeout("connecting")
	tr.GotConn(httptrace.GotConnInfo{Reused: true})
	timeout("sending_request")
	tr.WroteRequest(httptrace.WroteRequestInfo{})
	timeout("awaiting_response")
	tr.GotFirstResponseByte()
	timeout("response_body")
	check("downstream_canceled", false, "downstream_canceled", "")
	check("", true, "completed", "")
	for _, kind := range []string{"upstream_start_timeout", "upstream_idle_timeout", "failover_attempt_timeout"} {
		d.timedOut(kind)
		check("upstream_timeout", false, kind, "")
	}
}
