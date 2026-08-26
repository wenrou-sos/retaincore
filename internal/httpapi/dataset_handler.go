package httpapi

import (
	"net/http"

	"retaincore/internal/domain"
)

type createDatasetRequest struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	Category       string                `json:"category"`
	Classification domain.Classification `json:"classification"`
	Owner          string                `json:"owner"`
}

func (a *api) createDataset(w http.ResponseWriter, r *http.Request) {
	var req createDatasetRequest
	if !readJSON(w, r, &req) {
		return
	}
	dataset, err := a.svc.Datasets.Create(r.Context(), req.ID, req.Name, req.Category, req.Classification, req.Owner)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dataset)
}

func (a *api) getDataset(w http.ResponseWriter, r *http.Request) {
	dataset, err := a.svc.Datasets.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dataset)
}

func (a *api) listDatasets(w http.ResponseWriter, r *http.Request) {
	status := domain.DatasetStatus(r.URL.Query().Get("status"))
	datasets, err := a.svc.Datasets.List(r.Context(), r.URL.Query().Get("category"), status, queryInt(r, "limit", 100), queryInt(r, "offset", 0))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, datasets)
}

func (a *api) archiveDataset(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Datasets.Archive(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "archived"})
}

func (a *api) restoreDataset(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Datasets.Restore(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "active"})
}

type bindDatasetRequest struct {
	PolicyID string `json:"policy_id"`
}

func (a *api) bindDataset(w http.ResponseWriter, r *http.Request) {
	var req bindDatasetRequest
	if !readJSON(w, r, &req) {
		return
	}
	binding, err := a.svc.Datasets.Bind(r.Context(), r.PathValue("id"), req.PolicyID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, binding)
}

func (a *api) listBindings(w http.ResponseWriter, r *http.Request) {
	bindings, err := a.svc.Datasets.ListBindings(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bindings)
}
