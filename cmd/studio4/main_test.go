package main

import (
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestDefaultListen(t *testing.T) {
	host, port, err := net.SplitHostPort(defaultListen)
	if err != nil || host != "" || port != "3579" {
		t.Fatalf("既定の待受アドレス = %q, すべてのインタフェースのポート 3579 を期待しました", defaultListen)
	}
}

func TestRunOccupiedPort(t *testing.T) {
	listener := listenForTest(t)
	dataDir := filepath.Join(t.TempDir(), "data")
	err := run(listener.Addr().String(), dataDir, http.NotFoundHandler(), io.Discard, log.New(io.Discard, "", 0), make(chan os.Signal, 2))
	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "listen" {
		t.Fatalf("使用中ポートでの実行 = %v, 待受エラーを期待しました", err)
	}
	if _, err := os.Stat(dataDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("待ち受けに失敗した後のデータディレクトリの状態が %v でした. 期待値は存在しないことです", err)
	}
}

func TestRunServesUntilSignal(t *testing.T) {
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			// これがないと, run が登録していないシグナルを受け取った時に, テストが失敗するのではなくテストプロセスが終了してしまう.
			guard := make(chan os.Signal, 1)
			signal.Notify(guard, sig)
			defer signal.Stop(guard)

			dataDir := t.TempDir()
			output, signals, result := runForTest(t, "127.0.0.1:0", dataDir)
			if got := await(t, output); got != "データディレクトリ: "+dataDir+"\n" {
				t.Fatalf("データディレクトリの出力が %q でした", got)
			}
			for range 2 {
				url, _, _ := strings.Cut(await(t, output), " ")
				body, err := io.ReadAll(requestBody(t, url))
				if err != nil || !strings.HasPrefix(string(body), productName+"\n") {
					t.Fatalf("出力された URL %q からのレスポンス = %q, %v", url, body, err)
				}
			}

			if runtime.GOOS == "windows" {
				// Windows ではこれらのシグナルをテストプロセスに送信できない.
				signals <- sig
			} else {
				process, err := os.FindProcess(os.Getpid())
				if err != nil {
					t.Fatal(err)
				}
				if err := process.Signal(sig); err != nil {
					t.Fatal(err)
				}
			}
			if err := await(t, result); err != nil {
				t.Fatalf("%v の後の run = %v, want nil", sig, err)
			}
		})
	}
}

// chanWriter は各 Write を 1 つの文字列として送る.
type chanWriter chan string

func (w chanWriter) Write(p []byte) (int, error) {
	w <- string(p)
	return len(p), nil
}

func listenForTest(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

// runForTest は Windows でも操作できるシグナルチャネルを使って run を起動する.
func runForTest(t *testing.T, address, dataDir string) (chanWriter, chan<- os.Signal, <-chan error) {
	t.Helper()
	output := make(chanWriter, 3)
	signals := make(chan os.Signal, 2)
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- run(address, dataDir, rootHandler(buildVersion()), output, log.New(io.Discard, "", 0), signals)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
			return
		default:
		}
		for range 2 {
			select {
			case signals <- os.Interrupt:
			default:
			}
		}
		select {
		case <-done:
		case <-time.After(testTimeout):
			t.Error("テストの後処理中に run が停止しませんでした")
		}
	})
	return output, signals, result
}
