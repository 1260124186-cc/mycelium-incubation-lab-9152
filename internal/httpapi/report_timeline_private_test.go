package httpapi_test

import (
	"encoding/json"
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"net/http"
	"testing"
)

type eventItem struct {
	Type string `json:"type"`
}

type eventsPayload struct {
	Data struct {
		Items []eventItem `json:"items"`
	} `json:"data"`
}

func progressReportCulture(t *testing.T, server *httpapi.Server) {
	t.Helper()
	steps := []struct{ path, body string }{
		{"/cultures/demo-culture/observations", `{"cycle":1,"coverage":78,"moisture":"balanced","note":"first stable reading"}`},
		{"/cultures/demo-culture/advance", `{}`},
		{"/cultures/demo-culture/observations", `{"cycle":2,"coverage":80,"moisture":"balanced","note":"second stable reading"}`},
		{"/cultures/demo-culture/advance", `{}`},
	}
	for _, step := range steps {
		response := request(t, server, http.MethodPost, step.path, step.body)
		if response.Code != http.StatusOK {
			t.Fatalf("progress %s: %d %s", step.path, response.Code, response.Body.String())
		}
	}
}

func eventTypes(t *testing.T, server *httpapi.Server) []eventItem {
	t.Helper()
	response := request(t, server, http.MethodGet, "/cultures/demo-culture/events", "")
	if response.Code != http.StatusOK {
		t.Fatalf("events request: %d %s", response.Code, response.Body.String())
	}
	var payload eventsPayload
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Data.Items
}

func requireSameHistory(t *testing.T, before, after []eventItem) {
	t.Helper()
	if len(before) < 2 || len(before) != len(after) {
		t.Fatalf("event history changed size: before=%#v after=%#v", before, after)
	}
	for index := range before {
		if before[index].Type != after[index].Type {
			t.Fatalf("read-only report must not reorder audit history: before=%#v after=%#v", before, after)
		}
	}
}

func TestViewingCultureReportDoesNotReorderEventHistory(t *testing.T) {
	server := newServer(t)
	progressReportCulture(t, server)
	before := eventTypes(t, server)

	report := request(t, server, http.MethodGet, "/cultures/demo-culture/report", "")
	if report.Code != http.StatusOK {
		t.Fatalf("culture report: %d %s", report.Code, report.Body.String())
	}
	requireSameHistory(t, before, eventTypes(t, server))
}

func TestRepeatedReportViewsLeaveAuditHistoryStable(t *testing.T) {
	server := newServer(t)
	progressReportCulture(t, server)
	before := eventTypes(t, server)
	for attempt := 0; attempt < 2; attempt++ {
		report := request(t, server, http.MethodGet, "/cultures/demo-culture/report", "")
		if report.Code != http.StatusOK {
			t.Fatalf("report %d: %d %s", attempt, report.Code, report.Body.String())
		}
	}
	requireSameHistory(t, before, eventTypes(t, server))
}
