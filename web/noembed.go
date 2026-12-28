//go:build !embed_web

package web

import "io/fs"

// Files はビルド済みのフロントエンドを返し, embed_web タグなしのビルドでは nil を返す.
func Files() fs.FS { return nil }
