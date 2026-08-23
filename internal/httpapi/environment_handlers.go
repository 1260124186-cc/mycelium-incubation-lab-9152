package httpapi

import (
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/service"
	"net/http"
)

func (s *Server) environment(writer http.ResponseWriter, request *http.Request, id string) {
	switch request.Method {
	case http.MethodGet:
		report, err := s.service.EnvironmentReport(request.Context(), id)
		if err != nil {
			writeError(writer, err)
			return
		}
		writeSuccess(writer, "environment_report", report)
	case http.MethodPost:
		var input service.EnvironmentInput
		if err := decodeJSON(request, &input); err != nil {
			writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: "environmental reading must be JSON"})
			return
		}
		assessment, err := s.service.RecordEnvironment(request.Context(), id, input)
		if err != nil {
			writeError(writer, err)
			return
		}
		code := http.StatusOK
		if !assessment.Safe && input.Contamination == 0 {
			code = http.StatusAccepted
		}
		writeJSON(writer, code, response{Status: "environment_recorded", Data: assessment})
	default:
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "environment endpoint accepts GET or POST"})
	}
}

func (s *Server) environmentGate(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "use GET to inspect the advance gate"})
		return
	}
	allowed, reason, err := s.service.EnvironmentAllowsAdvance(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	status := "blocked"
	if allowed {
		status = "environment_ready"
	}
	writeSuccess(writer, status, map[string]any{"allowed": allowed, "reason": reason, "culture_id": id})
}

func (s *Server) actionPlan(writer http.ResponseWriter, request *http.Request, id string) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed", Error: "action plans are read-only"})
		return
	}
	report, err := s.service.EnvironmentReport(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	attention, err := s.service.EnvironmentAttention(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	actionsByPriority := domain.GroupActions(report.Plan.Actions)
	delete(actionsByPriority, domain.PriorityHold)
	payload := map[string]any{"culture_id": id, "plan": report.Plan, "forecast": report.Forecast, "window": report.Window, "attention": attention, "actions_by_priority": actionsByPriority, "keywords": domain.ActionKeywords(report.Plan)}
	writeSuccess(writer, "action_plan", payload)
}
