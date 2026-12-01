//go:build !solution

// Package gopherarena contains the student solution.
package gopherarena

import (
	"context"
	"net/http"
	"time"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

// NewBot returns a fresh strategy instance for one match.
func NewBot() game.Bot {
	panic("implement NewBot")
}

// RunBatch runs jobs with a bounded worker pool and returns successful results
// in input order. On error it cancels the remaining work and waits for workers.
func RunBatch(
	ctx context.Context,
	jobs []game.Job,
	workers int,
	sim game.Simulator,
) ([]game.Result, error) {
	_, _, _, _ = ctx, jobs, workers, sim

	panic("implement RunBatch")
}

// NewServer provides the game HTTP API. The starter signals absence with nil.
func NewServer(_ context.Context, _ time.Duration) http.Handler {
	return nil
}

// NewHTTPTransport creates a transport for a single side of a remote game.
func NewHTTPTransport(_, _ string, _ *http.Client) (api.Transport, error) {
	return nil, api.ErrNotImplemented
}

// PlayRemote plays a complete remote game with the given bot.
func PlayRemote(_ context.Context, _ api.Transport, _ game.Bot) (game.Result, error) {
	return game.Result{}, api.ErrNotImplemented
}
