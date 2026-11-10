package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"

	"hse-go/lectures/09-http/simpleserver"
)

func newProxy(target *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(target)
		},
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	backend := httptest.NewServer(simpleserver.Router())
	defer backend.Close()

	target, err := url.Parse(backend.URL)
	if err != nil {
		return err
	}

	gateway := httptest.NewServer(newProxy(target))
	defer gateway.Close()

	resp, err := gateway.Client().Get(gateway.URL + "/pong/gopher")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("%d %s\n", resp.StatusCode, body)

	return nil
}
