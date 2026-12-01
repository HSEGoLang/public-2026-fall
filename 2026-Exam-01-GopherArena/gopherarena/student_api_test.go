//go:build !change

package gopherarena_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	arena "hse-go/2026-Exam-01-GopherArena/gopherarena"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/api"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

const (
	clientGamePath = api.GamesPath + "/b678f136-4c8f-470d-bb7f-a7ba9b15790f"
	clientGameURL  = "http://arena.test" + clientGamePath
	clientToken    = "s87_ZeQ4Ugo"
)

func TestAdvancedServerCreatesGameAndAcceptsAction(t *testing.T) {
	handler := newAPIServer(t.Context(), t, 0)
	match := createAPIGame(t, handler, `{"seed":42}`)
	path := api.GamesPath + "/" + match.ID

	initial := readAPIState(t, handler, path)
	if !reflect.DeepEqual(initial.State, game.New(42)) {
		t.Fatalf("initial state = %+v", initial)
	}

	action := `{"turn":0,"action":{"kind":"move","direction":"right"}}`

	response := apiRequest(
		t.Context(),
		handler,
		http.MethodPost,
		path+"/actions",
		action,
		match.Tokens[0],
	)
	if response.Code != http.StatusAccepted {
		t.Fatalf("submit action: %d %s", response.Code, response.Body)
	}

	current := readAPIState(t, handler, path)
	if current.State.Turn != 0 || current.Submitted != [2]bool{true, false} ||
		current.LastActions != [2]game.Action{} {
		t.Fatalf("one action must stay pending: %+v", current)
	}
}

func TestAdvancedServerLongPollReturnsResolvedRound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := newAPIServer(t.Context(), t, 0)
		match := createAPIGame(t, handler, `{"seed":42}`)
		path := api.GamesPath + "/" + match.ID
		wait := `{"turn":0,"action":{"kind":"wait"}}`

		response := apiRequest(
			t.Context(),
			handler,
			http.MethodPost,
			path+"/actions",
			wait,
			match.Tokens[0],
		)
		if response.Code != http.StatusAccepted {
			t.Fatalf("first action: %d %s", response.Code, response.Body)
		}

		polled := make(chan *httptest.ResponseRecorder, 1)
		go func() {
			polled <- apiRequest(t.Context(), handler, http.MethodGet, path+"?after_turn=0", "", "")
		}()

		synctest.Wait()

		select {
		case <-polled:
			t.Fatal("long poll returned before both sides submitted")
		default:
		}

		response = apiRequest(
			t.Context(),
			handler,
			http.MethodPost,
			path+"/actions",
			wait,
			match.Tokens[1],
		)
		if response.Code != http.StatusAccepted {
			t.Fatalf("second action: %d %s", response.Code, response.Body)
		}

		synctest.Wait()

		select {
		case response = <-polled:
			got := decodeAPIResponse[api.StateResponse](t, response, http.StatusOK)
			if got.State.Turn != 1 || got.Submitted != [2]bool{} {
				t.Fatalf("resolved state = %+v", got)
			}
		default:
			t.Fatal("round resolution did not wake the long poll")
		}
	})
}

func TestAdvancedClientPlaysOneRoundWithFakeServer(t *testing.T) {
	submitted := false
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			checkClientRequest(t, r, http.MethodGet, clientGamePath)

			state := initialClientState()
			if submitted {
				state = finishedClientState()
			}

			writeClientResponse(t, w, http.StatusOK, state)
		case http.MethodPost:
			checkClientRequest(t, r, http.MethodPost, clientGamePath+"/actions")

			var got api.ActionRequest
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("decode action: %v", err)
				w.WriteHeader(http.StatusBadRequest)

				return
			}

			want := api.ActionRequest{Turn: 0, Action: game.Action{Kind: "wait"}}
			if got != want || submitted {
				t.Errorf("unexpected action: %+v", got)
				w.WriteHeader(http.StatusBadRequest)

				return
			}

			submitted = true

			w.WriteHeader(http.StatusAccepted)
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	transport := newTestHTTPTransport(t, apiHandlerTransport{handler: handler})

	got, err := arena.PlayRemote(t.Context(), transport, fixedAPIBot{Kind: "wait"})
	if want := game.Outcome(finishedClientState().State); err != nil || got != want || !submitted {
		t.Fatalf("result = %+v, error = %v, action submitted = %v", got, err, submitted)
	}
}

type fixedAPIBot game.Action

func (a fixedAPIBot) Decide(context.Context, game.Observation) (game.Action, error) {
	return game.Action(a), nil
}

func newAPIServer(ctx context.Context, t *testing.T, turnTimeout time.Duration) http.Handler {
	t.Helper()

	handler := arena.NewServer(ctx, turnTimeout)
	if handler == nil {
		t.Fatal("implement NewServer: nil HTTP handler")
	}

	return handler
}

func apiRequest(
	ctx context.Context,
	handler http.Handler,
	method, target, body, token string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func decodeAPIResponse[T any](
	t *testing.T,
	response *httptest.ResponseRecorder,
	status int,
) T {
	t.Helper()

	if response.Code != status {
		t.Fatalf("status = %d, want %d, body = %s", response.Code, status, response.Body)
	}

	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response: %v, body = %s", err, response.Body)
	}

	return value
}

func createAPIGame(t *testing.T, handler http.Handler, body string) api.CreateResponse {
	t.Helper()

	response := apiRequest(t.Context(), handler, http.MethodPost, api.GamesPath, body, "")

	return decodeAPIResponse[api.CreateResponse](t, response, http.StatusCreated)
}

func readAPIState(t *testing.T, handler http.Handler, path string) api.StateResponse {
	t.Helper()

	response := apiRequest(t.Context(), handler, http.MethodGet, path, "", "")

	return decodeAPIResponse[api.StateResponse](t, response, http.StatusOK)
}

// A recorder exercises the HTTP contract even in environments without bind.
type apiHandlerTransport struct {
	handler http.Handler
}

func (transport apiHandlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}

	ctx := req.Context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	request := req.Clone(ctx)
	request.RequestURI = request.URL.RequestURI()
	response := httptest.NewRecorder()
	transport.handler.ServeHTTP(response, request)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return response.Result(), nil
}

func newTestHTTPTransport(t *testing.T, roundTripper http.RoundTripper) api.Transport {
	t.Helper()

	transport, err := arena.NewHTTPTransport(
		clientGameURL,
		clientToken,
		&http.Client{Transport: roundTripper},
	)
	if err != nil {
		t.Fatal(err)
	}

	return transport
}

func initialClientState() api.StateResponse {
	player := 1

	return api.StateResponse{State: game.New(42), Player: &player}
}

func finishedClientState() api.StateResponse {
	response := initialClientState()
	response.State.Turn = 1
	response.State.Finished = true
	response.State.Winner = 1
	response.State.Reason = "knockout"

	return response
}

func checkClientRequest(t *testing.T, request *http.Request, method, path string) {
	t.Helper()

	if request.Method != method || request.URL.Path != path {
		t.Errorf("request = %s %s, want %s %s", request.Method, request.URL.Path, method, path)
	}

	if request.URL.Query().Has("token") || strings.Contains(request.URL.RawQuery, clientToken) {
		t.Error("do not send the token in the request URL")
	}

	if request.Header.Get("Authorization") != "Bearer "+clientToken {
		t.Errorf("%s must use the Bearer token", method)
	}
}

func writeClientResponse(t *testing.T, w http.ResponseWriter, status int, body any) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encode fake server response: %v", err)
	}
}
