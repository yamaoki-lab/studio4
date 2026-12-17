package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func serve(listener net.Listener, handler http.Handler, signals <-chan os.Signal, stopSignals, cleanup func(), logger *log.Logger) error {
	requests, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	// 終わりのないストリームや大きな転送を切断してしまうため, ReadTimeout と WriteTimeout は設定しない.
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return requests },
	}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		cleanup()
		return fmt.Errorf("HTTP サーバの実行に失敗しました: %w", err)
	case <-signals:
	}

	cancelRequests()
	logger.Print("処理中のリクエストの完了を待っています. 残りの接続を直ちに閉じるには, もう一度 Ctrl+C を押してください.")
	cleaned := make(chan struct{})
	forced := make(chan error)
	go func() {
		select {
		case <-signals:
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
	if serveErr := <-served; !errors.Is(serveErr, http.ErrServerClosed) {
		err = errors.Join(err, fmt.Errorf("HTTP サーバの実行に失敗しました: %w", serveErr))
	}
	cleanup()
	close(cleaned)
	if forceErr := <-forced; forceErr != nil {
		return forceErr
	}
	return err
}
