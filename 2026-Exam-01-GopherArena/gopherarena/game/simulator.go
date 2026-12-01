//go:build !change

package game

import (
	"context"
	"fmt"
)

// LocalSimulator runs only trusted, cooperative Go implementations of Bot.
// Cancellation is checked between calls; an in-process call cannot safely be
// stopped if its bot ignores context. The tournament platform uses processes.
type LocalSimulator struct{}

func (LocalSimulator) Play(ctx context.Context, job Job) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	var players [2]Bot

	for i, factory := range job.Bots {
		if factory == nil {
			return Result{}, fmt.Errorf("player %d: nil bot factory", i)
		}

		players[i] = factory()
		if players[i] == nil {
			return Result{}, fmt.Errorf("player %d: factory returned nil bot", i)
		}
	}

	replay, err := PlayMatch(ctx, job.Seed, players)
	if err != nil {
		return Result{}, err
	}

	result := replay.Result
	result.ID = job.ID

	return result, nil
}

// PlayMatch records a fully owned initial frame and one frame per resolved
// round. Both bots receive independent copies of the same pre-round snapshot.
func PlayMatch(ctx context.Context, seed int64, players [2]Bot) (Replay, error) {
	s := New(seed)
	r := Replay{Version: Version, Frames: []Frame{{State: clone(s)}}}

	for i, bot := range players {
		if bot == nil {
			return r, fmt.Errorf("player %d: nil bot", i)
		}

		if named, ok := bot.(interface{ Name() string }); ok {
			r.Names[i] = named.Name()
		}
	}

	for !s.Finished {
		var actions [2]Action

		for i, bot := range players {
			if err := ctx.Err(); err != nil {
				return r, err
			}

			a, err := bot.Decide(ctx, Observe(s, i))
			if err != nil {
				return r, fmt.Errorf("player %d turn %d: %w", i, s.Turn, err)
			}

			if err := ctx.Err(); err != nil {
				return r, err
			}

			actions[i] = a
		}

		next, events, err := Step(s, actions)
		if err != nil {
			return r, err
		}

		s = next
		r.Frames = append(
			r.Frames,
			Frame{State: clone(s), Actions: actions, Events: append([]Event(nil), events...)},
		)
	}

	r.Result = Outcome(s)

	return r, nil
}
