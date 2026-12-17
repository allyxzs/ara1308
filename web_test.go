package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1308"`) || !strings.Contains(rec.Body.String(), `"porta":13080`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndExplore(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Brass astrolabe") || !strings.Contains(rec.Body.String(), "curious_pairs") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"pieces":[{"id":"a","title":"A","period":"16th century","place":"Lisbon","material":"brass","tags":["navigation"]},{"id":"b","title":"B","period":"1800 BCE","place":"Babylon","material":"clay","tags":["navigation","astronomy"]}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"weight":2`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/explore", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET explore should 405")
	}
}

func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1308") {
		t.Fatal("page")
	}
}
