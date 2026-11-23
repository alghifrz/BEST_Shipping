package httpx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
)

type stubPinger struct {
	err error
}

func (s stubPinger) PingContext(context.Context) error { return s.err }

func TestHealthzOK(t *testing.T) {
	h := httpx.Healthz(stubPinger{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status body = %q, want ok", body["status"])
	}
}

func TestHealthzUnavailable(t *testing.T) {
	h := httpx.Healthz(stubPinger{err: errors.New("db down")})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "unavailable" {
		t.Fatalf("status body = %q, want unavailable", body["status"])
	}
}

func TestRecoverDoesNotLeakStack(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := httpx.Recover(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	raw := rec.Body.String()
	if strings.Contains(raw, "secret boom") || strings.Contains(raw, "goroutine") {
		t.Fatalf("response leaked panic details: %s", raw)
	}
	var envelope httpx.APIError
	if err := json.NewDecoder(strings.NewReader(raw)).Decode(&envelope); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if envelope.Error.Code != "internal_error" {
		t.Fatalf("code = %q, want internal_error", envelope.Error.Code)
	}
	if envelope.Error.Message != "Terjadi kesalahan internal" {
		t.Fatalf("message = %q", envelope.Error.Message)
	}
}

func TestWriteErrorShape(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteError(rec, http.StatusBadRequest, "invalid_body", "Body permintaan tidak valid")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var envelope httpx.APIError
	if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if envelope.Error.Code != "invalid_body" {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
	if envelope.Error.Message != "Body permintaan tidak valid" {
		t.Fatalf("message = %q", envelope.Error.Message)
	}
}

func TestDecodeJSONRejectsUnknownField(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","extra":1}`))
	rec := httptest.NewRecorder()
	if httpx.DecodeJSON(rec, req, &dst) {
		t.Fatal("expected DecodeJSON to fail on unknown field")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var envelope httpx.APIError
	if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if envelope.Error.Code != "invalid_body" {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
}

func TestDecodeJSONRejectsOversizedBody(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	body := `{"name":"` + strings.Repeat("x", 1<<20) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	rec := httptest.NewRecorder()
	if httpx.DecodeJSON(rec, req, &dst) {
		t.Fatal("expected DecodeJSON to fail on oversized body")
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	var envelope httpx.APIError
	if err := json.NewDecoder(rec.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if envelope.Error.Code != "invalid_body" {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
}

func TestDecodeJSONAcceptsValidBody(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"name":"ok"}`))
	rec := httptest.NewRecorder()
	if !httpx.DecodeJSON(rec, req, &dst) {
		t.Fatalf("DecodeJSON failed: %s", rec.Body.String())
	}
	if dst.Name != "ok" {
		t.Fatalf("name = %q, want ok", dst.Name)
	}
}

func TestRequestIDHeader(t *testing.T) {
	var got string
	h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = httpx.RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "fixed-id-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got != "fixed-id-123" {
		t.Fatalf("context id = %q", got)
	}
	if rec.Header().Get("X-Request-ID") != "fixed-id-123" {
		t.Fatalf("response header = %q", rec.Header().Get("X-Request-ID"))
	}
}
