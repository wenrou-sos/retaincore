package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"retaincore/internal/service"
)

// api 汇聚传输层处理器所依赖的服务。
type api struct {
	svc *service.Services
}

// NewHandler 构建完整的 HTTP 处理器并应用通用中间件。
func NewHandler(svc *service.Services) http.Handler {
	a := &api{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /readyz", a.readyz)

	mux.HandleFunc("POST /api/datasets", a.createDataset)
	mux.HandleFunc("GET /api/datasets", a.listDatasets)
	mux.HandleFunc("GET /api/datasets/{id}", a.getDataset)
	mux.HandleFunc("POST /api/datasets/{id}/archive", a.archiveDataset)
	mux.HandleFunc("POST /api/datasets/{id}/restore", a.restoreDataset)
	mux.HandleFunc("POST /api/datasets/{id}/bindings", a.bindDataset)
	mux.HandleFunc("GET /api/datasets/{id}/bindings", a.listBindings)

	mux.HandleFunc("POST /api/policies", a.createPolicy)
	mux.HandleFunc("GET /api/policies", a.listPolicies)
	mux.HandleFunc("GET /api/policies/{id}", a.getPolicy)
	mux.HandleFunc("POST /api/policies/{id}/activate", a.activatePolicy)
	mux.HandleFunc("POST /api/policies/{id}/retire", a.retirePolicy)

	mux.HandleFunc("POST /api/holds", a.createHold)
	mux.HandleFunc("GET /api/holds", a.listHolds)
	mux.HandleFunc("POST /api/holds/{id}/release", a.releaseHold)

	mux.HandleFunc("POST /api/exceptions", a.createException)
	mux.HandleFunc("GET /api/exceptions", a.listExceptions)
	mux.HandleFunc("POST /api/exceptions/{id}/approve", a.approveException)
	mux.HandleFunc("POST /api/exceptions/{id}/reject", a.rejectException)
	mux.HandleFunc("POST /api/exceptions/{id}/revoke", a.revokeException)

	mux.HandleFunc("POST /api/evaluations/run", a.runEvaluation)
	mux.HandleFunc("GET /api/purge-jobs", a.listPurgeJobs)
	mux.HandleFunc("POST /api/purge-jobs/{id}/approve", a.approvePurgeJob)
	mux.HandleFunc("POST /api/purge-jobs/{id}/cancel", a.cancelPurgeJob)

	mux.HandleFunc("GET /api/audit", a.listAudit)
	mux.HandleFunc("GET /api/overview", a.overview)

	return withMiddleware(mux)
}

func (a *api) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) readyz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func queryInt(r *http.Request, key string, fallback int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
