package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"task230-wasmcap/internal/service"
	"task230-wasmcap/internal/store"
	"testing"
)

func TestCreateModuleRoute(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	api := New(service.New(st))
	src := `{"functions":[{"name":"main","entry":true}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/modules", bytes.NewBufferString(`{"name":"m","source":`+quote(src)+`}`))
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}

// TestCreateModuleDuplicateReturnsConflict verifies that concurrent/identical
// submissions surface a uniform 409 "duplicate resource" result instead of a
// 500 carrying the raw SQLite UNIQUE-constraint error.
func TestCreateModuleDuplicateReturnsConflict(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	api := New(service.New(st))
	src := `{"functions":[{"name":"main","entry":true}]}`
	body := `{"name":"m","source":` + quote(src) + `}`

	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/modules", bytes.NewBufferString(body)))
	if rec.Code != 201 {
		t.Fatalf("first create code=%d body=%s", rec.Code, rec.Body.String())
	}

	rec2 := httptest.NewRecorder()
	api.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/api/modules", bytes.NewBufferString(body)))
	if rec2.Code != 409 {
		t.Fatalf("duplicate create code=%d body=%s (want 409)", rec2.Code, rec2.Body.String())
	}
	if b := rec2.Body.String(); !strings.Contains(b, "duplicate resource") {
		t.Fatalf("duplicate body=%s (want duplicate resource)", b)
	}
}
func TestHealthRoute(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	api := New(service.New(st))
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}
func quote(s string) string { b, _ := json.Marshal(s); return string(b) }
