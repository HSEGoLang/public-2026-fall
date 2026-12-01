//go:build !change

package game

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type botFunc func(context.Context, Observation) (Action, error)

func (f botFunc) Decide(ctx context.Context, o Observation) (Action, error) { return f(ctx, o) }

func waitingBot(
	context.Context,
	Observation,
) (Action, error) {
	return Action{Kind: "wait"}, nil
}

func TestReplayOwnsFramesAndBotSnapshots(t *testing.T) {
	mutator := botFunc(func(_ context.Context, o Observation) (Action, error) {
		o.State.Walls[0].X = 99
		o.State.Beacons[0].X = 99

		return Action{Kind: "wait"}, nil
	})

	replay, err := PlayMatch(context.Background(), 42, [2]Bot{mutator, botFunc(waitingBot)})
	if err != nil {
		t.Fatal(err)
	}

	if len(replay.Frames) < 3 || !replay.Frames[len(replay.Frames)-1].State.Finished {
		t.Fatal("replay did not complete")
	}

	initial := New(42)
	if !reflect.DeepEqual(replay.Frames[0].State, initial) {
		t.Fatal("bot corrupted initial replay state")
	}

	before := clone(replay.Frames[1].State)
	replay.Frames[0].State.Walls[0].X = 88

	replay.Frames[0].State.Beacons[0].X = 88
	if !reflect.DeepEqual(before, replay.Frames[1].State) {
		t.Fatal("replay frames share mutable slices")
	}
}

func TestSimulatorCreatesFreshBotsAndPreservesJobID(t *testing.T) {
	created := 0
	factory := func() Bot {
		created++
		return botFunc(waitingBot)
	}

	job := Job{ID: 123, Seed: 7, Bots: [2]Factory{factory, factory}}
	for range 2 {
		result, err := (LocalSimulator{}).Play(context.Background(), job)
		if err != nil {
			t.Fatal(err)
		}

		if result.ID != 123 || result.Seed != 7 || result.Turns == 0 {
			t.Fatalf("bad result: %+v", result)
		}
	}

	if created != 4 {
		t.Fatalf("created %d bots, expected 4", created)
	}
}

func TestCancellationDoesNotStartOrContinueBotCalls(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0

	bot := botFunc(
		func(context.Context, Observation) (Action, error) { calls++; return Action{Kind: "wait"}, nil },
	)
	if _, err := PlayMatch(ctx, 7, [2]Bot{bot, bot}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled match error: %v", err)
	}

	if calls != 0 {
		t.Fatal("cancelled match ran a bot")
	}

	ctx, cancel = context.WithCancel(context.Background())

	first := botFunc(
		func(context.Context, Observation) (Action, error) { cancel(); return Action{Kind: "wait"}, nil },
	)
	if _, err := PlayMatch(ctx, 7, [2]Bot{first, bot}); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-call cancellation error: %v", err)
	}

	if calls != 0 {
		t.Fatal("cancellation ran the second bot")
	}
}

func TestBotErrorAndMalformedActionReturnError(t *testing.T) {
	want := errors.New("bot failed")

	bad := botFunc(func(context.Context, Observation) (Action, error) { return Action{}, want })
	if _, err := PlayMatch(
		context.Background(),
		0,
		[2]Bot{bad, botFunc(waitingBot)},
	); !errors.Is(
		err,
		want,
	) {
		t.Fatalf("lost bot error: %v", err)
	}

	bad = botFunc(
		func(context.Context, Observation) (Action, error) { return Action{Kind: "bad"}, nil },
	)
	if _, err := PlayMatch(context.Background(), 0, [2]Bot{bad, botFunc(waitingBot)}); err == nil {
		t.Fatal("invalid action must fail")
	}

	if _, err := (LocalSimulator{}).Play(context.Background(), Job{}); err == nil {
		t.Fatal("nil factories must fail")
	}
}
