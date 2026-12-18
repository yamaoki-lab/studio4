package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

func serve(listener net.Listener, handler http.Handler, signals <-chan os.Signal, stopSignals func(), cleanup func() error, logger *log.Logger) error {
	requests, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	var connections atomic.Int64
	// 終わりのないストリームや大きな転送を切断してしまうため, ReadTimeout と WriteTimeout は設定しない.
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return requests },
		ConnState: func(_ net.Conn, state http.ConnState) {
			switch state {
			case http.StateNew:
				connections.Add(1)
			case http.StateClosed, http.StateHijacked:
				connections.Add(-1)
			}
		},
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	var serveErr error
	select {
	case serveErr = <-served:
	case <-signals:
	}

	cancelRequests()
	logger.Print("処理中のリクエストの完了を待っています. 残りの接続を直ちに閉じるには, もう一度 Ctrl+C を押してください.")
	var forcing atomic.Bool
	cleaned := make(chan struct{})
	forced := make(chan error)
	go func() {
		select {
		case <-signals:
			forcing.Store(true)
			stopSignals()
			// すべての接続を閉じることで, Shutdown も戻るようになる.
			err := server.Close()
			forced <- errors.Join(errors.New("2 回目のシグナルにより強制シャットダウンしました"), err)
		case <-cleaned:
			forced <- nil
		}
	}()

	// ユーザが 2 回目のシグナルを送らない限り重い処理が途中で打ち切られないよう, 期限は設けない.
	err := server.Shutdown(context.Background())
	if serveErr == nil {
		serveErr = <-served
	}
	if !errors.Is(serveErr, http.ErrServerClosed) {
		err = errors.Join(err, fmt.Errorf("HTTP サーバの実行に失敗しました: %w", serveErr))
	}
	// Close はハンドラが戻るのを待たない. Lyell が早期に閉じられないよう, 強制終了の後は
	// すべての接続が終了している場合にのみ後処理を行う.
	if !forcing.Load() || connections.Load() == 0 {
		if cleanupErr := cleanup(); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("cleanup: %w", cleanupErr))
		}
	} else {
		logger.Print("HTTP 接続が終了していないため, 後処理をスキップします")
	}
	close(cleaned)
	return errors.Join(err, <-forced)
}
