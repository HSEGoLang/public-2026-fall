package redis

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

func Example(ctx context.Context, client *redis.Client) (string, error) {
	const key = "key"
	if err := client.Set(ctx, key, "value", time.Hour).Err(); err != nil {
		return "", err
	}

	return client.Get(ctx, key).Result()
}

func Counts(ctx context.Context, client *redis.Client) (int64, bool, error) {
	pipe := client.Pipeline()
	defer func() { _ = pipe.Close() }()

	const key = "item:1:visitors"

	count := pipe.SCard(ctx, key)
	seen := pipe.SIsMember(ctx, key, "anna")

	if _, err := pipe.Exec(ctx); err != nil {
		return 0, false, err
	}

	return count.Val(), seen.Val(), nil
}
