package httpapi_test

import (
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"net/http"
	"strings"
	"testing"
)

func recordContamination(t *testing.T, server *httpapi.Server) {
	t.Helper()
	created := request(t, server, http.MethodPost, "/cultures", `{"species":"shiitake","protocol":"fast"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
}

func TestUnsafeContaminationIsMarkedForReview(t *testing.T) {
	server := newServer(t)
	recordContamination(t, server)
	recorded := request(t, server, http.MethodPost, "/cultures/culture-001/environment", `{"captured_at":"2026-08-23T11:00:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sterile-sensor"}`)
	if recorded.Code != http.StatusAccepted || !strings.Contains(recorded.Body.String(), `"safe":false`) || !strings.Contains(recorded.Body.String(), "contamination exceeds the protocol limit") {
		t.Fatalf("unsafe contamination must be accepted for review: %d %s", recorded.Code, recorded.Body.String())
	}
}

func TestUnsafeContaminationRemainsVisibleInReport(t *testing.T) {
	server := newServer(t)
	recordContamination(t, server)
	request(t, server, http.MethodPost, "/cultures/culture-001/environment", `{"captured_at":"2026-08-23T11:00:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sterile-sensor"}`)
	report := request(t, server, http.MethodGet, "/cultures/culture-001/environment", "")
	if report.Code != http.StatusOK || !strings.Contains(report.Body.String(), `"safe":false`) || !strings.Contains(report.Body.String(), "contamination exceeds the protocol limit") {
		t.Fatalf("report lost contamination safety signal: %d %s", report.Code, report.Body.String())
	}
}

func TestUnsafeContaminationCreatesHoldIsolationPlan(t *testing.T) {
	server := newServer(t)
	recordContamination(t, server)
	request(t, server, http.MethodPost, "/cultures/culture-001/environment", `{"captured_at":"2026-08-23T11:00:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sterile-sensor"}`)
	plan := request(t, server, http.MethodGet, "/cultures/culture-001/action-plan", "")
	if plan.Code != http.StatusOK || !strings.Contains(plan.Body.String(), "hold recommended until unsafe environmental signals are corrected") || !strings.Contains(plan.Body.String(), `"priority":"hold"`) || !strings.Contains(plan.Body.String(), "isolate the culture") {
		t.Fatalf("unsafe contamination needs hold/isolation plan: %d %s", plan.Code, plan.Body.String())
	}
}

func TestHoldActionsRemainGroupedForContamination(t *testing.T) {
	server := newServer(t)
	recordContamination(t, server)
	request(t, server, http.MethodPost, "/cultures/culture-001/environment", `{"captured_at":"2026-08-23T11:00:00Z","temperature":23,"humidity":82,"co2":800,"airflow":0.2,"contamination":3,"source":"sterile-sensor"}`)
	plan := request(t, server, http.MethodGet, "/cultures/culture-001/action-plan", "")
	if plan.Code != http.StatusOK || !strings.Contains(plan.Body.String(), `"hold":`) {
		t.Fatalf("hold actions must remain grouped: %d %s", plan.Code, plan.Body.String())
	}
}
