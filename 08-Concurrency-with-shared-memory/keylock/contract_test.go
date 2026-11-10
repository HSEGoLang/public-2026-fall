package keylock_test

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"hse-go/08-Concurrency-with-shared-memory/keylock"
)

type lockResult struct {
	canceled bool
	unlock   func()
}

func startLockKeys(l *keylock.KeyLock, keys []string, cancel <-chan struct{}) <-chan lockResult {
	finished := make(chan lockResult, 1)

	go func() {
		canceled, unlock := l.LockKeys(keys, cancel)
		finished <- lockResult{canceled: canceled, unlock: unlock}
	}()

	return finished
}

func awaitLockKeys(t *testing.T, finished <-chan lockResult) lockResult {
	t.Helper()

	select {
	case result := <-finished:
		return result
	case <-time.After(time.Second):
		t.Fatal("LockKeys did not return before the test deadline")

		return lockResult{}
	}
}

func observeLockKeysWaiting(t *testing.T, finished <-chan lockResult) {
	t.Helper()

	// This interval gives the call a chance to start, but does not prove that it
	// has acquired any keys internally. The release invariant is checked only
	// after the canceled call actually returns.
	select {
	case result := <-finished:
		if !result.canceled && result.unlock != nil {
			result.unlock()
		}

		t.Fatal("LockKeys returned while a required key was still held")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestKeyLock_AlreadyCanceled(t *testing.T) {
	defer goleak.VerifyNone(t)

	for _, keys := range [][]string{{"free"}, {}, nil} {
		l := keylock.New()
		cancel := make(chan struct{})
		close(cancel)

		result := awaitLockKeys(t, startLockKeys(l, keys, cancel))
		if !result.canceled && result.unlock != nil {
			result.unlock()
		}

		require.True(t, result.canceled, "keys: %v", keys)
		require.Nil(t, result.unlock)

		result = awaitLockKeys(t, startLockKeys(l, keys, nil))
		require.False(t, result.canceled)
		require.NotNil(t, result.unlock)
		result.unlock()
	}
}

func TestKeyLock_DuplicateKeys(t *testing.T) {
	defer goleak.VerifyNone(t)

	l := keylock.New()
	keys := []string{"b", "a", "b", "", "a"}
	original := slices.Clone(keys)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := awaitLockKeys(t, startLockKeys(l, keys, ctx.Done()))
	require.False(t, result.canceled, "duplicates must not lock the call against itself")
	require.NotNil(t, result.unlock)

	defer result.unlock()

	cancel() // Canceling a successful call does not release its keys.

	require.Equal(t, original, keys)

	blockedCtx, stop := context.WithCancel(context.Background())
	defer stop()

	pending := startLockKeys(l, []string{"b"}, blockedCtx.Done())
	observeLockKeysWaiting(t, pending)
	stop()

	blocked := awaitLockKeys(t, pending)
	require.True(t, blocked.canceled)
	require.Nil(t, blocked.unlock)
}

func TestKeyLock_CancellationReleasesKeys(t *testing.T) {
	defer goleak.VerifyNone(t)

	for round := range 5 {
		t.Run(strconv.Itoa(round), func(t *testing.T) {
			l := keylock.New()
			held := awaitLockKeys(t, startLockKeys(l, []string{"b"}, nil))
			require.False(t, held.canceled)
			require.NotNil(t, held.unlock)

			defer held.unlock()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			pending := startLockKeys(l, []string{"c", "a", "b"}, ctx.Done())
			observeLockKeysWaiting(t, pending)
			cancel()

			canceled := awaitLockKeys(t, pending)
			require.True(t, canceled.canceled)
			require.Nil(t, canceled.unlock)

			// The canceled call has returned. It must no longer own any keys.
			retryCtx, stopRetry := context.WithCancel(context.Background())
			defer stopRetry()

			retry := awaitLockKeys(t, startLockKeys(l, []string{"a", "c"}, retryCtx.Done()))
			require.False(t, retry.canceled, "the canceled call retained keys")
			require.NotNil(t, retry.unlock)
			retry.unlock()

			blockedCtx, stopBlocked := context.WithCancel(context.Background())
			defer stopBlocked()

			pending = startLockKeys(l, []string{"b"}, blockedCtx.Done())
			observeLockKeysWaiting(t, pending)
			stopBlocked()

			blocked := awaitLockKeys(t, pending)
			require.True(t, blocked.canceled)
			require.Nil(t, blocked.unlock)
		})
	}
}
