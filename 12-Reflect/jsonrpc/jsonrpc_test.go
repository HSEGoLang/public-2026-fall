package jsonrpc

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type testService struct{}

func (*testService) Name() string {
	return "calculator"
}

type (
	PingRequest  struct{}
	PingResponse struct{}
)

func (*testService) Ping(_ context.Context, _ *PingRequest) (*PingResponse, error) {
	return &PingResponse{}, nil
}

type (
	AddRequest  struct{ A, B int }
	AddResponse struct{ Sum int }
)

func (*testService) Add(_ context.Context, req *AddRequest) (*AddResponse, error) {
	return &AddResponse{Sum: req.A + req.B}, nil
}

type (
	ErrorRequest  struct{}
	ErrorResponse struct{}
)

func (*testService) Error(_ context.Context, _ *ErrorRequest) (*ErrorResponse, error) {
	return nil, fmt.Errorf("cache is empty")
}

func TestJSONRPC(t *testing.T) {
	server := httptest.NewServer(MakeHandler(&testService{}))
	defer server.Close()

	ctx := context.Background()

	t.Run("Ping", func(t *testing.T) {
		var (
			req PingRequest
			rsp PingResponse
		)

		require.NoError(t, Call(ctx, server.URL, "Ping", &req, &rsp))
	})

	t.Run("Add", func(t *testing.T) {
		var (
			req = AddRequest{A: 1, B: 2}
			rsp AddResponse
		)

		require.NoError(t, Call(ctx, server.URL, "Add", &req, &rsp))
		require.Equal(t, 3, rsp.Sum)
	})

	t.Run("Error", func(t *testing.T) {
		var (
			req ErrorRequest
			rsp ErrorResponse
		)

		err := Call(ctx, server.URL, "Error", &req, &rsp)
		require.Error(t, err)
		require.Contains(t, err.Error(), "cache is empty")
	})
}

func TestHandlerRejectsInvalidRequest(t *testing.T) {
	handler := MakeHandler(&testService{})

	for _, tc := range []struct {
		path string
		body string
		code int
	}{
		{path: "/Name", body: `{}`, code: http.StatusNotFound},
		{path: "/Add", body: `{"A":"bad"}`, code: http.StatusBadRequest},
	} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
		handler.ServeHTTP(recorder, request)
		require.Equal(t, tc.code, recorder.Code)
	}
}
