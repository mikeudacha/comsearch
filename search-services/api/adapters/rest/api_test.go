package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"comsearch/api/core"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

// --- Mocks ---

type mockPinger struct{ err error }

func (m *mockPinger) Ping(_ context.Context) error { return m.err }

type mockUpdater struct {
	updateErr error
	statsVal  core.UpdateStats
	statsErr  error
	statusVal core.UpdateStatus
	statusErr error
	dropErr   error
}

func (m *mockUpdater) Update(_ context.Context) error { return m.updateErr }
func (m *mockUpdater) Stats(_ context.Context) (core.UpdateStats, error) {
	return m.statsVal, m.statsErr
}
func (m *mockUpdater) Status(_ context.Context) (core.UpdateStatus, error) {
	return m.statusVal, m.statusErr
}
func (m *mockUpdater) Drop(_ context.Context) error { return m.dropErr }

type mockSearcher struct {
	result []core.Comics
	err    error
}

func (m *mockSearcher) Search(_ context.Context, _ string, _ int) ([]core.Comics, error) {
	return m.result, m.err
}
func (m *mockSearcher) SearchIndex(_ context.Context, _ string, _ int) ([]core.Comics, error) {
	return m.result, m.err
}

type mockAuth struct {
	token string
	err   error
}

func (m *mockAuth) Login(_, _ string) (string, error) { return m.token, m.err }

// --- Tests ---

func TestPingHandler(t *testing.T) {
	pingers := map[string]core.Pinger{
		"ok":   &mockPinger{},
		"fail": &mockPinger{err: errors.New("down")},
	}
	handler := NewPingHandler(testLog(), pingers)

	req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestLoginHandler_Success(t *testing.T) {
	handler := NewLoginHandler(testLog(), &mockAuth{token: "tok123"})
	body := `{"name":"admin","password":"pass"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
	if rr.Body.String() != "tok123" {
		t.Errorf("expected tok123, got %s", rr.Body.String())
	}
}

func TestLoginHandler_Unauthorized(t *testing.T) {
	handler := NewLoginHandler(testLog(), &mockAuth{err: errors.New("bad")})
	body := `{"name":"admin","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rr.Code)
	}
}

func TestLoginHandler_BadRequest(t *testing.T) {
	handler := NewLoginHandler(testLog(), &mockAuth{})
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("not json"))
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestUpdateHandler_Success(t *testing.T) {
	handler := NewUpdateHandler(testLog(), &mockUpdater{})
	req := httptest.NewRequest(http.MethodPost, "/api/db/update", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestUpdateHandler_AlreadyRunning(t *testing.T) {
	handler := NewUpdateHandler(testLog(), &mockUpdater{updateErr: core.ErrAlreadyExists})
	req := httptest.NewRequest(http.MethodPost, "/api/db/update", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Errorf("expected 202, got %d", rr.Code)
	}
}

func TestUpdateStatsHandler(t *testing.T) {
	handler := NewUpdateStatsHandler(testLog(), &mockUpdater{statsVal: core.UpdateStats{WordsTotal: 10}})
	req := httptest.NewRequest(http.MethodGet, "/api/db/stats", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["words_total"] != float64(10) {
		t.Errorf("expected words_total=10, got %v", resp["words_total"])
	}
}

func TestUpdateStatusHandler(t *testing.T) {
	handler := NewUpdateStatusHandler(testLog(), &mockUpdater{statusVal: core.StatusUpdateIdle})
	req := httptest.NewRequest(http.MethodGet, "/api/db/status", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestDropHandler_Success(t *testing.T) {
	handler := NewDropHandler(testLog(), &mockUpdater{})
	req := httptest.NewRequest(http.MethodDelete, "/api/db", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestSearchHandler_Success(t *testing.T) {
	handler := NewSearchHandler(testLog(), &mockSearcher{result: []core.Comics{{ID: 1, URL: "u"}}})
	req := httptest.NewRequest(http.MethodGet, "/api/search?phrase=test&limit=5", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestSearchHandler_MissingPhrase(t *testing.T) {
	handler := NewSearchHandler(testLog(), &mockSearcher{})
	req := httptest.NewRequest(http.MethodGet, "/api/search", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestSearchHandler_InvalidLimit(t *testing.T) {
	handler := NewSearchHandler(testLog(), &mockSearcher{})
	req := httptest.NewRequest(http.MethodGet, "/api/search?phrase=test&limit=abc", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestSearchIndexHandler_Success(t *testing.T) {
	handler := NewSearchIndexHandler(testLog(), &mockSearcher{result: []core.Comics{{ID: 1, URL: "u"}}})
	req := httptest.NewRequest(http.MethodGet, "/api/isearch?phrase=test", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestSearchIndexHandler_MissingPhrase(t *testing.T) {
	handler := NewSearchIndexHandler(testLog(), &mockSearcher{})
	req := httptest.NewRequest(http.MethodGet, "/api/isearch", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestUpdateStatsHandler_Error(t *testing.T) {
	handler := NewUpdateStatsHandler(testLog(), &mockUpdater{statsErr: errors.New("fail")})
	req := httptest.NewRequest(http.MethodGet, "/api/db/stats", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}

func TestUpdateStatusHandler_Error(t *testing.T) {
	handler := NewUpdateStatusHandler(testLog(), &mockUpdater{statusErr: errors.New("fail")})
	req := httptest.NewRequest(http.MethodGet, "/api/db/status", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}

func TestDropHandler_AlreadyRunning(t *testing.T) {
	handler := NewDropHandler(testLog(), &mockUpdater{dropErr: core.ErrAlreadyExists})
	req := httptest.NewRequest(http.MethodDelete, "/api/db", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Errorf("expected 202, got %d", rr.Code)
	}
}

func TestSearchHandler_Error(t *testing.T) {
	handler := NewSearchHandler(testLog(), &mockSearcher{err: errors.New("fail")})
	req := httptest.NewRequest(http.MethodGet, "/api/search?phrase=test", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}

func TestSearchIndexHandler_Error(t *testing.T) {
	handler := NewSearchIndexHandler(testLog(), &mockSearcher{err: errors.New("fail")})
	req := httptest.NewRequest(http.MethodGet, "/api/isearch?phrase=test", nil)
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Code)
	}
}
