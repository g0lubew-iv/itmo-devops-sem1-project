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
