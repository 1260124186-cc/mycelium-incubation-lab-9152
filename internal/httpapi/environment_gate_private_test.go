package httpapi_test

import (
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"net/http"
	"strings"
	"testing"
)

func recordTargetDeviation(t *testing.T, server *httpapi.Server) {
	t.Helper()
	created := request(t, server, http.MethodPost, "/cultures", `{"species":"shiitake","protocol":"fast"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	assigned := request(t, server, http.MethodPost, "/cultures/culture-001/assign", `{"chamber_id":"chamber-a"}`)
	if assigned.Code != http.StatusOK {
		t.Fatalf("assign: %d %s", assigned.Code, assigned.Body.String())
	}
	for _, body := range []string{
		`{"captured_at":"2026-08-23T10:00:00Z","temperature":27,"humidity":82,"co2":800,"airflow":0.2,"contamination":0,"source":"sensor-a"}`,
		`{"captured_at":"2026-08-23T10:05:00Z","temperature":27,"humidity":82,"co2":800,"airflow":0.2,"contamination":0,"source":"sensor-b"}`,
	} {
		recorded := request(t, server, http.MethodPost, "/cultures/culture-001/environment", body)
		if recorded.Code != http.StatusOK {
			t.Fatalf("record: %d %s", recorded.Code, recorded.Body.String())
		}
	}
}

func TestTargetDeviationIsReportedAsUnstable(t *testing.T) {
	server := newServer(t)
	recordTargetDeviation(t, server)
	report := request(t, server, http.MethodGet, "/cultures/culture-001/environment", "")
	if report.Code != http.StatusOK || !strings.Contains(report.Body.String(), `"stable":false`) {
		t.Fatalf("safe-but-out-of-target report must be unstable: %d %s", report.Code, report.Body.String())
	}
}

func TestTargetDeviationCreatesAdjustmentPlan(t *testing.T) {
	server := newServer(t)
	recordTargetDeviation(t, server)
	plan := request(t, server, http.MethodGet, "/cultures/culture-001/action-plan", "")
	if plan.Code != http.StatusOK || !strings.Contains(plan.Body.String(), "record the listed adjustments before the next scheduled advance") || !strings.Contains(plan.Body.String(), `"priority":"adjust"`) {
		t.Fatalf("plan must request adjustment: %d %s", plan.Code, plan.Body.String())
	}
}

func TestTargetDeviationBlocksEnvironmentalAdvance(t *testing.T) {
	server := newServer(t)
	recordTargetDeviation(t, server)
	gate := request(t, server, http.MethodGet, "/cultures/culture-001/environment-gate", "")
	if gate.Code != http.StatusOK || !strings.Contains(gate.Body.String(), `"status":"blocked"`) || !strings.Contains(gate.Body.String(), `"allowed":false`) || !strings.Contains(gate.Body.String(), "recent environmental readings are not stable") {
		t.Fatalf("target deviation must block gate: %d %s", gate.Code, gate.Body.String())
	}
}

func TestUnsafeEnvironmentalGateUsesBlockedStatus(t *testing.T) {
	server := newServer(t)
	created := request(t, server, http.MethodPost, "/cultures", `{"species":"shiitake","protocol":"fast"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	for _, body := range []string{
		`{"captured_at":"2026-08-23T10:00:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sensor-a"}`,
		`{"captured_at":"2026-08-23T10:05:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sensor-b"}`,
	} {
		recorded := request(t, server, http.MethodPost, "/cultures/culture-001/environment", body)
		if recorded.Code != http.StatusAccepted {
			t.Fatalf("record: %d %s", recorded.Code, recorded.Body.String())
		}
	}
	gate := request(t, server, http.MethodGet, "/cultures/culture-001/environment-gate", "")
	if gate.Code != http.StatusOK || !strings.Contains(gate.Body.String(), `"status":"blocked"`) || !strings.Contains(gate.Body.String(), `"allowed":false`) {
		t.Fatalf("unsafe gate must be blocked: %d %s", gate.Code, gate.Body.String())
	}
}
