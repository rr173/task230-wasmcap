package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
