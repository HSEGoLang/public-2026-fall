package rsem

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"hse-go/10-Database/internal/redisfixture"
	"hse-go/tools/testtool"
)

func TestSemaphore_Simple(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })

	rdb := redis.NewClient(&redis.Options{
		Addr: redisfixture.StartRedis(t),
	})

	defer func() { _ = rdb.Close() }()

	sem := NewSemaphore(rdb)
	ctx := context.Background()

	release, err := sem.Acquire(ctx, "simple", 1)
	require.NoError(t, err)
	require.NoError(t, release())

	release, err = sem.Acquire(ctx, "simple", 1)
	require.NoError(t, err)
	require.NoError(t, release())
}

func TestSemaphore_Limit1(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })

	rdb := redis.NewClient(&redis.Options{
		Addr: redisfixture.StartRedis(t),
	})

	defer func() { _ = rdb.Close() }()

	sem := NewSemaphore(rdb)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	release, err := sem.Acquire(ctx, "limit1", 1)
	require.NoError(t, err)

	waitCtx, stopWaiting := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer stopWaiting()

	unexpectedRelease, err := sem.Acquire(waitCtx, "limit1", 1)
	if unexpectedRelease != nil {
		_ = unexpectedRelease()
	}

	require.NoError(t, release())
	require.ErrorIs(t, err, context.DeadlineExceeded)

	release, err = sem.Acquire(ctx, "limit1", 1)
	require.NoError(t, err)
	require.NoError(t, release())
}

func TestSemaphore_IndependentKeys(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })

	rdb := redis.NewClient(&redis.Options{
		Addr: redisfixture.StartRedis(t),
	})

	defer func() { _ = rdb.Close() }()

	for i := range 1000 {
		sem := NewSemaphore(rdb)

		release, err := sem.Acquire(t.Context(), fmt.Sprint(i), 1)
		require.NoError(t, err)

		defer func() { require.NoError(t, release()) }()
	}
}

func TestSemaphore_LimitN(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t) })

	rdb := redis.NewClient(&redis.Options{
		Addr: redisfixture.StartRedis(t),
	})

	defer func() { _ = rdb.Close() }()

	sem := NewSemaphore(rdb)
	ctx := context.Background()

	const (
		N = 3
		G = 10
	)

	const (
		testDuration = time.Second * 5
		lockDuration = time.Millisecond * 100
	)

	startTime := time.Now()

	var (
		counter atomic.Int32
		wg      sync.WaitGroup
	)

	wg.Add(G)

	for g := 0; g < G; g++ {
		go func() {
			defer wg.Done()

			for time.Since(startTime) < testDuration {
				release, err := sem.Acquire(ctx, "limitN", N)
				if !assert.NoError(t, err) {
					return
				}

				if k := counter.Add(1); k > N {
					counter.Add(-1)
					assert.NoError(t, release())

					t.Errorf("%d goroutines in critical section", k)

					return
				}

				time.Sleep(lockDuration)

				counter.Add(-1)

				if !assert.NoError(t, release()) {
					return
				}
			}
		}()
	}

	wg.Wait()
}

func TestSemaphore_ContextCancel(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisfixture.StartRedis(t),
	})

	defer func() { _ = rdb.Close() }()

	sem := NewSemaphore(rdb)

	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	_, err := sem.Acquire(cancelCtx, "cancel", 1)
	require.NoError(t, err)

	cancel()

	release, err := sem.Acquire(ctx, "cancel", 1)
	require.NoError(t, err)

	require.NoError(t, release())
}

var binCache testtool.BinCache

func TestMain(m *testing.M) {
	os.Exit(func() int {
		var teardown testtool.CloseFunc

		binCache, teardown = testtool.NewBinCache()
		defer teardown()

		return m.Run()
	}())
}

func TestSemaphore_DeadCleanup(t *testing.T) {
	addr := redisfixture.StartRedis(t)

	rdb := redis.NewClient(&redis.Options{Addr: addr})

	defer func() { _ = rdb.Close() }()

	sem := NewSemaphore(rdb)

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	spawnWorker := func() *exec.Cmd {
		binary, err := binCache.GetBinary("hse-go/10-Database/rsem/worker")
		require.NoError(t, err)

		p := exec.CommandContext(ctx, binary, addr)
		p.Stderr = os.Stderr
		stdout, err := p.StdoutPipe()
		require.NoError(t, err)

		require.NoError(t, p.Start())
		t.Cleanup(func() {
			_ = p.Process.Kill()
			_ = p.Wait()
		})

		ready, err := bufio.NewReader(stdout).ReadString('\n')
		require.NoError(t, err)
		require.Equal(t, "ready\n", ready)

		return p
	}

	checkLocked := func() {
		ctx1, cancel := context.WithTimeout(ctx, time.Second*2)
		defer cancel()

		release, err := sem.Acquire(ctx1, "dead", 2)
		if release != nil {
			_ = release()
		}

		require.ErrorIs(t, err, context.DeadlineExceeded)
	}

	p1 := spawnWorker()
	p2 := spawnWorker()

	checkLocked()

	require.NoError(t, p2.Process.Kill())

	release, err := sem.Acquire(ctx, "dead", 2)
	require.NoError(t, err)

	defer func() { _ = release() }()

	checkLocked()

	require.NoError(t, p1.Process.Kill())

	release1, err := sem.Acquire(ctx, "dead", 2)
	require.NoError(t, err)

	defer func() { _ = release1() }()

	checkLocked()
}
