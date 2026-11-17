package pgfixture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hse-go/tools/testtool"
)

func lookPath(t *testing.T, name string) string {
	t.Helper()

	path, err := exec.LookPath(name)
	if err == nil {
		return path
	}

	const ubuntuPostgres = "/usr/lib/postgresql"

	if dirs, err := os.ReadDir(ubuntuPostgres); err == nil {
		for _, d := range dirs {
			path := filepath.Join(ubuntuPostgres, d.Name(), "bin", name)

			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	t.Fatalf("%s binary not found; is postgres installed?", name)

	return ""
}

func Start(t *testing.T) string {
	t.Helper()

	pgconn, ok := os.LookupEnv("PGCONN")
	if ok {
		t.Log("using external database from PGCONN")
		return pgconn
	}

	pgdata := t.TempDir()

	cmd := exec.Command(lookPath(t, "initdb"), "-N", "-D", pgdata)
	cmd.Stderr = os.Stderr

	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("initdb failed: %v", err)
	}

	port, err := testtool.GetFreePort()
	require.NoError(t, err)

	pgrun := t.TempDir()

	cmd = exec.Command(lookPath(t, "postgres"), "-D", pgdata, "-k", pgrun, "-F", "-p", port)
	cmd.Stderr = os.Stderr

	cmd.Stdout = os.Stdout
	if err := cmd.Start(); err != nil {
		t.Fatalf("postgres failed: %v", err)
	}

	finished := make(chan error, 1)

	go func() {
		finished <- cmd.Wait()

		close(finished)
	}()

	t.Cleanup(func() {
		// PostgreSQL treats SIGINT as a fast shutdown, including cleanup of shared memory.
		_ = cmd.Process.Signal(os.Interrupt)

		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()

			<-finished
		}
	})

	dsn := fmt.Sprintf("host=127.0.0.1 port=%s dbname=postgres", port)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()

	for {
		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			require.NoError(t, conn.Close(ctx))
			return dsn
		}

		select {
		case waitErr := <-finished:
			t.Fatalf("postgres server terminated: %v", waitErr)
		case <-ctx.Done():
			t.Fatalf("postgres did not accept connections: %v", err)
		case <-poll.C:
		}
	}
}
