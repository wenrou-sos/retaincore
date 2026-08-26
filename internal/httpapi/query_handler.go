package httpapi

import "net/http"

func (a *api) listAudit(w http.ResponseWriter, r *http.Request) {
	records, err := a.svc.Queries.ListAudit(r.Context(), r.URL.Query().Get("entity_type"), r.URL.Query().Get("entity_id"), queryInt(r, "limit", 100), queryInt(r, "offset", 0))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (a *api) overview(w http.ResponseWriter, r *http.Request) {
	overview, err := a.svc.Queries.Overview(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
