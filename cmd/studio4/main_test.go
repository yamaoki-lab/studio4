package main

import (
	"errors"
	"io"
	"log"
	"net"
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

func listenForTest(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}
