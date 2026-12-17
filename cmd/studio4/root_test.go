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
