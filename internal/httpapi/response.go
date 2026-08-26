package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"retaincore/internal/domain"
)

type envelope struct {
	Data  any       `json:"data,omitempty"`
	Error *apiError `json:"error,omitempty"`
}

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data})
}

func writeError(w http.ResponseWriter, err error) {
	status, code, fields := mapError(err)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Error: &apiError{Code: code, Message: err.Error(), Fields: fields}})
}

// mapError 将领域错误映射为 HTTP 状态码与错误码，避免泄露内部细节。
func mapError(err error) (int, string, map[string]string) {
	var validation *domain.ValidationError
	var notFound *domain.NotFoundError
	var conflict *domain.ConflictError
	var transition *domain.InvalidTransitionError

	switch {
	case errors.As(err, &validation):
		fields := map[string]string{}
		if validation.Field != "" {
			fields[validation.Field] = validation.Message
		}
		return http.StatusBadRequest, "validation_error", fields
	case errors.As(err, &notFound):
		return http.StatusNotFound, "not_found", nil
	case errors.As(err, &conflict):
		return http.StatusConflict, "conflict", nil
	case errors.As(err, &transition):
		return http.StatusConflict, "invalid_transition", nil
	default:
		return http.StatusInternalServerError, "internal_error", nil
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, domain.NewValidationError("", "请求体必须是合法的 JSON"))
		return false
	}
	return true
}
