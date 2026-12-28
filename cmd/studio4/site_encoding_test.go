package main

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSiteHandlerEncoding(t *testing.T) {
	handler := siteHandler(fstest.MapFS{
		"index.html":                {Data: []byte("page")},
		"index.html.br":             {Data: []byte("page br")},
		"index.html.gz":             {Data: []byte("page gzip")},
		"assets/index-1.js":         {Data: []byte("script")},
		"assets/index-1.js.br":      {Data: []byte("script br")},
		"assets/index-1.js.gz":      {Data: []byte("script gzip")},
		"assets/session-1.wasm":     {Data: []byte("wasm")},
		"assets/session-1.wasm.gz":  {Data: []byte("wasm gzip")},
		"assets/photo-1.png":        {Data: []byte("photo")},
		"assets/unknown-1.xyzzy":    {Data: []byte("text")},
		"assets/unknown-1.xyzzy.br": {Data: []byte("text br")},
	})
	const vary = "Accept-Encoding"
	for _, tc := range []struct {
		method, path, accept              string
		encoding, vary, contentType, body string
	}{
		{"GET", "/", "gzip, deflate, br, zstd", "br", vary, "text/html", "page br"},
		{"GET", "/", "gzip, deflate", "gzip", vary, "text/html", "page gzip"},
		{"GET", "/index.html", "gzip", "gzip", vary, "text/html", "page gzip"},
		{"GET", "/assets/index-1.js", "gzip, deflate, br", "br", vary, "text/javascript", "script br"},
		{"GET", "/assets/index-1.js", "br;q=0, GZIP;q=0.5", "gzip", vary, "text/javascript", "script gzip"},
		{"HEAD", "/assets/index-1.js", "gzip", "gzip", vary, "text/javascript", ""},
		{"GET", "/assets/index-1.js", "", "", vary, "text/javascript", "script"},
		{"GET", "/assets/index-1.js", "zstd", "", vary, "text/javascript", "script"},
		{"GET", "/assets/session-1.wasm", "gzip, br", "gzip", vary, "application/wasm", "wasm gzip"},
		{"GET", "/assets/photo-1.png", "gzip, br", "", "", "image/png", "photo"},
		{"GET", "/assets/unknown-1.xyzzy", "gzip, br", "", "", "text/plain", "text"},
	} {
		t.Run(tc.method+" "+tc.path+" "+tc.accept, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, nil)
			request.Header.Set("Accept-Encoding", tc.accept)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			header := response.Header()
			if response.Code != 200 || response.Body.String() != tc.body {
				t.Errorf("応答は %d %q でしたが, 期待値は 200 %q です", response.Code, response.Body, tc.body)
			}
			if got := header.Get("Content-Encoding"); got != tc.encoding {
				t.Errorf("Content-Encoding は %q でしたが, 期待値は %q です", got, tc.encoding)
			}
			if got := strings.Join(header.Values("Vary"), ", "); got != tc.vary {
				t.Errorf("Vary は %q でしたが, 期待値は %q です", got, tc.vary)
			}
			if got := header.Get("Content-Type"); !strings.HasPrefix(got, tc.contentType) {
				t.Errorf("Content-Type は %q でしたが, 期待値は %q です", got, tc.contentType)
			}
			if got := header.Get("Content-Length"); tc.method == "GET" && got != strconv.Itoa(len(tc.body)) {
				t.Errorf("Content-Length は %q でしたが, 期待値は %d です", got, len(tc.body))
			}
		})
	}
}
