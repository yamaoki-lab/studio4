package main

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSiteHandler(t *testing.T) {
	const immutable = "public, max-age=31536000, immutable"
	// オペレーティングシステムが別のタイプを登録していることがある.
	for _, extension := range []string{".css", ".html", ".js", ".svg", ".wasm"} {
		registered := mime.TypeByExtension(extension)
		register := func(contentType string) {
			if err := mime.AddExtensionType(extension, contentType); err != nil {
				t.Error(err)
			}
		}
		register("application/octet-stream")
		t.Cleanup(func() { register(registered) })
	}
	handler := siteHandler(fstest.MapFS{
		"index.html":            {Data: []byte("<!doctype html>")},
		"favicon.svg":           {Data: []byte("<svg/>")},
		"assets/index-abc.css":  {Data: []byte("a{}")},
		"assets/index-abc.js":   {Data: []byte("export {}")},
		"assets/session-1.wasm": {Data: []byte("\x00asm")},
	})
	for _, tc := range []struct {
		method, path      string
		status            int
		cacheControl      string
		contentType, body string
	}{
		{"GET", "/", 200, "no-cache", "text/html", "<!doctype html>"},
		{"HEAD", "/", 200, "no-cache", "text/html", ""},
		{"GET", "/favicon.svg", 200, "no-cache", "image/svg+xml", "<svg/>"},
		{"GET", "/assets/index-abc.css", 200, immutable, "text/css", "a{}"},
		{"GET", "/assets/index-abc.js", 200, immutable, "text/javascript", "export {}"},
		{"HEAD", "/assets/index-abc.js", 200, immutable, "text/javascript", ""},
		{"GET", "/assets/session-1.wasm", 200, immutable, "application/wasm", "\x00asm"},
		{"GET", "/assets/missing.js", 404, "", "text/plain", "404 page not found\n"},
		{"GET", "/assets", 404, "", "text/plain", "404 page not found\n"},
		{"GET", "/assets/", 404, "", "text/plain", "404 page not found\n"},
		{"GET", "/assets/../index.html", 404, "", "text/plain", "404 page not found\n"},
		{"POST", "/", 405, "", "text/plain", "Method Not Allowed\n"},
		{"POST", "/assets/index-abc.js", 405, "", "text/plain", "Method Not Allowed\n"},
		// Connect クライアントは 404 を未実装のサービスとして報告する.
		{"POST", "/example.v1.Service/Method", 404, "", "text/plain", "404 page not found\n"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			request.Header.Set("Origin", "http://studio.example")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			header := response.Header()
			if response.Code != tc.status || response.Body.String() != tc.body {
				t.Errorf("応答は %d %q でしたが, 期待値は %d %q です", response.Code, response.Body, tc.status, tc.body)
			}
			if got := header.Get("Cache-Control"); got != tc.cacheControl {
				t.Errorf("Cache-Control は %q でしたが, 期待値は %q です", got, tc.cacheControl)
			}
			if got := header.Get("Content-Type"); !strings.HasPrefix(got, tc.contentType) {
				t.Errorf("Content-Type は %q でしたが, 期待値は %q です", got, tc.contentType)
			}
			if got := header.Values("Vary"); len(got) != 0 {
				t.Errorf("Vary は %q でしたが, 期待値はなしです", got)
			}
		})
	}
}

func TestSiteHandlerWithoutFrontend(t *testing.T) {
	response := httptest.NewRecorder()
	siteHandler(nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if want := productName + "\n" + buildVersion() + "\n"; response.Body.String() != want {
		t.Fatalf("body は %q でしたが, 期待値は %q です", response.Body, want)
	}
}
