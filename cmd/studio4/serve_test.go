package main

import (
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/yamaoki-lab/lyell/server"
)

// 新しい SQLite データベースを開く処理は, 低速なディスクでは数秒かかることがある.
const testTimeout = 30 * time.Second

func TestServerTimeouts(t *testing.T) {
	servers := make(chan *http.Server, 1)
	url, signals, result := serveForTest(t, func(w http.ResponseWriter, r *http.Request) {
		servers <- r.Context().Value(http.ServerContextKey).(*http.Server)
	})
	requestBody(t, url)
	server := await(t, servers)
	if server.ReadHeaderTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout は %v ですが, 上限が必要です", server.ReadHeaderTimeout)
	}
	// どちらの上限も, 終了しないストリームや大きな転送を途中で切断してしまう.
	if server.ReadTimeout != 0 || server.WriteTimeout != 0 {
		t.Errorf("ReadTimeout は %v, WriteTimeout は %v ですが, 上限がないことが必要です", server.ReadTimeout, server.WriteTimeout)
	}
	signals <- os.Interrupt
	checkShutdown(t, result, false)
}

func TestShutdownEndsStream(t *testing.T) {
	url, signals, result := serveForTest(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ready\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})

	body := requestBody(t, url)
	signals <- os.Interrupt
	if got, err := io.ReadAll(body); err != nil || string(got) != "ready\n" {
		t.Fatalf("ストリームの終端 = %q, %v", got, err)
	}
	checkShutdown(t, result, false)
}

func TestShutdownFinishesActiveResponse(t *testing.T) {
	ready := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	url, signals, result := serveForTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(ready)
		<-release
		_, _ = io.WriteString(w, "complete\n")
	})

	body := requestBody(t, url)
	signals <- syscall.SIGTERM
	await(t, ready)
	release <- struct{}{}
	if got, err := io.ReadAll(body); err != nil || string(got) != "complete\n" {
		t.Fatalf("処理中のレスポンス = %q, %v", got, err)
	}
	checkShutdown(t, result, false)
}

func TestCleanupWaitsForActiveResponse(t *testing.T) {
	dir := t.TempDir()
	cfg := server.Config{DBPath: filepath.Join(dir, "lyell.db"), BlobDir: filepath.Join(dir, "blobs")}
	srv, err := server.Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	closeLyell := sync.OnceValue(srv.Close)
	t.Cleanup(func() { _ = closeLyell() })
	listener := &closeNotifyListener{Listener: listenForTest(t), closed: make(chan struct{})}
	var finished atomic.Bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		// Shutdown は最初にリスナを閉じるため, Shutdown より前に実行される cleanup から見ると, このハンドラは必ず未完了の状態である.
		<-listener.closed
		// RegisterOnShutdown のコールバックも, リスナが閉じた後に実行される.
		// 早すぎる cleanup を検知できるよう, 応答を十分な時間だけ処理中のままにしておく.
		time.Sleep(150 * time.Millisecond)
		finished.Store(true)
	})
	signals := make(chan os.Signal, 2)
	cleanedAfterResponse := make(chan bool, 1)
	result := make(chan error, 1)
	go func() {
		result <- serve(listener, handler, signals, func() {}, func() error {
			cleanedAfterResponse <- finished.Load()
			return closeLyell()
		}, log.New(io.Discard, "", 0))
	}()

	requestBody(t, "http://"+listener.Addr().String()+"/")
	signals <- os.Interrupt
	if !await(t, cleanedAfterResponse) {
		t.Error("処理中のレスポンスが完了する前に cleanup が実行されました")
	}
	if err := await(t, result); err != nil {
		t.Fatalf("serve = %v, want nil", err)
	}
	reopened, err := server.Open(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Lyell を開き直せませんでした: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSecondSignalForcesShutdown(t *testing.T) {
	canceled := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	url, signals, result := serveForTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(canceled)
		<-release
	})

	body := requestBody(t, url)
	signals <- os.Interrupt
	await(t, canceled)
	select {
	case outcome := <-result:
		t.Fatalf("最初のシグナル後に処理中のハンドラがある状態でサーバが終了しました: %+v", outcome)
	case <-time.After(150 * time.Millisecond):
	}
	signals <- syscall.SIGTERM
	checkShutdown(t, result, true)
	if _, err := io.ReadAll(body); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("強制シャットダウン時の読み取り = %v, 途中で切れたレスポンスを期待しました", err)
	}
}

type closeNotifyListener struct {
	net.Listener
	once   sync.Once
	closed chan struct{}
}

func (l *closeNotifyListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return l.Listener.Close()
}

type shutdownResult struct {
	err      error
	stopped  bool
	cleanups int
}

func serveForTest(t *testing.T, handler http.HandlerFunc) (string, chan<- os.Signal, <-chan shutdownResult) {
	t.Helper()
	listener := listenForTest(t)
	signals := make(chan os.Signal, 2)
	result := make(chan shutdownResult, 1)
	go func() {
		var outcome shutdownResult
		outcome.err = serve(listener, handler, signals, func() {
			outcome.stopped = true
		}, func() error {
			outcome.cleanups++
			return nil
		}, log.New(io.Discard, "", 0))
		result <- outcome
	}()
	t.Cleanup(func() {
		select {
		case signals <- os.Interrupt:
		default:
		}
		select {
		case signals <- os.Interrupt:
		default:
		}
	})
	return "http://" + listener.Addr().String() + "/", signals, result
}

func requestBody(t *testing.T, url string) io.ReadCloser {
	t.Helper()
	client := &http.Client{Timeout: testTimeout}
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response.Body
}

func checkShutdown(t *testing.T, result <-chan shutdownResult, forced bool) {
	t.Helper()
	outcome := await(t, result)
	wantCleanups := 1
	if forced {
		wantCleanups = 0 // 接続を閉じた後もハンドラはまだ実行中である.
	}
	if (outcome.err != nil) != forced || outcome.stopped != forced || outcome.cleanups != wantCleanups {
		t.Fatalf("終了処理 (forced = %t) が %+v でした. 期待値は後処理 %d 回と, 強制終了時のみシグナル処理が停止することです", forced, outcome, wantCleanups)
	}
}

func await[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(testTimeout):
		t.Fatal("サーバの待機がタイムアウトしました")
		var zero T
		return zero
	}
}

func TestCleanupError(t *testing.T) {
	for _, tc := range []struct {
		name  string
		force bool
	}{{"graceful", false}, {"forced", true}} {
		t.Run(tc.name, func(t *testing.T) {
			listener := listenForTest(t)
			signals := make(chan os.Signal, 2)
			entered := make(chan struct{})
			release := make(chan struct{})
			defer close(release)
			stopped := make(chan struct{})
			result := make(chan error, 1)
			closeErr := errors.New("後処理に失敗しました")
			go func() {
				result <- serve(listener, http.NotFoundHandler(), signals, func() { close(stopped) }, func() error {
					close(entered)
					<-release
					return closeErr
				}, log.New(io.Discard, "", 0))
			}()
			signals <- os.Interrupt
			await(t, entered)
			if tc.force {
				signals <- os.Interrupt
				await(t, stopped)
			}
			release <- struct{}{}
			if err := await(t, result); !errors.Is(err, closeErr) {
				t.Fatalf("serve が %v でした. 期待値は後処理のエラーです", err)
			}
		})
	}
}
