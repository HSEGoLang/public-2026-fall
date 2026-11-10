package customclient

import (
	"net/http"
	"net/http/cookiejar"
	"time"
)

func NewClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 8

	return &http.Client{
		Timeout:   2 * time.Second,
		Transport: transport,
		Jar:       jar,
	}
}
