//go:build !change

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func newHandler(t *testing.T, dataDir string) http.Handler {
	t.Helper()

	options := arenaUIOptions()
	options.DataDir = dataDir

	return newUIHandler(t.Context(), options)
}

func TestViewerRejectsTraversalAndSymlinks(t *testing.T) {
	dir := t.TempDir()

	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(secret, filepath.Join(dir, "demo.json")); err != nil {
		t.Fatal(err)
	}

	h := newHandler(t, dir)

	for _, path := range []string{"/api/replay?file=../secret", "/api/replay?file=demo.json", "/not-an-asset", "/api/replay?file=/etc/passwd"} {
		r := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if w.Code == 200 {
			t.Fatalf("%s unexpectedly readable", path)
		}

		if strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("%s leaked secret", path)
		}
	}
}

func TestHumanDuelOwnsRulesAndLimitsInput(t *testing.T) {
	h := newHandler(t, t.TempDir())

	for _, body := range []string{
		`{"seed":42,"players":["human","/bin/sh"]}`,
		`{"seed":42,"players":["human","baseline"],"state":{"winner":0}}`,
		`{"seed":42,"players":["human","baseline"]} {}`,
		strings.Repeat("x", 17000),
	} {
		w := requestUI(h, http.MethodPost, "/ui/local", body)
		if w.Code == http.StatusOK {
			t.Fatalf("invalid duel request accepted: %s", w.Body)
		}
	}

	path := startLocalGame(t, h, `{"seed":42,"players":["human","baseline"]}`)

	w := requestUI(h, http.MethodPost, path, `{"turn":0,"action":{"kind":"exec","direction":"rm"}}`)
	if w.Code == http.StatusOK {
		t.Fatalf("invalid action accepted: %s", w.Body)
	}

	w = requestUI(h, http.MethodPost, path, `{"turn":0,"action":{"kind":"rest"}}`)
	if w.Code != http.StatusOK || decodeUI[localState](t, w).State.Turn != 1 {
		t.Fatalf("authoritative duel did not advance: %d %s", w.Code, w.Body)
	}

	if w.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing CSP")
	}
}

func TestMapPreviewMatchesGameNew(t *testing.T) {
	h := newUIHandler(t.Context(), uiOptions{})

	for _, seed := range []int64{0, 42, -7, 9223372036854775807} {
		path := "/ui/preview?seed=" + strconv.FormatInt(seed, 10)

		w := requestUI(h, http.MethodGet, path, "")
		if w.Code != http.StatusOK {
			t.Fatalf("seed %d: %d %s", seed, w.Code, w.Body)
		}

		if got, want := decodeUI[game.State](t, w), game.New(seed); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: got %+v, want %+v", seed, got, want)
		}
	}

	for _, query := range []string{"", "?seed=", "?seed=1.5", "?seed=42&seed=5", "?seed=9223372036854775808"} {
		w := requestUI(h, http.MethodGet, "/ui/preview"+query, "")
		if w.Code != http.StatusBadRequest {
			t.Fatalf("preview %q: %d %s", query, w.Code, w.Body)
		}
	}
}

func TestViewerStaticAssets(t *testing.T) {
	h := newHandler(t, t.TempDir())

	for _, path := range []string{"/", "/app.js", "/app.css"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))

		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatalf("asset %s: %d", path, w.Code)
		}
	}
}

func TestTournamentMirrorsEveryMapAndOrdersArtifacts(t *testing.T) {
	dir := t.TempDir()

	data, err := runTournament(
		context.Background(),
		[]string{"a", "b", "c"},
		2,
		dir,
		"test",
		playSequential,
		func(_ context.Context, p pairing) (game.Replay, error) {
			return game.Replay{
				Version: game.Version,
				Result:  game.Result{Seed: p.Seed, Winner: 0, Turns: 1, Reason: "test"},
			}, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(data.Matches) != 12 {
		t.Fatalf("matches=%d", len(data.Matches))
	}

	for i := 0; i < len(data.Matches); i += 2 {
		a, b := data.Matches[i], data.Matches[i+1]
		if a.ID != i || b.ID != i+1 || a.Seed != b.Seed || a.Names[0] != b.Names[1] ||
			a.Names[1] != b.Names[0] {
			t.Fatal("missing mirrored pairing")
		}
	}

	for _, row := range data.Standings {
		if row.Played != 8 || row.Wins != 4 || row.Losses != 4 || row.Points != 12 {
			t.Fatalf("wrong standing %#v", row)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "tournament.json")); err != nil {
		t.Fatal(err)
	}
}

func TestTournamentDoesNotPublishFailedRun(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := runTournament(
		ctx,
		[]string{"a", "b"},
		2,
		dir,
		"test",
		playSequential,
		func(ctx context.Context, _ pairing) (game.Replay, error) { return game.Replay{}, ctx.Err() },
	)
	if err == nil {
		t.Fatal("cancelled tournament must fail")
	}

	if _, err := os.Stat(filepath.Join(dir, "tournament.json")); !os.IsNotExist(err) {
		t.Fatal("failed tournament published leaderboard")
	}
}

func TestFailedNewTournamentPreservesPreviousReplays(t *testing.T) {
	dir := t.TempDir()
	play := func(_ context.Context, p pairing) (game.Replay, error) {
		return game.Replay{Version: game.Version, Result: game.Result{Seed: p.Seed, Winner: 0}}, nil
	}

	old, err := runTournament(
		context.Background(),
		[]string{"old-a", "old-b"},
		1,
		dir,
		"test",
		playSequential,
		play,
	)
	if err != nil {
		t.Fatal(err)
	}

	manifest, err := os.ReadFile(filepath.Join(dir, "tournament.json"))
	if err != nil {
		t.Fatal(err)
	}

	previous := make(map[string]string)

	for _, match := range old.Matches {
		b, readErr := os.ReadFile(filepath.Join(dir, match.Replay))
		if readErr != nil {
			t.Fatal(readErr)
		}

		previous[match.Replay] = string(b)
	}

	_, err = runTournament(
		context.Background(),
		[]string{"new-a", "new-b"},
		1,
		dir,
		"test",
		playSequential,
		func(ctx context.Context, p pairing) (game.Replay, error) {
			if p.ID == 1 {
				return game.Replay{}, context.Canceled
			}

			return play(ctx, p)
		},
	)
	if err == nil {
		t.Fatal("second run should fail")
	}

	current, err := os.ReadFile(filepath.Join(dir, "tournament.json"))
	if err != nil {
		t.Fatal(err)
	}

	if string(current) != string(manifest) {
		t.Fatal("failed run overwrote published manifest")
	}

	for name, content := range previous {
		b, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr != nil || string(b) != content {
			t.Fatalf("published replay %s changed", name)
		}
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != len(previous)+1 {
		t.Fatal("failed generation left replay artifacts")
	}
}
