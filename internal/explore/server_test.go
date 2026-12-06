package explore

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandlerServesIndex(t *testing.T) {
	server := httptest.NewServer(NewHandler(testRoot(t)))
	defer server.Close()

	res, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("content-type = %q", res.Header.Get("Content-Type"))
	}
	if !strings.Contains(string(body), `id="search"`) {
		t.Fatal("el HTML no incluye la búsqueda")
	}
	if !strings.Contains(string(body), `id="reload"`) {
		t.Fatal("el HTML no incluye el botón de recarga")
	}
	if res.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("falta CSP")
	}
}

func TestHandlerServesSnapshot(t *testing.T) {
	server := httptest.NewServer(NewHandler(testRoot(t)))
	defer server.Close()

	res, err := http.Get(server.URL + "/api/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("cache-control = %q", res.Header.Get("Cache-Control"))
	}

	var snapshot Snapshot
	if err := json.NewDecoder(res.Body).Decode(&snapshot); err != nil {
		t.Fatalf("json: %v", err)
	}
	if !snapshot.Taxonomy.Present || snapshot.Counts.Keys == 0 {
		t.Fatalf("snapshot vacío: %+v", snapshot.Counts)
	}
}

func TestHandlerServesStaticAssets(t *testing.T) {
	server := httptest.NewServer(NewHandler(testRoot(t)))
	defer server.Close()

	res, err := http.Get(server.URL + "/static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "use strict") {
		t.Fatalf("status=%d body=%q", res.StatusCode, body[:min(len(body), 40)])
	}
}

func TestHandlerRejectsUnknownPath(t *testing.T) {
	server := httptest.NewServer(NewHandler(testRoot(t)))
	defer server.Close()

	res, err := http.Get(server.URL + "/no-existe")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", res.StatusCode)
	}
}

func TestHandlerRejectsNonGet(t *testing.T) {
	server := httptest.NewServer(NewHandler(testRoot(t)))
	defer server.Close()

	res, err := http.Post(server.URL+"/api/snapshot", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", res.StatusCode)
	}
}

func TestHandlerRejectsForeignHost(t *testing.T) {
	handler := NewHandler(testRoot(t))
	req := httptest.NewRequest(http.MethodGet, "http://evil.example/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestHandlerAllowsLocalhostHost(t *testing.T) {
	handler := NewHandler(testRoot(t))
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8765/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestHandlerSnapshotError(t *testing.T) {
	handler := NewHandler(filepath.Join(t.TempDir(), "no-existe"))
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/snapshot", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if body["error"] == "" {
		t.Fatal("falta el mensaje de error")
	}
}

func testRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "testdata", "ok"))
	if err != nil {
		t.Fatal(err)
	}
	return root
}
