package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRootHandler(t *testing.T) {
	handler := rootHandler("v1.2.3")
	for _, path := range []string{"/", "/health", "/health/.."} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if path != "/" {
				if response.Code != http.StatusNotFound {
					t.Fatalf("%s のステータス = %d, 404 を期待しました", path, response.Code)
				}
				return
			}
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
				t.Fatalf("ルートのレスポンス = %d %v", response.Code, response.Header())
			}
			if got := response.Body.String(); got != "YAMAOKI STUDIO Ver.4\nv1.2.3\n" {
				t.Fatalf("ルートのボディ = %q", got)
			}
		})
	}
}

func TestRootHandlerMethods(t *testing.T) {
	handler := rootHandler("v1.2.3")
	for _, tc := range []struct {
		method string
		status int
		allow  string
	}{
		{http.MethodHead, http.StatusOK, ""},
		{http.MethodPost, http.StatusMethodNotAllowed, "GET, HEAD"},
		{http.MethodPut, http.StatusMethodNotAllowed, "GET, HEAD"},
		{http.MethodDelete, http.StatusMethodNotAllowed, "GET, HEAD"},
	} {
		t.Run(tc.method, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(tc.method, "/", nil))
			if response.Code != tc.status || response.Header().Get("Allow") != tc.allow {
				t.Fatalf("応答は %d, Allow は %q でしたが, 期待値は %d, %q です", response.Code, response.Header().Get("Allow"), tc.status, tc.allow)
			}
		})
	}
}
