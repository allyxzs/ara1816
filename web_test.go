package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoAndConvert(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil || health["agente"] != "ara1816" {
		t.Fatalf("health=%s err=%v", rec.Body.String(), err)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/convert",
		strings.NewReader(`{"baseOffset":-3,"hour":10,"cities":[{"name":"Lisbon","offset":1}]}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"localHour":14`) {
		t.Fatalf("convert code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/convert", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
