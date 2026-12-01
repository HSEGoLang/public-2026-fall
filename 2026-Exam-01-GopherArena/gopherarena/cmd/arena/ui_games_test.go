//go:build !change

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/goleak"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func TestUIStarterCapabilitiesAndHints(t *testing.T) {
	h := newUIHandler(t.Context(), uiOptions{
		StudentBot: func() game.Bot { panic("implement NewBot") },
		NewServer:  func(context.Context, time.Duration) http.Handler { panic("implement NewServer") },
	})

	w := requestUI(h, http.MethodGet, "/ui/capabilities", "")
	if got := decodeUI[capabilities](t, w); w.Code != http.StatusOK || got != (capabilities{}) {
		t.Fatalf("capabilities = %+v, status %d", got, w.Code)
	}

	w = requestUI(h, http.MethodPost, "/ui/local", `{"players":["student","human"]}`)
	if w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "реализуйте NewBot") {
		t.Fatalf("student hint: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodPost, "/ui/run-bot", "")
	if w.Code != http.StatusNotImplemented ||
		!strings.Contains(w.Body.String(), "NewServer, NewHTTPTransport и PlayRemote") {
		t.Fatalf("API hint: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodPost, "/ui/local", `{"seed":42,"players":["human","baseline"]}`)
	if got := decodeUI[localState](
		t,
		w,
	); w.Code != http.StatusOK || got.State.Turn != 0 ||
		got.ID == "" {
		t.Fatalf("local play: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodPost, api.GamesPath, `{"seed":42}`)
	if w.Code == http.StatusOK || w.Code == http.StatusCreated {
		t.Fatalf("starter mounted an API: %d %s", w.Code, w.Body)
	}
}

func TestUIStudentLocalBotRunsInProcess(t *testing.T) {
	var seen []game.Observation

	h := newUIHandler(t.Context(), uiOptions{
		StudentBot: func() game.Bot {
			return uiTestBot(func(ctx context.Context, obs game.Observation) (game.Action, error) {
				if _, ok := ctx.Deadline(); !ok {
					return game.Action{}, errors.New("missing deadline")
				}

				seen = append(seen, obs)

				return game.Action{Kind: "rest"}, nil
			})
		},
	})

	w := requestUI(h, http.MethodGet, "/ui/capabilities", "")
	if caps := decodeUI[capabilities](t, w); !caps.StudentBot || caps.API {
		t.Fatalf("capabilities: %+v", caps)
	}

	path := startLocalGame(t, h, `{"seed":42,"players":["student","student"]}`)
	w = requestUI(h, http.MethodPost, path, `{"turn":0}`)

	got := decodeUI[localState](t, w)
	if got.State.Turn != 1 || got.State.Seed != 42 ||
		got.LastActions == nil || *got.LastActions != ([2]game.Action{{Kind: "rest"}, {Kind: "rest"}}) {
		t.Fatalf("state after one round: %s", w.Body)
	}

	if len(seen) != 2 || seen[0].Player != 0 || seen[1].Player != 1 ||
		seen[0].State.Turn != 0 || seen[1].State.Turn != 0 {
		t.Fatalf("student bot observations: %+v", seen)
	}

	w = requestUI(h, http.MethodDelete, path, "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("close: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodPost, path, `{"turn":1}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("playing a closed match: %d %s", w.Code, w.Body)
	}
}

func TestUIRejectsTwoHumanPlayers(t *testing.T) {
	h := newUIHandler(t.Context(), uiOptions{})

	w := requestUI(h, http.MethodPost, "/ui/local", `{"seed":42,"players":["human","human"]}`)
	if w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "только за одну сторону") {
		t.Fatalf("two humans: %d %s", w.Code, w.Body)
	}
}

func TestUIBoundsRetainedLocalMatches(t *testing.T) {
	h := newUIHandler(t.Context(), uiOptions{})

	const players = `{"players":["human","baseline"]}`

	oldest := startLocalGame(t, h, players)
	for range maxRetainedLocalGames - 1 {
		startLocalGame(t, h, players)
	}

	newest := startLocalGame(t, h, players)

	const turn = `{"turn":0,"action":{"kind":"wait"}}`

	w := requestUI(h, http.MethodPost, oldest, turn)
	if w.Code != http.StatusNotFound {
		t.Fatalf("oldest local match: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodPost, newest, turn)
	if w.Code != http.StatusOK || decodeUI[localState](t, w).State.Turn != 1 {
		t.Fatalf("newest local match: %d %s", w.Code, w.Body)
	}
}

func TestUIReleasesFinishedLocalMatch(t *testing.T) {
	h := newUIHandler(t.Context(), uiOptions{})
	path := startLocalGame(t, h, `{"seed":42,"players":["human","baseline"]}`)

	for turn := range game.TurnLimit {
		body := fmt.Sprintf(`{"turn":%d,"action":{"kind":"wait"}}`, turn)

		w := requestUI(h, http.MethodPost, path, body)
		if w.Code != http.StatusOK {
			t.Fatalf("turn %d: %d %s", turn, w.Code, w.Body)
		}

		state := decodeUI[localState](t, w).State
		if state.Finished {
			w = requestUI(h, http.MethodPost, path, body)
			if w.Code != http.StatusNotFound {
				t.Fatalf("finished local match: %d %s", w.Code, w.Body)
			}

			return
		}
	}

	t.Fatal("local match did not finish")
}

func TestUIStoppingLocalMatchCancelsBot(t *testing.T) {
	defer goleak.VerifyNone(t)

	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{})
		stopped := make(chan error, 1)
		bot := uiTestBot(func(ctx context.Context, _ game.Observation) (game.Action, error) {
			close(started)
			<-ctx.Done()

			stopped <- ctx.Err()

			return game.Action{}, ctx.Err()
		})
		h := newUIHandler(t.Context(), uiOptions{StudentBot: func() game.Bot { return bot }})
		path := startLocalGame(t, h, `{"seed":42,"players":["human","student"]}`)

		round := make(chan *httptest.ResponseRecorder, 1)

		go func() {
			round <- requestUI(h, http.MethodPost, path, `{"turn":0,"action":{"kind":"rest"}}`)
		}()

		synctest.Wait()

		select {
		case <-started:
		default:
			t.Fatal("bot did not start")
		}

		w := requestUI(h, http.MethodDelete, path, "")
		if w.Code != http.StatusNoContent {
			t.Fatalf("stop: %d %s", w.Code, w.Body)
		}

		synctest.Wait()

		select {
		case err := <-stopped:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("bot stopped with %v", err)
			}
		default:
			t.Fatal("DELETE did not cancel the bot")
		}

		if w = <-round; w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("cancelled round: %d %s", w.Code, w.Body)
		}
	})
}

func TestUIStudentLocalBotErrors(t *testing.T) {
	cases := []struct {
		name, message string
		bot           uiTestBot
	}{
		{
			name:    "panic",
			message: "паника в Decide",
			bot: func(context.Context, game.Observation) (game.Action, error) {
				panic("bot panicked")
			},
		},
		{
			name:    "invalid action",
			message: "недопустимое действие",
			bot: func(context.Context, game.Observation) (game.Action, error) {
				return game.Action{Kind: "impossible"}, nil
			},
		},
		{
			name:    "error",
			message: "ошибка бота",
			bot: func(context.Context, game.Observation) (game.Action, error) {
				return game.Action{}, errors.New("bot failure")
			},
		},
		{
			name:    "timeout",
			message: "превышено время хода бота",
			bot: func(ctx context.Context, _ game.Observation) (game.Action, error) {
				<-ctx.Done()

				return game.Action{}, ctx.Err()
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer goleak.VerifyNone(t)

			synctest.Test(t, func(t *testing.T) {
				h := newUIHandler(
					t.Context(),
					uiOptions{StudentBot: func() game.Bot { return tc.bot }},
				)
				path := startLocalGame(t, h, `{"seed":42,"players":["human","student"]}`)
				w := requestUI(
					h,
					http.MethodPost,
					path,
					`{"turn":0,"action":{"kind":"rest"}}`,
				)

				if w.Code != http.StatusUnprocessableEntity ||
					!strings.Contains(w.Body.String(), tc.message) {
					t.Fatalf("bot failure: %d %s", w.Code, w.Body)
				}

				startLocalGame(t, h, `{"seed":42,"players":["human","baseline"]}`)
			})
		})
	}
}

func TestUIRoutesMountedAPIAndCancelsRemoteBot(t *testing.T) {
	defer goleak.VerifyNone(t)

	const gameID = "00000000-0000-4000-8000-000000000000"

	type credentials struct{ url, token string }

	started := make(chan credentials, 1)
	h := newUIHandler(t.Context(), uiOptions{
		Origin: "http://127.0.0.1:8087",
		NewServer: func(ctx context.Context, _ time.Duration) http.Handler {
			if ctx != t.Context() {
				t.Fatal("student server did not get the viewer context")
			}

			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != api.GamesPath {
					http.NotFound(w, r)
					return
				}

				w.WriteHeader(http.StatusCreated)
			})
		},
		RemotePlay: func(ctx context.Context, url, token string, _ game.Bot) (game.Result, error) {
			started <- credentials{url, token}

			<-ctx.Done()

			return game.Result{}, ctx.Err()
		},
	})

	w := requestUI(h, http.MethodGet, "/ui/capabilities", "")
	if caps := decodeUI[capabilities](t, w); !caps.API || caps.StudentBot {
		t.Fatalf("capabilities: %+v", caps)
	}

	w = requestUI(h, http.MethodPost, api.GamesPath, `{"seed":42}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("API route: %d %s", w.Code, w.Body)
	}

	w = requestUI(h, http.MethodGet, api.GamesPath+"//", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("malformed API route: %d %s", w.Code, w.Body)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	body := `{"id":"` + gameID + `","bot":"baseline"}`

	w = requestUI(h, http.MethodPost, "/ui/run-bot", body)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("run bot without Bearer: %d %s", w.Code, w.Body)
	}

	r := httptest.NewRequestWithContext(
		ctx, http.MethodPost, "/ui/run-bot", strings.NewReader(body),
	)
	r.Host = "outside.invalid"
	r.Header.Set("Authorization", "Bearer test+token")

	done := make(chan struct{})
	go func() {
		defer close(done)

		h.ServeHTTP(httptest.NewRecorder(), r)
	}()

	got := <-started

	cancel()
	<-done

	want := credentials{"http://127.0.0.1:8087/api/games/" + gameID, "test+token"}
	if got != want {
		t.Fatalf("student client credentials: %+v", got)
	}
}

type uiTestBot func(context.Context, game.Observation) (game.Action, error)

func (b uiTestBot) Decide(ctx context.Context, obs game.Observation) (game.Action, error) {
	return b(ctx, obs)
}

func requestUI(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, reader))

	return w
}

func decodeUI[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var got T
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("response %d %q: %v", w.Code, w.Body, err)
	}

	return got
}

func startLocalGame(t *testing.T, h http.Handler, body string) string {
	t.Helper()

	w := requestUI(h, http.MethodPost, "/ui/local", body)
	if w.Code != http.StatusOK {
		t.Fatalf("start game: %d %s", w.Code, w.Body)
	}

	return "/ui/local/" + decodeUI[localState](t, w).ID
}
