package httpapi

import (
	"net/http"

	"retaincore/internal/domain"
)

type createExceptionRequest struct {
	DatasetID         string `json:"dataset_id"`
	PolicyID          string `json:"policy_id"`
	RetentionDuration string `json:"retention_duration"`
	Reason            string `json:"reason"`
}

func (a *api) createException(w http.ResponseWriter, r *http.Request) {
	var req createExceptionRequest
	if !readJSON(w, r, &req) {
		return
	}
	duration, err := domain.ParseRetentionDuration(req.RetentionDuration)
	if err != nil {
		writeError(w, err)
		return
	}
	exception, err := a.svc.Exceptions.Create(r.Context(), req.DatasetID, req.PolicyID, duration, req.Reason)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, exception)
}

func (a *api) listExceptions(w http.ResponseWriter, r *http.Request) {
	exceptions, err := a.svc.Exceptions.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, exceptions)
}

func (a *api) approveException(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Exceptions.Approve(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (a *api) rejectException(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Exceptions.Reject(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

func (a *api) revokeException(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Exceptions.Revoke(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
