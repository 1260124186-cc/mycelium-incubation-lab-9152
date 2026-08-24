package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestPendingHandoffDoesNotBlockLaterRelease(t *testing.T) {
	server := newServer(t)
	pending := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if pending.Code == http.StatusOK {
		return
	}
	if pending.Code != http.StatusServiceUnavailable || !strings.Contains(pending.Body.String(), "handoff_pending") {
		t.Fatalf("expected the initial handoff to wait for evidence: %d %s", pending.Code, pending.Body.String())
	}
	observed := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"first stable reading"}`)
	if observed.Code != http.StatusOK {
		t.Fatalf("observation: %d %s", observed.Code, observed.Body.String())
	}
	release := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if release.Code != http.StatusOK || !strings.Contains(release.Body.String(), `"summary"`) {
		t.Fatalf("a previous pending handoff must not keep the release unavailable: %d %s", release.Code, release.Body.String())
	}
}

func TestRepeatedPendingHandoffsRemainAvailable(t *testing.T) {
	server := newServer(t)
	for attempt := 0; attempt < 2; attempt++ {
		result := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
		if result.Code != http.StatusServiceUnavailable {
			t.Fatalf("pending handoff %d: %d %s", attempt, result.Code, result.Body.String())
		}
	}
}
