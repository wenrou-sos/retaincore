package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"retaincore/internal/clock"
	"retaincore/internal/service"
	"retaincore/internal/store"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	repo, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开存储失败: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	svc := service.New(service.Dependencies{
		Repository:       repo,
		Transactor:       repo,
		Clock:            clock.FixedClock{Instant: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		Purger:           service.LocalPurger{},
		MaxAttempts:      3,
		PurgeTimeout:     time.Second,
		Workers:          2,
		EvaluateInterval: time.Second,
		ExecuteInterval:  time.Second,
	})
	return NewHandler(svc)
}

func doRequest(handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, _ := json.Marshal(body)
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	handler := newTestHandler(t)
	rec := doRequest(handler, http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz 应返回 200，实际 %d", rec.Code)
	}
}

func TestCreateDatasetValidation(t *testing.T) {
	handler := newTestHandler(t)
	body := map[string]any{
		"id": "cust-1", "name": "订单", "category": "customer",
		"classification": "top-secret", "owner": "owner",
	}
	rec := doRequest(handler, http.MethodPost, "/api/datasets", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("非法敏感级别应返回 400，实际 %d", rec.Code)
	}
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	if envelope.Error.Code != "validation_error" {
		t.Fatalf("错误码应为 validation_error，实际 %s", envelope.Error.Code)
	}
}

func TestCreateDatasetSuccess(t *testing.T) {
	handler := newTestHandler(t)
	body := map[string]any{
		"id": "cust-1", "name": "订单", "category": "customer",
		"classification": "internal", "owner": "owner",
	}
	rec := doRequest(handler, http.MethodPost, "/api/datasets", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("合法数据集应返回 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
}

func TestNotFoundErrorMapping(t *testing.T) {
	handler := newTestHandler(t)
	rec := doRequest(handler, http.MethodGet, "/api/datasets/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("不存在的资源应返回 404，实际 %d", rec.Code)
	}
}
