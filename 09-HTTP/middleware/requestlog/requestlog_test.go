package requestlog_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"hse-go/09-HTTP/middleware/requestlog"
)

type oneShotHandler struct {
	inner http.HandlerFunc

	t    *testing.T
	used bool
}

func (h *oneShotHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.used {
		h.t.Errorf("handler used twice")
		return
	}

	h.used = true
	h.inner(w, r)
}

func TestRequestLog(t *testing.T) {
	core, obs := observer.New(zap.DebugLevel)

	m := chi.NewRouter()
	m.Use(requestlog.Log(zap.New(core)))

	m.Get("/simple", (&oneShotHandler{
		inner: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
		t: t,
	}).ServeHTTP)

	m.Post("/post", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	m.Get("/forbidden", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})

	m.Get("/slow", func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(time.Millisecond * 200)
		w.WriteHeader(http.StatusOK)
	})
	m.Get("/forgetful", func(_ http.ResponseWriter, _ *http.Request) {
		// TODO
	})
	m.Get("/late-status", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hello"))
		w.WriteHeader(http.StatusForbidden)
	})
	m.Get("/flushed", func(w http.ResponseWriter, _ *http.Request) {
		require.NoError(t, http.NewResponseController(w).Flush())
		w.WriteHeader(http.StatusForbidden)
	})
	m.Get("/buggy", func(_ http.ResponseWriter, _ *http.Request) {
		panic("bug")
	})

	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/simple", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/post", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/forbidden", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/slow", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/forgetful", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/late-status", nil))
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/flushed", nil))

	require.Panics(t, func() {
		m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/buggy", nil))
	})

	checkEntries := func(path string, isPanic bool, code int) {
		entries := obs.FilterField(zap.String("path", path)).All()

		require.Len(t, entries, 2)
		require.Equal(t, "request started", entries[0].Message)
		require.Contains(t, entries[0].ContextMap(), "request_id")

		var requestID zap.Field

		for _, f := range entries[0].Context {
			if f.Key == "request_id" {
				requestID = f
			}
		}

		if !isPanic {
			require.Equal(t, "request finished", entries[1].Message)
			require.Contains(t, entries[1].Context, zap.Int("status_code", code))
			require.Contains(t, entries[1].ContextMap(), "duration")
			require.Contains(t, entries[1].Context, requestID)
		} else {
			require.Equal(t, "request panicked", entries[1].Message)
			require.Contains(t, entries[1].Context, requestID)
		}
	}

	checkEntries("/simple", false, http.StatusOK)
	checkEntries("/post", false, http.StatusOK)
	checkEntries("/forbidden", false, http.StatusForbidden)
	checkEntries("/slow", false, http.StatusOK)
	checkEntries("/forgetful", false, http.StatusOK)
	checkEntries("/late-status", false, http.StatusOK)
	checkEntries("/flushed", false, http.StatusOK)
	checkEntries("/buggy", true, 0)
}
