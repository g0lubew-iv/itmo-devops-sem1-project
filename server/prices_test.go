package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestImportPricesUnsupportedType(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v0/prices?type=rar",
		strings.NewReader("test"),
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status 400, got %d",
			rec.Code,
		)
	}
}

func TestImportPricesInvalidArchive(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v0/prices?type=zip",
		strings.NewReader("not a ZIP archive"),
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status 400, got %d",
			rec.Code,
		)
	}
}

func TestExportPricesInvalidStartDate(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v0/prices?start=invalid",
		nil,
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestExportPricesInvalidEndDate(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v0/prices?end=invalid",
		nil,
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestExportPricesInvalidPriceRange(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v0/prices?min=500&max=100",
		nil,
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestExportPricesInvalidMinPrice(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v0/prices?min=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestExportPricesInvalidDateRange(t *testing.T) {
	router := New(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v0/prices?start=2026-12-31&end=2026-01-01",
		nil,
	)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
