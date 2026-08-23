package httpapi

import (
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/service"
	"net/http"
	"strings"
)

func (s *Server) reports(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "reports are read-only"})
		return
	}
	report, err := s.service.LabReport(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	payload := map[string]any{"report": report, "has_pending_advances": len(report.PendingAdvances) > 0, "culture_count": len(report.CultureIDs)}
	writeSuccess(writer, "lab_report", payload)
}

func (s *Server) cultureReport(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "culture reports require GET"})
		return
	}
	report, err := s.service.CultureReport(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	payload := map[string]any{"culture_id": id, "report": report, "event_count": report.Events.Total, "release_path": "/cultures/" + id + "/release"}
	writeSuccess(writer, "culture_report", payload)
}

func (s *Server) move(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	var input service.AssignInput
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: "invalid JSON"})
		return
	}
	culture, err := s.service.MoveIfNeeded(request.Context(), id, input.ChamberID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "moved", culture)
}

func (s *Server) scheduledAdvance(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "scheduler trigger requires POST"})
		return
	}
	queued := s.service.SchedulerPending(id)
	culture, err := s.service.ScheduleAndFlush(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "scheduled_advance_completed", map[string]any{"culture": culture, "was_already_queued": queued, "queue_drained": true})
}

func (s *Server) validate(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	if err := s.service.ValidateAll(request.Context()); err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "valid", map[string]bool{"valid": true})
}

func (s *Server) chamberLoad(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	id := request.URL.Query().Get("chamber_id")
	count, err := s.service.ChamberLoad(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "chamber_load", map[string]any{"chamber_id": id, "active_cultures": count})
}

func (s *Server) registered(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "registered cultures require GET"})
		return
	}
	cultures, err := s.service.RegisteredCultures(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	protocol := strings.TrimSpace(request.URL.Query().Get("protocol"))
	if protocol != "" {
		filtered := make([]domain.Culture, 0, len(cultures))
		for _, culture := range cultures {
			if culture.Protocol.Name == protocol {
				filtered = append(filtered, culture)
			}
		}
		cultures = filtered
	}
	writeSuccess(writer, "registered_cultures", map[string]any{"protocol": protocol, "count": len(cultures), "cultures": cultures})
}
