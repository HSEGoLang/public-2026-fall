//go:build !solution

package jsonrpc

import (
	"context"
	"net/http"
)

func MakeHandler(service interface{}) http.Handler {
	_ = service

	panic("implement me")
}

func Call(ctx context.Context, endpoint string, method string, req, rsp interface{}) error {
	_, _, _, _, _ = ctx, endpoint, method, req, rsp

	panic("implement me")
}
