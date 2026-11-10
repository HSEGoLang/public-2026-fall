//go:build !solution

package batcher

import "hse-go/08-Concurrency-with-shared-memory/batcher/slow"

type Batcher struct{}

func NewBatcher(_ *slow.Value) *Batcher {
	return nil
}

func (b *Batcher) Load() interface{} {
	// TODO: combine concurrent reads without returning stale values.
	return nil
}
