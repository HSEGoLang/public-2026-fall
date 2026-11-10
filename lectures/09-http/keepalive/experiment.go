package keepalive

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strconv"
	"strings"
)

func Run(newClients bool, readBody bool) error {
	payload := strings.Repeat("pong", 128<<10)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = io.WriteString(w, payload)
	}))
	defer srv.Close()

	shared := srv.Client()
	for i := 0; i < 2; i++ {
		client := shared
		if newClients {
			// Both zero-value clients use the same http.DefaultTransport.
			client = &http.Client{}
		}

		if err := get(client, srv.URL, readBody); err != nil {
			return err
		}
	}

	return nil
}

func get(client *http.Client, url string, readBody bool) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	trace := &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			fmt.Printf("reused: %t\n", info.Reused)
		},
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if readBody {
		_, err = io.Copy(io.Discard, resp.Body)
	}

	return err
}
