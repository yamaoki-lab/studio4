package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

const defaultListen = ":3579"

func main() {
	address := flag.String("listen", defaultListen, "HTTP 待受アドレス (host:port)")
	flag.Parse()

	if err := run(*address, os.Stdout, log.Default()); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(address string, output io.Writer, logger *log.Logger) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("%s での待ち受けに失敗しました: %w", address, err)
	}

	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	stopSignals := func() { signal.Stop(signals) }
	defer stopSignals()

	for _, url := range listeningURLs(listener.Addr().(*net.TCPAddr), logger) {
		_, _ = fmt.Fprintf(output, "%s を開いてください\n", url)
	}
	return serve(listener, rootHandler(buildVersion()), signals, stopSignals, func() {
		// HTTP のシャットダウン後にここで Lyell サーバを閉じる.
	}, logger)
}
