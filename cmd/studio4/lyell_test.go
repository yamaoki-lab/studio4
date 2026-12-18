package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	api "github.com/yamaoki-lab/lyell/gen/lyell/api/v1alpha1"
	"github.com/yamaoki-lab/lyell/gen/lyell/api/v1alpha1/apiv1alpha1connect"
	"github.com/yamaoki-lab/lyell/server"
)

func TestRunLyell(t *testing.T) {
	// 明示的な Close を省略した場合, ロックファイルのファイナライザがロックを解放してしまう恐れがある.
	gcPercent := debug.SetGCPercent(-1)
	t.Cleanup(func() { debug.SetGCPercent(gcPercent) })
	dataDir := filepath.Join(t.TempDir(), "data")
	output, signals, result := runForTest(t, "127.0.0.1:0", dataDir)
	if got := await(t, output); got != "データディレクトリ: "+dataDir+"\n" {
		t.Fatalf("データディレクトリの出力が %q でした", got)
	}
	await(t, output) // localhost の URL
	url, _, _ := strings.Cut(await(t, output), " ")
	base := strings.TrimSuffix(url, "/")
	body, err := io.ReadAll(requestBody(t, url))
	if err != nil || string(body) != productName+"\n"+buildVersion()+"\n" {
		t.Fatalf("ルートの応答が %q, %v でした", body, err)
	}
	client := &http.Client{Timeout: testTimeout}
	items := apiv1alpha1connect.NewItemServiceClient(client, base)
	listItems := func() {
		t.Helper()
		resp, err := items.ListItems(t.Context(), connect.NewRequest(&api.ListItemsRequest{}))
		if err != nil || resp.Msg.GetTotalSize() != 0 {
			t.Fatalf("ListItems が %v, %v でした", resp, err)
		}
	}
	listItems()

	lyellDir := filepath.Join(dataDir, "lyell")
	cfg := server.Config{DBPath: filepath.Join(lyellDir, "lyell.db"), BlobDir: filepath.Join(lyellDir, "blobs")}
	for _, dir := range []string{dataDir, lyellDir, cfg.BlobDir} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("ディレクトリ %q を確認できませんでした: %v", dir, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
			t.Fatalf("ディレクトリ %q の権限が %o でした. 期待値は 700 です", dir, info.Mode().Perm())
		}
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		t.Fatal(err)
	}
	const blob = "test blob"
	blobPath := fmt.Sprintf("/lyell/api/v1alpha1/blobs/sha256/%x", sha256.Sum256([]byte(blob)))
	put, err := http.NewRequestWithContext(t.Context(), http.MethodPut, base+blobPath, strings.NewReader(blob))
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(put)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("blob のアップロードのステータスが %d でした", response.StatusCode)
	}

	// 空きポートで 2 回目の実行を試し, エラー時にリスナを解放することを確認する.
	listener := listenForTest(t)
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	secondOutput, _, secondResult := runForTest(t, address, dataDir)
	select {
	case err = <-secondResult:
		if !errors.Is(err, server.ErrInUse) || len(secondOutput) != 0 {
			t.Fatalf("2 回目の実行が %v でした. 期待値は ErrInUse と出力なしです", err)
		}
	case got := <-secondOutput:
		t.Fatalf("2 回目の実行が予期せず起動しました: %q", got)
	case <-time.After(testTimeout):
		t.Fatal("2 回目の実行が戻りませんでした")
	}
	listener, err = net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("2 回目の実行がリスナを解放しませんでした: %v", err)
	}
	_ = listener.Close()
	listItems()

	// 長時間接続する Lyell のストリームが, 最初の終了処理を待たせてはならない.
	jobs := apiv1alpha1connect.NewJobServiceClient(client, base)
	stream, err := jobs.WatchJobs(t.Context(), connect.NewRequest(&api.WatchJobsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Close() }()
	if !stream.Receive() || !stream.Msg().GetRelist() {
		t.Fatalf("最初の WatchJobs の応答が %v でした", stream.Err())
	}
	signals <- os.Interrupt
	if err := await(t, result); err != nil {
		t.Fatalf("run の終了処理が %v でした", err)
	}
	if stream.Receive() {
		t.Fatal("終了処理の後も WatchJobs が継続しました")
	}
	srv, err := server.Open(t.Context(), cfg)
	if err != nil {
		t.Fatalf("終了処理の後に Lyell を開き直せませんでした: %v", err)
	}
	// 明示的に設定された blob ディレクトリに, アップロードされたデータが含まれている必要がある.
	mux := http.NewServeMux()
	srv.Register(mux)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, blobPath, nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != blob {
		t.Errorf("開き直した後の blob が %d, %q でした", recorder.Code, recorder.Body.String())
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunDefaultDataDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	want := filepath.Join(home, "studio4-experimental")
	if runtime.GOOS == "darwin" {
		want = filepath.Join(home, "Library", "Application Support", "studio4-experimental")
	}
	output, signals, result := runForTest(t, "127.0.0.1:0", "")
	if got := await(t, output); got != "データディレクトリ: "+want+"\n" {
		t.Fatalf("既定のデータディレクトリの出力が %q でした", got)
	}
	signals <- os.Interrupt
	if err := await(t, result); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(want, "lyell", "lyell.db")); err != nil {
		t.Fatal(err)
	}
}
