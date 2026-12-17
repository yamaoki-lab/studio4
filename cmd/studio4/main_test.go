package main

import (
	"errors"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

func TestDefaultListen(t *testing.T) {
	host, port, err := net.SplitHostPort(defaultListen)
	if err != nil || host != "" || port != "3579" {
		t.Fatalf("既定の待受アドレス = %q, すべてのインタフェースのポート 3579 を期待しました", defaultListen)
	}
}

func TestRunOccupiedPort(t *testing.T) {
	listener := listenForTest(t)
	err := run(listener.Addr().String(), io.Discard, log.New(io.Discard, "", 0))
	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "listen" {
		t.Fatalf("使用中ポートでの実行 = %v, 待受エラーを期待しました", err)
	}
}

func TestRunServesUntilSignal(t *testing.T) {
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			// これがないと, run が登録していないシグナルを受け取った時に, テストが失敗するのではなくテストプロセスが終了してしまう.
			guard := make(chan os.Signal, 1)
			signal.Notify(guard, sig)
			defer signal.Stop(guard)

			output := make(chanWriter, 2)
			result := make(chan error, 1)
			go func() { result <- run("127.0.0.1:0", output, log.New(io.Discard, "", 0)) }()
			for range 2 {
				url, _, _ := strings.Cut(await(t, output), " ")
				body, err := io.ReadAll(requestBody(t, url))
				if err != nil || !strings.HasPrefix(string(body), productName+"\n") {
					t.Fatalf("出力された URL %q からのレスポンス = %q, %v", url, body, err)
				}
			}

			if runtime.GOOS == "windows" {
				// Windows ではこれらのシグナルをプロセスに送れないため, テストプロセスが終了するまでサーバは動作し続ける.
				return
			}
			process, err := os.FindProcess(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			if err := process.Signal(sig); err != nil {
				t.Fatal(err)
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
