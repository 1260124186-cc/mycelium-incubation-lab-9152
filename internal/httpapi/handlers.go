package httpapi

import (
	"example.com/mycelium-incubation-lab/internal/service"
	"net/http"
)

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	if !methodAllowed(request.Method, http.MethodGet) {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	writeSuccess(writer, "ready", map[string]string{"service": "mycelium-incubation-lab"})
}
func (s *Server) cultures(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		items, err := s.service.ListCultures(request.Context())
		if err != nil {
			writeError(writer, err)
			return
		}
		writeSuccess(writer, "cultures", items)
	case http.MethodPost:
		var input service.RegisterInput
		if err := decodeJSON(request, &input); err != nil {
			writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: "invalid JSON"})
			return
		}
		culture, err := s.service.RegisterCulture(request.Context(), input)
		if err != nil {
			writeError(writer, err)
			return
		}
		writeSuccess(writer, "registered", culture)
	default:
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
	}
}
func (s *Server) chambers(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(writer, http.StatusMethodNotAllowed, response{Status: "method_not_allowed"})
		return
	}
	items, err := s.service.ListChambers(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeSuccess(writer, "chambers", items)
}
func (s *Server) cultureRoute(writer http.ResponseWriter, request *http.Request) {
	parts := pathParts(request.URL.Path)
	if len(parts) < 3 {
		writeJSON(writer, http.StatusNotFound, response{Status: "not_found"})
		return
	}
	id := parts[1]
	action := parts[2]
	switch action {
	case "assign":
		s.assign(writer, request, id)
	case "observations":
		s.observe(writer, request, id)
	case "advance":
		s.advance(writer, request, id)
	case "release":
		s.release(writer, request, id)
	case "events":
		s.events(writer, request, id)
	case "report":
		s.cultureReport(writer, request, id)
	case "move":
		s.move(writer, request, id)
	case "schedule":
		s.scheduledAdvance(writer, request, id)
	case "environment":
		s.environment(writer, request, id)
	case "environment-gate":
		s.environmentGate(writer, request, id)
	case "action-plan":
		s.actionPlan(writer, request, id)
	default:
		writeJSON(writer, http.StatusNotFound, response{Status: "not_found"})
	}
}
