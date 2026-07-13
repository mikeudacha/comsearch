package core

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
)

// --- Mocks ---

type mockDB struct {
	ids      []int
	idsErr   error
	stats    DBStats
	statsErr error
	addErr   error
	dropErr  error
}

func (m *mockDB) Add(_ context.Context, _ Comics) error    { return m.addErr }
func (m *mockDB) Stats(_ context.Context) (DBStats, error) { return m.stats, m.statsErr }
func (m *mockDB) IDs(_ context.Context) ([]int, error)     { return m.ids, m.idsErr }
func (m *mockDB) Drop(_ context.Context) error             { return m.dropErr }

type mockXKCD struct {
	lastID    int
	lastIDErr error
	getErr    error
}

func (m *mockXKCD) Get(_ context.Context, id int) (XKCDInfo, error) {
	if m.getErr != nil {
		return XKCDInfo{}, m.getErr
	}
	return XKCDInfo{ID: id, URL: "http://xkcd.com/" + string(rune('0'+id)), Description: "test"}, nil
}
func (m *mockXKCD) LastID(_ context.Context) (int, error) { return m.lastID, m.lastIDErr }

type mockWords struct {
	words []string
	err   error
}

func (m *mockWords) Norm(_ context.Context, _ string) ([]string, error) {
	return m.words, m.err
}

type mockNotifier struct {
	updatedCalled bool
	droppedCalled bool
	err           error
}

func (m *mockNotifier) NotifyUpdated() error { m.updatedCalled = true; return m.err }
func (m *mockNotifier) NotifyDropped() error { m.droppedCalled = true; return m.err }

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

// --- Tests ---

func TestNewService_InvalidConcurrency(t *testing.T) {
	_, err := NewService(testLogger(), &mockDB{}, &mockXKCD{}, &mockWords{}, &mockNotifier{}, 0)
	if err == nil {
		t.Error("expected error for concurrency=0")
	}
}

func TestNewService_Valid(t *testing.T) {
	s, err := NewService(testLogger(), &mockDB{}, &mockXKCD{}, &mockWords{}, &mockNotifier{}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatal("expected non-nil service")
	}
}

func TestStatus_Idle(t *testing.T) {
	s, _ := NewService(testLogger(), &mockDB{}, &mockXKCD{}, &mockWords{}, &mockNotifier{}, 1)
	if st := s.Status(context.Background()); st != StatusIdle {
		t.Errorf("expected idle, got %v", st)
	}
}

func TestStats_Success(t *testing.T) {
	db := &mockDB{stats: DBStats{WordsTotal: 100, WordsUnique: 50, ComicsFetched: 10}}
	xkcd := &mockXKCD{lastID: 20}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{}, &mockNotifier{}, 1)

	stats, err := s.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.WordsTotal != 100 {
		t.Errorf("expected 100 words total, got %d", stats.WordsTotal)
	}
	if stats.ComicsTotal != 19 {
		t.Errorf("expected 19 comics total, got %d", stats.ComicsTotal)
	}
}

func TestStats_DBError(t *testing.T) {
	db := &mockDB{statsErr: errors.New("db error")}
	xkcd := &mockXKCD{lastID: 10}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{}, &mockNotifier{}, 1)

	_, err := s.Stats(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestStats_XKCDError(t *testing.T) {
	db := &mockDB{stats: DBStats{}}
	xkcd := &mockXKCD{lastIDErr: errors.New("xkcd error")}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{}, &mockNotifier{}, 1)

	_, err := s.Stats(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestUpdate_NoMissing(t *testing.T) {
	db := &mockDB{ids: []int{1, 2, 3}}
	xkcd := &mockXKCD{lastID: 3}
	notifier := &mockNotifier{}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{words: []string{"w"}}, notifier, 1)

	err := s.Update(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdate_FetchNew(t *testing.T) {
	db := &mockDB{ids: []int{1}}
	xkcd := &mockXKCD{lastID: 3}
	notifier := &mockNotifier{}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{words: []string{"w"}}, notifier, 1)

	err := s.Update(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !notifier.updatedCalled {
		t.Error("expected notifier.NotifyUpdated to be called")
	}
}

func TestUpdate_AlreadyRunning(t *testing.T) {
	db := &mockDB{ids: []int{1}}
	xkcd := &mockXKCD{lastID: 3}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{words: []string{"w"}}, &mockNotifier{}, 1)

	s.running.Store(true)
	err := s.Update(context.Background())
	if !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestUpdate_LastIDError(t *testing.T) {
	xkcd := &mockXKCD{lastIDErr: errors.New("fail")}
	s, _ := NewService(testLogger(), &mockDB{}, xkcd, &mockWords{}, &mockNotifier{}, 1)

	err := s.Update(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestUpdate_IDsError(t *testing.T) {
	xkcd := &mockXKCD{lastID: 5}
	db := &mockDB{idsErr: errors.New("fail")}
	s, _ := NewService(testLogger(), db, xkcd, &mockWords{}, &mockNotifier{}, 1)

	err := s.Update(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestDrop_Success(t *testing.T) {
	notifier := &mockNotifier{}
	s, _ := NewService(testLogger(), &mockDB{}, &mockXKCD{}, &mockWords{}, notifier, 1)

	err := s.Drop(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !notifier.droppedCalled {
		t.Error("expected notifier.NotifyDropped to be called")
	}
}

func TestDrop_AlreadyRunning(t *testing.T) {
	s, _ := NewService(testLogger(), &mockDB{}, &mockXKCD{}, &mockWords{}, &mockNotifier{}, 1)
	s.running.Store(true)

	err := s.Drop(context.Background())
	if !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestDrop_DBError(t *testing.T) {
	db := &mockDB{dropErr: errors.New("fail")}
	s, _ := NewService(testLogger(), db, &mockXKCD{}, &mockWords{}, &mockNotifier{}, 1)

	err := s.Drop(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}
