package pubsub

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPubSub_unsubscribeAfterClose(t *testing.T) {
	p := NewPubSub()
	sub, err := p.Subscribe("topic", func(interface{}) {})
	require.NoError(t, err)

	checkedClose(t, p)

	const callers = 16

	done := make(chan struct{}, callers)
	for i := 0; i < callers; i++ {
		go func() {
			sub.Unsubscribe()
			sub.Unsubscribe()

			done <- struct{}{}
		}()
	}

	for i := 0; i < callers; i++ {
		waitSignal(t, done)
	}
}

func TestPubSub_subscribeCloseRace(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Repeatedly race the first worker registration with shutdown. Run with -race
	// to catch Add/Wait misuse even when no observable message is lost.
	for i := 0; i < 1000; i++ {
		p := NewPubSub()
		start := make(chan struct{})
		done := make(chan struct{}, 2)
		closeErr := make(chan error, 1)

		go func() {
			<-start

			_, _ = p.Subscribe("topic", func(interface{}) {})

			done <- struct{}{}
		}()

		go func() {
			<-start

			closeErr <- p.Close(ctx)

			done <- struct{}{}
		}()

		close(start)
		waitSignal(t, done)
		waitSignal(t, done)
		require.NoError(t, <-closeErr)
	}
}

func TestPubSub_unsubscribeDrainsQueue(t *testing.T) {
	p := NewPubSub()
	release := make(chan struct{})
	received := make(chan interface{}, 3)

	// Release the callback before cleanup even if an earlier assertion fails.
	defer checkedClose(t, p)
	defer close(release)

	sub, err := p.Subscribe("topic", func(msg interface{}) {
		<-release

		received <- msg
	})
	require.NoError(t, err)
	require.NoError(t, p.Publish("topic", 1))
	require.NoError(t, p.Publish("topic", 2))

	done := make(chan struct{})

	go func() {
		sub.Unsubscribe()
		close(done)
	}()

	waitSignal(t, done)
	require.NoError(t, p.Publish("topic", 3))

	// Function defers release the callback and drain the queue before Cleanup.
	t.Cleanup(func() {
		require.Len(t, received, 2)
		require.Equal(t, 1, <-received)
		require.Equal(t, 2, <-received)
	})
}

func TestPubSub_closeAlreadyCanceled(t *testing.T) {
	p := NewPubSub()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, p.Close(ctx), context.Canceled)

	_, err := p.Subscribe("topic", func(interface{}) {})
	require.Error(t, err)
	require.Error(t, p.Publish("topic", 1))
	require.Error(t, p.Close(context.Background()))
}

func waitSignal(t *testing.T, done <-chan struct{}) {
	t.Helper()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("pubsub operation did not finish")
	}
}
