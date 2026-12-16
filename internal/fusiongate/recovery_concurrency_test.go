package fusiongate

import (
	"testing"
	"time"
)

func TestRecoveryLateCompletionCannotReleaseProbe(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	z := schedulerRoute(1, 1, "public-model", 0, 0)
	z.Provider.MaxConcurrency = 0
	take := func() (resolvedRoute, routeAvailability, bool) {
		return a.acquireInferenceRoute([]resolvedRoute{z}, nil, 1)
	}
	complete := func(z resolvedRoute, res attemptResult) {
		a.completeRouteWithWriter(z, res, time.Millisecond, func(string, ...any) {})
	}
	old, _, ok := take()
	if !ok {
		t.Fatal("first request denied")
	}
	late, _, ok := take()
	if !ok {
		t.Fatal("second request denied")
	}
	a.routeMu.Lock()
	state := a.stateForLocked(z.Provider)
	state.CircuitOpenUntil = time.Now().Add(-time.Second)
	a.routeMu.Unlock()
	probe, _, ok := take()
	if !ok {
		t.Fatal("expired circuit not probed")
	}
	complete(old, attemptResult{Reason: "downstream_canceled"})
	if _, av, ok := take(); ok || av.Reason != "half_open_probe_inflight" {
		t.Fatal("late cancellation released another request's probe")
	}
	complete(late, attemptResult{Status: 200})
	if _, av, ok := take(); ok || av.Reason != "half_open_probe_inflight" {
		t.Fatal("stale success bypassed probe")
	}
	complete(probe, attemptResult{Reason: "downstream_canceled"})
	next, _, ok := take()
	if !ok {
		t.Fatal("canceled probe did not release slot")
	}
	if _, _, ok := take(); ok {
		t.Fatal("parallel probes admitted")
	}
	complete(next, attemptResult{Status: 200})
	normal, _, ok := take()
	if !ok {
		t.Fatal("successful probe did not restore traffic")
	}
	complete(normal, attemptResult{Status: 200})
	if state.Inflight != 0 || state.HalfOpenProbe || !state.CircuitOpenUntil.IsZero() {
		t.Fatal("stale state after recovery")
	}
}
