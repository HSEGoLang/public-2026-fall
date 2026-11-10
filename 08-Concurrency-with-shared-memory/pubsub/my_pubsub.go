//go:build !solution

package pubsub

import "context"

var _ Subscription = (*MySubscription)(nil)

type MySubscription struct{}

func (s *MySubscription) Unsubscribe() {
	panic("implement me")
}

var _ PubSub = (*MyPubSub)(nil)

type MyPubSub struct{}

func NewPubSub() PubSub {
	return &MyPubSub{}
}

func (p *MyPubSub) Subscribe(_ string, _ MsgHandler) (Subscription, error) {
	panic("implement me")
}

func (p *MyPubSub) Publish(_ string, _ interface{}) error {
	panic("implement me")
}

func (p *MyPubSub) Close(_ context.Context) error {
	panic("implement me")
}
