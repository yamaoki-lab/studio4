package main

import (
	"bytes"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
)

// web/compress.ts が書き出すファイルを小さい順に並べたもの.
var siteEncodings = []struct{ coding, suffix string }{{"br", ".br"}, {"gzip", ".gz"}}

// mime.TypeByExtension は Windows のレジストリなど, オペレーティングシステムに登録されたタイプを優先する.
// ブラウザはタイプが誤っているスクリプトとスタイルシートを拒否する.
var siteTypes = map[string]string{
	".css":  "text/css; charset=utf-8",
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".svg":  "image/svg+xml",
	".wasm": "application/wasm",
}

// siteHandler は埋め込みフロントエンドを配信し, files が nil の場合はプロダクト名とバージョンを配信する.
func siteHandler(files fs.FS) http.Handler {
	if files == nil {
		return rootHandler(buildVersion())
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		// http.FileServer はディレクトリ一覧を表示し, すべてのメソッドを受け入れてしまう.
		data, err := fs.ReadFile(files, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if !allowRead(w, r) {
			return
		}
		header := w.Header()
		header.Set("Cache-Control", "no-cache")
		if strings.HasPrefix(name, "assets/") {
			// Vite はこれらのファイル名にコンテンツハッシュを入れる. silica のスプラッシュ画面は, ブラウザが
			// これらのファイルをキャッシュから再利用できるときにのみダウンロードの進捗を表示するため, Vary: Origin を追加してはならない.
			header.Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		contentType := siteTypes[path.Ext(name)]
		if contentType == "" {
			contentType = mime.TypeByExtension(path.Ext(name))
		}
		// http.ServeContent は圧縮されたバイト列のタイプを判定してしまう.
		if contentType != "" {
			header.Set("Content-Type", contentType)
			for _, encoding := range siteEncodings {
				compressed, err := fs.ReadFile(files, name+encoding.suffix)
				if err != nil {
					continue
				}
				header.Set("Vary", "Accept-Encoding")
				if acceptsEncoding(r, encoding.coding) {
					data = compressed
					header.Set("Content-Encoding", encoding.coding)
					// http.ServeContent はエンコードされたコンテンツの長さを省略する.
					header.Set("Content-Length", strconv.Itoa(len(data)))
					break
				}
			}
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}

func acceptsEncoding(r *http.Request, coding string) bool {
	for accepted := range strings.SplitSeq(strings.Join(r.Header.Values("Accept-Encoding"), ","), ",") {
		name, weight, _ := strings.Cut(accepted, ";")
		if !strings.EqualFold(strings.TrimSpace(name), coding) {
			continue
		}
		value, found := strings.CutPrefix(strings.TrimSpace(weight), "q=")
		if !found {
			return true
		}
		q, err := strconv.ParseFloat(value, 64)
		return err == nil && q > 0
	}
	return false
}
