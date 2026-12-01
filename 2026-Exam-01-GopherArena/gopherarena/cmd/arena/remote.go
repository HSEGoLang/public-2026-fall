//go:build !change

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"

	arena "hse-go/2026-Exam-01-GopherArena/gopherarena"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/bots"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

var errRemoteAlreadyFinished = errors.New("партия уже завершена")

func remoteCommand(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("remote", flag.ContinueOnError)
	rawURL := fs.String("url", "", "URL of the game")
	token := fs.String("token", "", "player bearer token")
	botName := fs.String("bot", "student", "student, baseline, or random")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *rawURL == "" || *token == "" || fs.NArg() != 0 {
		return errors.New("remote requires --url and --token and accepts flags only")
	}

	gameURL, err := url.Parse(*rawURL)
	if err != nil {
		return errors.New("некорректный URL партии")
	}

	bot, err := newBot(*botName, arena.NewBot)
	if err != nil {
		return err
	}

	player := -1

	var ended *game.Result

	observe := func(first api.StateResponse) error {
		if first.Player == nil || *first.Player < 0 || *first.Player > 1 {
			return errors.New("сервер не указал корректную сторону игрока")
		}

		player = *first.Player
		if first.State.Finished {
			ended = new(game.Outcome(first.State))

			return errRemoteAlreadyFinished
		}

		fmt.Fprintf(
			out,
			"Подключились к партии %s за сторону %d, играем…\n",
			path.Base(gameURL.Path),
			player,
		)

		return nil
	}

	result, err := playRemote(ctx, *rawURL, *token, bot, observe)

	if ended != nil {
		fmt.Fprintln(out, "Партия уже завершена")
		printRemoteResult(out, player, *botName, *ended)

		return errRemoteAlreadyFinished
	}

	if err != nil {
		return err
	}

	if player < 0 {
		return errors.New("не удалось определить сторону игрока")
	}

	printRemoteResult(out, player, *botName, result)

	return nil
}

func printRemoteResult(w io.Writer, player int, botName string, result game.Result) {
	side := [2]string{"слева", "справа"}[player]
	outcome := "поражение"

	switch {
	case result.Reason == "stopped":
		outcome = "партия остановлена"
	case result.Winner == player:
		outcome = "победа"
	case result.Winner == -1:
		outcome = "ничья"
	}

	reason := "причина не указана"

	switch result.Reason {
	case "stopped":
		reason = "остановка дуэли"
	case "ko":
		reason = "нокаут"
	case "double_ko":
		reason = "двойной нокаут"
	case "score":
		reason = "преимущество по очкам"
	case "hp":
		reason = "преимущество по здоровью"
	case "draw":
		reason = "равный результат"
	}

	fmt.Fprintf(
		w,
		"Сторона %d (%s), бот %s — %s. Причина — %s. Раундов %d. Ваш счёт %d, соперника %d.\n",
		player,
		side,
		botName,
		outcome,
		reason,
		result.Turns,
		result.Scores[player],
		result.Scores[1-player],
	)
}

func runRemote(
	ctx context.Context,
	gameURL, token string,
	bot game.Bot,
) (game.Result, error) {
	return playRemote(ctx, gameURL, token, bot, nil)
}

func playRemote(
	ctx context.Context,
	gameURL, token string,
	bot game.Bot,
	observe func(api.StateResponse) error,
) (result game.Result, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("паника в NewHTTPTransport или PlayRemote")
		}

		if errors.Is(err, api.ErrNotImplemented) {
			err = fmt.Errorf("реализуйте NewHTTPTransport и PlayRemote (см. README): %w", err)
		}
	}()

	transport, err := arena.NewHTTPTransport(gameURL, token, nil)
	if err != nil {
		return game.Result{}, err
	}

	if observe != nil {
		transport = &observedTransport{Transport: transport, observe: observe}
	}

	return arena.PlayRemote(ctx, transport, bot)
}

type observedTransport struct {
	api.Transport
	observe func(api.StateResponse) error
}

func (t *observedTransport) State(ctx context.Context, afterTurn int) (api.StateResponse, error) {
	state, err := t.Transport.State(ctx, afterTurn)
	if err != nil || t.observe == nil {
		return state, err
	}

	observe := t.observe
	t.observe = nil

	return state, observe(state)
}

// probeRoundTripper keeps the capability check offline.
type probeRoundTripper struct{}

func (probeRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.Canceled
}

func probeRemote() (available bool) {
	defer func() {
		if recover() != nil {
			available = false
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	const (
		probeURL   = "http://127.0.0.1" + api.GamesPath + "/00000000-0000-4000-8000-000000000000"
		probeToken = "MT4G4PTD55L7NDBQ4TDTNMRL34"
	)

	transport, err := arena.NewHTTPTransport(
		probeURL,
		probeToken,
		&http.Client{Transport: probeRoundTripper{}},
	)
	if err != nil {
		return false
	}

	bot, _ := bots.New("baseline")
	_, err = arena.PlayRemote(ctx, transport, bot)

	return !errors.Is(err, api.ErrNotImplemented)
}
