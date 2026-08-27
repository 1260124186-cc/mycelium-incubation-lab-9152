package httpapi

import (
	"example.com/mycelium-incubation-lab/internal/service"
	"net/http"
	"strconv"
)

func (s *Server) assign(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	var input service.AssignInput
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: "invalid JSON"})
		return
	}
	culture, err := s.service.AssignCulture(request.Context(), id, input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "assigned", culture)
}

func (s *Server) observe(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	var input service.ObserveInput
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: "invalid JSON"})
		return
	}
	culture, err := s.service.RecordObservation(request.Context(), id, input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "observation_recorded", culture)
}

func (s *Server) advance(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "advance requires POST"})
		return
	}
	before, err := s.service.CultureReport(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	culture, err := s.service.AdvanceCycle(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	payload := map[string]any{"culture": culture, "from_cycle": before.Culture.CurrentCycle, "to_cycle": culture.CurrentCycle, "readiness_before": before.Readiness.Complete}
	writeSuccess(writer, "cycle_advanced", payload)
}

func (s *Server) release(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "release summaries are read-only"})
		return
	}
	eligible, reason, err := s.service.ReleaseDecision(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	summary, err := s.service.ReleaseSummary(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "release", map[string]any{"summary": summary, "eligible": eligible, "decision_reason": reason})
}

func (s *Server) events(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "events require GET"})
		return
	}
	events, err := s.service.CultureEvents(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	limit, parseErr := strconv.Atoi(request.URL.Query().Get("limit"))
	if parseErr != nil || limit < 0 {
		limit = 0
	}
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	writeSuccess(writer, "events", map[string]any{"culture_id": id, "count": len(events), "items": events})
}
