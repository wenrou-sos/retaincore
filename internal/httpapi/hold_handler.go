package httpapi

import (
	"net/http"

	"retaincore/internal/domain"
)

type createHoldRequest struct {
	Name       string   `json:"name"`
	Reason     string   `json:"reason"`
	DatasetIDs []string `json:"dataset_ids"`
	ExpiresAt  string   `json:"expires_at"`
}

func (a *api) createHold(w http.ResponseWriter, r *http.Request) {
	var req createHoldRequest
	if !readJSON(w, r, &req) {
		return
	}
	expiresAt, err := parseOptionalTime(req.ExpiresAt)
	if err != nil {
		writeError(w, domain.NewValidationError("expires_at", "过期时间必须是 RFC3339 格式"))
		return
	}
	hold, err := a.svc.Holds.Create(r.Context(), req.Name, req.Reason, req.DatasetIDs, expiresAt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, hold)
}

func (a *api) listHolds(w http.ResponseWriter, r *http.Request) {
	holds, err := a.svc.Holds.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, holds)
}

func (a *api) releaseHold(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Holds.Release(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "released"})
}
