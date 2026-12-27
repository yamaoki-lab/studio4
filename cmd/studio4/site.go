package main

import (
	"io/fs"
	"net/http"
	"strings"
)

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
		if info, err := fs.Stat(files, name); err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		if !allowRead(w, r) {
			return
		}
		cacheControl := "no-cache"
		if strings.HasPrefix(name, "assets/") {
			// Vite はこれらのファイル名にコンテンツハッシュを入れる. silica のスプラッシュ画面は, ブラウザが
			// これらのファイルをキャッシュから再利用できるときにのみダウンロードの進捗を表示するため, Vary: Origin を追加してはならない.
			cacheControl = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cacheControl)
		http.ServeFileFS(w, r, files, name)
	})
}
