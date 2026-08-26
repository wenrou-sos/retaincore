package httpapi

import (
	"net/http"

	"retaincore/internal/domain"
)

type createPolicyRequest struct {
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Description       string             `json:"description"`
	RetentionDuration string             `json:"retention_duration"`
	PurgeMethod       domain.PurgeMethod `json:"purge_method"`
	RequiresApproval  bool               `json:"requires_approval"`
	ReviewDays        int                `json:"review_days"`
}

func (a *api) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req createPolicyRequest
	if !readJSON(w, r, &req) {
		return
	}
	duration, err := domain.ParseRetentionDuration(req.RetentionDuration)
	if err != nil {
		writeError(w, err)
		return
	}
	policy, err := a.svc.Policies.Create(r.Context(), req.ID, req.Name, req.Description, duration, req.PurgeMethod, req.RequiresApproval, req.ReviewDays)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, policy)
}

func (a *api) getPolicy(w http.ResponseWriter, r *http.Request) {
	policy, err := a.svc.Policies.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, policy)
}

func (a *api) listPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := a.svc.Policies.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, policies)
}

func (a *api) activatePolicy(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Policies.Activate(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "active"})
}

func (a *api) retirePolicy(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Policies.Retire(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "retired"})
}
