package main

import (
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestForcedCleanupWhenHandlersEnd(t *testing.T) {
	canceled := make(chan struct{})
	release := make(chan struct{})
	endHandler := sync.OnceFunc(func() { close(release) })
	defer endHandler()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Shutdown は, ConnState が閉じられたと報告する前に, アイドル状態の接続の追跡をやめる.
		// アイドル状態にならないように, 応答後に接続を閉じる.
		w.Header().Set("Connection", "close")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(canceled)
		<-release
	})
	listener := listenForTest(t)
	signals := make(chan os.Signal, 2)
	cleaned := make(chan struct{}, 2)
	result := make(chan error, 1)
	go func() {
		result <- serve(listener, handler, signals, func() {
			// serve は, 強制終了を選んだ後, 接続を閉じる前にこれを呼ぶ.
			// Server.Close も, ConnState が閉じられたと報告する前に接続の追跡をやめるため, serve が cleanup をスキップすることがある.
			// Close が実行される前に, ハンドラを終了させて cleanup を待つ.
			endHandler()
			select {
			case <-cleaned:
				cleaned <- struct{}{}
			case <-time.After(5 * time.Second):
			}
		}, func() error {
			cleaned <- struct{}{}
			return nil
		}, log.New(io.Discard, "", 0))
	}()

	requestBody(t, "http://"+listener.Addr().String()+"/")
	signals <- os.Interrupt
	await(t, canceled)
	select {
	case err := <-result:
		t.Fatalf("処理中のハンドラがあるまま, 最初のシグナルでサーバが停止しました: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	signals <- syscall.SIGTERM
	if err := await(t, result); err == nil {
		t.Error("serve = nil, want 強制終了のエラー")
	}
	if got := len(cleaned); got != 1 {
		t.Errorf("cleanup の実行回数 = %d, want 1", got)
	}
}

// failAfterFirstListener は, 最初のリクエストが始まった後に, 注入されたエラーを返す.
type failAfterFirstListener struct {
	net.Listener
	accepted bool
	entered  <-chan struct{}
	err      error
}

func (l *failAfterFirstListener) Accept() (net.Conn, error) {
	if l.accepted {
		<-l.entered
		return nil, l.err
	}
	l.accepted = true
	return l.Listener.Accept()
}

func TestServeErrorWaitsForHandler(t *testing.T) {
	entered := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	acceptErr := errors.New("accept failed")
	listener := &failAfterFirstListener{Listener: listenForTest(t), entered: entered, err: acceptErr}
	var handlerFinished atomic.Bool
	cleanedAfterHandler := make(chan bool, 1)
	result := make(chan error, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		close(entered)
		<-r.Context().Done()
		close(canceled)
		<-release
		_, _ = io.WriteString(w, "complete\n")
		handlerFinished.Store(true)
	})
	go func() {
		result <- serve(listener, handler, make(chan os.Signal, 2), func() {}, func() error {
			cleanedAfterHandler <- handlerFinished.Load()
			return nil
		}, log.New(io.Discard, "", 0))
	}()

	body := requestBody(t, "http://"+listener.Addr().String()+"/")
	await(t, canceled)
	select {
	case <-cleanedAfterHandler:
		t.Fatal("ハンドラが終了する前に cleanup が実行されました")
	case <-time.After(150 * time.Millisecond):
	}
	release <- struct{}{}
	if got, err := io.ReadAll(body); err != nil || string(got) != "complete\n" {
		t.Errorf("処理中の応答 = %q, %v, want 完全な応答", got, err)
	}
	if !await(t, cleanedAfterHandler) {
		t.Error("ハンドラが終了する前に cleanup が実行されました")
	}
	if err := await(t, result); !errors.Is(err, acceptErr) {
		t.Errorf("serve = %v, want %v", err, acceptErr)
	}
}
