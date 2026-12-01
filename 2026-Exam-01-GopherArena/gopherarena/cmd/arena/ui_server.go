//go:build !change

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/web"
)

type uiOptions struct {
	DataDir     string
	Origin      string
	TurnTimeout time.Duration
	StudentBot  game.Factory
	NewServer   func(context.Context, time.Duration) http.Handler
	RemotePlay  func(context.Context, string, string, game.Bot) (game.Result, error)
}

func serveUI(ctx context.Context, args []string, options uiOptions) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8087", "loopback address")
	data := fs.String("data", "arena-data", "replay directory")

	turnTimeout := fs.Duration("turn-timeout", time.Minute, "API round timeout (0 disables it)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 0 || *turnTimeout < 0 {
		return errors.New("serve expects flags only and a nonnegative turn timeout")
	}

	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		return err
	}

	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("viewer binds only to a numeric loopback address")
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	options.DataDir = *data
	options.TurnTimeout = *turnTimeout
	options.Origin = (&url.URL{Scheme: "http", Host: listener.Addr().String()}).String()

	srv := &http.Server{
		Handler:           newUIHandler(ctx, options),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      api.LongPollTimeout + 5*time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	shutdown := make(chan struct{})

	stop := context.AfterFunc(ctx, func() {
		defer close(shutdown)

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		if srv.Shutdown(shutdownCtx) != nil {
			_ = srv.Close()
		}
	})
	defer stop()

	fmt.Printf("Gopher Arena: %s\nLocal practice and replay viewer.\n", options.Origin)

	err = srv.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		<-shutdown

		return nil
	}

	return err
}

var replayFilename = regexp.MustCompile(`^(demo|match-([a-f0-9]{16}-)?[0-9]{6})\.json$`)

func newUIHandler(ctx context.Context, options uiOptions) http.Handler {
	mux := http.NewServeMux()
	apiServer := registerGames(ctx, mux, options)

	mux.HandleFunc("GET /ui/preview", previewMap)

	mux.HandleFunc("GET /api/replay", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("file")
		if !replayFilename.MatchString(name) {
			http.Error(w, "invalid replay filename", 400)
			return
		}

		serveData(w, options.DataDir, name)
	})

	for _, asset := range []struct {
		pattern, name, contentType string
	}{
		{"GET /{$}", "index.html", "text/html; charset=utf-8"},
		{"GET /app.css", "app.css", "text/css; charset=utf-8"},
		{"GET /app.js", "app.js", "text/javascript; charset=utf-8"},
	} {
		mux.HandleFunc(asset.pattern, func(w http.ResponseWriter, _ *http.Request) {
			b, err := web.Files.ReadFile(asset.name)
			if err != nil {
				http.Error(w, "asset unavailable", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", asset.contentType)
			_, _ = w.Write(b)
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().
			Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		// Pass the original path to the student handler so ServeMux never
		// redirects an invalid protocol route before the handler sees it.
		if apiServer != nil && isProtocolRequest(r.URL.Path) {
			apiServer.ServeHTTP(w, r)
			return
		}

		mux.ServeHTTP(w, r)
	})
}

func previewMap(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()["seed"]
	if len(values) != 1 {
		http.Error(w, "Укажите одно значение seed.", http.StatusBadRequest)
		return
	}

	seed, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		http.Error(w, "Seed должен быть целым числом.", http.StatusBadRequest)
		return
	}

	writeJSON(w, game.New(seed))
}

func isProtocolRequest(path string) bool {
	return path != "/api/replay" && (path == "/api" || strings.HasPrefix(path, "/api/"))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

func serveData(w http.ResponseWriter, dir, name string) {
	path := filepath.Join(dir, name)

	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		http.Error(w, "results not available", 404)
		return
	}

	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "results not available", 404)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = io.Copy(w, io.LimitReader(f, 4<<20))
}
