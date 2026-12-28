# studio4
YAMAOKI STUDIO Ver.4.0

## 開発

リポジトリのルートから Go サーバを起動する:

```sh
go run ./cmd/studio4
```

別のターミナルで, Node.js 26 と pnpm (バージョンは `web/package.json` に記載) を使う:

```sh
cd web
pnpm install --frozen-lockfile
pnpm dev
```

Vite が表示する URL を開く.
Lyell のリクエストは既定で `http://127.0.0.1:3579` へプロキシされる.
別の Go サーバを使う場合は, Vite を起動する前に環境変数 `STUDIO4_API_URL` を設定する.

## ビルド

フロントエンドをビルドし, Go バイナリに埋め込む:

```sh
(cd web && pnpm install --frozen-lockfile && pnpm build)
go build -tags embed_web ./cmd/studio4
```

`-tags embed_web` がない場合, ビルドに Node.js は不要であり, `/` にはプロダクト名とバージョンだけが表示される.
