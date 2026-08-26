package httpapi

import (
	"net/http"

	"retaincore/internal/domain"
)

func (a *api) runEvaluation(w http.ResponseWriter, r *http.Request) {
	created, err := a.svc.Evaluator.RunOnce(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"created": created})
}

func (a *api) listPurgeJobs(w http.ResponseWriter, r *http.Request) {
	state := domain.PurgeJobState(r.URL.Query().Get("state"))
	jobs, err := a.svc.Queries.ListPurgeJobs(r.Context(), r.URL.Query().Get("dataset_id"), state, queryInt(r, "limit", 100), queryInt(r, "offset", 0))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, jobs)
}

func (a *api) approvePurgeJob(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.PurgeJobs.Approve(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (a *api) cancelPurgeJob(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.PurgeJobs.Cancel(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}
