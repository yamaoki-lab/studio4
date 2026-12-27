//go:build embed_web

package web

import (
	"embed"
	"io/fs"
)

// all: プレフィックスを付けることで, "_" または "." で始まるバンドラの出力も保持される.
//
//go:embed all:dist
var dist embed.FS

// Files はビルド済みのフロントエンドを返し, embed_web タグなしのビルドでは nil を返す.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // 失敗するのは無効なディレクトリ名のみであり, この名前は定数である.
	}
	return files
}
