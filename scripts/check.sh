#!/bin/sh
# ubuntu-26.04 の CI ジョブの検証を同じ順序で実行する.
set -eu

step='locate repository'
trap 'status=$?; if [ "$status" -ne 0 ]; then printf "Failed: %s\n" "$step" >&2; fi' 0
unset CDPATH
# CI には go.work がなく, `go tool -modfile` は go.work と一緒には動作しない.
export GOWORK=off
cd "$(dirname "$0")/.."

run() {
	step=$1
	shift
	printf '==> %s\n' "$step"
	"$@"
}

check_gofmt() {
	unformatted=$(gofmt -l .)
	if [ -n "$unformatted" ]; then
		printf 'gofmt が必要なファイル:\n%s\n' "$unformatted" >&2
		return 1
	fi
}

check_build() (
	output=$(mktemp -d "${TMPDIR:-/tmp}/studio4-check.XXXXXXXX")
	trap 'rm -rf "$output"' 0
	go build -o "$output/" ./...
)

lint() {
	# macOS でも CI と同じターゲットを検証できるよう, ホスト向けに linter をビルドし, 解析時のみ GOOS を変更する.
	linter=$(go tool -modfile=tools/golangci-lint/go.mod -n golangci-lint)
	GOOS="$1" "$linter" run
}

run gofmt check_gofmt
run 'go build' check_build
run 'go vet' go vet ./...
run 'golangci-lint (linux)' lint linux
run 'golangci-lint (windows)' lint windows
run 'go test -race' go test -race ./...
