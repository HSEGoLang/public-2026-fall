//go:build !change

package gopherarena_test

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"reflect"
	"runtime/debug"
	"slices"
	"sync"
	"testing"
	"time"

	arena "hse-go/2026-Exam-01-GopherArena/gopherarena"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/bots"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func TestMain(m *testing.M) {
	flag.Parse()

	filtered := false

	flag.Visit(func(f *flag.Flag) {
		if f.Name == "test.run" || f.Name == "test.skip" {
			filtered = true
		}
	})

	if filtered {
		os.Exit(m.Run())
	}

	raceSuffix := ""

	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "-race" && setting.Value == "true" {
				raceSuffix = " (-race)"
				break
			}
		}
	}

	_ = flag.Set("test.skip", "^TestAdvanced")

	baseCode := m.Run()
	if baseCode == 0 {
		fmt.Println("=== БАЗА: все тесты пройдены" + raceSuffix)
	} else {
		fmt.Println("=== БАЗА: есть упавшие тесты" + raceSuffix)
	}

	if raceSuffix == "" {
		fmt.Println("=== УСЛОЖНЕНИЕ: не запускалось, запустите go test -race")
		os.Exit(baseCode)
	}

	_ = flag.Set("test.skip", "")
	_ = flag.Set("test.run", "^TestAdvanced")

	advancedCode := m.Run()
	if advancedCode == 0 {
		fmt.Println("=== УСЛОЖНЕНИЕ: все тесты пройдены")
	} else {
		fmt.Println("=== УСЛОЖНЕНИЕ: есть упавшие тесты")
	}

	os.Exit(max(baseCode, advancedCode))
}

type simulatorFunc func(context.Context, game.Job) (game.Result, error)

func (f simulatorFunc) Play(ctx context.Context, job game.Job) (game.Result, error) {
	return f(ctx, job)
}

func TestBaseBatchEmptyAndInvalidWorkers(t *testing.T) {
	sim := simulatorFunc(func(context.Context, game.Job) (game.Result, error) {
		return game.Result{}, errors.New("empty batch must not call Play")
	})
	for _, workers := range []int{-1, 0} {
		if _, err := arena.RunBatch(context.Background(), nil, workers, sim); err == nil {
			t.Errorf("workers=%d: expected an error even for empty input", workers)
		}
	}

	got, err := arena.RunBatch(context.Background(), nil, 3, sim)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty batch = %v, %v", got, err)
	}
}

func TestBaseBatchPreservesInputOrderAndSimulatorResults(t *testing.T) {
	jobs := []game.Job{{ID: 9, Seed: 1}, {ID: 9, Seed: 2}, {ID: -3, Seed: 3}}
	snapshot := append([]game.Job(nil), jobs...)
	expected := []game.Result{
		{ID: 109, Seed: 1, Winner: 1},
		{ID: 109, Seed: 2, Winner: 1},
		{ID: 97, Seed: 3, Winner: 1},
	}

	var mu sync.Mutex

	calls := make(map[int64]int)

	got, err := arena.RunBatch(
		context.Background(),
		jobs,
		2,
		simulatorFunc(func(_ context.Context, job game.Job) (game.Result, error) {
			mu.Lock()
			calls[job.Seed]++
			mu.Unlock()

			return game.Result{ID: job.ID + 100, Seed: job.Seed, Winner: 1}, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("results = %#v, want %#v", got, expected)
	}

	if !reflect.DeepEqual(jobs, snapshot) {
		t.Fatal("RunBatch modified input jobs")
	}

	for _, job := range jobs {
		if calls[job.Seed] != 1 {
			t.Errorf("seed=%d called %d times", job.Seed, calls[job.Seed])
		}
	}
}

func TestBaseBatchStartsAvailableWorkers(t *testing.T) {
	const workers = 3

	started := make(chan int, workers+1)
	release := make(chan struct{})

	var once sync.Once

	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	finished := make(chan error, 1)

	go func() {
		_, err := arena.RunBatch(ctx, []game.Job{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}, workers,
			simulatorFunc(func(ctx context.Context, job game.Job) (game.Result, error) {
				started <- job.ID

				select {
				case <-ctx.Done():
					return game.Result{}, ctx.Err()
				case <-release:
					return game.Result{ID: job.ID}, nil
				}
			}))
		finished <- err
	}()

	for range workers {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("RunBatch did not use all available workers")
		}
	}

	unblock()

	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("RunBatch did not finish")
	}
}

func TestBaseBotReturnsLegalActions(t *testing.T) {
	for seed := int64(0); seed < 8; seed++ {
		state := game.New(seed)

		for player := range 2 {
			bot := arena.NewBot()
			if bot == nil {
				t.Fatal("NewBot returned nil")
			}

			action, err := bot.Decide(context.Background(), game.Observe(state, player))
			if err != nil {
				t.Fatalf("seed=%d player=%d: %v", seed, player, err)
			}

			if !game.Valid(action) {
				t.Fatalf("invalid action %#v", action)
			}
		}
	}
}

func TestBaseBotMakesProgressInSimplePositions(t *testing.T) {
	tests := []struct {
		name        string
		player      int
		position    game.Point
		opponent    game.Point
		energy      int
		wantActions []game.Action
	}{
		{
			name:     "approach from the left",
			position: game.Point{X: 3, Y: 5},
			opponent: game.Point{X: 9, Y: 9},
			energy:   4,
			wantActions: []game.Action{
				{Kind: "move", Direction: "right"},
				{Kind: "dash", Direction: "right"},
			},
		},
		{
			name:     "approach from the right",
			player:   1,
			position: game.Point{X: 7, Y: 5},
			opponent: game.Point{X: 1, Y: 9},
			energy:   4,
			wantActions: []game.Action{
				{Kind: "move", Direction: "left"},
				{Kind: "dash", Direction: "left"},
			},
		},
		{
			name:        "recharge on the beacon",
			position:    game.Point{X: 5, Y: 5},
			opponent:    game.Point{X: 9, Y: 9},
			wantActions: []game.Action{{Kind: "rest"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := game.New(1)
			state.Walls = nil
			state.Fighters[tt.player].Position = tt.position
			state.Fighters[tt.player].Energy = tt.energy
			state.Fighters[1-tt.player].Position = tt.opponent

			action, err := arena.NewBot().Decide(t.Context(), game.Observe(state, tt.player))
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Contains(tt.wantActions, action) {
				t.Fatalf("got action %#v, want one of %#v", action, tt.wantActions)
			}
		})
	}
}

func TestBaseBotReproducesMatchDuringParallelPlay(t *testing.T) {
	playMatch := func(t *testing.T, seed int64, player int) game.Replay {
		t.Helper()

		opponent, err := bots.New("baseline")
		if err != nil {
			t.Fatal(err)
		}

		players := [2]game.Bot{}
		players[player] = arena.NewBot()
		players[1-player] = opponent

		replay, err := game.PlayMatch(t.Context(), seed, players)
		if err != nil {
			t.Fatal(err)
		}

		return replay
	}
	for _, match := range []struct {
		name   string
		seed   int64
		player int
	}{
		{name: "left", seed: 15, player: 0},
		{name: "right", seed: 29, player: 1},
	} {
		t.Run(match.name, func(t *testing.T) {
			want := playMatch(t, match.seed, match.player)

			t.Parallel()

			got := playMatch(t, match.seed, match.player)
			if len(got.Frames) != len(want.Frames) || got.Result != want.Result {
				t.Fatalf(
					"result changed between matches: got %#v, want %#v",
					got.Result,
					want.Result,
				)
			}

			for i, frame := range got.Frames {
				if frame.Actions != want.Frames[i].Actions {
					t.Fatalf(
						"turn %d: actions %#v, want %#v",
						i,
						frame.Actions,
						want.Frames[i].Actions,
					)
				}
			}
		})
	}
}

func TestBaseBotRespectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := arena.NewBot().Decide(ctx, game.Observe(game.New(1), 0))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
