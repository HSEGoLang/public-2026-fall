//go:build !change

package pubsub

import "context"

// MsgHandler processes messages sequentially for one subscription.
// The callback must return normally and must not call Close on its own PubSub.
type MsgHandler func(msg interface{})

type Subscription interface {
	// Unsubscribe stops accepting new messages for this subscription.
	// Already queued messages are still delivered; this call does not wait for them.
	// Repeated and concurrent calls are safe, including calls after PubSub.Close.
	Unsubscribe()
}

// PubSub methods may be called concurrently.
type PubSub interface {
	// Subscribe creates an asynchronous queue subscriber on the given subject.
	// It returns an error after Close has shut down the system.
	Subscribe(subj string, cb MsgHandler) (Subscription, error)

	// Publish queues msg for the current subscribers without waiting for callbacks.
	// Sequential Publish calls preserve their order for each subscriber.
	// The order of concurrent Publish calls is unspecified.
	// Publishing without subscribers succeeds; publishing after Close returns an error.
	Publish(subj string, msg interface{}) error

	// Close stops new subscriptions and publications, then waits for all accepted
	// messages to be delivered and callbacks to finish, including unsubscribed queues.
	// Cancellation returns ctx.Err() without stopping callbacks or discarding queues;
	// delivery continues in the background. An already canceled context also closes
	// the system and returns ctx.Err().
	// If delivery and cancellation complete concurrently, either nil or ctx.Err()
	// is permitted; cancellation has no strict priority.
	// A repeated or concurrent Close after shutdown begins returns an error.
	Close(ctx context.Context) error
}
