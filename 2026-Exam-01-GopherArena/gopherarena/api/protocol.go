//go:build !change

// Package api defines the wire format and interfaces for a remote Gopher Arena match.
package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

const (
	GamesPath       = "/api/games"
	MaxBodyBytes    = 1024
	LongPollTimeout = 25 * time.Second
)

const (
	CodeBadRequest       = "bad_request"
	CodeUnauthorized     = "unauthorized"
	CodeNotFound         = "not_found"
	CodeMethodNotAllowed = "method_not_allowed"
	CodeConflict         = "conflict"
	CodeFinished         = "finished"
	CodeUnavailable      = "unavailable"
)

// ErrNotImplemented lets the local UI detect the starter's remote client.
var ErrNotImplemented = errors.New("implement the remote game API")

type CreateRequest struct {
	Seed int64 `json:"seed"`
}

type CreateResponse struct {
	ID     string    `json:"id"`
	Tokens [2]string `json:"tokens"`
}

type StateResponse struct {
	State       game.State     `json:"state"`
	Player      *int           `json:"player,omitempty"`
	Submitted   [2]bool        `json:"submitted"`
	LastActions [2]game.Action `json:"last_actions"`
}

type ActionRequest struct {
	Turn   int         `json:"turn"`
	Action game.Action `json:"action"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// HTTPError carries the status of an unsuccessful request.
type HTTPError struct {
	Status int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d", e.Status)
}

// Transport is scoped to one game and one side. Each call makes one attempt.
type Transport interface {
	// State reads immediately with afterTurn == -1, otherwise it may long-poll.
	State(ctx context.Context, afterTurn int) (StateResponse, error)
	Act(ctx context.Context, turn int, action game.Action) error
}
