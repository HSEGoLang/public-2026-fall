//go:build !change

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/bots"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

const (
	botHint               = "реализуйте NewBot в student.go"
	apiHint               = "Реализуйте NewServer, NewHTTPTransport и PlayRemote для игры по API."
	botTimeout            = 2 * time.Second
	maxRetainedLocalGames = 64
)

type capabilities struct {
	StudentBot bool `json:"student_bot"`
	API        bool `json:"api"`
}

func registerGames(ctx context.Context, mux *http.ServeMux, options uiOptions) http.Handler {
	_, botErr := newBot("student", options.StudentBot)
	apiServer := studentServer(ctx, options)
	caps := capabilities{
		StudentBot: botErr == nil,
		API:        apiServer != nil && options.RemotePlay != nil,
	}

	mux.HandleFunc("GET /ui/capabilities", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, caps)
	})

	local := &localGames{ctx: ctx, games: make(map[string]*localMatch), student: options.StudentBot}
	mux.HandleFunc("POST /ui/local", local.create)
	mux.HandleFunc("POST /ui/local/{id}", local.play)
	mux.HandleFunc("DELETE /ui/local/{id}", local.close)
	mux.HandleFunc("POST /ui/run-bot", func(w http.ResponseWriter, r *http.Request) {
		if !caps.API {
			http.Error(w, apiHint, http.StatusNotImplemented)
			return
		}

		runAPIBot(w, r, options)
	})

	return apiServer
}

func studentServer(ctx context.Context, options uiOptions) (handler http.Handler) {
	defer func() {
		if recover() != nil {
			handler = nil
		}
	}()

	if options.NewServer == nil {
		return nil
	}

	return options.NewServer(ctx, options.TurnTimeout)
}

var gameIDPattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

func runAPIBot(w http.ResponseWriter, r *http.Request, options uiOptions) {
	var input struct {
		ID  string `json:"id"`
		Bot string `json:"bot"`
	}

	if !readInput(w, r, &input) {
		return
	}

	if !gameIDPattern.MatchString(input.ID) {
		http.Error(w, "Некорректный ID партии.", http.StatusBadRequest)
		return
	}

	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		http.Error(w, "Передайте токен стороны в Authorization: Bearer.", http.StatusUnauthorized)
		return
	}

	bot, err := newBot(input.Bot, options.StudentBot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	gameURL := options.Origin + api.GamesPath + "/" + input.ID

	// The browser holds this request for the entire match. Cancellation
	// follows the browser request and the HTTP server's base context.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})

	result, err := options.RemotePlay(r.Context(), gameURL, token, bot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	writeJSON(w, result)
}

type localGames struct {
	ctx     context.Context
	mu      sync.Mutex
	games   map[string]*localMatch
	order   []string
	student game.Factory
}

type localMatch struct {
	ctx    context.Context
	cancel context.CancelFunc

	mu    sync.Mutex
	bots  [2]game.Bot
	state localState
}

type localState struct {
	ID          string          `json:"id"`
	State       game.State      `json:"state"`
	LastActions *[2]game.Action `json:"last_actions,omitempty"`
	Events      []game.Event    `json:"events,omitempty"`
}

func (l *localGames) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Seed    int64    `json:"seed"`
		Players []string `json:"players"`
	}

	if !readInput(w, r, &input) {
		return
	}

	if len(input.Players) != 2 {
		http.Error(w, "Выберите двух участников дуэли.", http.StatusBadRequest)
		return
	}

	if input.Players[0] == "human" && input.Players[1] == "human" {
		http.Error(w, "Человек может играть только за одну сторону.", http.StatusBadRequest)
		return
	}

	var players [2]game.Bot

	for i, name := range input.Players {
		if name == "human" {
			continue
		}

		bot, err := newBot(name, l.student)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}

		players[i] = bot
	}

	if r.Context().Err() != nil {
		return
	}

	snapshot := localState{ID: rand.Text(), State: game.New(input.Seed)}
	ctx, cancel := context.WithCancel(l.ctx)
	match := &localMatch{ctx: ctx, cancel: cancel, bots: players, state: snapshot}

	l.mu.Lock()

	if len(l.order) == maxRetainedLocalGames {
		l.removeLocked(0)
	}

	l.games[snapshot.ID] = match
	l.order = append(l.order, snapshot.ID)

	l.mu.Unlock()

	writeJSON(w, snapshot)
}

func (l *localGames) close(w http.ResponseWriter, r *http.Request) {
	l.remove(r.PathValue("id"))
	w.WriteHeader(http.StatusNoContent)
}

func (l *localGames) remove(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if index := slices.Index(l.order, id); index >= 0 {
		l.removeLocked(index)
	}
}

// Remove the oldest match at capacity, or a specific match once it ends.
func (l *localGames) removeLocked(index int) {
	id := l.order[index]
	l.games[id].cancel()
	delete(l.games, id)
	l.order = slices.Delete(l.order, index, index+1)
}

type localAction struct {
	Turn   int          `json:"turn"`
	Action *game.Action `json:"action"`
}

func (l *localGames) play(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	match := l.games[r.PathValue("id")]
	l.mu.Unlock()

	if match == nil {
		http.Error(w, "Партия закрыта.", http.StatusNotFound)
		return
	}

	var input localAction
	if !readInput(w, r, &input) {
		return
	}

	state, err := match.play(r.Context(), input)
	if state.State.Finished || match.ctx.Err() != nil {
		l.remove(state.ID)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	writeJSON(w, state)
}

func (m *localMatch) play(ctx context.Context, input localAction) (localState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.ctx.Err(); err != nil {
		return m.state, err
	}

	if m.state.State.Finished || m.state.State.Turn != input.Turn {
		return m.state, errors.New("ход уже завершён")
	}

	if (input.Action != nil) != (m.bots[0] == nil || m.bots[1] == nil) ||
		input.Action != nil && !game.Valid(*input.Action) {
		return m.state, errors.New("невозможно принять это действие")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stop := context.AfterFunc(m.ctx, cancel)
	defer stop()

	var actions [2]game.Action

	for i, bot := range m.bots {
		if bot == nil {
			actions[i] = *input.Action
			continue
		}

		action, err := bot.Decide(ctx, game.Observe(m.state.State, i))
		if err != nil {
			m.cancel()

			return m.state, fmt.Errorf("сторона %d: %w", i+1, err)
		}

		actions[i] = action
	}

	if err := ctx.Err(); err != nil {
		return m.state, err
	}

	next, events, err := game.Step(m.state.State, actions)
	if err != nil {
		return m.state, err
	}

	m.state = localState{
		ID:          m.state.ID,
		State:       next,
		LastActions: &actions,
		Events:      events,
	}

	return m.state, nil
}

func readInput(w http.ResponseWriter, r *http.Request, data any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, api.MaxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(data); err != nil {
		http.Error(w, "Некорректный запрос.", http.StatusBadRequest)
		return false
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Ожидается один JSON-объект.", http.StatusBadRequest)
		return false
	}

	return true
}

// newBot opens a trusted built-in bot or protects the supplied student bot.
func newBot(name string, factory game.Factory) (bot game.Bot, err error) {
	if name != "student" {
		return bots.New(name)
	}

	if factory == nil {
		return nil, errors.New(botHint)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if recovered == "implement NewBot" {
				err = errors.New(botHint)
			} else {
				err = fmt.Errorf("паника при создании бота: %v", recovered)
			}
		}
	}()

	bot = factory()
	if bot == nil {
		return nil, errors.New(botHint)
	}

	return guardedBot{bot: bot}, nil
}

type guardedBot struct {
	bot game.Bot
}

type botDecision struct {
	action game.Action
	err    error
}

func (b guardedBot) Decide(ctx context.Context, observation game.Observation) (game.Action, error) {
	ctx, cancel := context.WithTimeout(ctx, botTimeout)
	defer cancel()

	done := make(chan botDecision, 1)

	go func() {
		var decision botDecision

		defer func() {
			if recovered := recover(); recovered != nil {
				decision.err = fmt.Errorf("паника в Decide: %v", recovered)
			}

			done <- decision
		}()

		decision.action, decision.err = b.bot.Decide(ctx, observation)
	}()

	select {
	case <-ctx.Done():
		return game.Action{}, botContextError(ctx.Err())
	case decision := <-done:
		if err := ctx.Err(); err != nil {
			return game.Action{}, botContextError(err)
		}

		if decision.err != nil {
			return game.Action{}, fmt.Errorf("ошибка бота: %w", decision.err)
		}

		if !game.Valid(decision.action) {
			return game.Action{}, fmt.Errorf(
				"бот вернул недопустимое действие: %+v",
				decision.action,
			)
		}

		return decision.action, nil
	}
}

func botContextError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("превышено время хода бота: %w", err)
	}

	return err
}
