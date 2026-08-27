package httpapi_test

import (
	"encoding/json"
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"net/http"
	"testing"
)

func releaseEligible(t *testing.T, body string) bool {
	t.Helper()
	var envelope struct {
		Data struct {
			Eligible bool `json:"eligible"`
			Summary  struct {
				Eligible bool `json:"eligible"`
			} `json:"summary"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatalf("decode release response: %v: %s", err, body)
	}
	return envelope.Data.Eligible && envelope.Data.Summary.Eligible
}

func progressFastCulture(t *testing.T, server *httpapi.Server) {
	t.Helper()
	steps := []struct{ path, body string }{
		{"/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"first stable reading"}`},
		{"/cultures/demo-culture/advance", ``},
		{"/cultures/demo-culture/observations", `{"cycle":2,"coverage":80,"moisture":"balanced","note":"second stable reading"}`},
		{"/cultures/demo-culture/advance", ``},
	}
	for _, step := range steps {
		response := request(t, server, http.MethodPost, step.path, step.body)
		if response.Code != http.StatusOK {
			t.Fatalf("progress %s: %d %s", step.path, response.Code, response.Body.String())
		}
	}
}

func TestEarlierReleaseReviewDoesNotOverrideReadySummary(t *testing.T) {
	server := newServer(t)
	initial := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if initial.Code != http.StatusOK || releaseEligible(t, initial.Body.String()) {
		t.Fatalf("expected an initial non-ready release summary: %d %s", initial.Code, initial.Body.String())
	}
	progressFastCulture(t, server)
	release := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if release.Code != http.StatusOK || !releaseEligible(t, release.Body.String()) {
		t.Fatalf("a ready culture must not retain an earlier blocked release summary: %d %s", release.Code, release.Body.String())
	}
}

func TestFreshReadyCultureReceivesEligibleSummary(t *testing.T) {
	server := newServer(t)
	progressFastCulture(t, server)
	release := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if release.Code != http.StatusOK || !releaseEligible(t, release.Body.String()) {
		t.Fatalf("ready culture should receive an eligible release summary: %d %s", release.Code, release.Body.String())
	}
}
