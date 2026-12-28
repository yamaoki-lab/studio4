#!/bin/sh
# 埋め込みフロントエンドを含むバイナリを起動し, ページが配信されることを確認する.
# 先に web/ で pnpm build を実行すること.
set -eu

unset CDPATH
cd "$(dirname "$0")/.."

work=$(mktemp -d "${TMPDIR:-/tmp}/studio4-embed.XXXXXXXX")
pid=
cleanup() {
	if [ -n "$pid" ]; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" || true
	fi
	rm -rf "$work"
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

fail() {
	printf '失敗しました: %s\n' "$1" >&2
	cat "$work/log" >&2
	exit 1
}

go build -tags embed_web -o "$work/studio4" ./cmd/studio4
"$work/studio4" -listen 127.0.0.1:0 -data "$work/data" >"$work/log" 2>&1 &
pid=$!

url=
tries=0
while [ -z "$url" ]; do
	tries=$((tries + 1))
	if [ "$tries" -gt 60 ] || ! kill -0 "$pid" 2>/dev/null; then
		fail 'サーバが起動しませんでした'
	fi
	sleep 0.5
	url=$(sed -n 's|^\(http://127\.0\.0\.1:[0-9]*\)/.*|\1|p' "$work/log")
done

curl -fsS --max-time 10 "$url/" >"$work/index.html" || fail 'GET /'
cmp "$work/index.html" web/dist/index.html || fail 'ページが web/dist/index.html と異なります'

# ヘッダは Vite がハッシュ付きのファイルを assets/ に書き出すことに依存している.
script=$(sed -n 's|.*<script type="module"[^>]* src="\(/assets/[^"]*\)".*|\1|p' "$work/index.html")
[ -n "$script" ] || fail 'ページに /assets/ 内のスクリプトがありません'
curl -fsS --max-time 10 -D "$work/headers" -o "$work/script.js" "$url$script" || fail "GET $script"
cmp "$work/script.js" "web/dist$script" || fail "$script が web/dist と異なります"
grep -qi '^cache-control:.*immutable' "$work/headers" || fail "$script が immutable ではありません"

for coding in br gzip; do
	curl -fsS --max-time 10 -H "Accept-Encoding: $coding" -D "$work/headers" -o "$work/script.$coding" "$url$script" || fail "GET $script ($coding)"
	grep -qi "^content-encoding: $coding" "$work/headers" || fail "$script が $coding として送信されていません"
done
cmp "$work/script.br" "web/dist$script.br" || fail "$script.br が web/dist と異なります"
gzip -dc "$work/script.gzip" | cmp - "web/dist$script" || fail "$script.gz が $script と一致しません"

printf '埋め込みフロントエンドは正しく配信されています.\n'
