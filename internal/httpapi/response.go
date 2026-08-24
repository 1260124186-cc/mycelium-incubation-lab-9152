package httpapi

import (
	"encoding/json"
	"errors"
	"example.com/mycelium-incubation-lab/internal/domain"
	"net/http"
)

type response struct {
	Status string `json:"status"`
	Data   any    `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
}

func writeJSON(writer http.ResponseWriter, status int, value response) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	var notFound domain.NotFoundError
	switch {
	case domain.IsValidation(err):
		writeJSON(writer, http.StatusBadRequest, response{Status: "invalid", Error: err.Error()})
	case domain.IsConflict(err):
		writeJSON(writer, http.StatusConflict, response{Status: "conflict", Error: err.Error()})
	case errors.As(err, &notFound):
		writeJSON(writer, http.StatusNotFound, response{Status: "not_found", Error: err.Error()})
	case isHandoffPreparationError(err):
		writeJSON(writer, http.StatusServiceUnavailable, response{Status: "handoff_pending", Error: err.Error()})
	case isHandoffBusyError(err):
		writeJSON(writer, http.StatusServiceUnavailable, response{Status: "handoff_busy", Error: err.Error()})
	default:
		writeJSON(writer, http.StatusInternalServerError, response{Status: "error", Error: err.Error()})
	}
}

func writeSuccess(writer http.ResponseWriter, status string, data any) {
	writeJSON(writer, http.StatusOK, response{Status: status, Data: data})
}

func isHandoffPreparationError(err error) bool {
	var target domain.HandoffPreparationError
	return errors.As(err, &target)
}

func isHandoffBusyError(err error) bool {
	var target domain.HandoffBusyError
	return errors.As(err, &target)
}
