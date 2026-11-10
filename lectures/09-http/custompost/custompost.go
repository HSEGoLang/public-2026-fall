package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	body := bytes.NewBufferString(`{"message":"ping"}`)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"http://127.0.0.1:8090/echo", body)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println(resp.StatusCode)
	_, err = io.Copy(os.Stdout, resp.Body)

	return err
}
