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

### ローカルリポジトリを使用する

追跡対象ファイルを変更せずに, ローカルパッケージを `web/node_modules` にリンクする:

```sh
cd web
pnpm link:local ../../xg-hozonnyou/web
```

その前に, ローカルパッケージの依存関係をインストールし, ビルドが必要な場合はビルドしておくこと.
リンク後は `pnpm dev` を再起動すること.
`pnpm unlink:local` はすべてのリンクを削除し, リリース済みのパッケージを復元する.

アプリを追加するか, 同じ ID のアプリを置き換えるには, Git が無視する `web/local-apps.ts` を作成する:

```ts
import type { AppEntry } from 'silica'
import { myApp } from 'my-app'

export default [{ app: myApp, autostart: true }] satisfies AppEntry[]
```

`pnpm build` には, リンクされたパッケージと `local-apps.ts` も含まれる.

Go パッケージの場合は, リポジトリのルートに, 同じく Git が無視する `go.work` を作成する:

```sh
go work init . ../lyell
```

## ビルド

フロントエンドをビルドし, Go バイナリに埋め込む:

```sh
(cd web && pnpm install --frozen-lockfile && pnpm build)
go build -tags embed_web ./cmd/studio4
```

`-tags embed_web` がない場合, ビルドに Node.js は不要であり, `/` にはプロダクト名とバージョンだけが表示される.
