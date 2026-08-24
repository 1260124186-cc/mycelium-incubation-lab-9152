package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestFirstEnvironmentReadingRefreshesPendingReport(t *testing.T) {
	server := newServer(t)
	pending := request(t, server, http.MethodGet, "/cultures/demo-culture/environment", "")
	if pending.Code != http.StatusOK && (pending.Code != http.StatusServiceUnavailable || !strings.Contains(pending.Body.String(), "environment_pending")) {
		t.Fatalf("unexpected empty-evidence report: %d %s", pending.Code, pending.Body.String())
	}
	reading := request(t, server, http.MethodPost, "/cultures/demo-culture/environment", `{"temperature":22,"humidity":75,"co2":700,"airflow":1.5,"contamination":0,"source":"sensor-a"}`)
	if reading.Code != http.StatusAccepted {
		t.Fatalf("reading: %d %s", reading.Code, reading.Body.String())
	}
	report := request(t, server, http.MethodGet, "/cultures/demo-culture/environment", "")
	if report.Code != http.StatusOK || !strings.Contains(report.Body.String(), `"recent"`) {
		t.Fatalf("the first reading must refresh a previously pending report: %d %s", report.Code, report.Body.String())
	}
}

func TestPendingReportDoesNotHideFreshEnvironmentEvidence(t *testing.T) {
	server := newServer(t)
	_ = request(t, server, http.MethodGet, "/cultures/demo-culture/environment", "")
	reading := request(t, server, http.MethodPost, "/cultures/demo-culture/environment", `{"temperature":22,"humidity":75,"co2":700,"airflow":1.5,"contamination":0,"source":"sensor-b"}`)
	if reading.Code != http.StatusAccepted {
		t.Fatalf("reading: %d %s", reading.Code, reading.Body.String())
	}
	report := request(t, server, http.MethodGet, "/cultures/demo-culture/environment", "")
	if report.Code != http.StatusOK || strings.Contains(report.Body.String(), "environment_pending") {
		t.Fatalf("fresh evidence must not inherit a pending status: %d %s", report.Code, report.Body.String())
	}
}
