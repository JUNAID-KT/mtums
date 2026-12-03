package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func TestHealthEndpoints(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tests := []struct {
		name   string
		pinger fakePinger
		path   string
		want   int
	}{
		{"liveness", fakePinger{}, "/healthz", http.StatusOK},
		{"ready", fakePinger{}, "/readyz", http.StatusOK},
		{"not ready", fakePinger{err: errors.New("down")}, "/readyz", http.StatusServiceUnavailable},
		{"unknown route", fakePinger{}, "/nope", http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewRouter(log, tc.pinger)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}
