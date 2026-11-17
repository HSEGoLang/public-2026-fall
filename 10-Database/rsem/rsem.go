//go:build !solution

package rsem

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type Semaphore struct{}

func NewSemaphore(rdb redis.UniversalClient) *Semaphore {
	_ = rdb

	panic("not implemented")
}

// Acquire waits for a permit for key. At most limit permits can be held at once.
func (s *Semaphore) Acquire(
	ctx context.Context,
	key string,
	limit int,
) (release func() error, err error) {
	_, _, _ = ctx, key, limit

	panic("not implemented")
}
