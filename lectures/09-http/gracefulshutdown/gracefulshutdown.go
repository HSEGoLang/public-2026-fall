package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hse-go/lectures/09-http/simpleserver"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	stop, restore := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer restore()

	srv := &http.Server{Addr: "127.0.0.1:8090", Handler: simpleserver.Router()}

	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}

	fmt.Println("listening on", srv.Addr)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(listener) }()

	select {
	case err := <-serveErr:
		return err
	case <-stop.Done():
		restore()
		return shutdown(srv, serveErr)
	}
}

func shutdown(srv *http.Server, serveErr <-chan error) error {
	fmt.Println("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return err
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	fmt.Println("server stopped")

	return nil
}
