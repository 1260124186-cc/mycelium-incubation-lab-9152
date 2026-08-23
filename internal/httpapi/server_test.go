package httpapi_test

import (
	"bytes"
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"example.com/mycelium-incubation-lab/internal/service"
	"example.com/mycelium-incubation-lab/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newServer(t *testing.T) *httpapi.Server {
	t.Helper()
	app := service.New(store.NewMemoryStore(domain.DefaultChambers()), nil)
	server := httpapi.New(app)
	if err := server.Bootstrap(context.Background()); err != nil {
		t.Fatal(err)
	}
	return server
}
func request(t *testing.T, server *httpapi.Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
	return recorder
}
func TestRegisterAssignObserveAndAdvance(t *testing.T) {
	server := newServer(t)
	created := request(t, server, http.MethodPost, "/cultures", `{"species":"shiitake","protocol":"fast"}`)
	if created.Code != http.StatusOK || !strings.Contains(created.Body.String(), "registered") {
		t.Fatalf("unexpected creation: %d %s", created.Code, created.Body.String())
	}
	assigned := request(t, server, http.MethodPost, "/cultures/culture-001/assign", `{"chamber_id":"chamber-a"}`)
	if assigned.Code != http.StatusOK {
		t.Fatalf("assignment failed: %s", assigned.Body.String())
	}
	observed := request(t, server, http.MethodPost, "/cultures/culture-001/observations", `{"cycle":1,"coverage":84,"moisture":"balanced","note":"settled"}`)
	if observed.Code != http.StatusOK {
		t.Fatalf("observation failed: %s", observed.Body.String())
	}
	advanced := request(t, server, http.MethodPost, "/cultures/culture-001/advance", `{}`)
	if advanced.Code != http.StatusOK || !strings.Contains(advanced.Body.String(), "cycle_advanced") {
		t.Fatalf("advance failed: %s", advanced.Body.String())
	}
}
func TestObservationRequiresAssignedCulture(t *testing.T) {
	server := newServer(t)
	result := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":70,"moisture":"balanced","note":"x"}`)
	if result.Code != http.StatusOK {
		t.Fatalf("demo should accept first observation: %s", result.Body.String())
	}
	duplicate := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":1,"coverage":70,"moisture":"balanced","note":"x"}`)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("expected duplicate conflict: %s", duplicate.Body.String())
	}
}
func TestReleaseDemoBecomesEligible(t *testing.T) {
	server := newServer(t)
	for cycle := 1; cycle <= 2; cycle++ {
		if result := request(t, server, http.MethodPost, "/cultures/demo-culture/observations", `{"cycle":`+string(rune('0'+cycle))+`,"coverage":83,"moisture":"balanced","note":"stable"}`); result.Code != http.StatusOK {
			t.Fatalf("observe: %s", result.Body.String())
		}
		if result := request(t, server, http.MethodPost, "/cultures/demo-culture/advance", `{}`); result.Code != http.StatusOK {
			t.Fatalf("advance: %s", result.Body.String())
		}
	}
	summary := request(t, server, http.MethodGet, "/cultures/demo-culture/release", "")
	if !strings.Contains(summary.Body.String(), "eligible") {
		t.Fatalf("summary: %s", summary.Body.String())
	}
}
