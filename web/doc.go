// Package web はフロントエンドを保持し, そのビルド出力を Go バイナリに埋め込む.
//
// embed_web タグ付きでビルドするには, dist に pnpm build の出力が必要である.
// このタグがない場合, Go 側は Node.js なしでビルドできる.
package web
