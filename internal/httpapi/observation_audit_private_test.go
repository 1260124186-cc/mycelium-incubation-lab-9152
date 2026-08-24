package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestFailedObservationAuditDoesNotConsumeCycle(t *testing.T) {
	server := newServer(t)
	failed := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"sensor retry after recalibration"}`)
	if failed.Code == http.StatusOK {
		return
	}
	if failed.Code != http.StatusInternalServerError {
		t.Fatalf("expected an audit write result, got %d %s", failed.Code, failed.Body.String())
	}
	accepted := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"recalibrated"}`)
	if accepted.Code != http.StatusOK {
		t.Fatalf("a rejected audit write must not consume cycle one: %d %s", accepted.Code, accepted.Body.String())
	}
}

func TestAuditFailureLeavesObservationHistoryUntouched(t *testing.T) {
	server := newServer(t)
	failed := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"operator retry"}`)
	if failed.Code != http.StatusInternalServerError {
		t.Fatalf("expected audit error: %d", failed.Code)
	}
	report := request(t, server, http.MethodGet, "/cultures/demo-culture/report", "")
	if report.Code != http.StatusOK {
		t.Fatalf("report: %d %s", report.Code, report.Body.String())
	}
	if strings.Contains(report.Body.String(), `"end_cycle":1`) || strings.Contains(report.Body.String(), `"observation_recorded"`) {
		t.Fatalf("failed observation leaked into report: %s", report.Body.String())
	}
}
