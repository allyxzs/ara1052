package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara1052" || health["porta"] != float64(10520) {
		t.Fatalf("health wrong: %v", health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Central Recycling") {
		t.Fatalf("demo wrong: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Waste Atlas") {
		t.Fatalf("page wrong: %d", rec.Code)
	}
}

func TestAtlasPost(t *testing.T) {
	h := handler()
	body := `{"origin":{"x_km":0,"y_km":0},"points":[{"name":"A","neighborhood":"N","type":"reuse","x_km":1,"y_km":0,"capacity_t":10,"used_t":5}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/atlas", strings.NewReader(body)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"distance_km":1`) {
		t.Fatalf("atlas wrong: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/atlas", strings.NewReader(`{"points":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty should be 400, got %d", rec.Code)
	}
}
