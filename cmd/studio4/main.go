package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/yamaoki-lab/lyell/server"

	"github.com/yamaoki-lab/studio4/web"
)

const defaultListen = ":3579"

func main() {
	address := flag.String("listen", defaultListen, "HTTP 待受アドレス (host:port)")
	dataDir := flag.String("data", "", "データディレクトリ (既定値は OS のユーザデータディレクトリ)")
	flag.Parse()

	if err := run(*address, *dataDir, siteHandler(web.Files()), os.Stdout, log.Default(), make(chan os.Signal, 2)); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(address, dataDir string, site http.Handler, output io.Writer, logger *log.Logger, signals chan os.Signal) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("%s での待ち受けに失敗しました: %w", address, err)
	}
	defer func() { _ = listener.Close() }()

	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	stopSignals := func() { signal.Stop(signals) }
	defer stopSignals()

	dataDir, err = resolveDataDir(dataDir)
	if err != nil {
		return fmt.Errorf("データディレクトリを解決できませんでした: %w", err)
	}
	lyellDir := filepath.Join(dataDir, "lyell")
	blobDir := filepath.Join(lyellDir, "blobs")
	if err := os.MkdirAll(blobDir, 0o700); err != nil {
		return fmt.Errorf("データディレクトリ内に Lyell 用のディレクトリを作成できませんでした: %w", err)
	}
	srv, err := server.Open(context.Background(), server.Config{
		DBPath:  filepath.Join(lyellDir, "lyell.db"),
		BlobDir: blobDir,
		Logger:  slog.New(slog.NewTextHandler(os.Stderr, nil)),
	})
	if err != nil {
		return fmt.Errorf("データディレクトリの Lyell を開けませんでした: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", site)
	srv.Register(mux)

	_, _ = fmt.Fprintf(output, "データディレクトリ: %s\n", dataDir)
	for _, url := range listeningURLs(listener.Addr().(*net.TCPAddr), logger) {
		_, _ = fmt.Fprintf(output, "%s を開いてください\n", url)
	}
	return serve(listener, mux, signals, stopSignals, srv.Close, logger)
}
