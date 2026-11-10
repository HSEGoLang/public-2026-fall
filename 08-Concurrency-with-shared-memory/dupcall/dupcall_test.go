package dupcall

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"hse-go/tools/testtool"
)

func TestCall_Simple(t *testing.T) {
	defer goleak.VerifyNone(t)

	called := 0

	var call Call

	result, err := call.Do(context.Background(), func(_ context.Context) (interface{}, error) {
		called++
		return "ok", nil
	})

	require.NoError(t, err)
	require.Equal(t, "ok", result)
	require.Equal(t, 1, called)

	errFailed := errors.New("failed")

	result, err = call.Do(context.Background(), func(_ context.Context) (interface{}, error) {
		called++
		return nil, errFailed
	})

	require.Equal(t, errFailed, err)
	require.Nil(t, result)
	require.Equal(t, 2, called)
}

type callResult struct {
	value interface{}
	err   error
}

func callAsync(
	ctx context.Context,
	c *Call,
	cb func(context.Context) (interface{}, error),
) <-chan callResult {
	result := make(chan callResult, 1)

	go func() {
		value, err := c.Do(ctx, cb)
		result <- callResult{value: value, err: err}
	}()

	return result
}

func TestCall_NoBusyWait(t *testing.T) {
	defer goleak.VerifyNone(t)

	done := make(chan struct{})

	var wg sync.WaitGroup

	defer func() {
		close(done)
		wg.Wait()
	}()

	var call Call

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, _ = call.Do(context.Background(), func(_ context.Context) (interface{}, error) {
				<-done
				return nil, nil
			})
		}()
	}

	testtool.VerifyNoBusyGoroutines(t)
}

func awaitCall(t *testing.T, result <-chan callResult) callResult {
	t.Helper()

	select {
	case got := <-result:
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("Do did not return")
		return callResult{}
	}
}

func awaitContext(t *testing.T, started <-chan context.Context) context.Context {
	t.Helper()

	select {
	case ctx := <-started:
		return ctx
	case <-time.After(2 * time.Second):
		t.Fatal("callback did not start")
		return nil
	}
}

func TestCall_Dedup(t *testing.T) {
	defer goleak.VerifyNone(t)

	releaseCtx, release := context.WithCancel(context.Background())
	defer release()

	var call Call

	started := make(chan context.Context, 11)
	cb := func(ctx context.Context) (interface{}, error) {
		started <- ctx

		<-releaseCtx.Done()

		return "ok", nil
	}

	results := []<-chan callResult{callAsync(context.Background(), &call, cb)}

	awaitContext(t, started)

	for range 10 {
		results = append(results, callAsync(context.Background(), &call, cb))
	}

	// The first callback stays blocked throughout this observation window.
	// Scheduling may delay peers: this checks overlap when it occurs, without
	// assuming that every peer has entered Do by the end of the window.
	select {
	case <-started:
		t.Fatal("a second callback started while the first was still running")
	case <-time.After(20 * time.Millisecond):
	}

	release()

	for _, result := range results {
		got := awaitCall(t, result)
		require.NoError(t, got.err)
		require.Equal(t, "ok", got.value)
	}
	// Late-scheduled calls may legitimately start a fresh callback after release.
}

func TestCall_HalfCancel(t *testing.T) {
	defer goleak.VerifyNone(t)

	releaseCtx, release := context.WithCancel(context.Background())
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var call Call

	started := make(chan context.Context, 11)
	cb := func(ctx context.Context) (interface{}, error) {
		started <- ctx

		<-releaseCtx.Done()

		return "ok", nil
	}

	waiting := callAsync(context.Background(), &call, cb)
	workCtx := awaitContext(t, started)

	canceling := make([]<-chan callResult, 10)
	for i := range canceling {
		canceling[i] = callAsync(ctx, &call, cb)
	}

	cancel()

	for _, result := range canceling {
		require.ErrorIs(t, awaitCall(t, result).err, context.Canceled)
	}

	require.NoError(t, workCtx.Err(), "the first caller still needs the callback")

	select {
	case <-waiting:
		t.Fatal("the remaining caller returned before the callback finished")
	default:
	}

	release()

	got := awaitCall(t, waiting)
	require.NoError(t, got.err)
	require.Equal(t, "ok", got.value)
}

func TestCall_CancelFirstCaller(t *testing.T) {
	defer goleak.VerifyNone(t)

	releaseCtx, release := context.WithCancel(context.Background())
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var call Call

	started := make(chan context.Context, 2)
	cb := func(ctx context.Context) (interface{}, error) {
		started <- ctx

		<-releaseCtx.Done()

		return "ok", ctx.Err()
	}

	first := callAsync(ctx, &call, cb)

	awaitContext(t, started)

	second := callAsync(context.Background(), &call, cb)

	// Give the second caller an opportunity to join, without relying on it.
	select {
	case <-started:
		t.Fatal("a second callback started while the first was still running")
	case <-time.After(20 * time.Millisecond):
	}

	cancel()
	require.ErrorIs(t, awaitCall(t, first).err, context.Canceled)
	release()

	// Whether the second caller joined earlier or started fresh after cancellation,
	// its uncanceled context must receive a successful callback result.
	got := awaitCall(t, second)
	require.NoError(t, got.err)
	require.Equal(t, "ok", got.value)
}

func TestCall_FullCancel(t *testing.T) {
	defer goleak.VerifyNone(t)

	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()

	// The escape hatch lets a defective implementation finish during cleanup.
	releaseCtx, release := context.WithCancel(context.Background())
	defer release()

	var call Call

	started := make(chan context.Context, 2)
	finished := make(chan struct{}, 2)
	cb := func(ctx context.Context) (interface{}, error) {
		started <- ctx

		select {
		case <-ctx.Done():
		case <-releaseCtx.Done():
		}

		finished <- struct{}{}

		return nil, ctx.Err()
	}

	first := callAsync(firstCtx, &call, cb)
	workCtx := awaitContext(t, started)
	second := callAsync(secondCtx, &call, cb)

	cancelSecond()

	require.ErrorIs(t, awaitCall(t, second).err, context.Canceled)
	require.NoError(t, workCtx.Err(), "the first caller is still waiting")

	cancelFirst()

	require.ErrorIs(t, awaitCall(t, first).err, context.Canceled)

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("the callback did not observe cancellation of its last caller")
	}

	require.ErrorIs(t, workCtx.Err(), context.Canceled)
}

func TestCall_NonBlockingCancel(t *testing.T) {
	defer goleak.VerifyNone(t)

	releaseCtx, release := context.WithCancel(context.Background())
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var call Call

	started := make(chan context.Context, 1)
	cb := func(ctx context.Context) (interface{}, error) {
		started <- ctx
		// Deliberately ignore cancellation until the test releases the work.
		<-releaseCtx.Done()

		return "old", nil
	}

	result := callAsync(ctx, &call, cb)

	awaitContext(t, started)
	cancel()

	require.ErrorIs(t, awaitCall(t, result).err, context.Canceled)

	// A canceled callback may still be exiting; new work must not join it.
	fresh := callAsync(context.Background(), &call, func(_ context.Context) (interface{}, error) {
		return "new", nil
	})
	got := awaitCall(t, fresh)
	require.NoError(t, got.err)
	require.Equal(t, "new", got.value)
}
